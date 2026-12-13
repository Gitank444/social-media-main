package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"social-media-backend/internal/database"
	"social-media-backend/internal/middleware"
	"social-media-backend/internal/models"
)

type TweetHandler struct {
	store *database.Store
}

func NewTweetHandler(store *database.Store) *TweetHandler {
	return &TweetHandler{store: store}
}

// HandleTweets dispatches /api/tweets requests based on HTTP method
func (h *TweetHandler) HandleTweets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.ListTweets(w, r)
	case http.MethodPost:
		middleware.RequireAuth(h.store, h.CreateTweet)(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// ListTweets returns all tweets chronologically
func (h *TweetHandler) ListTweets(w http.ResponseWriter, r *http.Request) {
	currentUserID := middleware.GetUserID(r)
	tweets := h.store.GetTweets(currentUserID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tweets)
}

// CreateTweet posts a new tweet for the current user
func (h *TweetHandler) CreateTweet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID <= 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req models.CreateTweetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
		return
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		http.Error(w, `{"error":"tweet content cannot be empty"}`, http.StatusBadRequest)
		return
	}
	if len(content) > 280 {
		http.Error(w, `{"error":"tweet content cannot exceed 280 characters"}`, http.StatusBadRequest)
		return
	}

	tweet, err := h.store.CreateTweet(userID, content)
	if err != nil {
		http.Error(w, `{"error":"failed to create tweet"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(tweet)
}

// ListLikedTweets returns all tweets liked by the authenticated user
func (h *TweetHandler) ListLikedTweets(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID <= 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	tweets := h.store.GetLikedTweets(userID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tweets)
}

// ListUserTweets returns tweets or replies by a specific user
func (h *TweetHandler) ListUserTweets(w http.ResponseWriter, r *http.Request) {
	currentUserID := middleware.GetUserID(r)

	path := strings.TrimPrefix(r.URL.Path, "/api/tweets/user/")

	// Check if requesting user's replies: /api/tweets/user/{id}/replies
	if strings.HasSuffix(path, "/replies") {
		idStr := strings.TrimSuffix(path, "/replies")
		targetUserID, err := strconv.Atoi(idStr)
		if err != nil || targetUserID <= 0 {
			http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
			return
		}
		replies := h.store.GetUserReplies(targetUserID, currentUserID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(replies)
		return
	}

	targetUserID, err := strconv.Atoi(path)
	if err != nil || targetUserID <= 0 {
		http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
		return
	}

	tweets := h.store.GetUserTweets(targetUserID, currentUserID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tweets)
}

// HandleTweetAction handles /api/tweets/{id}/like and /api/tweets/{id}/comments
func (h *TweetHandler) HandleTweetAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/tweets/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}

	tweetID, err := strconv.Atoi(parts[0])
	if err != nil || tweetID <= 0 {
		http.Error(w, `{"error":"invalid tweet id"}`, http.StatusBadRequest)
		return
	}

	action := parts[1]

	switch action {
	case "like":
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		middleware.RequireAuth(h.store, func(w http.ResponseWriter, r *http.Request) {
			userID := middleware.GetUserID(r)
			liked, likesCount, err := h.store.ToggleLike(userID, tweetID)
			if err != nil {
				if err == database.ErrTweetNotFound {
					http.Error(w, `{"error":"tweet not found"}`, http.StatusNotFound)
					return
				}
				http.Error(w, `{"error":"failed to update like"}`, http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(models.LikeResponse{
				Liked:      liked,
				LikesCount: likesCount,
			})
		})(w, r)

	case "comments":
		switch r.Method {
		case http.MethodGet:
			comments := h.store.GetComments(tweetID)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(comments)

		case http.MethodPost:
			middleware.RequireAuth(h.store, func(w http.ResponseWriter, r *http.Request) {
				userID := middleware.GetUserID(r)
				var req models.CreateCommentRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
					return
				}

				content := strings.TrimSpace(req.Content)
				if content == "" {
					http.Error(w, `{"error":"comment content cannot be empty"}`, http.StatusBadRequest)
					return
				}
				if len(content) > 280 {
					http.Error(w, `{"error":"comment cannot exceed 280 characters"}`, http.StatusBadRequest)
					return
				}

				comment, err := h.store.CreateComment(tweetID, userID, content)
				if err != nil {
					if err == database.ErrTweetNotFound {
						http.Error(w, `{"error":"tweet not found"}`, http.StatusNotFound)
						return
					}
					http.Error(w, `{"error":"failed to add comment"}`, http.StatusInternalServerError)
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(comment)
			})(w, r)

		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}

	default:
		http.NotFound(w, r)
	}
}

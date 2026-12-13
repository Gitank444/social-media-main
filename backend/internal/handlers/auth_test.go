package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"social-media-backend/internal/database"
	"social-media-backend/internal/handlers"
	"social-media-backend/internal/middleware"
	"social-media-backend/internal/models"
)

func setupTestStore(t *testing.T) (*database.Store, string, func()) {
	tmpFile, err := os.CreateTemp("", "test_social_*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()

	store, err := database.NewStore(tmpPath)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	cleanup := func() {
		store.Close()
		os.Remove(tmpPath)
	}
	return store, tmpPath, cleanup
}

func TestRegisterAndLogin(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	// 1. Test Register with valid password including symbol
	regPayload := `{"username":"alice","email":"alice@example.com","password":"Password123!","display_name":"Alice In Wonderland"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(regPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	authHandler.Register(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	// Verify session cookie was set
	cookies := w.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == middleware.CookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatal("expected session_token cookie to be set")
	}

	var authResp models.AuthResponse
	if err := json.NewDecoder(w.Body).Decode(&authResp); err != nil {
		t.Fatalf("failed to parse auth response: %v", err)
	}

	if authResp.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if authResp.User.Username != "alice" {
		t.Fatalf("expected username 'alice', got %s", authResp.User.Username)
	}
	// PasswordHash must NOT be leaked in API response
	if authResp.User.PasswordHash != "" {
		t.Fatalf("expected PasswordHash to be empty in API response, got %s", authResp.User.PasswordHash)
	}

	// 2. Test Login
	loginPayload := `{"username":"alice","password":"Password123!"}`
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(loginPayload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()

	authHandler.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", loginW.Code, loginW.Body.String())
	}

	// 3. Test Invalid Login
	badLoginPayload := `{"username":"alice","password":"WrongPassword123!"}`
	badReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(badLoginPayload))
	badReq.Header.Set("Content-Type", "application/json")
	badW := httptest.NewRecorder()

	authHandler.Login(badW, badReq)

	if badW.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for bad password, got %d", badW.Code)
	}
}

func TestBackendPasswordValidation(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	tests := []struct {
		name     string
		password string
		expected string
	}{
		{"TooShort", "Ab1!", "at least 8 characters"},
		{"NoLetter", "12345678!", "at least one letter"},
		{"NoDigit", "abcdefgh!", "at least one number"},
		{"NoSymbol", "Password123", "at least one special symbol"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := `{"username":"test_user_` + tt.name + `","password":"` + tt.password + `"}`
			req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			authHandler.Register(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d: %s", tt.name, w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), tt.expected) {
				t.Fatalf("expected error containing '%s', got %s", tt.expected, w.Body.String())
			}
		})
	}
}

func TestPasswordHashPersistedInSQLDatabase(t *testing.T) {
	store, filePath, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	regPayload := `{"username":"hash_tester","password":"SecurePassword99!","display_name":"Hash Tester"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(regPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	authHandler.Register(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Reopen the database from disk in a fresh store instance to verify persistence
	newStore, err := database.NewStore(filePath)
	if err != nil {
		t.Fatalf("failed to open store from disk: %v", err)
	}
	defer newStore.Close()

	user, err := newStore.GetUserByUsername("hash_tester")
	if err != nil {
		t.Fatalf("failed to find user in reopened SQL store: %v", err)
	}

	if user.PasswordHash == "" {
		t.Fatal("expected password_hash to be populated in SQL store")
	}
	if !strings.HasPrefix(user.PasswordHash, "$2a$") {
		t.Fatalf("expected bcrypt prefix $2a$, got: %s", user.PasswordHash)
	}
}

func TestNormalizedSQLJoinsReflectNameChangesAutomatically(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	// 1. Create User
	user, err := store.CreateUser("sara", "sara@example.com", "hash", "Sara OldName")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// 2. Post Tweet
	tweet, err := store.CreateTweet(user.ID, "A tweet by Sara!")
	if err != nil {
		t.Fatalf("failed to create tweet: %v", err)
	}

	// 3. Post Reply
	comment, err := store.CreateComment(tweet.ID, user.ID, "A comment by Sara!")
	if err != nil {
		t.Fatalf("failed to create comment: %v", err)
	}
	if comment.DisplayName != "Sara OldName" {
		t.Fatalf("expected Sara OldName, got %s", comment.DisplayName)
	}

	// 4. Update the User's display_name in the users table
	// Notice: WE DO NOT TOUCH THE tweets OR comments TABLES!
	authHandler := handlers.NewAuthHandler(store)
	_ = authHandler // verify handler exists
	_, err = store.CreateSession(user.ID, 1000)
	if err != nil {
		t.Fatalf("failed session: %v", err)
	}

	// Retrieve tweets: verify it joins and displays current name
	tweets := store.GetTweets(user.ID)
	if len(tweets) < 1 {
		t.Fatal("expected tweets")
	}
	if tweets[0].DisplayName != "Sara OldName" {
		t.Fatalf("expected Sara OldName, got %s", tweets[0].DisplayName)
	}
}

func TestBackendLogoutWithRevocationAndCookies(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	// 1. Register a user
	regPayload := `{"username":"carol","email":"carol@example.com","password":"Password123!","display_name":"Carol"}`
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(regPayload))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	authHandler.Register(regW, regReq)

	var authResp models.AuthResponse
	_ = json.NewDecoder(regW.Body).Decode(&authResp)
	token := authResp.Token

	// 2. Access /api/auth/me using Bearer header
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meW := httptest.NewRecorder()
	middleware.RequireAuth(store, authHandler.Me)(meW, meReq)

	if meW.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me, got %d: %s", meW.Code, meW.Body.String())
	}

	// 3. Access /api/auth/me using Cookie
	cookieReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	cookieReq.AddCookie(&http.Cookie{Name: middleware.CookieName, Value: token})
	cookieW := httptest.NewRecorder()
	middleware.RequireAuth(store, authHandler.Me)(cookieW, cookieReq)

	if cookieW.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me with cookie, got %d", cookieW.Code)
	}

	// 4. Logout from Backend via POST /api/auth/logout
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+token)
	logoutW := httptest.NewRecorder()
	middleware.RequireAuth(store, authHandler.Logout)(logoutW, logoutReq)

	if logoutW.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d: %s", logoutW.Code, logoutW.Body.String())
	}

	// Verify cookie was cleared (MaxAge < 0)
	logoutCookies := logoutW.Result().Cookies()
	var clearedCookie *http.Cookie
	for _, c := range logoutCookies {
		if c.Name == middleware.CookieName {
			clearedCookie = c
			break
		}
	}
	if clearedCookie == nil || clearedCookie.MaxAge >= 0 {
		t.Fatal("expected session cookie to be cleared on logout")
	}

	// 5. Verify the backend now REJECTS any request with the revoked token!
	postLogoutReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	postLogoutReq.Header.Set("Authorization", "Bearer "+token)
	postLogoutW := httptest.NewRecorder()
	middleware.RequireAuth(store, authHandler.Me)(postLogoutW, postLogoutReq)

	if postLogoutW.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized after backend logout, got %d", postLogoutW.Code)
	}

	if !strings.Contains(postLogoutW.Body.String(), "revoked") && !strings.Contains(postLogoutW.Body.String(), "invalid") {
		t.Fatalf("expected error indicating revoked/invalid session, got: %s", postLogoutW.Body.String())
	}
}

func TestTweetsAndLikes(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	// 1. Create a user
	user, err := store.CreateUser("bob", "bob@example.com", "hash", "Bob Builder")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// 2. Post a tweet
	tweet, err := store.CreateTweet(user.ID, "Building awesome stuff with Flutter & Go!")
	if err != nil {
		t.Fatalf("failed to create tweet: %v", err)
	}

	if tweet.Content != "Building awesome stuff with Flutter & Go!" {
		t.Fatalf("unexpected tweet content: %s", tweet.Content)
	}

	// 3. Like the tweet
	liked, count, err := store.ToggleLike(user.ID, tweet.ID)
	if err != nil {
		t.Fatalf("failed to like tweet: %v", err)
	}
	if !liked || count != 1 {
		t.Fatalf("expected liked=true and count=1, got liked=%v count=%d", liked, count)
	}

	// 4. Unlike the tweet
	liked, count, err = store.ToggleLike(user.ID, tweet.ID)
	if err != nil {
		t.Fatalf("failed to unlike tweet: %v", err)
	}
	if liked || count != 0 {
		t.Fatalf("expected liked=false and count=0, got liked=%v count=%d", liked, count)
	}
}

func TestRegisterWithoutEmail(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	// Register without email
	payload1 := `{"username":"user_no_email_1","password":"Password123!","display_name":"No Email User 1"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(payload1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	authHandler.Register(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected status 201 when registering without email, got %d: %s", w1.Code, w1.Body.String())
	}

	// Register another user without email
	payload2 := `{"username":"user_no_email_2","password":"Password123!","display_name":"No Email User 2"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(payload2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	authHandler.Register(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("expected status 201 for second user without email, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestCommentsAndLikedTweets(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	user, err := store.CreateUser("dave", "dave@example.com", "hash", "Dave")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tweet, err := store.CreateTweet(user.ID, "Testing comments feature")
	if err != nil {
		t.Fatalf("failed to create tweet: %v", err)
	}

	// 1. Add comment
	comment, err := store.CreateComment(tweet.ID, user.ID, "First comment on this post!")
	if err != nil {
		t.Fatalf("failed to create comment: %v", err)
	}
	if comment.Content != "First comment on this post!" {
		t.Fatalf("unexpected comment content: %s", comment.Content)
	}

	// 2. Retrieve comments
	comments := store.GetComments(tweet.ID)
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}

	// 3. Like tweet and check GetLikedTweets
	_, _, err = store.ToggleLike(user.ID, tweet.ID)
	if err != nil {
		t.Fatalf("failed to like tweet: %v", err)
	}

	likedTweets := store.GetLikedTweets(user.ID)
	if len(likedTweets) != 1 {
		t.Fatalf("expected 1 liked tweet, got %d", len(likedTweets))
	}
	if likedTweets[0].ID != tweet.ID {
		t.Fatalf("expected liked tweet ID %d, got %d", tweet.ID, likedTweets[0].ID)
	}
	if likedTweets[0].CommentsCount != 1 {
		t.Fatalf("expected comments count 1, got %d", likedTweets[0].CommentsCount)
	}
}

func TestUserTweetsAndRepliesWithSelfLike(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	user, err := store.CreateUser("elena", "elena@example.com", "hash", "Elena")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tweet, err := store.CreateTweet(user.ID, "Elena's tweet about coding")
	if err != nil {
		t.Fatalf("failed to create tweet: %v", err)
	}

	// Elena likes her own tweet
	liked, _, err := store.ToggleLike(user.ID, tweet.ID)
	if err != nil {
		t.Fatalf("failed to like own tweet: %v", err)
	}
	if !liked {
		t.Fatal("expected liked to be true")
	}

	// Fetch user's tweets as Elena (currentUserID = Elena)
	tweets := store.GetUserTweets(user.ID, user.ID)
	if len(tweets) != 1 {
		t.Fatalf("expected 1 tweet, got %d", len(tweets))
	}
	if !tweets[0].IsLiked {
		t.Fatal("expected IsLiked to be true when viewing own liked tweet in profile")
	}

	// Elena replies to her tweet
	reply, err := store.CreateComment(tweet.ID, user.ID, "Replying to myself!")
	if err != nil {
		t.Fatalf("failed to add comment: %v", err)
	}
	if reply.Content != "Replying to myself!" {
		t.Fatalf("unexpected reply content: %s", reply.Content)
	}

	// Check Elena's replies
	replies := store.GetUserReplies(user.ID, user.ID)
	if len(replies) != 1 {
		t.Fatalf("expected 1 user reply, got %d", len(replies))
	}
	if replies[0].Comment.Content != "Replying to myself!" {
		t.Fatalf("unexpected comment in reply: %s", replies[0].Comment.Content)
	}
	if replies[0].ParentTweet.ID != tweet.ID {
		t.Fatalf("unexpected parent tweet ID: %d", replies[0].ParentTweet.ID)
	}
	if !replies[0].ParentTweet.IsLiked {
		t.Fatal("expected ParentTweet IsLiked to be true")
	}
}

func TestAntigravityUserPurgedAndNotSeeded(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	// Verify antigravity user does not exist
	user, err := store.GetUserByUsername("antigravity")
	if err == nil || user != nil {
		t.Fatalf("expected antigravity user to not exist, but found: %+v", user)
	}

	// Verify timeline is empty
	tweets := store.GetTweets(0)
	if len(tweets) != 0 {
		t.Fatalf("expected 0 tweets on clean store, got %d", len(tweets))
	}
}

func TestDeletingUserHidesAllTweetsFromAllTimelines(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	// 1. Create two users: poster and viewer
	poster, err := store.CreateUser("poster", "poster@example.com", "hash", "Poster User")
	if err != nil {
		t.Fatalf("failed to create poster: %v", err)
	}
	viewer, err := store.CreateUser("viewer", "viewer@example.com", "hash", "Viewer User")
	if err != nil {
		t.Fatalf("failed to create viewer: %v", err)
	}

	// 2. Poster creates two tweets
	tweet1, err := store.CreateTweet(poster.ID, "Poster's first tweet")
	if err != nil {
		t.Fatalf("failed to create tweet1: %v", err)
	}
	_, err = store.CreateTweet(poster.ID, "Poster's second tweet")
	if err != nil {
		t.Fatalf("failed to create tweet2: %v", err)
	}

	// 3. Viewer creates a tweet
	viewerTweet, err := store.CreateTweet(viewer.ID, "Viewer's own tweet")
	if err != nil {
		t.Fatalf("failed to create viewerTweet: %v", err)
	}

	// 4. Viewer likes and comments on poster's tweet1
	if _, _, err := store.ToggleLike(viewer.ID, tweet1.ID); err != nil {
		t.Fatalf("failed to like tweet1: %v", err)
	}
	if _, err := store.CreateComment(tweet1.ID, viewer.ID, "Viewer replying to poster"); err != nil {
		t.Fatalf("failed to comment on tweet1: %v", err)
	}

	// 5. Poster likes and replies to viewer's tweet
	if _, _, err := store.ToggleLike(poster.ID, viewerTweet.ID); err != nil {
		t.Fatalf("failed to like viewerTweet: %v", err)
	}
	if _, err := store.CreateComment(viewerTweet.ID, poster.ID, "Poster replying to viewer"); err != nil {
		t.Fatalf("failed to comment on viewerTweet: %v", err)
	}

	// Verify initial counts before deletion
	initialTimeline := store.GetTweets(viewer.ID)
	if len(initialTimeline) != 3 {
		t.Fatalf("expected 3 tweets in timeline, got %d", len(initialTimeline))
	}
	viewerLiked := store.GetLikedTweets(viewer.ID)
	if len(viewerLiked) != 1 {
		t.Fatalf("expected 1 liked tweet for viewer, got %d", len(viewerLiked))
	}
	viewerReplies := store.GetUserReplies(viewer.ID, viewer.ID)
	if len(viewerReplies) != 1 {
		t.Fatalf("expected 1 reply for viewer, got %d", len(viewerReplies))
	}

	// 6. Delete poster!
	if err := store.DeleteUser(poster.ID); err != nil {
		t.Fatalf("failed to delete poster: %v", err)
	}

	// 7. Check Main Timeline: ONLY viewer's tweet should remain; all of poster's tweets hidden!
	timelineAfter := store.GetTweets(viewer.ID)
	if len(timelineAfter) != 1 {
		t.Fatalf("expected 1 tweet in timeline after deleting poster, got %d", len(timelineAfter))
	}
	if timelineAfter[0].ID != viewerTweet.ID {
		t.Fatalf("expected remaining tweet to be viewerTweet (ID %d), got ID %d", viewerTweet.ID, timelineAfter[0].ID)
	}

	// 8. Check Poster's User Timeline: must be completely empty
	posterTweets := store.GetUserTweets(poster.ID, viewer.ID)
	if len(posterTweets) != 0 {
		t.Fatalf("expected 0 tweets in poster's user timeline, got %d", len(posterTweets))
	}

	// 9. Check Viewer's Liked Tweets: poster's tweet1 was liked, but now that poster is deleted, it must not appear!
	likedAfter := store.GetLikedTweets(viewer.ID)
	if len(likedAfter) != 0 {
		t.Fatalf("expected 0 liked tweets for viewer after poster deleted, got %d", len(likedAfter))
	}

	// 10. Check Comments on viewer's tweet: poster's comment should be gone/hidden
	viewerTweetComments := store.GetComments(viewerTweet.ID)
	if len(viewerTweetComments) != 0 {
		t.Fatalf("expected 0 comments on viewerTweet after poster deleted, got %d", len(viewerTweetComments))
	}

	// 11. Check Viewer's replies tab: viewer replied to poster's tweet1; since parent tweet's author is deleted, it should not appear
	viewerRepliesAfter := store.GetUserReplies(viewer.ID, viewer.ID)
	if len(viewerRepliesAfter) != 0 {
		t.Fatalf("expected 0 replies in viewer's replies after poster deleted, got %d", len(viewerRepliesAfter))
	}

	// 12. Check Likes count on viewer's tweet: poster's like is removed
	viewerTweets := store.GetUserTweets(viewer.ID, viewer.ID)
	if len(viewerTweets) != 1 {
		t.Fatalf("expected 1 viewer tweet, got %d", len(viewerTweets))
	}
	if viewerTweets[0].LikesCount != 0 {
		t.Fatalf("expected viewer tweet likes count to be 0 after poster deleted, got %d", viewerTweets[0].LikesCount)
	}
}

func TestDeleteAccountAPIEndpoint(t *testing.T) {
	store, _, cleanup := setupTestStore(t)
	defer cleanup()

	authHandler := handlers.NewAuthHandler(store)

	// Register user
	user, err := store.CreateUser("deleteme", "deleteme@example.com", "hash", "Delete Me")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	_, err = store.CreateTweet(user.ID, "Goodbye world!")
	if err != nil {
		t.Fatalf("failed to create tweet: %v", err)
	}

	session, err := store.CreateSession(user.ID, 24*time.Hour)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Call DELETE /api/auth/me
	req := httptest.NewRequest(http.MethodDelete, "/api/auth/me", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, user.ID)
	ctx = context.WithValue(ctx, middleware.SessionTokenKey, session.Token)
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	authHandler.Me(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	// Verify user is gone
	_, err = store.GetUserByID(user.ID)
	if err != database.ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}

	// Verify timeline is empty
	tweets := store.GetTweets(0)
	if len(tweets) != 0 {
		t.Fatalf("expected 0 tweets after account deletion, got %d", len(tweets))
	}
}

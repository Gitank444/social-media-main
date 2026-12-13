package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"social-media-backend/internal/database"
	"social-media-backend/internal/handlers"
	"social-media-backend/internal/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = os.Getenv("DATA_PATH")
	}
	if dbPath == "" {
		dbPath = "data/social.db"
	}

	// Initialize SQL database store
	store, err := database.NewStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer store.Close()

	authHandler := handlers.NewAuthHandler(store)
	tweetHandler := handlers.NewTweetHandler(store)

	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok","message":"Social Media Backend is healthy"}`)
	})

	// Auth routes
	mux.HandleFunc("/api/auth/register", authHandler.Register)
	mux.HandleFunc("/api/auth/login", authHandler.Login)
	mux.HandleFunc("/api/auth/logout", middleware.RequireAuth(store, authHandler.Logout))
	mux.HandleFunc("/api/auth/logout-all", middleware.RequireAuth(store, authHandler.LogoutAll))
	mux.HandleFunc("/api/auth/me", middleware.RequireAuth(store, authHandler.Me))
	mux.HandleFunc("/api/auth/delete", middleware.RequireAuth(store, authHandler.DeleteAccount))

	// Tweet routes
	mux.HandleFunc("/api/tweets/liked", middleware.RequireAuth(store, tweetHandler.ListLikedTweets))
	mux.HandleFunc("/api/tweets/user/", middleware.OptionalAuth(store, tweetHandler.ListUserTweets))
	mux.HandleFunc("/api/tweets", middleware.OptionalAuth(store, tweetHandler.HandleTweets))
	mux.HandleFunc("/api/tweets/", tweetHandler.HandleTweetAction)

	// Apply Middlewares: CORS + Logger
	handler := middleware.CORS(middleware.Logger(mux))

	addr := ":" + port
	log.Printf("==================================================")
	log.Printf("🚀 Social Backend Server running on http://localhost:%s", port)
	log.Printf("   Health check: http://localhost:%s/api/health", port)
	log.Printf("   Logout API:   http://localhost:%s/api/auth/logout", port)
	log.Printf("   Tweets API:   http://localhost:%s/api/tweets", port)
	log.Printf("==================================================")

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

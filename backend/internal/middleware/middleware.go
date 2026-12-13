package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"social-media-backend/internal/database"
)

type contextKey string

const (
	UserIDKey       contextKey = "user_id"
	SessionTokenKey contextKey = "session_token"
	CookieName                 = "session_token"
)

// CORS Middleware enables cross-origin requests for Flutter web & mobile, supporting cookies & credentials
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Cookie")
		w.Header().Set("Access-Control-Expose-Headers", "Set-Cookie")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Logger logs each incoming HTTP request
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.Method, r.RemoteAddr, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// ExtractSessionToken extracts session token from either Authorization header or Cookie
func ExtractSessionToken(r *http.Request) string {
	// 1. Check Bearer token in Authorization header
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token != "" {
			return token
		}
	}

	// 2. Check Cookie
	if cookie, err := r.Cookie(CookieName); err == nil && cookie.Value != "" {
		return strings.TrimSpace(cookie.Value)
	}

	return ""
}

// RequireAuth validates stateful session from either Bearer header or Cookie
func RequireAuth(store *database.Store, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := ExtractSessionToken(r)
		if token == "" {
			http.Error(w, `{"error":"unauthorized: missing authorization header or session cookie"}`, http.StatusUnauthorized)
			return
		}

		session, err := store.GetSession(token)
		if err != nil {
			http.Error(w, `{"error":"unauthorized: session is invalid, revoked, or expired"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, session.UserID)
		ctx = context.WithValue(ctx, SessionTokenKey, session.Token)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// OptionalAuth attaches session info if present without blocking unauthenticated requests
func OptionalAuth(store *database.Store, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := ExtractSessionToken(r)
		if token != "" {
			session, err := store.GetSession(token)
			if err == nil {
				ctx := context.WithValue(r.Context(), UserIDKey, session.UserID)
				ctx = context.WithValue(ctx, SessionTokenKey, session.Token)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	}
}

// GetUserID retrieves the authenticated user ID from context
func GetUserID(r *http.Request) int {
	if val := r.Context().Value(UserIDKey); val != nil {
		if id, ok := val.(int); ok {
			return id
		}
	}
	return 0
}

// GetSessionToken retrieves the active session token from context
func GetSessionToken(r *http.Request) string {
	if val := r.Context().Value(SessionTokenKey); val != nil {
		if token, ok := val.(string); ok {
			return token
		}
	}
	return ""
}

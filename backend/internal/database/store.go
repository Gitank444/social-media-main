package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/glebarez/go-sqlite"
	"social-media-backend/internal/models"
)

type Store struct {
	db *sql.DB
}

var (
	ErrUserExists     = errors.New("username already taken")
	ErrUserNotFound   = errors.New("user not found")
	ErrTweetNotFound  = errors.New("tweet not found")
	ErrSessionInvalid = errors.New("session is invalid, revoked, or expired")
)

func NewStore(dbPath string) (*Store, error) {
	// If path is not in-memory, ensure parent directory exists
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Optimize SQLite performance and concurrency
	db.SetMaxOpenConns(1) // SQLite single writer safety
	if _, err := db.Exec("PRAGMA journal_mode = WAL; PRAGMA foreign_keys = ON;"); err != nil {
		// Non-fatal if WAL is unsupported in memory
	}

	s := &Store{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	s.cleanupLegacySeed()

	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL COLLATE NOCASE,
		email TEXT,
		display_name TEXT NOT NULL,
		bio TEXT DEFAULT '',
		password_hash TEXT NOT NULL,
		deleted_at DATETIME DEFAULT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS tweets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tweet_id INTEGER NOT NULL REFERENCES tweets(id) ON DELETE CASCADE,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS likes (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tweet_id INTEGER NOT NULL REFERENCES tweets(id) ON DELETE CASCADE,
		created_at DATETIME NOT NULL,
		PRIMARY KEY (user_id, tweet_id)
	);

	CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL,
		revoked INTEGER NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_tweets_user ON tweets(user_id);
	CREATE INDEX IF NOT EXISTS idx_comments_tweet ON comments(tweet_id);
	CREATE INDEX IF NOT EXISTS idx_likes_tweet ON likes(tweet_id);
	CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
	`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}

	// Backwards compatibility migration: ensure deleted_at exists for existing databases
	_, _ = s.db.Exec("ALTER TABLE users ADD COLUMN deleted_at DATETIME DEFAULT NULL")

	return nil
}

// cleanupLegacySeed ensures any historical default 'antigravity' user and its posts are removed
func (s *Store) cleanupLegacySeed() {
	_ = s.DeleteUserByUsername("antigravity")
}

// ----------------------------------------------------
// Users
// ----------------------------------------------------

func (s *Store) CreateUser(username, email, passwordHash, displayName string) (*models.User, error) {
	normUsername := strings.TrimSpace(username)
	normEmail := strings.TrimSpace(email)

	// Check if username exists
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE LOWER(username) = LOWER(?)", normUsername).Scan(&count)
	if err == nil && count > 0 {
		return nil, ErrUserExists
	}

	// Check email if provided
	if normEmail != "" {
		err = s.db.QueryRow("SELECT COUNT(*) FROM users WHERE email != '' AND LOWER(email) = LOWER(?)", normEmail).Scan(&count)
		if err == nil && count > 0 {
			return nil, ErrUserExists
		}
	}

	now := time.Now()
	res, err := s.db.Exec(`
		INSERT INTO users (username, email, display_name, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, normUsername, normEmail, strings.TrimSpace(displayName), passwordHash, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrUserExists
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:           int(id),
		Username:     normUsername,
		Email:        normEmail,
		DisplayName:  strings.TrimSpace(displayName),
		PasswordHash: passwordHash,
		CreatedAt:    now,
	}, nil
}

func (s *Store) GetUserByUsername(username string) (*models.User, error) {
	norm := strings.TrimSpace(username)
	row := s.db.QueryRow(`
		SELECT id, username, email, display_name, bio, password_hash, deleted_at, created_at
		FROM users
		WHERE (LOWER(username) = LOWER(?) OR (email != '' AND LOWER(email) = LOWER(?)))
		  AND deleted_at IS NULL
		LIMIT 1
	`, norm, norm)

	var u models.User
	var emailVal, bioVal sql.NullString
	var deletedAtVal sql.NullTime
	err := row.Scan(&u.ID, &u.Username, &emailVal, &u.DisplayName, &bioVal, &u.PasswordHash, &deletedAtVal, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	u.Email = emailVal.String
	u.Bio = bioVal.String
	if deletedAtVal.Valid {
		u.DeletedAt = &deletedAtVal.Time
	}
	return &u, nil
}

func (s *Store) GetUserByID(id int) (*models.User, error) {
	row := s.db.QueryRow(`
		SELECT id, username, email, display_name, bio, password_hash, deleted_at, created_at
		FROM users
		WHERE id = ? AND deleted_at IS NULL
	`, id)

	var u models.User
	var emailVal, bioVal sql.NullString
	var deletedAtVal sql.NullTime
	err := row.Scan(&u.ID, &u.Username, &emailVal, &u.DisplayName, &bioVal, &u.PasswordHash, &deletedAtVal, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	u.Email = emailVal.String
	u.Bio = bioVal.String
	if deletedAtVal.Valid {
		u.DeletedAt = &deletedAtVal.Time
	}
	return &u, nil
}

// DeleteUser permanently deletes a user and cascades deletion to all their tweets,
// likes, comments, and sessions, hiding them completely from all timelines.
func (s *Store) DeleteUser(userID int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Delete likes on tweets authored by this user
	if _, err := tx.Exec("DELETE FROM likes WHERE tweet_id IN (SELECT id FROM tweets WHERE user_id = ?)", userID); err != nil {
		return err
	}

	// 2. Delete comments on tweets authored by this user
	if _, err := tx.Exec("DELETE FROM comments WHERE tweet_id IN (SELECT id FROM tweets WHERE user_id = ?)", userID); err != nil {
		return err
	}

	// 3. Delete likes made by this user
	if _, err := tx.Exec("DELETE FROM likes WHERE user_id = ?", userID); err != nil {
		return err
	}

	// 4. Delete comments made by this user
	if _, err := tx.Exec("DELETE FROM comments WHERE user_id = ?", userID); err != nil {
		return err
	}

	// 5. Delete all tweets authored by this user
	if _, err := tx.Exec("DELETE FROM tweets WHERE user_id = ?", userID); err != nil {
		return err
	}

	// 6. Delete all sessions for this user
	if _, err := tx.Exec("DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}

	// 7. Delete the user
	res, err := tx.Exec("DELETE FROM users WHERE id = ?", userID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrUserNotFound
	}

	return tx.Commit()
}

// DeleteUserByUsername deletes a user by username if they exist
func (s *Store) DeleteUserByUsername(username string) error {
	var userID int
	err := s.db.QueryRow("SELECT id FROM users WHERE LOWER(username) = LOWER(?)", strings.TrimSpace(username)).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	return s.DeleteUser(userID)
}

// SoftDeleteUser marks a user as deleted and revokes their active sessions
func (s *Store) SoftDeleteUser(userID int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	res, err := tx.Exec("UPDATE users SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, userID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrUserNotFound
	}

	if _, err := tx.Exec("UPDATE sessions SET revoked = 1 WHERE user_id = ?", userID); err != nil {
		return err
	}

	return tx.Commit()
}

// ----------------------------------------------------
// Stateful Sessions
// ----------------------------------------------------

func (s *Store) CreateSession(userID int, duration time.Duration) (*models.Session, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(b)
	now := time.Now()
	expiresAt := now.Add(duration)

	_, err := s.db.Exec(`
		INSERT INTO sessions (token, user_id, created_at, expires_at, revoked)
		VALUES (?, ?, ?, ?, 0)
	`, token, userID, now, expiresAt)
	if err != nil {
		return nil, err
	}

	return &models.Session{
		Token:     token,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}, nil
}

func (s *Store) GetSession(token string) (*models.Session, error) {
	row := s.db.QueryRow(`
		SELECT s.token, s.user_id, s.created_at, s.expires_at, s.revoked
		FROM sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.token = ? AND u.deleted_at IS NULL
	`, token)

	var sess models.Session
	var revokedInt int
	err := row.Scan(&sess.Token, &sess.UserID, &sess.CreatedAt, &sess.ExpiresAt, &revokedInt)
	if err != nil {
		return nil, ErrSessionInvalid
	}

	sess.Revoked = (revokedInt == 1)
	if sess.Revoked || time.Now().After(sess.ExpiresAt) {
		return nil, ErrSessionInvalid
	}

	return &sess, nil
}

func (s *Store) RevokeSession(token string) error {
	res, err := s.db.Exec("UPDATE sessions SET revoked = 1 WHERE token = ?", token)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrSessionInvalid
	}
	return nil
}

func (s *Store) RevokeAllUserSessions(userID int) error {
	_, err := s.db.Exec("UPDATE sessions SET revoked = 1 WHERE user_id = ?", userID)
	return err
}

// ----------------------------------------------------
// Tweets, Comments & Likes (Normalized Relational SQL)
// ----------------------------------------------------

func (s *Store) GetTweets(currentUserID int) []models.Tweet {
	query := `
		SELECT t.id, t.user_id, u.username, u.display_name, t.content, t.created_at,
		       (SELECT COUNT(*) FROM likes l JOIN users lu ON l.user_id = lu.id WHERE l.tweet_id = t.id AND lu.deleted_at IS NULL) AS likes_count,
		       (SELECT COUNT(*) FROM comments c JOIN users cu ON c.user_id = cu.id WHERE c.tweet_id = t.id AND cu.deleted_at IS NULL) AS comments_count,
		       CASE WHEN ? > 0 AND EXISTS (SELECT 1 FROM likes ul WHERE ul.tweet_id = t.id AND ul.user_id = ?) THEN 1 ELSE 0 END AS is_liked
		FROM tweets t
		JOIN users u ON t.user_id = u.id
		WHERE u.deleted_at IS NULL
		ORDER BY t.created_at DESC
	`

	rows, err := s.db.Query(query, currentUserID, currentUserID)
	if err != nil {
		return []models.Tweet{}
	}
	defer rows.Close()

	res := make([]models.Tweet, 0)
	for rows.Next() {
		var t models.Tweet
		var isLikedInt int
		if err := rows.Scan(&t.ID, &t.UserID, &t.Username, &t.DisplayName, &t.Content, &t.CreatedAt, &t.LikesCount, &t.CommentsCount, &isLikedInt); err == nil {
			t.IsLiked = (isLikedInt == 1)
			res = append(res, t)
		}
	}
	return res
}

func (s *Store) GetUserTweets(targetUserID int, currentUserID int) []models.Tweet {
	query := `
		SELECT t.id, t.user_id, u.username, u.display_name, t.content, t.created_at,
		       (SELECT COUNT(*) FROM likes l JOIN users lu ON l.user_id = lu.id WHERE l.tweet_id = t.id AND lu.deleted_at IS NULL) AS likes_count,
		       (SELECT COUNT(*) FROM comments c JOIN users cu ON c.user_id = cu.id WHERE c.tweet_id = t.id AND cu.deleted_at IS NULL) AS comments_count,
		       CASE WHEN ? > 0 AND EXISTS (SELECT 1 FROM likes ul WHERE ul.tweet_id = t.id AND ul.user_id = ?) THEN 1 ELSE 0 END AS is_liked
		FROM tweets t
		JOIN users u ON t.user_id = u.id
		WHERE t.user_id = ? AND u.deleted_at IS NULL
		ORDER BY t.created_at DESC
	`

	rows, err := s.db.Query(query, currentUserID, currentUserID, targetUserID)
	if err != nil {
		return []models.Tweet{}
	}
	defer rows.Close()

	res := make([]models.Tweet, 0)
	for rows.Next() {
		var t models.Tweet
		var isLikedInt int
		if err := rows.Scan(&t.ID, &t.UserID, &t.Username, &t.DisplayName, &t.Content, &t.CreatedAt, &t.LikesCount, &t.CommentsCount, &isLikedInt); err == nil {
			t.IsLiked = (isLikedInt == 1)
			res = append(res, t)
		}
	}
	return res
}

func (s *Store) GetLikedTweets(userID int) []models.Tweet {
	query := `
		SELECT t.id, t.user_id, u.username, u.display_name, t.content, t.created_at,
		       (SELECT COUNT(*) FROM likes l JOIN users lu ON l.user_id = lu.id WHERE l.tweet_id = t.id AND lu.deleted_at IS NULL) AS likes_count,
		       (SELECT COUNT(*) FROM comments c JOIN users cu ON c.user_id = cu.id WHERE c.tweet_id = t.id AND cu.deleted_at IS NULL) AS comments_count,
		       1 AS is_liked
		FROM tweets t
		JOIN users u ON t.user_id = u.id
		JOIN likes ul ON t.id = ul.tweet_id AND ul.user_id = ?
		WHERE u.deleted_at IS NULL
		ORDER BY ul.created_at DESC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return []models.Tweet{}
	}
	defer rows.Close()

	res := make([]models.Tweet, 0)
	for rows.Next() {
		var t models.Tweet
		var isLikedInt int
		if err := rows.Scan(&t.ID, &t.UserID, &t.Username, &t.DisplayName, &t.Content, &t.CreatedAt, &t.LikesCount, &t.CommentsCount, &isLikedInt); err == nil {
			t.IsLiked = true
			res = append(res, t)
		}
	}
	return res
}

func (s *Store) CreateTweet(userID int, content string) (*models.Tweet, error) {
	// Verify user exists and fetch current display name & username
	author, err := s.GetUserByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	now := time.Now()
	res, err := s.db.Exec(`
		INSERT INTO tweets (user_id, content, created_at)
		VALUES (?, ?, ?)
	`, userID, strings.TrimSpace(content), now)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Tweet{
		ID:            int(id),
		UserID:        author.ID,
		Username:      author.Username,
		DisplayName:   author.DisplayName,
		Content:       strings.TrimSpace(content),
		LikesCount:    0,
		CommentsCount: 0,
		IsLiked:       false,
		CreatedAt:     now,
	}, nil
}

func (s *Store) ToggleLike(userID int, tweetID int) (bool, int, error) {
	// Verify tweet exists
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM tweets WHERE id = ?", tweetID).Scan(&count)
	if err != nil || count == 0 {
		return false, 0, ErrTweetNotFound
	}

	// Check if already liked
	var existing int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM likes WHERE user_id = ? AND tweet_id = ?", userID, tweetID).Scan(&existing)

	isLiked := false
	if existing > 0 {
		// Unlike
		_, err = s.db.Exec("DELETE FROM likes WHERE user_id = ? AND tweet_id = ?", userID, tweetID)
		if err != nil {
			return false, 0, err
		}
		isLiked = false
	} else {
		// Like
		_, err = s.db.Exec("INSERT INTO likes (user_id, tweet_id, created_at) VALUES (?, ?, ?)", userID, tweetID, time.Now())
		if err != nil {
			return false, 0, err
		}
		isLiked = true
	}

	var likesCount int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM likes WHERE tweet_id = ?", tweetID).Scan(&likesCount)

	return isLiked, likesCount, nil
}

func (s *Store) GetComments(tweetID int) []models.Comment {
	query := `
		SELECT c.id, c.tweet_id, c.user_id, u.username, u.display_name, c.content, c.created_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.tweet_id = ? AND u.deleted_at IS NULL
		ORDER BY c.created_at ASC
	`
	rows, err := s.db.Query(query, tweetID)
	if err != nil {
		return []models.Comment{}
	}
	defer rows.Close()

	res := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.TweetID, &c.UserID, &c.Username, &c.DisplayName, &c.Content, &c.CreatedAt); err == nil {
			res = append(res, c)
		}
	}
	return res
}

func (s *Store) CreateComment(tweetID, userID int, content string) (*models.Comment, error) {
	// Verify tweet exists
	var tweetCount int
	err := s.db.QueryRow("SELECT COUNT(*) FROM tweets WHERE id = ?", tweetID).Scan(&tweetCount)
	if err != nil || tweetCount == 0 {
		return nil, ErrTweetNotFound
	}

	// Verify user exists and get username/displayName
	author, err := s.GetUserByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	now := time.Now()
	res, err := s.db.Exec(`
		INSERT INTO comments (tweet_id, user_id, content, created_at)
		VALUES (?, ?, ?, ?)
	`, tweetID, userID, strings.TrimSpace(content), now)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Comment{
		ID:          int(id),
		TweetID:     tweetID,
		UserID:      author.ID,
		Username:    author.Username,
		DisplayName: author.DisplayName,
		Content:     strings.TrimSpace(content),
		CreatedAt:   now,
	}, nil
}

func (s *Store) GetUserReplies(targetUserID int, currentUserID int) []models.UserReply {
	query := `
		SELECT c.id, c.tweet_id, c.user_id, cu.username, cu.display_name, c.content, c.created_at,
		       t.id, t.user_id, tu.username, tu.display_name, t.content, t.created_at,
		       (SELECT COUNT(*) FROM likes l JOIN users lu ON l.user_id = lu.id WHERE l.tweet_id = t.id AND lu.deleted_at IS NULL) AS likes_count,
		       (SELECT COUNT(*) FROM comments tc JOIN users tcu ON tc.user_id = tcu.id WHERE tc.tweet_id = t.id AND tcu.deleted_at IS NULL) AS comments_count,
		       CASE WHEN ? > 0 AND EXISTS (SELECT 1 FROM likes ul WHERE ul.tweet_id = t.id AND ul.user_id = ?) THEN 1 ELSE 0 END AS is_liked
		FROM comments c
		JOIN users cu ON c.user_id = cu.id
		JOIN tweets t ON c.tweet_id = t.id
		JOIN users tu ON t.user_id = tu.id
		WHERE c.user_id = ? AND cu.deleted_at IS NULL AND tu.deleted_at IS NULL
		ORDER BY c.created_at DESC
	`

	rows, err := s.db.Query(query, currentUserID, currentUserID, targetUserID)
	if err != nil {
		return []models.UserReply{}
	}
	defer rows.Close()

	res := make([]models.UserReply, 0)
	for rows.Next() {
		var c models.Comment
		var pt models.Tweet
		var isLikedInt int

		err := rows.Scan(
			&c.ID, &c.TweetID, &c.UserID, &c.Username, &c.DisplayName, &c.Content, &c.CreatedAt,
			&pt.ID, &pt.UserID, &pt.Username, &pt.DisplayName, &pt.Content, &pt.CreatedAt,
			&pt.LikesCount, &pt.CommentsCount, &isLikedInt,
		)
		if err == nil {
			pt.IsLiked = (isLikedInt == 1)
			res = append(res, models.UserReply{
				Comment:     c,
				ParentTweet: pt,
			})
		}
	}
	return res
}

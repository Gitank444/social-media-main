# Platform Features & Specifications

This document details all client-side and backend capabilities implemented across the Twitter/X clone platform.

---

## 📋 Table of Contents
- [1. Authentication & Security](#1-authentication--security)
- [2. Timeline & Home Feed](#2-timeline--home-feed)
- [3. Posts & Composition](#3-posts--composition)
- [4. Comments & Replies](#4-comments--replies)
- [5. Profile & Activity](#5-profile--activity)
- [6. Account Deletion & Cascade Rules](#6-account-deletion--cascade-rules)
- [7. API Feature Matrix](#7-api-feature-matrix)

---

## 1. Authentication & Security

### Optional Email Registration
- **No Mandatory Email**: Users can sign up with solely a `username`, `password`, and `display_name`.
- **Validation**: Usernames must be unique (case-insensitive) and alphanumeric (`_` permitted). Emails are validated only if provided.

### Multi-Criteria Password Validator
Enforced identically on both **Flutter client** and **Go backend**:
- **Minimum Length**: At least 8 characters.
- **Letter Required**: At least one alphabetical character (`a-z`, `A-Z`).
- **Number Required**: At least one digit (`0-9`).
- **Symbol Required**: At least one special symbol (e.g. `!@#$%^&*()_+-=[]{}|;:,.<>?`).

```
[✓] At least 8 characters
[✓] Contains at least one letter
[✓] Contains at least one number
[✓] Contains at least one symbol (!@#$%^&*)
```

### Animated UI Checklist
- The Flutter client dynamically displays the criteria checklist below the password input field.
- Uses `AnimatedSwitcher` and slide-down transitions to expand smoothly without abrupt layout jumps when the user focuses on the field.

### Stateful Session Management
- **Cryptographic Tokens**: 32-byte hex-encoded cryptographically secure random session tokens.
- **Dual Transport Authentication**:
  - `Authorization: Bearer <token>` header (mobile apps).
  - `session_token` HTTP-only, SameSite cookie (web browsers).
- **Server-Side Session Revocation**:
  - `POST /api/auth/logout`: Revokes the current session token immediately on the backend and clears cookies.
  - `POST /api/auth/logout-all`: Revokes all active sessions across all devices for the authenticated user.
- **Password Storage**: Passwords are never stored in plaintext; hashed with `bcrypt` (cost factor 10) and persisted to SQLite.

---

## 2. Timeline & Home Feed

- **Reverse-Chronological Stream**: Posts are ordered by `created_at DESC`.
- **Clean Twitter Aesthetics**: Streamlined tweet cards featuring:
  - Author Avatar with initials.
  - Display Name, `@username`, and relative timestamp (`now`, `5m`, `2h`, `3d`).
  - Tweet content text.
  - Action row: Comment button (with dynamic count) and Like button (with heart animation and count).
  - Retweet and Share buttons removed per design specification for a focused feed.
- **Optimistic Interactions**: Liking a tweet updates heart color and counter instantaneously in the UI while synchronizing with the server in the background.

---

## 3. Posts & Composition

- **Post Creation**: Authenticated users can compose tweets up to 280 characters.
- **Instant Feed Insertion**: Newly created tweets appear at the top of the timeline immediately.
- **Empty & Length Validation**: Rejects empty posts or posts exceeding the 280-character limit on both client and server.

---

## 4. Comments & Replies

- **Interactive Comments Bottom Sheet**: Tapping the comment icon opens a modal sheet displaying all replies for the post.
- **Reply Creation**: Authenticated users can post inline comments to any tweet.
- **Dynamic Counters**: Comment counts update automatically across the card on the timeline and profile views.
- **Author Attribution**: Replies dynamically join the commenting user's current username and display name via normalized SQL.

---

## 5. Profile & Activity

### Tabbed Profile Screen
- **Header Section**:
  - Banner backdrop and avatar badge.
  - User display name, `@username`, and bio.
  - Formatted join date (e.g., `Joined October 2026`).
  - Real-time stats count (`Posts`, `Replies`).
- **Tab 1: Posts**: Displays all posts authored by the user in reverse chronological order.
- **Tab 2: Replies**: Displays all replies made by the user, paired with an inline preview of the parent tweet to provide context.
- **Subpixel Sliver Layout**: Built using `SliverAppBar` with native Material 3 `TabBar` bounds to prevent fractional subpixel rendering overflow (`paintExtent` vs `layoutExtent`).

### Activity Screen (Bookmarks / Liked Posts)
- Accessible from the app drawer ("Activity - Liked posts").
- Lists all tweets that the authenticated user has liked.
- Unliking a tweet from Activity or the timeline synchronizes across all screens.

---

## 6. Account Deletion & Cascade Rules

- **Client Deletion Trigger**: Available in the navigation drawer with an explicit confirmation dialog.
- **Backend Cascade**:
  - Deleting a user immediately purges all their tweets, likes, comments, and sessions from the database.
  - **Hides from All Timelines**:
    - The deleted user's tweets disappear from the global home feed.
    - The deleted user's profile and user feed return 404 / empty.
    - The deleted user's comments on other users' tweets disappear.
    - The deleted user's likes on other users' tweets are removed and decrement the tweet's like count.
    - If user A liked user B's tweet, and user B is deleted, the tweet disappears from user A's Activity feed.
    - If user A replied to user B's tweet, and user B is deleted, the reply is hidden from user A's replies tab.

---

## 7. API Feature Matrix

| Endpoint | Method | Auth Required | Description |
| :--- | :--- | :---: | :--- |
| `/api/health` | `GET` | No | System health check and uptime probe |
| `/api/auth/register` | `POST` | No | Register new user (username, password, display_name) |
| `/api/auth/login` | `POST` | No | Login; returns session token & sets HttpOnly cookie |
| `/api/auth/logout` | `POST` | Yes | Revokes current session on backend & clears cookie |
| `/api/auth/logout-all`| `POST` | Yes | Revokes all active sessions for the user |
| `/api/auth/me` | `GET` | Yes | Fetch profile of current authenticated user |
| `/api/auth/me` | `DELETE`| Yes | Permanently deletes account & all associated tweets |
| `/api/auth/delete` | `POST` | Yes | Alternative deletion endpoint for account removal |
| `/api/tweets` | `GET` | Optional | Reverse-chronological global feed |
| `/api/tweets` | `POST` | Yes | Post a new tweet (max 280 chars) |
| `/api/tweets/{id}/like` | `POST` | Yes | Toggle like on a tweet |
| `/api/tweets/{id}/comments` | `GET` | No | Fetch comments for a specific tweet |
| `/api/tweets/{id}/comments` | `POST` | Yes | Post a reply to a tweet |
| `/api/tweets/liked` | `GET` | Yes | Fetch all tweets liked by current user (Activity) |
| `/api/tweets/user/{id}` | `GET` | Optional | Fetch all posts authored by user `{id}` |
| `/api/tweets/user/{id}/replies` | `GET` | Optional | Fetch all replies by user `{id}` with parent tweets |

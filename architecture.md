# System Architecture & Technical Design

This document describes the architectural design, database modeling, authentication protocols, and rendering pipeline of the Twitter/X clone application.

---

## 🏛️ High-Level System Architecture

```mermaid
flowchart TD
    subgraph Client["Flutter Mobile & Web Client"]
        UI["UI Layer\n(Screens, Widgets, Themes)"]
        State["State & Controllers\n(TextEditing, TabController)"]
        Services["Client Services\n(AuthService, TweetService)"]
        Prefs["Local Storage\n(SharedPreferences, Secure Cache)"]
    end

    subgraph Backend["Go REST API Backend (CGO-Free)"]
        Mux["HTTP Router & Middleware\n(CORS, Logging, Auth Enforcement)"]
        AuthH["Auth Handlers\n(Register, Login, Logout, Sessions, Deletion)"]
        TweetH["Tweet & Interaction Handlers\n(Feed, Likes, Comments, Profile)"]
        Store["SQL Store Interface\n(Parameterized Prepared Queries)"]
    end

    subgraph Database["Persistent SQLite SQL Engine"]
        UsersT[("users Table")]
        TweetsT[("tweets Table")]
        CommentsT[("comments Table")]
        LikesT[("likes Table")]
        SessionsT[("sessions Table")]
    end

    UI --> State
    State --> Services
    Services --> Prefs
    Services -- "HTTP / JSON REST\n(Bearer Token or Cookie)" --> Mux
    Mux --> AuthH
    Mux --> TweetH
    AuthH --> Store
    TweetH --> Store
    Store --> UsersT
    Store --> TweetsT
    Store --> CommentsT
    Store --> LikesT
    Store --> SessionsT
```

---

## 🗄️ Normalized Relational SQL Data Model

### Why Normalized SQL Over Denormalized JSON?

In a naive denormalized system (e.g. storing JSON documents where a tweet contains `"username": "alice"` and `"display_name": "Alice"` directly inside the tweet object):
1. **Update Anomalies**: If a user updates their username or display name, the system must scan and rewrite every single tweet and comment they have ever made.
2. **Data Inconsistency**: If a background batch update fails halfway through, historical tweets show conflicting identities.
3. **Storage Bloat**: Duplicating identity metadata across hundreds of thousands of posts wastes disk and cache memory.

In this normalized architecture, `tweets`, `comments`, `likes`, and `sessions` store **only foreign keys** (`user_id`). All author identities are resolved dynamically via SQL `JOIN users`:

```mermaid
erDiagram
    users ||--o{ tweets : "authors"
    users ||--o{ comments : "writes"
    users ||--o{ likes : "gives"
    users ||--o{ sessions : "holds"
    tweets ||--o{ comments : "receives"
    tweets ||--o{ likes : "receives"

    users {
        int id PK
        string username UK
        string email
        string display_name
        string bio
        string password_hash
        datetime deleted_at
        datetime created_at
    }

    tweets {
        int id PK
        int user_id FK
        string content
        datetime created_at
    }

    comments {
        int id PK
        int tweet_id FK
        int user_id FK
        string content
        datetime created_at
    }

    likes {
        int user_id PK,FK
        int tweet_id PK,FK
        datetime created_at
    }

    sessions {
        string token PK
        int user_id FK
        datetime created_at
        datetime expires_at
        int revoked
    }
```

### Relational Schema Definitions

```sql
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
```

---

## 🔐 Stateful Session & Authentication Flow

The system implements stateful backend sessions rather than stateless JWTs. This gives immediate server-side revocation power without relying on blacklists.

```mermaid
sequenceDiagram
    autonumber
    actor Client as Flutter App / Browser
    participant API as Go Backend Mux
    participant Auth as Auth Handler
    participant DB as SQLite DB

    Client->>API: POST /api/auth/login {username, password}
    API->>Auth: Verify credentials
    Auth->>DB: Query user by username
    DB-->>Auth: User record (with bcrypt password_hash)
    Auth->>Auth: bcrypt.CompareHashAndPassword()
    Auth->>DB: INSERT INTO sessions (token, user_id, expires_at, revoked=0)
    Auth-->>Client: 200 OK + JSON {token, user} + Set-Cookie: session_token (HttpOnly)

    Note over Client,API: Subsequent requests authenticate via Bearer token or Cookie

    Client->>API: POST /api/tweets {content: "Hello!"} (Bearer <token>)
    API->>DB: SELECT user_id FROM sessions WHERE token=? AND revoked=0 AND expires_at > NOW()
    DB-->>API: Valid session (user_id = 42)
    API->>DB: INSERT INTO tweets (user_id, content) VALUES (42, "Hello!")
    API-->>Client: 201 Created

    Note over Client,API: Immediate Server-Side Logout

    Client->>API: POST /api/auth/logout
    API->>DB: UPDATE sessions SET revoked=1 WHERE token=?
    API-->>Client: 200 OK + Clear-Cookie
```

---

## ⚡ Optimized Timeline Query Engineering

To serve timeline feeds in single-query roundtrips without N+1 query overhead, SQL subqueries calculate metrics and current-user like states in parallel:

```sql
SELECT t.id, t.user_id, u.username, u.display_name, t.content, t.created_at,
       (SELECT COUNT(*) FROM likes l JOIN users lu ON l.user_id = lu.id 
        WHERE l.tweet_id = t.id AND lu.deleted_at IS NULL) AS likes_count,
       (SELECT COUNT(*) FROM comments c JOIN users cu ON c.user_id = cu.id 
        WHERE c.tweet_id = t.id AND cu.deleted_at IS NULL) AS comments_count,
       CASE WHEN ? > 0 AND EXISTS (
           SELECT 1 FROM likes ul WHERE ul.tweet_id = t.id AND ul.user_id = ?
       ) THEN 1 ELSE 0 END AS is_liked
FROM tweets t
JOIN users u ON t.user_id = u.id
WHERE u.deleted_at IS NULL
ORDER BY t.created_at DESC;
```

**Key Optimizations**:
- **Automatic Name Propagation**: Joining `users` ensures any profile changes are instantly reflected on every historical tweet.
- **Deleted User Isolation**: `WHERE u.deleted_at IS NULL` and inner joins guarantee that if a user deletes their account, all their posts disappear across every feed.
- **Dynamic `is_liked` Evaluation**: The `CASE WHEN` clause checks whether the requester has liked each post in the same query.

---

## 📱 Flutter UI Architecture & Sliver Layout

### Subpixel Sliver Layout Fix
In `ProfileScreen`, placing a custom `SliverPersistentHeaderDelegate` inside a `NestedScrollView` caused a runtime rendering error:
`SliverGeometry is not valid: The "layoutExtent" exceeds the "paintExtent" (paintExtent: 49.8, layoutExtent: 50.0)`.

**Root Cause**: Custom delegates calculating fixed bounds clashed with fractional subpixel screen scaling in `NestedScrollViewViewport`.

**Architecture Solution**:
Instead of a custom persistent header delegate, the profile tab bar is mounted as a pinned `SliverAppBar` with Flutter's native Material 3 `TabBar` bottom:
```dart
SliverAppBar(
  pinned: true,
  primary: false,
  automaticallyImplyLeading: false,
  backgroundColor: Colors.black,
  toolbarHeight: 0,
  bottom: TabBar(
    controller: _tabController,
    indicatorColor: AppColors.twitterBlue,
    indicatorWeight: 3,
    labelColor: Colors.white,
    unselectedLabelColor: AppColors.textSecondaryDark,
    dividerColor: AppColors.borderDark,
    dividerHeight: 0.8,
    tabs: const [Tab(text: 'Posts'), Tab(text: 'Replies')],
  ),
)
```
This guarantees exact constraint propagation, preventing subpixel overflow while delivering clean pinned tab transitions during vertical scrolling.

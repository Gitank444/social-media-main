# Social Media Twitter Clone

A high-performance Twitter/X style social media application built with a **Flutter** mobile client and a **Go** backend powered by **Normalized SQL (SQLite)**.

---

## 📚 Project Documentation

Detailed guides and specifications are organized across dedicated documentation files:

| Document | Description |
| :--- | :--- |
| **[features.md](features.md)** | Comprehensive breakdown of all platform features: registration without required email, multi-criteria password validator with animated UI checklist, comments & replies bottom sheet, profile tabbed view ("Posts" and "Replies"), activity bookmarks, and account deletion rules. |
| **[architecture.md](architecture.md)** | Technical architecture documentation: Normalized SQL relational schema vs denormalized JSON, Entity-Relationship (ER) diagram, stateful session authentication lifecycle, subpixel sliver layout design, and query optimization. |
| **[deploy.md](deploy.md)** | Production deployment guide: Simplest VM instance setup, multi-stage Docker Compose, native systemd service, one-click provisioning script, GitHub Actions CI/CD pipeline, and Nginx reverse proxy with SSL. |

---

## 📁 Project Structure

```
social-media/
├── features.md               # Complete platform feature specifications & API matrix
├── architecture.md           # System architecture, SQL normalization, ER diagrams
├── deploy.md                 # VM instance setup, Docker Compose, systemd & CI/CD
│
├── .github/
│   └── workflows/
│       └── deploy.yml        # Automated CI/CD (Test, Build & Deploy to VM)
│
├── backend/                  # Go REST API backend (Normalized SQL, pure Go)
│   ├── cmd/server/main.go    # HTTP server entrypoint
│   ├── Dockerfile            # Multi-stage production container
│   ├── docker-compose.yml    # Single-command local/VM startup
│   ├── deploy/
│   │   ├── setup-vm.sh       # One-click Ubuntu/Debian VM provisioning script
│   │   └── systemd/          # Native systemd service unit
│   ├── internal/
│   │   ├── auth/             # Session tokens, bcrypt hashing & password validator
│   │   ├── database/         # Normalized SQL engine (database/sql + SQLite)
│   │   ├── handlers/         # Auth & Tweet API route handlers & test suites
│   │   ├── middleware/       # CORS, Logging, and stateful session auth
│   │   └── models/           # DTOs & Domain models
│   ├── go.mod
│   └── go.sum
│
└── mobile/                   # Flutter mobile client (iOS, Android, Web)
    ├── lib/
    │   ├── core/             # API constants, validators & Twitter Dark palette
    │   ├── models/           # User, Tweet, Comment, UserReply models
    │   ├── screens/          # Login, Register, Home Feed, Compose, Profile, Activity
    │   ├── services/         # AuthService & TweetService
    │   ├── widgets/          # TweetCard, CommentsSheet
    │   └── main.dart         # Flutter app entrypoint & Twitter Dark theme
    └── pubspec.yaml
```

---

## 🚀 Quick Start Guide

### 1. Start the Go Backend Locally

```bash
cd backend
go run cmd/server/main.go
```
The server starts on `http://localhost:8080`, backed by `data/social.db`.

#### Running Backend Tests:
```bash
cd backend
go test -v ./...
```

#### Core Backend Endpoints:
- `GET    /api/health` - Service health probe
- `POST   /api/auth/register` - Create account (`username`, `password`, `display_name`)
- `POST   /api/auth/login` - Authenticate (`session_token` cookie + Bearer token)
- `POST   /api/auth/logout` - Revoke current session & clear cookie
- `POST   /api/auth/logout-all` - Revoke all active sessions across all devices
- `GET    /api/auth/me` - Profile of authenticated user
- `DELETE /api/auth/me` - Permanently delete account & purge all tweets
- `GET    /api/tweets` - Global feed (reverse chronological)
- `POST   /api/tweets` - Compose tweet (max 280 chars)
- `POST   /api/tweets/{id}/like` - Toggle like on post
- `GET    /api/tweets/{id}/comments` - Fetch replies on post
- `POST   /api/tweets/{id}/comments` - Post comment/reply
- `GET    /api/tweets/liked` - Liked posts (Activity)
- `GET    /api/tweets/user/{id}` - Posts authored by user `{id}`
- `GET    /api/tweets/user/{id}/replies` - Replies authored by user `{id}` with parent preview

*(See **[features.md](features.md)** for detailed payloads and error codes).*

---

### 2. Run the Flutter App

```bash
cd mobile
flutter pub get
flutter run
```

#### Running Flutter Tests & Analysis:
```bash
cd mobile
flutter test
flutter analyze
```

---

## 🗄️ Database & System Architecture

The database strictly adheres to **Relational Normalization (3NF)**:
- Identity fields (`username`, `display_name`) are stored exclusively in the `users` table.
- Tweet, comment, like, and session records reference only `user_id`.
- SQL `JOIN users` dynamically populates user details so any profile updates propagate instantly across all historical posts without requiring batch updates.

*(Read **[architecture.md](architecture.md)** for entity-relationship diagrams, session flows, and query designs).*

---

## ☁️ Deployment & CI/CD

Deploy to any Linux VM (AWS, DigitalOcean, Hetzner, GCP) with Docker Compose:

```bash
cd backend
docker compose up -d --build
```

Automated deployments are wired via `.github/workflows/deploy.yml` with automated testing, SSH remote deployment, and zero-downtime health probes.

*(Read **[deploy.md](deploy.md)** for complete step-by-step VM setup, systemd units, Nginx reverse proxy configuration, and SSL certificates).*

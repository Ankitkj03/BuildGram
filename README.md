# BuildGram

A full-stack social media web app for builders. Share what you're working on, follow people, like and comment on posts.

## Tech Stack

- **Frontend**: React 18 + Vite + React Router v6
- **Backend**: Go 1.22 + Chi router
- **Database**: PostgreSQL 16
- **Auth**: JWT (HS256, 7-day access tokens)
- **Containerization**: Docker + docker-compose

## Features

- Register / Login with JWT auth
- Create posts (text + optional image up to 5MB)
- Cursor-based infinite-scroll feed (fan-out push model)
- Like / unlike posts (optimistic UI)
- Comment on posts
- Follow / unfollow users
- User profiles with follower/following counts
- Real-time notification bell (polls every 30s) with unread badge
- Full-text search for posts; ILIKE search for users
- Dark theme UI

## Local Setup

### Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### Steps

```bash
git clone <repo-url>
cd buildgram
cp .env.example .env
# Edit .env and set a strong JWT_SECRET
docker-compose up --build
```

The app will be available at **http://localhost:5173**

- API: http://localhost:8080
- PostgreSQL: localhost:5432

Migrations run automatically on server startup.

### Stopping

```bash
docker-compose down
# To also remove the database volume:
docker-compose down -v
```

## Project Structure

```
/buildgram
  /client              ← React Vite app
    /src
      /pages           ← Login, Register, Feed, PostDetail, Profile, Search
      /components      ← Navbar, PostCard, CommentSection, FollowButton, NotificationBell, ...
      /hooks           ← useInfiniteScroll, useAuth
      /api             ← axios client with auth interceptor
      /context         ← AuthContext (JWT + user stored in localStorage)
  /server              ← Go backend
    main.go
    /handlers          ← auth, posts, feed, users, notifications, search
    /middleware        ← JWT auth, CORS
    /db                ← pgx pool + migration runner
    /models            ← Go structs
    /utils             ← JWT, bcrypt, file upload, JSON response helpers
  /migrations          ← numbered .sql files applied on startup
  docker-compose.yml
  Dockerfile.prod      ← multi-stage production build for Railway
  railway.json
  .env.example
```

## API Overview

### Auth (public)

| Method | Path | Body |
|--------|------|------|
| POST | `/auth/register` | `{ username, email, password }` |
| POST | `/auth/login` | `{ email, password }` |

Both return `{ token, user }`.

### Protected (Bearer token required)

| Method | Path | Notes |
|--------|------|-------|
| POST | `/api/posts` | multipart/form-data: `content`, optional `image` |
| GET | `/api/posts/:id` | post + comments |
| DELETE | `/api/posts/:id` | soft delete, own posts only |
| POST | `/api/posts/:id/like` | |
| DELETE | `/api/posts/:id/like` | |
| POST | `/api/posts/:id/comment` | `{ content }` |
| GET | `/api/feed?cursor=<ts>` | cursor-based, 20 posts/page |
| GET | `/api/users/:id` | profile + posts |
| PATCH | `/api/users/me` | `{ bio?, avatar_url? }` |
| POST | `/api/users/:id/follow` | |
| DELETE | `/api/users/:id/follow` | |
| GET | `/api/notifications` | |
| POST | `/api/notifications/read` | mark all read |
| GET | `/api/search?q=&type=users\|posts` | |

### Error format

```json
{ "error": "human message", "code": "SNAKE_CASE_CODE" }
```

Codes: `UNAUTHORIZED`, `NOT_FOUND`, `VALIDATION_ERROR`, `FORBIDDEN`, `INTERNAL_ERROR`

## Deploying to Railway

Railway can serve this as a single service (Go binary serves both API and compiled React).

### Steps

1. Push repo to GitHub
2. Go to [railway.app](https://railway.app) → **New Project** → **Deploy from GitHub repo**
3. Add a **PostgreSQL** plugin from the Railway dashboard
4. Set environment variables in Railway:
   - `DATABASE_URL` — Railway auto-injects this; update `db.go` to use it when `DATABASE_URL` is set
   - `JWT_SECRET` — use a long random string
   - `CLIENT_URL` — your Railway public URL (e.g. `https://buildgram.up.railway.app`)
   - `PORT=8080`
5. Railway will detect `railway.json` and use `Dockerfile.prod`
6. `Dockerfile.prod`:
   - Builds React (`node:20` stage → `npm run build`)
   - Builds Go binary (`golang:1.22` stage)
   - Final `alpine` image copies both — Go server serves `/client/dist` on non-API routes
7. Migrations run automatically on startup

### DATABASE_URL support

To support Railway's `DATABASE_URL` env var, update `server/db/db.go`:

```go
if url := os.Getenv("DATABASE_URL"); url != "" {
    pool, err = pgxpool.New(ctx, url)
} else {
    // existing DSN construction
}
```

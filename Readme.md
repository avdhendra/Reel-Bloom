# 🎬 Reel Bloom

Short-form video / reels app with Golang backend and Next.js frontend — infinite scroll, profiles, AWS S3 uploads, and JWT authentication.

---

## ✨ Features

- Email + password signup & login
- Access + Refresh JWTs (HTTP-only cookies)
- Refresh token rotation (Redis)
- Direct video upload to S3 using presigned URLs
- Reel metadata stored in Postgres
- Global infinite-scroll feed
- Per-user profile feed
  - Grid of the logged-in user's reels only
  - Modal viewer with next/prev navigation
- Redis caching & Bloom-like “seen” filtering in feed

---

## 🧱 Tech Stack

### Backend
- Go 1.22+
- Chi router
- Postgres
- Redis
- AWS S3 SDK v2
- JWT (golang-jwt)
- zap logger

### Frontend
- Next.js (App Router)
- React 18 + TypeScript
- shadcn/ui + Tailwind CSS
- lucide-react

---

## 📁 Project Structure

```
├── backend/
│ ├── cmd/
│ │ ├── main.go # entrypoint
│ │ ├── api.go # server setup / routing
│ │ ├── reel.go # reel handlers
│ │ ├── auth.go # auth handlers
│ │ ├── middleware.go # auth middleware, context, etc.
│ │ ├── cookies.go # cookie helpers
│ │ ├── json.go # JSON helpers, validator
│ │ ├── errors.go # error helpers
│ ├── internal/
│ │ ├── auth/jwt.go # JWT authenticator
│ │ ├── db/db.go # DB connection
│ │ ├── env/env.go # env helpers
│ │ ├── store/
│ │ │ ├── storage.go # Storage interface
│ │ │ ├── users.go # UserStore
│ │ │ ├── reels.go # ReelsStore
│ │ └── cache/
│ │ ├── redis.go # Redis client
│ │ ├── storage.go # Redis storage wrapper
│ │ ├── users.go # cached users
│ │ └── reels.go # cached seen-state
│ └── docker-compose.yml

```



---

## ⚙️ Environment Variables

### Backend (`backend/.env`)
| Name | Default / Example | Description |
|------|------------------|-------------|
| ENV | development | Environment name |
| ADDR | :8080 | API listen address |
| EXTERNAL_URL | http://localhost:8080 | Public backend URL |
| FRONTEND_URL | http://localhost:3000 | CORS allowed origin |
| DB_ADDR | postgres://admin:adminpassword@db:5432/REEL_BLOOM?sslmode=disable | Postgres connection |
| REDIS_ENABLED | false | Enable Redis features |
| AUTH_ACCESS_SECRET | access-secret-change-me | JWT HMAC secret |
| AUTH_REFRESH_SECRET | refresh-secret-change-me | JWT HMAC secret |
| COOKIE_DOMAIN | localhost | Cookie domain |
| S3_REGION | ap-south-1 | AWS S3 region |
| S3_BUCKET | your-bucket-name | Bucket name |
| CORS_ALLOWED_ORIGIN | http://localhost:3000 | Allowed frontend origin |

*(Plus additional TTL and cookie configs — see full env list above.)*

### Frontend (`frontend/.env.local`)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/v1


```
### Getting Started
### 1️⃣ Prerequisites

- Go 1.24

- Node.js 18+

- Postgres

- Redis

AWS S3 credentials

### 2️⃣ Backend Setup
```
cd backend
go mod tidy

go cmd/main.go

```


#### ➡️ Runs at: http://localhost:8080

3️⃣ Frontend Setup
``` cd frontend
pnpm install
pnpm dev
```


#### ➡️ Runs at: http://localhost:3000


📦 Docker (optional)
```cd backend
docker compose up --build
```

### Services:

- API

- Postgres

- Redis
- S3

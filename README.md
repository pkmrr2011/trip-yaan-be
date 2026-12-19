# TripYaan Backend API (Go + Gin + PostgreSQL + Redis + S3)

Production-ready REST API for the **TripYaan** travel platform & internal CRM.

## Stack
- **Framework:** Go (`gin-gonic/gin`)
- **Database:** PostgreSQL 16 (Docker with persistent volume `tripyaan_pgdata`, `pgxpool`, embedded SQL migrations)
- **Cache & Rate Limiting:** Redis 7 (Docker with persistent volume `tripyaan_redisdata`, AOF, atomic Lua rate limiter)
- **Object Storage:** AWS S3 (`aws-sdk-go-v2` presigned `PUT` URLs) or local MinIO (`local-s3` Docker profile)
- **Auth:** Argon2id password hashing + HS256 JWT Access/Refresh in `HttpOnly` cookies + Redis revocation

---

## Documentation
- **[API Reference](./docs/API_REFERENCE.md)** — Every endpoint with headers, request bodies, and responses
- **[Frontend Integration Guide](./docs/INTEGRATION_GUIDE.md)** — Next.js integration, S3 upload flow, auth cookies, custom packages, and offline bookings

---

## Quick Start (Local Development)

### 1. Create `.env` from `.env.example`
```bash
cp .env.example .env
```
Update `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET` (32+ chars), and your S3 credentials (or use MinIO below).

### 2. Start PostgreSQL & Redis (Docker)
```bash
docker compose up -d postgres redis
```
*(Optional: include `--profile local-s3` to also start local MinIO on ports `9000`/`9001`.)*

### 3. Seed Initial Super Admin & Configs
```bash
go run ./cmd/seed
```
Default seeded login (configurable in `.env`):
- **Email:** `admin@tripyaan.com`
- **Password:** `ChangeMe123!`

### 4. Run the API Server
```bash
go run ./cmd/api
```
Verify health:
```bash
curl http://localhost:8080/api/v1/health
```

---

## Run Full Stack in Docker
```bash
docker compose up -d --build
docker compose exec api /app/tripyaan-seed
```

---

## Run Tests & Checks
```bash
go vet ./...
go build ./...
go test -v ./...
```

---

## Production Go-Live Checklist
1. Set `APP_ENV=production`, `COOKIE_SECURE=true`, strong `JWT_ACCESS_SECRET` / `JWT_REFRESH_SECRET`, and `TRUSTED_PROXIES` (your Nginx/ALB/Cloudflare CIDR).
2. If frontend and API are on different root domains, set `COOKIE_SAMESITE=none` with `COOKIE_SECURE=true`; if on subdomains of the same root domain, set `COOKIE_DOMAIN=.yourdomain.com` and `COOKIE_SAMESITE=lax`.
3. Configure **AWS S3 Bucket CORS** to allow `PUT` from your Admin domain for browser presigned uploads.
4. Change the default seeded Super Admin password immediately after first login.

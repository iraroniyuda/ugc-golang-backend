# UGC Go API

Backend Go (Gin + GORM + PostgreSQL) dengan JWT Access/Refresh Token, CORS, Swagger, dan admin action logs.

**Base URL**: http://localhost:3000/api  
**Swagger UI**: http://localhost:3000/api-docs/index.html

## Setup Cepat
1. Install Go dan PostgreSQL.
2. Buat database: `CREATE DATABASE ugc_go_dev WITH ENCODING 'UTF8';`
3. Salin `.env.example` jadi `.env.local` lalu isi.
4. Jalankan:

    go mod tidy
    go run .

## ENV contoh
    PORT=3000
    NODE_ENV=development
    TIMEZONE=Asia/Jakarta
    DB_HOST=127.0.0.1
    DB_PORT=5432
    DB_USER=postgres
    DB_PASS=postgres
    DB_NAME=ugc_go_dev
    DB_SSLMODE=disable
    JWT_SECRET=dev-secret-change-me
    JWT_REFRESH_SECRET=dev-refresh-secret-change-me
    REFRESH_TOKEN_TTL_DAYS=30

## Endpoint Ringkas
- POST /api/auth/register
- POST /api/auth/login
- POST /api/auth/refresh
- POST /api/auth/logout
- GET  /api/user/me
- GET  /api/user/balance
- PATCH /api/user/password
- PATCH /api/user/profile
- GET  /api/admin/users (admin)
- PATCH /api/admin/users/:id/suspend?suspend=true/false (admin)
- GET  /api/admin/logs (admin)

## Promote Admin
Jalankan di PostgreSQL:

    UPDATE "Users" SET "role"='admin' WHERE id=1;

## Swagger
Regenerate docs jika perlu:

    swag init --parseDependency --parseInternal

---
MIT License

# Go Starter API

A Go backend playground built to practice a lightweight version of a work-style backend architecture. The project uses Echo, a simple Clean Architecture layout, PostgreSQL through GORM, JWT authentication, Swagger UI, and a public CRUD demo for `test_table` that anyone can try without an account, protected by database-backed change quotas.

## Live Deployment

The project is deployed on Google Cloud Platform using Cloud Run.

- Backend API: `https://be.rizkistarter.com`
- Backend Swagger: `https://be.rizkistarter.com/swagger`
- Frontend Website: `https://rizkistarter.com`
- Backend GitHub: `https://github.com/rizkiar00/go-starter`
- Frontend GitHub: `https://github.com/rizkiar00/next-starter`

The deployed database uses PostgreSQL on Neon Free Tier. The production deployment uses `DATABASE_URL` for the hosted PostgreSQL connection, while local development can still use a local PostgreSQL instance through `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USERNAME`, and `DB_PASSWORD`.

## Tech Stack

- Go
- Echo (`github.com/labstack/echo/v4`)
- GORM with PostgreSQL driver
- PostgreSQL
- Google Cloud Run for deployment
- Neon PostgreSQL Free Tier for the deployed database
- JWT (`github.com/golang-jwt/jwt/v5`)
- bcrypt for password hashing
- `dig` for dependency injection
- `godotenv` and `caarlos0/env` for configuration
- Swagger UI and server route generation from an OpenAPI contract

## Features

- Health endpoints:
  - `GET /health`
  - `GET /readiness`
- Authentication:
  - `POST /auth/register`
  - `POST /auth/verify-email`
  - `POST /auth/resend-verification`
  - `POST /auth/forgot-password`
  - `POST /auth/reset-password`
  - `POST /auth/login`
  - `POST /auth/logout` private
  - `GET /auth/me` private
- Public `test_db` CRUD demo (see [Public Test DB](#public-test-db)):
  - `GET /test_db` guests and users (guests: guest rows; users: guest rows and their own; admins: all)
  - `GET /test_db/{test_id}` guests and users, same visibility
  - `POST /test_db` guests and users
  - `PUT /test_db/{test_id}` guests and users, rows they can see
  - `DELETE /test_db/{test_id}` signed-in users, guest rows and their own (admins: any row)
- Action based access management:
  - `GET /actions`
  - `POST /roles`
  - `PUT /roles/{role_id}`
  - `PUT /roles/{role_id}/actions`
  - `PUT /users/{user_id}/role`
- Pagination and ordering for `GET /test_db`
- Swagger UI:
  - `/swagger/index.html`
  - `/contract.yaml`

## Project Structure

```text
cmd/server                  Application entry point
pkg/config                  Environment config loader
pkg/di                      Dependency injection wiring
pkg/resource                Resource bootstrap, such as DB and logger
pkg/token                   JWT generation and parsing
internal/controller/http    Generated API router, controllers, middleware, Swagger, OpenAPI contract
internal/usecase            Business logic
internal/repository/db      PostgreSQL repositories
internal/entity             GORM entities
internal/model              Request and response models
migrations/db               SQL migration files
files/codegen               oapi-codegen config
scripts/http.sh             oapi-codegen generation script
```

The active server is `cmd/server/main.go`. HTTP routes are registered from `internal/controller/http`.

## Prerequisites

- Go installed
- PostgreSQL running
- A PostgreSQL database, for example `postgres`
- A PostgreSQL user, for example `postgres`

## Environment Setup

Create `.env` from `.env.example`, then adjust it for your machine:

```bash
cp .env.example .env
```

The complete environment variable template is maintained in `.env.example`.
Do not commit real secret values such as `DATABASE_URL`, `JWT_SECRET`, `RESEND_API_KEY`, or database passwords.

When `APP_ENV=production`, the server refuses to start unless `JWT_SECRET` is set to a real value of at least 32 characters (the example placeholders are rejected). Generate one with:

```bash
openssl rand -base64 48
```

Use `DB_HOST=auto` for local development. It resolves to the Windows host when running from WSL, and falls back to `127.0.0.1` when running from Windows PowerShell.

Use `DATABASE_URL` for hosted PostgreSQL providers such as Neon, Supabase, or GCP. When `DATABASE_URL` is set, the app ignores `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD`, `DB_SCHEMA`, and `DB_SSLMODE`.

Example hosted PostgreSQL format:

```env
DATABASE_URL=postgresql://user:password@host/database?sslmode=require
```

Email is used for registration verification and password reset. `EMAIL_PROVIDER` chooses how:

- `resend` sends real email through Resend. Required when `APP_ENV=production`, together with `EMAIL_FROM` and `RESEND_API_KEY`. Keep the key out of git.
- `log` sends nothing and writes the code to the server log, so you can register and reset passwords locally without an email account. The server refuses to start with `log` when `APP_ENV=production`.

The server also refuses to start in production when `APP_TIMEZONE` is not a valid timezone or any quota setting is zero or negative.

## Database Setup

Run all pending migrations:

```bash
go run ./cmd/migrate up
```

Run one migration step up:

```bash
go run ./cmd/migrate up -steps=1
```

Rollback one migration step:

```bash
go run ./cmd/migrate down
```

Check current migration version:

```bash
go run ./cmd/migrate version
```

Force a migration version after fixing a dirty migration state:

```bash
go run ./cmd/migrate force -version=1
```

Create a local admin user after migrations:

```bash
go run ./cmd/admin create -username=admin -email=admin@example.com -full-name=Admin -password=your_password
```

Do not commit real admin credentials. The command hashes the password with bcrypt before saving it to the local database.

## Registration Verification Flow

Public user registration requires email verification:

```text
POST /auth/register
  -> creates or updates a pending user
  -> stores a hashed verification code in PostgreSQL
  -> sends the plain verification code to the user's email through Resend

POST /auth/verify-email
  -> validates the submitted code
  -> activates the user
  -> allows login

POST /auth/login
  -> rejects users whose email is not verified
```

Register request:

```json
{
  "full_name": "Rizki Achmad",
  "username": "rizki",
  "email": "rizki@example.com",
  "password": "password123"
}
```

Verify request:

```json
{
  "email": "rizki@example.com",
  "code": "482193"
}
```

If a pending user registers again with the same email, the app reuses that pending user and sends a new verification code instead of creating a duplicate account.

## Reset Password Flow

Public reset password uses an emailed code:

```text
POST /auth/forgot-password
  -> accepts an email
  -> returns a generic success response
  -> sends a reset password code if the email belongs to an active verified user

POST /auth/reset-password
  -> validates the submitted code
  -> hashes the new password with bcrypt
  -> marks the reset code as used
```

Forgot password request:

```json
{
  "email": "rizki@example.com"
}
```

Reset password request:

```json
{
  "email": "rizki@example.com",
  "code": "482193",
  "new_password": "newPassword123"
}
```

The reset code is stored as a hash, expires after 15 minutes, and is limited to 5 failed attempts.

## Run The App

```bash
go run ./cmd/server
```

The server will be available at:

```text
http://127.0.0.1:8081
```

Stop the server with `Ctrl+C`. The app will stop accepting new requests, wait for active requests to finish within `APP_SHUTDOWN_TIMEOUT_SECONDS`, and close the database connection.

If the global Go build cache has permission issues on Windows, use a local cache:

```powershell
$env:GOCACHE="E:\Work\go-starter\.gocache"
go run ./cmd/server
```

## Run With Docker

Create Docker env file:

```bash
cp .env.docker.example .env.docker
```

Build and start the API with PostgreSQL:

```bash
docker compose up --build app
```

Run migrations:

```bash
docker compose --profile tools run --rm migrate
```

Create or update a local admin user:

```bash
docker compose --profile tools run --rm admin /app/admin create -username=admin -email=admin@example.com -full-name=Admin -password=your_password
```

Open Swagger:

```text
http://127.0.0.1:8081/swagger/index.html
```

The Compose setup uses:

- API container on internal port `8080`, exposed locally as `8081`.
- PostgreSQL service hostname `postgres`.

For Cloud Run or other GCP container platforms, set the app to listen on `0.0.0.0` and use environment variables for PostgreSQL and JWT secrets. The app supports the platform-provided `PORT` variable when `APP_PORT` is not set.

## Swagger

Open:

```text
http://127.0.0.1:8081/swagger/index.html
```

Live Swagger:

```text
https://be.rizkistarter.com/swagger
```

OpenAPI contract:

```text
http://127.0.0.1:8081/contract.yaml
```

For private endpoints, login first, then click `Authorize` in Swagger UI and paste the JWT access token.

## Public API Protection

Swagger stays public so other people can try the API:

```text
/swagger
/swagger/index.html
/contract.yaml
```

The server applies these request guards:

- Global rate limit: `HTTP_RATE_LIMIT_REQUESTS_PER_MINUTE`, default `60` requests per minute per IP.
- Auth rate limit: `HTTP_AUTH_RATE_LIMIT_REQUESTS_PER_MINUTE`, default `5` requests per minute per IP for public auth endpoints.
- Email sending limit: max 3 email codes per email within 15 minutes for `POST /auth/register`, `POST /auth/resend-verification`, and `POST /auth/forgot-password`.
- Email sending cooldown: 60 seconds before the same email can request another code.
- Failed login limit: after `AUTH_LOGIN_MAX_FAILED_ATTEMPTS` wrong passwords (default `5`) for one username within `AUTH_LOGIN_LOCK_MINUTES` (default `15`), login for that username returns `429` until the window ends. This works even when many attackers share or rotate IPs.
- Body limit: `HTTP_BODY_LIMIT`, default `1M`.
- Request timeout: `HTTP_TIMEOUT_SECONDS`, default `30` seconds.

- Daily email budget: at most `EMAIL_DAILY_LIMIT` (default `50`) verification and reset emails per day across all users, so bots cannot run up the email bill. When it is spent, those endpoints return `429` until midnight `APP_TIMEZONE`.
- Test DB change quotas: see [Public Test DB](#public-test-db).

The general and auth rate limits are kept in process memory on purpose: they run on every request, and
storing them in the database would keep a serverless database (Neon) awake for every request, including
rejected ones. Every other limit is stored in PostgreSQL, so it is shared by all instances and survives
restarts.

When the rate limit is exceeded, the API returns `429 Too Many Requests`.
When the request body is too large, the API returns `413 Payload Too Large`.

### Client IP behind proxies

Per-IP limits are only as good as the IP the server sees. `X-Forwarded-For` can be sent by anyone, so the
server never trusts its leftmost entry. It picks the client IP in this order:

1. `X-Client-IP`, only when the request also carries `X-Proxy-Secret` equal to `HTTP_PROXY_SECRET`. The
   frontend Nginx sets both headers and overwrites any value the browser sent.
2. The entry `HTTP_TRUSTED_PROXY_HOPS` positions from the right of `X-Forwarded-For`. Each proxy appends the
   address it received the request from, so counting from the right skips your own proxies.
3. The TCP peer address. This is the default (`HTTP_TRUSTED_PROXY_HOPS=0`), which suits local development.

For the Cloud Run deployment:

- Set the same random value as `HTTP_PROXY_SECRET` here and as `BACKEND_PROXY_SECRET` on the frontend
  service, so browser traffic through the frontend is limited per real user instead of per Nginx instance.
- Set `HTTP_TRUSTED_PROXY_HOPS=1` so people calling the API directly (for example from Swagger) are limited by
  the address Google's front end appended. Check the `remote_ip` field in the request logs after deploying
  and adjust if it shows a Google address instead of the caller's.

## Public Test DB

`test_table` is a public demo: anyone can try the API without an account.

Guest rows are shared by everyone. A user's rows belong to that user: other users and guests never see them.

| | Read and edit | Create | Delete |
| --- | --- | --- | --- |
| Guest | guest rows | yes | no |
| Signed-in user | guest rows and own rows | yes | guest rows and own rows |
| Admin | all rows | yes | all rows |

- A row the caller may not see returns `404`, exactly like a missing row.
- `desc_test` is required, trimmed, and at most 255 characters. The database enforces the same rule
  (`varchar(255)`, `NOT NULL`, not blank).
- `created_by` / `updated_by` return usernames, or `null` for guests. When another signed-in user edited a
  guest row, only admins and that user see the name: everyone else gets `updated_by: null` with
  `updated_by_hidden: true`.
- Each row in a list carries `can_delete`, so clients can show the delete button only where it works.
- `GET /test_db?mine=true` lists only the signed-in caller's rows.
- Delete is a soft delete: the row gets `is_active = false` and is hidden. Soft-deleted guest rows are still
  removed for good by the daily cleanup.

### Change quotas

Every create, edit and delete counts as one change. Admins are neither limited nor counted.

| Setting | Default | Scope |
| --- | --- | --- |
| `TEST_DB_GUEST_HOURLY_LIMIT` | `10` | per guest IP, rolling hour (IPv6 grouped by /64) |
| `TEST_DB_USER_HOURLY_LIMIT` | `50` | per signed-in account, rolling hour |
| `TEST_DB_GUEST_DAILY_LIMIT` | `200` | all guests together, per day |
| `TEST_DB_DAILY_LIMIT` | `500` | everyone except admins, per day |

A day starts at midnight in `APP_TIMEZONE` (default `Asia/Jakarta`). When a guest limit is reached the API
answers `429` with code `ERR_GUEST_LIMIT`, so the frontend can offer sign-in; other limits answer `429` with
`ERR_TOO_MANY_REQUESTS`. Guest IPs are stored only as a keyed hash.

Quotas are counted in the `usage_events` table under a PostgreSQL advisory lock, so parallel requests
cannot overshoot them.

### Daily cleanup

There is no cron job. Instead, the first Test DB change after 24 hours have passed runs a cleanup
("lazy cleanup"); the `app_jobs` table makes sure only one request runs it, even across instances. It:

- permanently deletes guest-created rows older than `GUEST_DATA_RETENTION_DAYS` (default `30`), soft-deleted
  or not. Rows created by signed-in users are never removed by the cleanup;
- removes `usage_events` older than two days, expired `revoked_tokens`, and verification or reset codes that
  expired more than a day ago.

## API Contract

The OpenAPI contract lives at:

```text
internal/controller/http/contract.yaml
```

This file is used by Swagger UI to display the available APIs. It is also used by oapi-codegen to generate the Echo route registration file:

```text
internal/controller/http/openapi_server.gen.go
```

Regenerate the route file after changing `contract.yaml`:

```bash
./scripts/http.sh
```

On Windows PowerShell, run the generator directly:

```powershell
$env:GOCACHE="E:\Work\go-starter\.gocache"
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config files\codegen\server.cfg.yaml -package http -o internal\controller\http\openapi_server.gen.go internal\controller\http\contract.yaml
```

## Runtime Notes

- Auth uses stateless JWT access tokens.
- Login returns the token in the body and also sets it as an `HttpOnly`, `Secure`, `SameSite=Strict` cookie
  (`AUTH_COOKIE_NAME`, default `access_token`). Browsers use the cookie, so page scripts never see the token.
  API clients and Swagger send `Authorization: Bearer <token>`; the header wins when both are present.
- `SameSite=Strict` keeps the cookie off cross-site requests, which covers CSRF for this setup. The browser
  app must be served from the same site as the API, which the frontend Nginx `/api` proxy already does.
- There is no refresh token flow yet.
- Logout clears the cookie and stores the token's `jti` in `revoked_tokens` until it expires, so a copied
  token stops working too.
- When a request sends an invalid or logged-out session cookie, the API clears the cookie in its `401`
  response, so the browser continues as a guest.
- Swagger UI loads assets from the `swagger-ui-dist` CDN, so opening Swagger UI needs internet access.

## Deploying To Production

The production database is changed by hand in the Neon SQL Editor, not with `cmd/migrate`. The files in
`migrations/db` stay the source of truth for fresh databases (local, Docker, new environments).

1. **Database.** In the Neon SQL Editor, paste the contents of the new migration's `.up.sql` file
   (for this release: `migrations/db/000008_public_test_db.up.sql`) between `BEGIN;` and `COMMIT;` and run
   it. The statements are safe to run more than once.
2. **Backend.** Deploy the new image, then update the Cloud Run variables:

   | Variable | Value |
   | --- | --- |
   | `APP_ENV` | `production` |
   | `JWT_SECRET` | at least 32 random characters (`openssl rand -base64 48`) |
   | `EMAIL_PROVIDER` | `resend` |
   | `EMAIL_FROM`, `RESEND_API_KEY` | your Resend sender and key |
   | `APP_TIMEZONE` | `Asia/Jakarta` |
   | `HTTP_TRUSTED_PROXY_HOPS` | `1` |
   | `HTTP_PROXY_SECRET` | random value shared with the frontend's `BACKEND_PROXY_SECRET` |
   | quota settings | optional; defaults are listed in [Change quotas](#change-quotas) |

   Remove any `REDIS_*` variables; Redis is no longer used.
3. **Frontend.** Deploy it after the backend.

Outside the app, two console settings protect the bill: set **maximum instances** on both Cloud Run services
(1 or 2 is plenty for a demo), and add a **budget alert** in GCP Billing. App-level quotas cap what is
stored, but Cloud Run still bills for every request that reaches it.

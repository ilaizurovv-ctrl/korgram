# KorGram API

Independent Go backend for KorGram. The backend does not use Telegram APIs or MTProto.

## Requirements

- Go 1.22 or newer
- PostgreSQL 13+ for persistent accounts and sessions (optional for local in-memory auth testing)

## Run tests

From this directory:

```bash
go mod tidy
go test ./...
```

## Run the health endpoint

```bash
go run ./cmd/api
```

The API listens on port 8080 by default. Set `PORT` to use another port.

`GET /health` returns:

```json
{"status":"ok","service":"korgram-api"}
```

## Phone registration: local development only

The OTP flow is deliberately disabled unless `AUTH_DEV_OTP=true`.

For temporary in-memory testing:

```bash
AUTH_DEV_OTP=true go run ./cmd/api
```

Request a code:

```bash
curl -X POST http://localhost:8080/v1/auth/phone/request \
  -H 'Content-Type: application/json' \
  -d '{"phone":"+31612345678"}'
```

The server prints a clearly marked development code to its console. This is not an SMS. Accounts and sessions are lost when the process stops in this mode.

## PostgreSQL-backed development

Set `DATABASE_URL` together with `AUTH_DEV_OTP=true`:

```bash
DATABASE_URL='postgres://USER:PASSWORD@HOST:5432/DB?sslmode=require' \
AUTH_DEV_OTP=true go run ./cmd/api
```

At startup the current schema is ensured, including profile fields and `auth_sessions`. The equivalent SQL migrations are in `migrations/`. Existing account rows are retained; missing KorGram IDs are generated once.

A successful verification returns a bearer `session_token` and `expires_in` (30 days). PostgreSQL stores only the SHA-256 hash of the token, never the raw token. Sessions expire automatically; explicit logout/revocation and device/session management are planned for a later step.

Read the signed-in profile:

```bash
curl http://localhost:8080/v1/me \
  -H 'Authorization: Bearer YOUR_SESSION_TOKEN'
```

The response includes account ID, phone, display name, first/last name, KorGram ID, avatar URL, and creation time. Profile editing is not implemented yet.

The development OTP is still printed to server logs; no real SMS is sent. Never expose `AUTH_DEV_OTP=true` on a public deployment.

## Current limitations

- OTP challenges remain process-local and disappear on restart.
- Development OTP logs verification codes; this is strictly local development functionality.
- Real SMS delivery, OTP resend throttling, rate limiting, logout/revocation, profile editing, and production authentication hardening are not implemented.
- Do not put database credentials in Git. Use environment secrets on the machine that runs the server.

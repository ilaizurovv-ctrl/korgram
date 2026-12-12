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

A successful verification returns a bearer `session_token` and `expires_in` (30 days). PostgreSQL stores only the SHA-256 hash of the token, never the raw token. Sessions expire automatically. `POST /v1/auth/logout` revokes the current bearer token in PostgreSQL or memory mode. Device/session listing and revoking other devices are still planned.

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
- Real SMS delivery, OTP resend throttling, rate limiting, device/session listing, profile editing, and production authentication hardening are not implemented.
- Do not put database credentials in Git. Use environment secrets on the machine that runs the server.

## Logout

Revoke the current session:

```bash
curl -X POST http://localhost:8080/v1/auth/logout \
  -H 'Authorization: Bearer YOUR_SESSION_TOKEN'
```

A successful logout returns HTTP 204. The revoked token can no longer access authenticated endpoints.

## Telegram bot sign-in (early implementation)

The Telegram-only flow is enabled when both `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` are configured. Create a bot with BotFather, then set these values as deployment secrets/environment variables. Never commit the token or paste it into source control.

For local development, set:
- `TELEGRAM_BOT_TOKEN`: secret token from BotFather.
- `TELEGRAM_BOT_USERNAME`: bot username without the leading `@`.
- `DATABASE_URL`: PostgreSQL connection string for persistent accounts, sessions, and Telegram login challenges.
- `AUTH_HMAC_KEY`: stable secret of at least 32 bytes, used to hash login codes. Generate one with `openssl rand -hex 32`; keep it in the hosting provider secret settings and do not rotate it without planning for active login challenges.
- `PORT`: optional HTTP port (default 8080).

The bot uses Bot API long polling; run only one API instance/poller for this bot token and do not configure a webhook at the same time.

### API

1. `POST /v1/auth/telegram/request` returns `attempt_id`, `bot_url`, and `expires_in`.
2. The Android app opens `bot_url`. The user presses Start; the bot sends a six-digit code.
3. `POST /v1/auth/telegram/verify` with `{"attempt_id":"…","code":"123456"}` returns a KorGram session token.
4. The client sends the session as `Authorization: Bearer …` to `/v1/me`.

Example request:
```bash
curl -X POST http://localhost:8080/v1/auth/telegram/request
```

When PostgreSQL is configured, Telegram challenge/start-token hashes, confirmation state, code MACs, expiry, and failed-attempt counters are stored durably. The stable `AUTH_HMAC_KEY` is required in this mode so verification survives API restarts. Without PostgreSQL, challenge state remains in process memory and is for local development only. Production rate limiting, deployment/HTTPS configuration, and end-to-end security testing are still required; do not expose public registration until those are complete.

The Android app defaults to the Android emulator API address `http://10.0.2.2:8080`. Set `korgramApiBaseUrl` in Gradle properties to your HTTPS API URL for a physical device or deployment. Cleartext traffic is enabled only in the debug build; release builds disallow it.

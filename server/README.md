# KorGram API

Independent Go backend for KorGram. The messaging backend and protocol do not use Telegram or MTProto. The Telegram Bot API is used only by the optional sign-in adapter to verify an external Telegram identity.

## Requirements

- Go 1.22 or newer
- PostgreSQL 13+ for persistent accounts, sessions, and Telegram login challenges (optional for local in-memory development)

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

## Telegram bot sign-in (early implementation)

The Telegram-only flow is enabled when both `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` are configured. Create a bot with BotFather, then set these values as environment secrets. Never commit the token or paste it into source control.

Required configuration for persistent sign-in:

- `TELEGRAM_BOT_TOKEN`: secret token from BotFather.
- `TELEGRAM_BOT_USERNAME`: bot username without the leading `@`.
- `DATABASE_URL`: PostgreSQL connection string for persistent accounts, sessions, and Telegram login challenges.
- `AUTH_HMAC_KEY`: stable secret of at least 32 bytes, used to create login-code MACs. Generate one with `openssl rand -hex 32`; keep it in the hosting provider's secret settings. Do not rotate it without planning for active login challenges.
- `PORT`: optional HTTP port (default 8080).

The bot uses Bot API long polling. Run only one poller per bot token and do not configure a webhook for that token at the same time. For local-only development, the implementation can run in memory without PostgreSQL, but accounts, sessions, and login challenges will be lost on restart.

### Sign-in flow

1. `POST /v1/auth/telegram/request` returns `attempt_id`, `bot_url`, and `expires_in`.
2. The Android app opens `bot_url`. The user presses Start; the bot sends a six-digit code.
3. `POST /v1/auth/telegram/verify` with `{"attempt_id":"…","code":"123456"}` returns a KorGram session token.
4. The client sends the session as `Authorization: Bearer …` to `/v1/me`.

Example request:

```bash
curl -X POST http://localhost:8080/v1/auth/telegram/request
```

Login codes expire after five minutes, are single-use, and have a five-attempt limit. With PostgreSQL, challenge state and account/session records survive API restarts. PostgreSQL stores the session-token hash, not the raw token.

## Legacy phone OTP (local development only)

The old phone OTP endpoints are retained temporarily for tests and local development. They are disabled unless `AUTH_DEV_OTP=true`. The development sender prints codes to server logs; it does not send SMS. Do not enable this mode on a public deployment. KorGram's selected sign-in method is Telegram only, with no phone/SMS fallback.

## Current limitations and launch requirements

- Production rate limiting, resend cooldowns, and broader abuse controls are not implemented.
- HTTPS deployment and an end-to-end security test are required before public registration.
- Profile editing, device/session listing, and multi-device management are planned.
- The Android signed-in home screen still uses demo chat data; real messaging is not implemented.
- Use database migrations in `migrations/`; do not commit credentials. Free hosting tiers are for development and may sleep or impose limits.

The Android app defaults to the Android emulator API address `http://10.0.2.2:8080`. Set `korgramApiBaseUrl` in Gradle properties to your HTTPS API URL for a physical device or deployment. Cleartext traffic is enabled only in the debug build; release builds disallow it.

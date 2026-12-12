# KorGram API

Independent Go backend for KorGram. The backend does not use Telegram APIs or MTProto.

## Requirements

- Go 1.22 or newer
- PostgreSQL 13+ for persistent accounts (optional for local in-memory auth testing)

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

## Persistent account records with PostgreSQL

Set `DATABASE_URL` together with `AUTH_DEV_OTP=true`:

```bash
DATABASE_URL='postgres://USER:PASSWORD@HOST:5432/DB?sslmode=require' \
AUTH_DEV_OTP=true go run ./cmd/api
```

On startup, the server creates the `accounts` table if it does not exist. The matching SQL migration is in `migrations/0001_accounts.sql`. A unique database constraint ensures one account per normalized E.164 phone number. Re-verifying the same phone returns the existing account.

The development OTP is still printed to server logs; no real SMS is sent.

## Current limitations

- PostgreSQL persists account records only. OTP challenges and login sessions are still in memory and disappear on restart.
- Do not expose `AUTH_DEV_OTP=true` on a public server. It logs verification codes and is intended only for local development.
- Real SMS delivery, persistent challenges/sessions, rate limiting, profile editing, and production authentication hardening are not implemented yet.
- Do not put database credentials in Git. Use environment secrets on the machine that runs the server.

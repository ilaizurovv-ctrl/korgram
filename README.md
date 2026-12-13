# KorGram

An independent messaging platform built from scratch. KorGram uses its own backend, database, messaging protocol, and clients. Telegram is not used to deliver KorGram messages; the Telegram Bot API is used only as the initial external account-verification provider.

## Project status

**Stage:** backend foundation and early Android client.

Telegram-only sign-in is implemented in the current development branch, with Go and Android CI passing. The Android app is not yet a usable messenger: the signed-in chat list still contains demo content, and real conversations and messaging APIs are planned.

## Initial goals

- Android app first (native Kotlin + Jetpack Compose).
- Go backend with a modular-monolith architecture.
- PostgreSQL for persistent server data.
- WebSocket transport for real-time events.
- Cloud chats and a separately designed end-to-end encrypted (E2EE) 1:1 chat mode.
- Telegram-only account verification through a KorGram-owned bot; no phone number or SMS fallback.
- Start with free development tiers; expect limits, sleeping services, and possible pauses.

## Planned technology

- Backend: Go
- Android: Kotlin, Jetpack Compose
- Local database: SQLite
- Server database: PostgreSQL
- Realtime: WebSocket
- API: REST
- Protocol schemas: Protocol Buffers
- Local development: Docker Compose

## Repository layout

```text
korgram/
├── server/
├── app/ (Android)
├── protocol/
├── infrastructure/
├── docs/
└── scripts/
```

## Authentication

The Android app starts sign-in by opening the KorGram bot in Telegram. The bot verifies the Telegram account and returns a short-lived, one-time code. KorGram then creates its own account and session. A phone number is not requested. Telegram is an external identity check only; chats, accounts, sessions, storage, and the KorGram protocol remain on KorGram infrastructure.

The implementation is in the open pull request [#3](https://github.com/ilaizurovv-ctrl/korgram/pull/3) and is not yet merged into `main`. See [Telegram sign-in design](docs/TELEGRAM_AUTH_DESIGN.md).

## Security notes

- Never commit passwords, API keys, database URLs, private keys, OTPs, or `.env` files.
- Use TLS for network connections.
- Do not implement cryptographic primitives from scratch.
- Cloud-chat encryption at rest is not E2EE. Secret chats must be designed so the server receives ciphertext only.
- Public registration must wait for rate limiting, abuse controls, HTTPS deployment, and end-to-end security testing.

## Development

Open the repository root in Android Studio to load the Android app. See [app setup](app/README.md) and [the project plan](docs/PROJECT_PLAN.md).

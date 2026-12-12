# KorGram

An independent messaging platform, built from scratch. KorGram is not based on Telegram, MTProto, or the Telegram API.

## Project status

**Stage:** backend foundation + first Android UI scaffold.

The repository contains an early Go API and a native Android application shell. It is not yet a usable messenger; the Android screens currently show demo content.

## Initial goals

- Android app first (native Kotlin + Jetpack Compose).
- Go backend with a modular-monolith architecture.
- PostgreSQL for persistent server data.
- WebSocket transport for real-time events.
- Cloud chats and a separately designed end-to-end encrypted (E2EE) 1:1 chat mode.
- Email and phone verification, with configurable providers.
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

## Security notes

- Never commit passwords, API keys, database URLs, private keys, OTPs, or `.env` files.
- Use TLS for network connections.
- Store passwords using Argon2id.
- Do not implement cryptographic primitives from scratch.
- Cloud-chat encryption at rest is not E2EE. Secret chats must be designed so the server receives ciphertext only.

## Development

Open the repository root in Android Studio to load the Android app. See [app setup](app/README.md) and [the project plan](docs/PROJECT_PLAN.md).

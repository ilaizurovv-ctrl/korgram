# KorGram

An independent messaging platform, built from scratch. KorGram is not based on Telegram, MTProto, or the Telegram API.

## Project status

**Stage:** project bootstrap / planning.

This repository currently contains the initial project documentation. It is not yet a working messenger.

## Initial goals

- Windows x64 desktop client first.
- Go backend with a modular-monolith architecture.
- PostgreSQL for persistent server data.
- WebSocket transport for real-time events.
- Cloud chats and a separately designed end-to-end encrypted (E2EE) 1:1 chat mode.
- Email and phone verification, with configurable providers.
- Start with free development tiers; expect limits, sleeping services, and possible pauses.

## Planned technology

- Backend: Go
- Desktop: Tauri 2, React, TypeScript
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
├── desktop/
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

Implementation will be added in small, testable stages. See [the project plan](docs/PROJECT_PLAN.md).

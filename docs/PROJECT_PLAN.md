# KorGram — initial project plan

## Product scope

KorGram is an independent messenger. It will use its own backend, API, data model, and client; it will not depend on Telegram or MTProto.

The first client target is Windows x64. Development and repository maintenance may be performed from Android using browser-based tools.

## MVP phases

1. **Foundation:** repository conventions, architecture decisions, API contract, database migrations, CI.
2. **Backend core:** Go application, PostgreSQL, account registration, email verification, sessions, rate limits.
3. **Desktop shell:** Tauri 2 + React + TypeScript, sign-in screens, secure local storage.
4. **Messaging:** conversations, message history, WebSocket events, reconnect and cursor-based synchronization.
5. **Media:** upload/download flow, object storage adapter, file validation and limits.
6. **Security:** threat model, device management, security review, then a vetted E2EE library feasibility test.
7. **Release preparation:** automated tests, backups, restore drills, monitoring, Windows packaging.

## Architecture direction

Start as a modular monolith, not as many microservices. Keep modules separated so they can be extracted later if actual traffic requires it.

Proposed server modules: auth, users, devices, sessions, conversations, messages, media, events, presence, notifications, encryption, and admin.

## Free-tier constraints

Free hosting and database plans are for development and demos only. They may sleep, pause, impose storage/bandwidth limits, or change their terms. Do not promise production availability or capacity based on free tiers.

SMS delivery may not be free. Keep phone-verification providers configurable; use a development-only OTP adapter until a legitimate provider is selected.

## Initial load-test hypothesis

The earlier planning target of 1,000 concurrent sessions and 100 messages/second is only a test hypothesis, not a capacity guarantee. Define realistic workloads and benchmark before making capacity claims.

## Security requirements

- TLS for client-server traffic.
- Argon2id password hashing.
- Short-lived access credentials and revocable refresh sessions.
- Rate limits and abuse protection for registration and OTP endpoints.
- No secrets in Git.
- No custom cryptographic algorithms.
- E2EE must be separately specified and tested; the server must not receive plaintext for secret chats.
- Plan multi-device key management and recovery explicitly.

## Next implementation task

Agree on the API and PostgreSQL schema, then add the first Go backend health endpoint and migration tooling.

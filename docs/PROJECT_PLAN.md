# KorGram — independent messenger roadmap

## Product direction

KorGram is an independent messenger with Telegram-level breadth of product features, but its own brand, server, database, client protocol, user API and bot API. “Copy of Telegram” means feature and usability parity, not copying proprietary source code, branding/assets, or using Telegram infrastructure.

The KorGram backend does not use MTProto. Telegram Bot API is currently only an optional sign-in adapter; the messaging protocol and bot platform are first-party KorGram systems.

## Current repository baseline

- Go HTTP backend and PostgreSQL persistence.
- Telegram-bot sign-in adapter with one-time verification codes and persistent sessions when PostgreSQL is configured.
- Initial direct-chat/message REST endpoints.
- Android Kotlin + Jetpack Compose scaffold and initial API integration.
- Existing CI for Go and Android.
- Admin dashboard HTML prototype only; it is not connected to a secure admin API.

These are foundations, not a finished messenger. Current messaging does not yet include realtime delivery, full group/channel management, media, reactions, calls, or the Bot API.

## Delivery sequence

### 1. Core platform and API contracts
- [x] Independent KorGram backend and protocol direction.
- [x] Initial user API endpoints for auth, chats and text messages.
- [x] Document current API and planned versioned event protocol.
- [x] Specify first-party Bot API and credential/security model.
- [ ] Add OpenAPI schema and contract tests.
- [ ] Add explicit database migration runner; stop relying on production startup schema creation.
- [ ] Add structured logs, request IDs, metrics, readiness and graceful operational checks.

### 2. First-party identity
- [ ] Choose and implement KorGram-owned registration and verification (email, phone/SMS provider, passkeys, or a staged combination).
- [ ] Create KorGram username/ID discovery and profile editing.
- [ ] Add device records, refresh/rotation, multi-device sessions and revocation.
- [ ] Add rate limits, resend cooldowns, anti-enumeration and abuse controls.
- [ ] Keep Telegram sign-in only as an optional linked identity during transition; remove it only after first-party login works and account linking/migration is tested.

### 3. Complete messaging core
- [ ] Conversation membership and authorization model.
- [ ] Message send/edit/delete/reply/forward/pin with idempotency.
- [ ] Durable event outbox and WebSocket realtime delivery.
- [ ] Reconnect/catch-up cursors, delivery/read receipts, typing and presence.
- [ ] Search, drafts, archive, folders and saved messages.
- [ ] Android chat screen, composer, message states, local cache and push notifications.

### 4. Groups and channels
- [ ] Group creation, invites, roles, permissions, moderation and topics.
- [ ] Channel creation, subscribers, publishing rights and discovery.
- [ ] Blocking, reporting, spam controls and audit trails.

### 5. Media and expressive features
- [ ] Secure object storage abstraction and upload/download authorization.
- [ ] Photo, video, document, audio and voice messages.
- [ ] Thumbnails, media galleries, reactions, stickers, GIFs and custom emoji.
- [ ] Polls, scheduled messages and disappearing messages.

### 6. Bot platform
- [ ] Bot identity and ownership model.
- [ ] Hashed/revocable bot tokens with scopes.
- [ ] First-party Bot API endpoints and documentation.
- [ ] Webhooks with signatures, retries, deduplication and SSRF protections.
- [ ] Bot commands, buttons and moderation controls.

### 7. Privacy, security and calls
- [ ] Threat model and external security review.
- [ ] Privacy controls, block/report, data export and account deletion.
- [ ] Secret chats only with a reviewed, established E2EE protocol; never invent cryptographic primitives.
- [ ] One-to-one voice/video calls, then group calls using suitable media infrastructure.

### 8. Admin and production
- [ ] Secure admin identity, roles, MFA, audit log and session revocation.
- [ ] Connect dashboard to real admin APIs; current HTML is a prototype only.
- [ ] Backups and tested restores, monitoring, alerts and incident playbooks.
- [ ] Load/soak tests and capacity planning before setting public user targets.
- [ ] Production deployment, TLS, domain, privacy policy and app release process.

## Architecture rules

- Begin as a modular Go monolith; split services only when real scale/team needs justify it.
- PostgreSQL is the source of truth for accounts, conversations, memberships and message metadata.
- Use durable outbox/events for realtime fan-out; WebSocket is transport, not storage.
- Keep media storage behind an interface (S3-compatible object storage can be self-hosted).
- Version public user and bot APIs independently.
- Bot credentials and human sessions are separate credential classes with different scopes and rate limits.
- Never expose admin APIs to ordinary user/bot tokens.
- Use explicit, reversible database migrations.
- Do not provision paid hosting, SMS, or databases without explicit approval.

## Definition of done

Every milestone requires tests, documented API behavior, migration safety, authorization tests, passing CI and an honest list of limitations. A design document or UI prototype is not counted as an implemented feature.

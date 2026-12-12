# KorGram — project roadmap

## Product direction

KorGram is an independent messenger targeting feature parity with modern full-featured messengers, using its own backend, database schema, API, and client protocol. Telegram-like capabilities are a product reference only: KorGram will not use Telegram APIs, MTProto, Telegram servers, proprietary Telegram code, branding, or visual assets.

The first and primary client is Android. The backend and API remain platform-neutral so other clients can be considered later.

## Current implementation

- Go HTTP API with a health endpoint and graceful shutdown.
- Development-only phone OTP request/verification using cryptographically generated codes.
- PostgreSQL persistence for account records when DATABASE_URL is configured.
- PostgreSQL-backed account records and bearer sessions with expiry; current-session logout/revocation is implemented.
- OTP challenges remain process-local and are lost on restart.
- CI runs Go tests.

Anything not listed above is planned, not implemented.

## Delivery roadmap

### Phase 0 — foundation and product contract
- [x] Independent KorGram backend and API.
- [x] Initial Go API and CI.
- [x] Development phone OTP flow.
- [x] PostgreSQL account persistence.
- [ ] Feature parity checklist and API conventions.
- [ ] Threat model and data lifecycle decisions.

### Phase 1 — identity and durable authentication
- [ ] Persistent OTP challenges with expiry, attempt limits, and one-time use.
- [x] Persistent sessions with hashed bearer tokens, expiry, and current-session logout/revocation (device metadata and multi-device management remain planned).
- [x] Bearer authentication and GET /v1/me.
- [x] Initial profile fields: first/last name, display name, avatar URL metadata, unique KorGram ID (profile editing remains planned).
- [ ] Rate limits, resend cooldowns, abuse controls, and generic error responses.
- [ ] Real SMS provider adapter (provider and cost to be decided; development OTP must remain local-only).

### Phase 2 — Android client foundation
- [x] Native Kotlin + Jetpack Compose application scaffold.
- [x] Initial chat list, contacts, and settings navigation shell (demo content only).
- [ ] Sign-in and profile setup flows connected to the KorGram API.
- [ ] Secure Android Keystore-backed credential storage.
- [ ] API client, error handling, reconnect strategy, and offline behavior.
- [ ] Local persistence and notification foundation.

### Phase 3 — core messaging
- [ ] Contacts and user discovery with privacy controls.
- [ ] One-to-one cloud chats.
- [ ] Conversation list, message history, pagination, and sync cursors.
- [ ] Send/edit/delete/reply/forward messages.
- [ ] Delivery/read states, typing, presence, and online status controls.
- [ ] Groups, roles, permissions, invite links, and moderation.
- [ ] Channels, admins, subscribers, and posting permissions.
- [ ] Search across chats and messages.
- [ ] Realtime event transport and reconnect/resume behavior.

### Phase 4 — media and expressive features
- [ ] Photo, video, document, and audio upload/download.
- [ ] Voice messages, playback metadata, thumbnails, and file limits.
- [ ] Stickers, GIFs, emoji reactions, and custom emoji.
- [ ] Drafts, pinned messages, saved messages, scheduled messages.
- [ ] Folders, archive, mute, notification preferences, and chat themes.

### Phase 5 — privacy and secure communications
- [ ] Block/report, last-seen and profile visibility controls.
- [ ] Multi-device and session/device management.
- [ ] Secret chats with a reviewed, established E2EE protocol/library.
- [ ] Key verification, forward secrecy, device linking, and recovery design.
- [ ] Disappearing messages and local data protection.
- [ ] Security review and abuse/threat-model testing.

### Phase 6 — calls and platform expansion
- [ ] One-to-one voice/video calls.
- [ ] Group calls and live streams, subject to infrastructure and cost review.
- [x] Android client project scaffold; functional messaging client remains planned.
- [ ] Cross-platform notification delivery.

### Phase 7 — ecosystem and operations
- [ ] Bot platform and scoped bot API.
- [ ] Optional mini-app / integration platform.
- [ ] Admin and moderation console.
- [ ] Observability, backups, restore drills, migrations, and incident procedures.
- [ ] Load, soak, security, and failure-recovery tests.
- [ ] Android release packaging, signing, Play distribution, and update strategy.

## Architecture principles

- Start with a modular monolith; split services only when measured scale or team boundaries justify it.
- Define a versioned KorGram protocol/API. Do not adopt MTProto.
- PostgreSQL is the source of truth for identity, conversations, and message metadata.
- Use explicit migrations; avoid silently creating production schema at application startup.
- Keep media storage behind an interface so local disk and compatible object storage can be swapped.
- Design realtime delivery for reconnects and cursor-based catch-up; do not rely on a socket as durable storage.
- Secret chats must use a vetted cryptographic design. Do not invent cryptographic primitives.
- Keep platform-specific concerns in clients/adapters, not in the core domain model.

## Cost and capacity constraints

- Prefer free, local development tools and self-hostable components.
- Do not provision paid hosting, paid databases, SMS, or other billable services without explicit approval.
- Free tiers are suitable only for development/demos and have limits.
- A target of 10,000 registered users is a planning goal, not a current capacity claim. Establish workloads, then benchmark and size infrastructure before launch.

## Definition of done for each milestone

- Code is covered by focused unit/integration tests.
- Database changes are migration-backed and safe for existing data.
- API behavior and security assumptions are documented.
- CI passes.
- Operational limitations are stated honestly; planned work is not described as shipped.

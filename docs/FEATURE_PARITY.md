# KorGram feature parity checklist

This document is a product checklist, not a claim that these features already exist. The references are used to understand feature categories and architecture patterns only. KorGram remains an independent implementation with its own protocol and data model; Telegram APIs and MTProto are out of scope.

Legend:
- [x] Implemented in the current repository.
- [ ] Planned / not implemented.

## Identity and account
- [x] Phone number in E.164 format.
- [x] Development OTP request and verification.
- [x] Account record persisted in PostgreSQL when configured.
- [ ] Real SMS delivery provider.
- [ ] Persistent OTP challenges, resend cooldown, rate limits, anti-enumeration.
- [x] Persistent sessions with hashed tokens and expiry; revoke current session via logout endpoint.
- [ ] Device/session list and revocation of other devices.
- [ ] Profile setup and editing; avatar; unique KorGram ID.
- [ ] Multi-device sign-in and device management.
- [ ] Optional passkeys / additional account protection.

## Chats and messaging
- [ ] One-to-one cloud chats.
- [ ] Conversation list, unread counters, drafts, archive, folders.
- [ ] Text, formatted text, links, mentions, attachments.
- [ ] Reply, forward, edit, delete, pin, schedule.
- [ ] Delivery/read receipts and per-chat notification settings.
- [ ] Typing indicators and configurable presence.
- [ ] Message history pagination, search, sync cursors, reconnect recovery.
- [ ] Saved messages / personal notes.

## Groups and channels
- [ ] Group creation, membership, invite links.
- [ ] Admin roles, granular permissions, moderation tools.
- [ ] Topics/forum-style group organization.
- [ ] Channels, subscribers, admin publishing permissions.
- [ ] Public/private discovery and join requests.
- [ ] Anti-spam controls, reporting, blocking.

## Media and expression
- [ ] Photo and video sharing, previews, thumbnails.
- [ ] Documents and generic files with validation and size limits.
- [ ] Voice messages and audio playback.
- [ ] Stickers, GIF search/integration, emoji reactions.
- [ ] Custom emoji and sticker packs.
- [ ] Media gallery and per-chat media search.

## Privacy and security
- [ ] Last-seen/profile visibility controls.
- [ ] Block and report workflows.
- [ ] Session/device revocation.
- [ ] Secret chats with end-to-end encryption.
- [ ] Key verification and multi-device key lifecycle.
- [ ] Disappearing messages.
- [ ] Local credential protection and encrypted local storage.
- [ ] Threat model, security review, abuse monitoring.

## Calls and live features
- [ ] One-to-one voice calls.
- [ ] One-to-one video calls.
- [ ] Group voice/video calls.
- [ ] Screen sharing / live streaming (later; infrastructure and cost review required).

## Platform and ecosystem
- [x] Android native app scaffold (Kotlin + Jetpack Compose; demo screens only).
- [ ] Android authentication, real chat UI, local storage, notifications, and release build.
- [ ] Cross-device sync and notifications.
- [ ] Bot API with scoped permissions and abuse controls.
- [ ] Optional mini-app / integration framework.
- [ ] Admin and moderation console.

## Non-functional requirements
- [x] Go test workflow in GitHub Actions.
- [ ] Versioned API/protocol contract.
- [ ] Explicit database migration runner.
- [ ] Structured logs, metrics, tracing, health/readiness checks.
- [ ] Backups and tested restore process.
- [ ] Load, soak, and failure-recovery tests.
- [ ] Documented privacy policy, retention, deletion, and data export.
- [ ] Production deployment/security checklist.

## Reference review boundaries

The supplied OpenGram and OwpenGram repositories expose useful feature categories and architectural examples. They also include Telegram/MTProto-oriented compatibility. KorGram may learn from general patterns (module boundaries, persistence, media pipelines, realtime delivery, moderation), but must not import MTProto or Telegram dependencies as its protocol foundation. Review each repository's license and individual dependency licenses before considering any code reuse.

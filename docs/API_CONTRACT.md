# KorGram API contract

Status: design contract for the independent KorGram protocol. Endpoints marked **planned** are not implemented yet.

## Principles

- The KorGram backend is authoritative for identity, conversations, messages, membership, permissions, and media metadata.
- Clients never call Telegram servers for messaging. Telegram Bot API is currently an optional external sign-in adapter only; it is not part of the messaging protocol.
- JSON over HTTPS is used for request/response operations. WebSocket is reserved for realtime events.
- All timestamps are UTC RFC 3339. IDs are opaque strings; clients must not infer database structure.
- API versions are explicit in the path. Breaking changes require a new version.
- Authenticated user endpoints use `Authorization: Bearer <KorGram-session>`.
- Pagination is cursor-based where possible. Clients must tolerate duplicate event delivery and deduplicate by event/message ID.

## Current HTTP endpoints

| Method | Path | Status | Purpose |
|---|---|---|---|
| GET | `/health` | Implemented | Process health |
| POST | `/v1/auth/telegram/request` | Implemented | Start optional Telegram-bot identity verification |
| POST | `/v1/auth/telegram/verify` | Implemented | Exchange one-time code for KorGram session |
| GET | `/v1/me` | Implemented | Current account profile |
| POST | `/v1/auth/logout` | Implemented | Revoke current session |
| GET | `/v1/chats` | Implemented, initial | List conversations for current account |
| POST | `/v1/chats/direct` | Implemented, initial | Create/get a direct conversation |
| GET | `/v1/chats/{chat_id}/messages` | Implemented, initial | Read message history |
| POST | `/v1/chats/{chat_id}/messages` | Implemented, initial | Send a text message |

The current chat endpoints require PostgreSQL and are not yet a complete production messaging system. The implementation does not yet provide realtime delivery, read receipts, groups/channels management, media, or message edit/delete operations.

## Planned user API

| Method | Path | Purpose |
|---|---|---|
| POST | `/v1/auth/register` | Register a KorGram account using the selected first-party verification method |
| POST | `/v1/auth/verify` | Verify a first-party challenge |
| POST | `/v1/auth/refresh` | Rotate/refresh a session |
| GET | `/v1/devices` | List signed-in devices |
| DELETE | `/v1/devices/{device_id}` | Revoke a device |
| PATCH | `/v1/me` | Edit profile |
| GET | `/v1/users/search?q=...` | Search public KorGram IDs/usernames subject to privacy rules |
| POST | `/v1/chats/{chat_id}/read` | Advance read cursor |
| PATCH | `/v1/messages/{message_id}` | Edit own message |
| DELETE | `/v1/messages/{message_id}` | Delete message subject to policy |
| POST | `/v1/media/uploads` | Create a bounded media upload |
| GET | `/v1/media/{media_id}` | Read authorized media metadata/download |
| GET | `/v1/events` (WebSocket upgrade) | Realtime events and reconnect catch-up |

## Realtime event envelope (planned)

```json
{
  "event_id": "opaque-event-id",
  "type": "message.created",
  "created_at": "2026-12-13T12:00:00Z",
  "conversation_id": "opaque-conversation-id",
  "sequence": 123,
  "data": {
    "message_id": "opaque-message-id"
  }
}
```

Initial event types: `message.created`, `message.updated`, `message.deleted`, `message.read`, `typing.started`, `typing.stopped`, `presence.updated`, `conversation.updated`, `membership.updated`.

Clients reconnect with their last acknowledged event cursor. The server must replay durable events or provide a sync response; transient typing/presence events may expire.

## Error format (target)

```json
{
  "error": {
    "code": "invalid_request",
    "message": "The request is invalid",
    "request_id": "opaque-request-id"
  }
}
```

Do not expose database errors, tokens, challenge secrets, or internal stack traces.

## Security requirements before public launch

- TLS only; secure proxy configuration and trusted-host validation.
- Per-IP, per-account, per-device and per-token rate limits.
- Strict request-size and content-type limits.
- Session rotation, expiry, logout and device revocation.
- Authorization checks on every conversation, message and media operation.
- Audit events for privileged/admin actions.
- Abuse reporting, blocking, retention/deletion policy and backups.
- OpenAPI contract tests and integration tests for unauthorized cross-account access.

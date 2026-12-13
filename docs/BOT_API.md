# KorGram Bot API

Status: design specification. This API is **not implemented yet**. It is a first-party KorGram interface, not Telegram Bot API compatibility.

## Goals

Bots are KorGram accounts with an explicit bot identity and separately scoped credentials. They can participate only in conversations where they are permitted. A bot token must never be treated as a human user's session token.

## Credential model

- A user creates a bot through the KorGram developer portal or a future in-app bot-management screen.
- The server issues a one-time display token. Store only a strong hash of the token.
- Tokens can be revoked and rotated without deleting the bot identity.
- Scopes are granted explicitly and can be reduced at any time.
- Tokens are shown only at creation/rotation; never log them or return them in list endpoints.
- Bot credentials are stored separately from human sessions.

Suggested scopes:
- `messages:read` — receive messages from allowed conversations.
- `messages:write` — send messages.
- `conversations:read` — read allowed conversation metadata.
- `members:read` — read permitted member information.
- `commands:manage` — register and manage bot commands.
- `webhooks:manage` — configure update delivery.

## Initial endpoint design

All endpoints are planned under `/bot/v1`. Authentication uses:

```
Authorization: Bearer <bot-token>
```

| Method | Path | Purpose |
|---|---|---|
| GET | `/bot/v1/me` | Bot identity and granted scopes |
| POST | `/bot/v1/messages` | Send a message to an allowed conversation |
| GET | `/bot/v1/conversations` | List conversations the bot can access |
| GET | `/bot/v1/conversations/{id}/messages` | Read allowed message history |
| POST | `/bot/v1/webhooks` | Register an HTTPS webhook |
| DELETE | `/bot/v1/webhooks/{id}` | Remove a webhook |
| GET | `/bot/v1/updates` | Long-poll updates when webhook delivery is not used |
| POST | `/bot/v1/commands` | Register bot commands |

## Update envelope

```json
{
  "update_id": "opaque-update-id",
  "type": "message.created",
  "created_at": "2026-12-13T12:00:00Z",
  "conversation": { "id": "conversation-id", "type": "group" },
  "message": {
    "id": "message-id",
    "sender_id": "account-id",
    "text": "Hello"
  }
}
```

## Webhook security and delivery

- HTTPS endpoints only; reject private, loopback, link-local and cloud metadata destinations to reduce SSRF risk.
- Sign each delivery with an HMAC signature and timestamp header.
- Require a fast 2xx acknowledgement; retry transient failures with bounded exponential backoff.
- Deliver at least once; consumers deduplicate by `update_id`.
- Support a delivery secret rotation process.
- Limit payload size, request rate, retries and concurrent deliveries.
- Never send updates for conversations outside the bot's granted membership/permissions.

## Message model

Initial text messages support:
- text body with a documented length limit;
- optional reply-to message ID;
- optional idempotency key;
- explicit parse mode only after a safe, well-defined formatting grammar exists.

Later additions: media upload references, buttons, callback actions, commands, inline queries and payments only after a separate security/product review.

## Platform safeguards

- Bot creation, token issuance, rotation and revocation are audited.
- Bots have explicit ownership and transfer/deletion policy.
- Rate limits apply per bot, owner, conversation and destination.
- Spam, phishing, impersonation and abuse reports can suspend bot credentials.
- Bot API cannot bypass user privacy settings or conversation permissions.

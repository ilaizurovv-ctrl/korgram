# KorGram direct chat backend

## Scope
Build the first real private one-to-one chat path on KorGram's own Go API and PostgreSQL database. This is a foundation, not Telegram feature parity by itself.

## Data model
- A direct conversation has two participants and a stable unique key derived from sorted account UUIDs.
- Messages are durable PostgreSQL rows with monotonically increasing IDs.
- Every Android send includes a client-generated UUID so retrying after a network timeout does not create duplicates.
- Chat and message reads are authorized against conversation membership.
- Message history uses an ID cursor and bounded page size.

## HTTP API
- POST /v1/chats/direct — JSON field peer_account_id.
- GET /v1/chats — current account conversations, latest message and unread count.
- GET /v1/chats/{chat_id}/messages?before_id=...&limit=50 — chronological page.
- POST /v1/chats/{chat_id}/messages — JSON fields client_message_id and body.

All endpoints require the KorGram bearer session. Telegram is not used to deliver chat data.

## Follow-on work
1. Add read receipts and unread synchronization.
2. Add WebSocket event delivery and reconnect/resume cursors.
3. Connect the Android chat list and conversation screen to these endpoints.
4. Add offline outbox, retries, and local Room persistence.
5. Extend to groups, channels, media, editing, deletion, replies, forwarding and reactions.

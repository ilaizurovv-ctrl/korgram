# KorGram Telegram sign-in design

## Decision

The Android KorGram client uses Telegram as its only account-verification provider in the initial release. There is no SMS or phone-number fallback. A phone number is not required to create a KorGram account.

KorGram remains independent at the application layer: its accounts, database, sessions, messaging API, and client protocol are owned by KorGram. Telegram is an external identity-verification dependency only. This is not total independence from Telegram.

## Sign-in flow

1. Android asks the KorGram API to create a short-lived Telegram sign-in attempt.
2. The API returns an opaque, cryptographically random start token and a Telegram bot deep link.
3. Android opens the bot link. The user explicitly starts the bot.
4. The bot receives the start token and Telegram's authenticated numeric user ID from the Bot API update. The bot must never trust a username as an identity.
5. The bot confirms the request and delivers a short-lived one-time code (or confirmation) to that Telegram account.
6. Android submits the attempt identifier and code to KorGram.
7. KorGram verifies the challenge, atomically consumes it, finds or creates the account linked to that Telegram user ID, and issues a KorGram session.
8. The app stores the session using Android Keystore-backed protection.

## Security requirements

- Use HTTPS outside local development.
- Generate start tokens and codes using crypto/rand.
- Challenges expire after five minutes, allow at most five verification attempts, and can be consumed only once.
- Store only keyed hashes of codes; keep the HMAC key in an environment secret, not source control.
- Bind every challenge to the Telegram numeric user ID received from a genuine Bot API update.
- Reject replayed, expired, malformed, or already-consumed challenges.
- Apply request, polling, and verification rate limits before public launch.
- Never log bot tokens, raw codes, session tokens, or full authentication secrets.
- Keep TELEGRAM_BOT_TOKEN in deployment environment secrets. Never paste it into source files or commit it.
- A Telegram bot cannot read a user's phone number automatically. If a future feature needs it, the user must explicitly share their contact; phone sharing is not part of this sign-in design.
- The backend must not issue a KorGram session merely because a client claims a Telegram ID.

## API shape (implementation target)

- `POST /v1/auth/telegram/request` — create an attempt and return `attempt_id`, `bot_url`, and `expires_in`.
- Bot update processing — validate and bind the Telegram user ID to the pending attempt.
- `POST /v1/auth/telegram/verify` — accept `attempt_id` and `code`, consume the challenge, create/find account, and return a KorGram session.
- The existing `/v1/me` and `/v1/auth/logout` session APIs remain provider-neutral.

## Delivery sequence

1. Add identity schema that supports Telegram IDs without requiring a phone number.
2. Implement bot update handling and challenge verification with tests.
3. Add Android deep-link handling, Telegram handoff, code entry, and secure session storage.
4. Configure the bot token as a deployment secret and test end-to-end before enabling public sign-up.

An early in-memory implementation now exists for API challenge creation, Bot API long polling, code delivery, and Android code entry/session storage. PostgreSQL-backed challenge storage now preserves challenge state across API restarts when `DATABASE_URL` and a stable `AUTH_HMAC_KEY` are configured. Production rate limiting and end-to-end deployment tests remain outstanding. This is not production-ready authentication.

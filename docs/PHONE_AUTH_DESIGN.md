# KorGram phone registration and sign-in

## Product behavior

KorGram uses phone-number-first authentication, similar in user experience to common messenger apps, but with its own backend and protocol. It does not use Telegram APIs, MTProto, or Telegram accounts.

1. The desktop client asks the user to select a country and enter a phone number.
2. The client sends the normalized E.164 number to request a one-time code.
3. The server creates a short-lived challenge and sends the code through the configured SMS provider.
4. The client submits the challenge ID and code.
5. The server verifies the challenge and either creates the account or signs in the existing account.
6. For a new account, the client asks for a display name and may optionally collect an avatar later.
7. The server issues a revocable session for the device.

A verified phone number is unique to one account. Re-verifying the same number signs in to that account; it must not create a duplicate.

## API contract (planned)

### POST /v1/auth/phone/request

Request:

```json
{ "phone": "+31612345678" }
```

Response (generic, to avoid account enumeration):

```json
{ "challenge_id": "opaque-random-id", "expires_in": 300 }
```

### POST /v1/auth/phone/verify

Request:

```json
{ "challenge_id": "opaque-random-id", "code": "123456" }
```

On success, return an access token/session and an account summary. The response indicates whether profile setup is required, without revealing whether a phone number was previously registered before verification.

These are planned contracts, not implemented endpoints yet.

## Security requirements

- Normalize and validate phone numbers as E.164 on the server; never trust client-side validation alone.
- Generate codes with a cryptographically secure random source. Never use predictable fixed codes outside isolated tests.
- Store only a keyed hash of each code, not the plaintext code.
- Expire challenges quickly (initial target: 5 minutes); make each challenge single-use.
- Limit requests by phone number, IP address, device, and global service capacity. Add escalating cooldowns and abuse monitoring.
- Limit verification attempts per challenge and invalidate a challenge after the attempt limit.
- Avoid responses that reveal whether a phone number already has an account.
- Do not log phone numbers, OTP values, access tokens, or secrets.
- Store verified phone numbers with a unique database constraint.
- Store refresh/session tokens as hashes; support revocation per device.
- Use HTTPS for all non-local environments.
- Keep SMS provider credentials in environment secrets, never in Git.
- Do not treat a development mock code as real phone verification.

## Development mode and free-tier constraint

Development can use a clearly marked mock delivery adapter that prints a one-time code only to the local developer console. It must be disabled by default outside local development and must never be presented as an SMS sent to a real phone.

Real SMS delivery usually has a per-message cost. The production SMS provider is intentionally not selected yet; no paid provider or billing commitment is assumed.

## Persistence and rollout

The first persistent implementation should use PostgreSQL with migrations and a unique index on the normalized phone number. Challenges, accounts, and sessions must survive API restarts. An in-memory map is acceptable only for unit tests, never as the production account store.

Before enabling public registration, add integration tests for duplicate registration, expiry, replay, brute-force limits, concurrent verification, session revocation, and database uniqueness.

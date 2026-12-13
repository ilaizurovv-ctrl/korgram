# KorGram Android client baseline

## Selected upstream baseline

- Upstream: https://github.com/TelegramMessenger/Telegram-Android
- Pinned revision: `4a0740dc2a41e53bbb563eee9dafdcf3999bb8d7`
- Target upstream release: 13.4.6 (build 7421)
- License: GNU GPL version 2.0; see upstream `LICENSE`.

The exact upstream revision is now pinned as a Git submodule at `android/telegram-upstream`. CI checks out the submodule recursively and verifies the pinned commit and GPL license. This does not yet mean the upstream app is rebranded, builds as KorGram, or is connected to KorGram services.

## License and redistribution

When distributing a KorGram binary derived from this source, the project must retain GPL-2.0 and applicable copyright notices, mark modified upstream files and identify changes, provide recipients access to complete corresponding source under GPL-2.0, and comply with bundled components' licenses. Do not use Telegram's product name or standard logo as KorGram branding.

## Technical boundary

The upstream Android client is designed around Telegram APIs and MTProto. KorGram must not ship as a Telegram-connected client. Telegram-specific networking and account flows must be replaced or isolated behind KorGram-owned interfaces:

1. KorGram number + bot-issued one-time code registration/login.
2. KorGram-owned account/profile endpoints.
3. KorGram-owned chats, messages, media transfer and update delivery.
4. KorGram-owned push and call signaling as server capabilities become available.

Telegram Bot API remains only the account-verification adapter; it is not the messenger transport.

## Build notes

The pinned upstream README documents Android Studio 2025.1.4, Android NDK 27.2.12479018 and Android SDK 36. Its source contains native JNI code and Git submodules, including the MTProto engine. CI must fetch submodules and install the native toolchain.

Do not reuse upstream dummy signing keys, Firebase configuration, application IDs, Telegram API credentials or Telegram service endpoints. KorGram needs its own package identity, signing key, icon, Firebase project if used, and backend configuration.

## Migration stages

- [x] Pin upstream source as a Git submodule and enable recursive checkout in CI.\n- [ ] Integrate the upstream Android project and all required nested submodules into a reproducible build.
- [ ] Establish reproducible debug build in GitHub Actions.
- [ ] Rebrand package metadata and visual identity.
- [ ] Add KorGram networking module and account/session storage.
- [ ] Implement KorGram number + OTP onboarding.
- [ ] Replace chat list, history, send-message and live-update paths with KorGram API.
- [ ] Audit and remove Telegram API/MTProto from the KorGram runtime path.
- [ ] Publish complete corresponding source with every distributed APK.

The existing small Compose client remains a prototype until the upstream-based client builds and its KorGram service flows are verified.

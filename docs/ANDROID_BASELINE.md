# KorGram Android client baseline

## Selected upstream baseline

- Upstream: https://github.com/TelegramMessenger/Telegram-Android
- Pinned revision: `4a0740dc2a41e53bbb563eee9dafdcf3999bb8d7`
- Target upstream release: 13.4.6 (build 7421)
- License: GNU GPL version 2.0; see upstream `LICENSE`.

The exact upstream revision is pinned as a Git submodule at `android/telegram-upstream`. CI checks out the submodule recursively and verifies the pinned commit and GPL license. This does not yet mean the upstream app is rebranded, builds as KorGram, or is connected to KorGram services.

## License and redistribution

When distributing a KorGram binary derived from this source, the project must retain GPL-2.0 and applicable copyright notices, mark modified upstream files and identify changes, provide recipients access to complete corresponding source under GPL-2.0, and comply with bundled components' licenses. Do not use Telegram's product name or standard logo as KorGram branding.

## Technical boundary

The upstream Android client is designed around Telegram APIs and MTProto. KorGram must not ship as a Telegram-connected client. Telegram-specific networking and account flows must be replaced or isolated behind KorGram-owned interfaces:

1. KorGram number + bot-issued one-time code registration/login.
2. KorGram-owned account/profile endpoints.
3. KorGram-owned chats, messages, media transfer and update delivery.
4. KorGram-owned push and call signaling as server capabilities become available.

Telegram Bot API remains only the account-verification adapter; it is not the messenger transport.

## Build findings from the pinned source

The pinned source is a multi-module Gradle project, not a drop-in Android module. Its root build declares Android Gradle Plugin 9.5.2 and Kotlin Gradle Plugin 2.2.10. The app depends on the `:TMessagesProj` library; that library compiles native JNI targets and includes local WebRTC, Media3 and JLatexMath modules. The app module uses compile/target SDK 36 and NDK 27.2.12479018.

The upstream README documents Android Studio 2025.1.4, Android NDK 27.2.12479018 and Android SDK 36. A separate CI job for this project must use a compatible Gradle wrapper/toolchain and fetch every nested submodule. The existing KorGram prototype workflow deliberately continues to use its own Gradle 8.9 setup; do not silently mix the two build environments.

Do not reuse upstream dummy signing keys, Firebase configuration, application IDs, Telegram API credentials or Telegram service endpoints. KorGram needs its own package identity, signing key, icon, Firebase project if used, and backend configuration.

## Migration stages

- [x] Pin upstream source as a Git submodule and enable recursive checkout in CI.
- [x] Inspect upstream app/library module graph, Android/NDK requirements and plugin versions.
- [ ] Integrate the upstream Android project and all required nested submodules into a reproducible build.
- [ ] Establish reproducible debug build in GitHub Actions.
- [ ] Rebrand package metadata and visual identity.
- [ ] Add KorGram networking module and account/session storage.
- [ ] Implement KorGram number + OTP onboarding.
- [ ] Replace chat list, history, send-message and live-update paths with KorGram API.
- [ ] Audit and remove Telegram API/MTProto from the KorGram runtime path.
- [ ] Publish complete corresponding source with every distributed APK.

The existing small Compose client remains a prototype until the upstream-based client builds and its KorGram service flows are verified.

# KorGram Admin

This directory contains the first responsive web interface for the KorGram administration panel.

## Preview locally

Open `index.html` in a browser. The navigation works locally and the layout adapts to mobile screens.

## Current status

- Responsive dark icon sidebar and light dashboard layout.
- Russian-first interface with placeholders for language switching and administrator profile.
- Overview cards for users, online presence, bots, channels, groups, stickers, messages, and media.
- Navigation placeholders for users, security, bots, communities, media, and settings.
- No fake statistics: values remain unavailable until the server exposes real administrative metrics.

## Security and integration requirements

This is currently a UI prototype, not a protected administration system. Do not publish it as an open admin console or connect destructive actions yet.

Before deployment on the KorGram server, implement:
1. Separate administrator identities and role-based permissions (never reuse ordinary user sessions as admin credentials).
2. Secure admin login, short-lived sessions, logout/revocation, CSRF protection for cookie sessions, and rate limiting.
3. Audited administrative actions with actor, target, timestamp, and reason.
4. Read-only statistics endpoints first; add user moderation and other write operations only after permission checks and audit logging.
5. Serve the built panel over HTTPS from the KorGram host, behind the admin authentication middleware.

Telesrv is not a dependency of this panel. The panel is KorGram-owned and will be deployed only to infrastructure the KorGram owner controls.

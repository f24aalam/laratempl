# Changelog

## [0.1.3] - 2026-12-24

- Updated Laravel Go to v0.5.0 in the library and its bundled playground.
- Added `APP_LOCALE` and `APP_FALLBACK_LOCALE` to the playground's `.env.example` with English defaults.

## [0.1.2] - 2026-12-17

- Updated Laravel Go to v0.4.0 in the library and its bundled playground.

## [0.1.1] - 2026-12-15

- Added `RenderWithErrors` so validation failures can re-render a form fragment with HTTP 422 for HTMX without a redirect.

## [0.1.0] - 2026-12-13

- Added native Laravel package registration and buffered rendering of typed templ components.
- Exposed request context, CSRF fields, HTTP method spoofing, named route generation, and route matching in components.
- Added validation errors, sensitive-input filtering, old form values, typed session reads, and flash messages.
- Integrated Laravel authentication status, typed current-user access, and policy checks with server-side authorization in the playground.
- Added native Vite tags, versioned and public asset URL helpers, and CSP nonce access.
- Added pinned templ installation, generation, formatting, and watch commands, plus `make:component`, `make:layout`, and `make:view` with nested paths and overwrite protection.
- Upgraded Laravel Go from v0.2.0 to v0.3.0 and templ from v0.3.960 to v0.3.1118. Go stays at 1.27.5.
- Adopted Laravel's native HTTP 403 CSRF mismatch response and `X-CSRF-Error: token-mismatch` header in place of HTTP 419. Application user models now implement Laravel's `auth.Authenticatable`.
- Added a concise quick start, detailed Markdown guides, and contribution instructions.
- Moved the templ compiler to Go's native tool dependencies and retained the Laravel command wrappers.
- Patched indirect Go networking dependencies for GO-2026-7051 and GO-2026-7052.
- Laravel CLI wrappers require a buildable application. Use `go tool templ generate` for bootstrap generation. The integrated `--serve` workflow is Unix-only.

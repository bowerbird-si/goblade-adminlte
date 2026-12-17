# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-adminlte v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Embedded AdminLTE 4 page, navbar, sidebar, card and auth views for GoBlade.
- Request-local navigation with keyed edits, authorization, active URL matching, search forms, badges and bounded submenus.
- Core asset and plugin manifests with RTL, local/CDN resolution and SRI metadata.
- Standalone Blade registration and a Laravel for Go adapter.
- Conformance replay for all 30 PHP fixtures from Laravel-AdminLTE 4.1.0.

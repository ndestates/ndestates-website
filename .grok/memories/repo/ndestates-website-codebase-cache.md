# ND Estates Website — Repo Memory [2026-06-17]

**What:** Go 1.26 marketing site — Jersey property listings, team, services, articles, lead forms, XML feeds.
**Stack:** Piko SSR + Politepages CMS + SQLite. Not Laravel.

## Quick commands

- Dev: `air` → `./bin/main dev-i`
- Test: `go test ./...`
- Docker: copy `../politepages-piko`, build per `README.md`

## Architecture (one paragraph)

`cmd/main/main.go` boots Piko with Politepages gRPC, Mandrill, Turnstile, Mailchimp. Pages in `pages/*.pk` call `database.Get*WithContext` (CMS-first, dummy fallback). Forms via `actions/email/*`. Feeds at `/feeds/placesfile.xml` and `/feeds/ndefeed.xml`. `dist/` is generated — never hand-edit.

## Top risks

1. `POLITEPAGES_DEV_MODE=true` forced in main — override in prod
2. Hardcoded dev CMS creds when env empty
3. Register/alert forms not wired to backend
4. Integration errors silent to users

## Key paths

`cmd/main/main.go`, `internal/piko.go`, `internal/database/`, `internal/content/`, `actions/email/`, `internal/feed/`, `pages/`, `dist/`

## Full cache

`docs/codebase/*` — start with README.md + CONCERNS.md
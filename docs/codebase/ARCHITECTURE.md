# ND Estates Website — Architecture (stub)

> Stub until `/read-codebase` full scan. Update after onboarding.

## Stack

- **Language:** Go (module `nd-estates-website`)
- **Framework:** Piko / Politepages (`piko.sh/piko`, `politepixels/politepages-piko`)
- **Database:** SQLite via Piko WDK (`db_engine_sqlite`, orchestrator schema)
- **Runtime:** Air live reload locally; Docker image for GCP Artifact Registry deploy

## Layout

| Area | Path | Role |
|------|------|------|
| Entry | `cmd/main/main.go` | HTTP server, routing, Piko provider wiring |
| Domain | `internal/` | Content, DB, feeds, Mailchimp, env, symbols |
| Views | `pages/`, `components/`, `partials/` | Politepages templates |
| Static | `dist/` | Compiled/bundled assets |
| Actions | `actions/` | Server actions / handlers |

## Integrations

- Mailchimp member upsert (`internal/mailchimp/`)
- Property feed pipeline (`internal/feed/`)
- Turnstile captcha provider (Piko WDK)
- GCP Docker publish (see root `README.md`)

## Deploy notes

Docker build copies `politepages-piko` sibling during image build; not checked into this repo.
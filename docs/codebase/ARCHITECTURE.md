# Architecture [UPDATED 2026-06-17]

## Purpose

Public marketing website for **ND Estates** (Jersey property sales, lettings, management). Serves CMS-backed listings, team, services, articles, lead-capture forms, and XML property feeds. Built on **Go + Piko SSR + Politepages CMS**.

## Request flow

```mermaid
flowchart LR
  Browser --> PikoRouter
  PikoRouter --> PagePK["pages/*.pk Render()"]
  PagePK --> Database["database.Get*WithContext"]
  Database --> CMS["content.RuntimeProvider gRPC"]
  Database --> Dummy["dummy_*.go fallback"]
  PagePK --> Partials["partials/*.pk"]
  FormPOST --> Actions["actions/email/*"]
  Actions --> Mandrill
  Actions --> Mailchimp
  Actions --> Turnstile
  FeedGET["/feeds/*.xml"] --> Feed["internal/feed/*"]
  Feed --> Database
```

## Bootstrap (`cmd/main/main.go`)

1. Optional `STATIC_MODE` → dummy data only
2. Run mode from argv: `dev` | `dev-i` | `prod`
3. Dev modes: pprof on `localhost:6060`
4. Sync CMS blueprints (`syncBlueprintsToPolitepages`)
5. Open SQLite: `.piko/metadata.db` (registry), `.piko/task_store.db` (orchestrator)
6. Wire providers: monitoring, CSP, toasts, GTM, Mandrill, Turnstile, Mailchimp
7. `internal.NewServer` + interpreter symbols
8. Register feed routes on SSR router
9. `ssr.Run(command)`

## Data layer

- **CMS-first:** `internal/content/service.go` fetches via Politepages gRPC
- **Facade:** `internal/database/database.go` — tries CMS, falls back to `dummy_*.go`
- **DTOs:** `internal/dto/*` register Politepages blueprints at `init()`
- **Projections:** `internal/content/projections.go` — lightweight card fields

## Form pipeline

| Action | Page | Outcome |
|--------|------|---------|
| `email.Contact` | `pages/contact.pk` | Mandrill internal email + Mailchimp tags |
| `email.Booking` | `pages/book-a-viewing.pk` | Same pattern |
| `email.Valuation` | `pages/services/*.pk` | Same pattern |

Handlers: `actions/email/*.go` → templates `emails/*.pk`.

## Build pipeline

1. `cmd/generator` → `dist/` (pages, actions, assets manifest)
2. `go build cmd/main` → binary
3. Docker: piko-cli + generator + prod binary (`Dockerfile`)

## Shared config

`internal/piko.go` — Sonic JSON, mem limit, imaging, trusted proxies, theme/fonts, image profiles. Prod adds forced HTTPS.

## Related docs

- `STACK.md` — dependencies
- `STRUCTURE.md` — directory map
- `INTEGRATIONS.md` — external services
- `CONCERNS.md` — open risks
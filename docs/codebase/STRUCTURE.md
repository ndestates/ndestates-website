# Structure [UPDATED 2026-06-17]

## Top-level layout

| Path | Role |
|------|------|
| `cmd/main/main.go` | HTTP server entry, provider wiring, feed routes |
| `cmd/generator/main.go` | Build-time manifest/assets/SQL codegen |
| `internal/` | Domain logic, CMS client, DB facade, feeds, env |
| `pages/` | Route templates (`.pk`) with embedded Go `Render()` |
| `partials/` | Layout, cards, forms, sections |
| `components/` | Toast UI (`.pkc`) |
| `actions/` | Form handlers (contact, booking, valuation) |
| `emails/` | Mandrill transactional templates |
| `dist/` | **Generated** — pages, actions registry (do not hand-edit) |
| `lib/` | Static assets (icons, images, CSS) |
| `.piko/` | SQLite metadata + task store (runtime) |
| `.grok/`, `.github/`, `.claude/` | Orchestrator skills, chains, manifest |
| `chains/`, `scripts/` | Chain registry, sync/audit tooling |

## `internal/` packages

| Package | Files | Purpose |
|---------|-------|---------|
| `content` | `service.go`, `projections.go` | Politepages gRPC fetch; static/dummy fallback |
| `database` | `database.go`, `dummy_*.go` | CMS-first data access; dummy when offline |
| `dto` | `property.go`, `article.go`, `team.go`, etc. | CMS blueprints (`pp.MustRegister` in `init`) |
| `feed` | `ndefeed.go`, `placesfile.go` | XML syndication feeds |
| `mailchimp` | `client.go`, `member.go` | Marketing API upsert + tags |
| `env` | `env.go` | `go-envconfig` singleton (Mandrill, team emails) |
| `domain` | `format.go` | Parish/status display maps |
| `filters` | `property_filters.go` | Query-param filters + sync.Pool |
| `pagination` | `paginator.go` | Client-side property pagination |
| `seo` | `metadata.go` | Title, canonical, OG helpers |
| `symbols` | `provider.go` | Piko interpreter symbol map (scaffold) |
| root | `piko.go` | `NewServer`, shared Piko options |

## Route patterns (`pages/`)

| Pattern | Example |
|---------|---------|
| Index | `pages/index.pk` → `/` |
| Static | `pages/contact.pk`, `pages/about-us.pk` |
| Listings | `pages/properties/for-sale.pk`, `for-rent.pk` |
| Dynamic slug | `pages/properties/{slug}.pk` |
| Landing alias | `pages/services/l-sales.pk` |
| CMS dynamic | `pages/services/{slug}.pk`, `pages/team/{slug}.pk` |
| Errors | `pages/!404.pk`, `pages/!500.pk` |

## Custom HTTP routes (not `.pk`)

- `/feeds/placesfile.xml` — `internal/feed/placesfile.go` via `cmd/main/main.go:223-255`
- `/feeds/ndefeed.xml` — `internal/feed/ndefeed.go`

## CMS collections (blueprints)

Registered in `internal/dto/` `init()`: `properties`, `articles`, `team-members`, `services`, `site-text`, `school-catchments`.
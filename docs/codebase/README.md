# ND Estates Website — Codebase Cache Index

**Last full scan:** 2026-06-17 (`docs/codebase/.codebase-scan.txt`)

**Project purpose:** Go marketing site for ND Estates (Jersey property). Piko/Politepages SSR, CMS-backed listings, Mailchimp/Mandrill forms, XML feeds. Docker → GCP Artifact Registry.

## Cache files

| File | Contents |
|------|----------|
| `README.md` | This index |
| `ARCHITECTURE.md` | Request flow, bootstrap, data layer |
| `STACK.md` | Go/Piko/CMS dependencies |
| `STRUCTURE.md` | Directory and route map |
| `CONVENTIONS.md` | Templates, data access, build rules |
| `INTEGRATIONS.md` | CMS, Mailchimp, Turnstile, feeds, GTM |
| `TESTING.md` | `go test ./...` coverage gaps |
| `CONCERNS.md` | Numbered risks |
| `.codebase-scan.txt` | Freshness marker |

## How to use

1. Read `.github/project-manifest.yaml` + this README + latest `TODO/TODO-*.md`
2. Load ≤2 additional `docs/codebase/*` per session (`token_policy.max_cache_files_default`)
3. Cite cache paths; avoid full source reads until direction confirmed
4. `/cache-efficient` for lean sessions; `/chain session-start` for daily work

## Key entry points

| Task | Path |
|------|------|
| Server bootstrap | `cmd/main/main.go` |
| Piko config | `internal/piko.go` |
| CMS fetch | `internal/content/service.go` |
| Data facade | `internal/database/database.go` |
| Form handlers | `actions/email/*.go` |
| Feeds | `internal/feed/`, routes in `cmd/main/main.go:223-255` |
| Local dev | `air` (`.air.toml`) |
| Deploy | `Dockerfile`, `README.md` |

## Follow-up prompts

- "Per CONCERNS §1, what env vars must prod override?"
- "Show the contact form data flow from `pages/contact.pk` to Mailchimp"
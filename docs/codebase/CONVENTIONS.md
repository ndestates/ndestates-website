# Conventions [UPDATED 2026-06-17]

## Template authoring

- **`.pk` files** — HTML + scoped CSS + `<script type="application/x-go">` with `Render()` returning `piko.Metadata` for SEO.
- **Partials** — `<piko:partial src="...">` for composition (`partials/`).
- **Components** — `.pkc` for reusable UI (`components/pp-toast-manager.pkc`).
- **Landing aliases** — `l-` prefix for stable service routes (`pages/services/l-sales.pk`).

## Data access

- Always use `database.Get*WithContext(ctx)` — CMS first, dummy fallback (`internal/database/database.go`).
- `STATIC_MODE=true` or global static flag forces dummy data (`internal/content/service.go`).
- CMS projections for list cards (`internal/content/projections.go`).

## Build / codegen

- **Never edit `dist/`** — produced by `cmd/generator` (`Dockerfile:38-40`).
- Blank import `_ "nd-estates-website/dist"` registers generated routes (`cmd/main/main.go:9`).
- Blank import `_ "nd-estates-website/internal/dto"` registers blueprints (`cmd/main/main.go:40`).
- Actions registered in `dist/actions/registry.go` from `actions/email/*.go`.

## Run modes

| Arg | Mode | Notes |
|-----|------|-------|
| `dev` | Default dev | pprof on `:6060` |
| `dev-i` | Interpreted dev | Air uses this (`.air.toml:11`) |
| `prod` | Production | `WithForceHTTPS(true)` (`internal/piko.go:68-69`) |

## Local commands

- Dev: `air` (manifest `runtime.start_command`)
- Test: `go test ./...`
- Build: `go build ./cmd/main/main.go`
- Docker: copy sibling `politepages-piko`, build image (`README.md`)

## Jersey domain

Parishes, listing types, qualifications in `internal/dto/property.go` and `internal/domain/format.go`.

## Orchestrator template

This repo carries `.grok/skills/` from ndestates/orchestrator. Skills mentioning DDEV/Laravel apply to **other** repos, not this Go site. Follow `.github/project-manifest.yaml` for this project's runtime.
# Stack [UPDATED 2026-06-17]

| Layer | Technology | Evidence |
|-------|------------|----------|
| Language | Go 1.26 | `go.mod:3` |
| SSR framework | Piko (`piko.sh/piko` v0.0.0-alpha.22) | `go.mod:8` |
| CMS | Politepages (`github.com/politepixels/politepages-piko`) | `go.mod:6`, `internal/content/service.go` |
| Templates | `.pk` pages, `.pkc` components | `pages/`, `components/` |
| Database | SQLite (registry + orchestrator) | `cmd/main/main.go:80-88`, `go.mod:10-11` |
| JSON | Sonic | `go.mod:15` |
| Markdown | Goldmark | `go.mod:17` |
| Images | imaging provider | `go.mod:17`, `internal/piko.go` |
| Email (staff) | Mandrill / Mailchimp Transactional | `cmd/main/main.go:169-191` |
| Email (audience) | Mailchimp Marketing API | `internal/mailchimp/` |
| Captcha | Cloudflare Turnstile | `cmd/main/main.go:193-211` |
| Analytics | Google Tag Manager `GTM-PCRXLD` | `cmd/main/main.go:163-166` |
| Monitoring | OTEL + gRPC transport + watchdog | `cmd/main/main.go:97-112` |
| Local dev | Air live reload | `.air.toml` |
| Container | Docker multi-stage → GCP Artifact Registry | `Dockerfile`, `README.md` |

**Not Laravel.** Orchestrator skills referencing DDEV/Laravel/Filament are template carry-over; this repo runs Go natively (`air`, `go test ./...`).
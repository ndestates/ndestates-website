# ND Estates Website — Codebase Cache Index

**Last full scan:** not yet run. Use `/read-codebase` when onboarding or after major changes.

**Project purpose:** Go marketing site for ND Estates built on Piko/Politepages. Serves property pages, feeds, Mailchimp integration, and static assets via Docker/GCP.

**Cache structure (this dir):**
- `README.md` (this file) — spine index
- `ARCHITECTURE.md` — high-level layout (stub until full scan)

**How to use this cache:**
- Start with `.claude/project-manifest.yaml` + this README + latest `TODO/TODO-*.md`
- Load ≤2 additional `docs/codebase/*` files per session (`token_policy.max_cache_files_default`)
- Cite cache paths; avoid full source reads until direction is confirmed
- For deep work: `/load-project-cache-first` → `/cache-efficient` → expand only as needed

**Key paths (pre-scan):**
- Entry: `cmd/main/main.go`
- Internal: `internal/` (content, database, feed, mailchimp, env)
- UI: `pages/`, `components/`, `partials/`
- Build: `Dockerfile`, `.air.toml`, `go.mod`

**Next steps:**
- Run `/read-codebase` to populate STRUCTURE.md, CONCERNS.md, STACK.md
- Add `docs/codebase/.codebase-scan.txt` freshness marker after first scan
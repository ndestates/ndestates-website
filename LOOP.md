# Loop Registry

**Cache is king.** Every loop loads manifest + cache before any source scan, `gh` deep-dive, or sub-agent spawn. See `loop-budget.md` and `/cache-efficient`.

Promotion pipeline: `feature/*` → `develop` → `master` (production).

## Active loops

| Loop | Cadence | Level | Maker | Verifier | Cache files (required) |
|------|---------|-------|-------|----------|----------------------|
| [daily-triage](patterns/daily-triage.md) | Weekdays 09:00 UTC | **L1** report-only | `loop-triage` | `loop-verifier` | `README.md`, `CONCERNS.md`, `TODO`, `STATE.md` |
| branch-promotion-watch | On push `feature/**`, `develop` | L1 | `github-expert` | human | `CONVENTIONS.md`, `STATE.md` |

## Levels

| Level | Behaviour | Auto-fix |
|-------|-----------|----------|
| **L1** | Cache synthesis → report in `reports/loops/` + `STATE.md` | No |
| **L2** | Assisted fixes in worktree; PR draft | Only allowlisted paths |
| **L3** | Unattended merge gates | Not enabled in this template |

## Invocation

| Tool | Command |
|------|---------|
| Grok | `/loop 1d Run loop-triage per patterns/daily-triage.md. Cache-first. L1 only.` |
| Claude Code | `/loop-triage` then `/loop-verifier` on the report artifact |
| GitHub Actions | `.github/workflows/loop-daily-triage.yml` (host snapshot + readiness) |

## Adding a loop

1. Add pattern under `patterns/` and entry in `patterns/registry.yaml`.
2. Register here with required cache files and token tier.
3. Run `bash scripts/loop-audit.sh` — target score ≥ 80 before enabling schedule.
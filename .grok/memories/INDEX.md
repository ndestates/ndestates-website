# Memory index (read this first — do not load all memories)

**Orchestrator template** (`ndestates/orchestrator`): manifest-first, cache-first prompt/agent system. Grok source in `.grok/`; synced to `.github/` (Copilot) and `.claude/` (Claude Code). Loops + chains for token-efficient composition.

**Goal:** Pick ≤3 files below. Pair with `docs/codebase/README.md` + latest `TODO/*.md`.

## Always (tier 1)

| File | When |
|------|------|
| `docs/codebase/README.md` | Every session (refreshed 2026-06-16) |
| `docs/codebase/.codebase-scan.txt` | Freshness / last scan |
| `docs/codebase/CONCERNS.md` | Open risks (numbered) |
| Latest `TODO/*_TODO.md` | Current scope (`2026-06-16_TODO.md`) |
| `repo/orchestrator-template-cache.md` | Template architecture, commands, branch flow |

## Grok topic files (tier 2)

| File | Load if task involves… |
|------|------------------------|
| `2026-06-05-grok-caching-setup.md` | Initial .grok setup history |
| `CHAIN.md` / `chains/registry.yaml` | Skill chaining, `/chain` |
| `LOOP.md` / `STATE.md` | Loop triage, L1 reports |
| Skills: `chain`, `loop-triage`, `cache-efficient`, `script-not-shell` | On-demand composition, lean mode, or shell/script discipline |

## Repo memories (`repo/`)

| File | Load if task involves… |
|------|------------------------|
| `orchestrator-template-cache.md` | General template work, standup, sync, workflows |
| `ndestates-io-codebase-cache.md` | [Legacy] Only when forked skills target ndestates-io app repos |

## Session memories (`session/`)

| File | Load if task involves… |
|------|------------------------|
| `2026-06-05-initial-grok-setup.md` | Historical setup context |

## How memories are updated

- `/read-codebase`: refresh `docs/codebase/*` + `repo/orchestrator-template-cache.md` + INDEX
- `/chain loop-daily`: triage updates `STATE.md` (not full memory rescan)
- Sync script after skill edits: `python3 scripts/sync_grok_to_github_claude.py`

## Rules

- Cite exact cache/memory path + section.
- ≤3 tier-2 files per turn.
- Refresh when `.codebase-scan.txt` exceeds `cache_stale_days` (14).
- Follow `.github/copilot-instructions.md`.
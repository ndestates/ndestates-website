# Chain Registry

**Cache is king.** Chains load shared cache **once** at the start, then pass minimal handoffs between steps — never reload full cache per step unless a step explicitly requires new files.

Machine-readable catalog (skills + chains): [`chains/registry.yaml`](chains/registry.yaml)

## Purpose

`/chain` discovers which skills and prompts work together for a task, runs them in order, and keeps token use lean via shared context and the handoff schema in `chain_policy` (manifest).

**Chains are optional.** When intent is ambiguous or the user prefers not to chain, the agent offers a menu with a **No chain** option and runs a single skill or direct task instead.

## Active chains

| Chain | Steps | Token tier | Use when |
|-------|-------|------------|----------|
| [session-start](chains/registry.yaml) | load-cache → standup → token meter → cache-efficient | low | Default dev session |
| [token-monitor](chains/registry.yaml) | token-usage-meter (sync + report) | low | Token usage and context warnings |
| [loop-daily](chains/registry.yaml) | loop-triage → loop-verifier | low | Scheduled / manual L1 triage |
| [delivery](chains/registry.yaml) | branch-context → git-workflow → test-safety → tests | medium | Commit, push, PR |
| [promote-master](chains/registry.yaml) | branch-context → git gates → github PR sync → git promote | medium | Merge develop into master |
| [migration-safe](chains/registry.yaml) | model-schema-check → schema-audit → test-safety → mysql | medium | Migrations / schema work |
| [security-review](chains/registry.yaml) | security-audit → test-safety | medium | Auth, permissions, secrets |
| [cyber-essentials-review](chains/registry.yaml) | cyber-security-essentials → security-audit | medium | UK NCSC Cyber Essentials code/config |
| [cyber-essentials-hunt](chains/registry.yaml) | load-cache → CE → bug-hunt → security | high | CE compliance + defect hunt |
| [cyber-essentials-pre-deploy](chains/registry.yaml) | drift → CE → pre-deploy hunt → security → test-safety | high | CE readiness before release |
| [cyber-essentials-maturity](chains/registry.yaml) | CE → ai-maturity → security | medium | CE + engineering SDLC posture |
| [deploy-check](chains/registry.yaml) | drift-guardian → DO deploy → eval | high | Production deploy |
| [ses-email-setup](chains/registry.yaml) | route53-dns → amazon-ses | medium | Email DNS + SES |
| [complex-task](chains/registry.yaml) | load-cache → orchestrator | high | Multi-domain features |
| [repo-health](chains/registry.yaml) | github-expert → git-workflow → drift-guardian | medium | Repo/branch health, pull all branches |
| [eod-shutdown](chains/registry.yaml) | todo → readme → token meter → ddev-cleanup | low | End of day: close TODO, README, token report, repo status |
| [documentation-full](chains/registry.yaml) | load-cache → read-codebase → readme-specialist → documentation-specialist | high | Full project documentation + optional cache rebuild |
| [documentation-refresh](chains/registry.yaml) | load-cache → readme-specialist → documentation-specialist | medium | Update docs from current cache (no full scan) |
| [template-deploy](chains/registry.yaml) | load-cache → orchestrator-deploy | medium | Deploy .grok + root chains to target project |
| [loop-engineering-audit](chains/registry.yaml) | load-cache → loop-engineering | low | Loop maturity and readiness |
| [pre-flight](chains/registry.yaml) | branch-context → drift-guardian → test-safety | medium | Before starting feature work |
| [laravel-feature](chains/registry.yaml) | load-cache → branch → laravel-expert → tests | medium | Laravel/Filament implementation |
| [filament-review](chains/registry.yaml) | load-cache → filament-panel-review → security | medium | Filament panel audit |
| [paypal-setup](chains/registry.yaml) | drift-guardian → paypal-billing | medium | PayPal billing integration |
| [prod-db-ops](chains/registry.yaml) | drift-guardian → prod-db-maintenance → eval | high | Production DB maintenance |
| [cache-rebuild](chains/registry.yaml) | load-cache → read-codebase | high | Full cache refresh |
| [ai-maturity](chains/registry.yaml) | load-cache → ai-engineering-maturity | low | AI engineering maturity assessment |
| [web-design](chains/registry.yaml) | load-cache → web-build-design → readme | medium | Marketing/landing pages |
| [beta-ready](chains/registry.yaml) | load-cache → beta-checklist → drift-guardian | medium | Pre-beta readiness |
| [bug-hunt](chains/registry.yaml) | load-cache → bug-hunter-agent (scan) | medium | Find bugs — report only |
| [bug-hunt-fix](chains/registry.yaml) | load-cache → bug-hunter (fix) → test-safety → tests | high | Hunt + safe fixes + verify |
| [bug-hunt-deep](chains/registry.yaml) | deep hunt → security → schema → test-safety → tests | high | Full defect pass (report) |
| [bug-hunt-fix-deep](chains/registry.yaml) | deep fix → security → test-safety → tests → schema | high | Fix + security + mandatory tests |
| [bug-hunt-pre-deploy](chains/registry.yaml) | drift → hunt → security → test-safety → schema | high | Pre-release report |
| [bug-hunt-pre-deploy-fix](chains/registry.yaml) | drift → hunt fix → security → test-safety → tests | high | Pre-release with safe fixes |

**Fix policy:** auto-fix low/medium isolated issues; critical/high and auth/payment/crypto are suggest-only unless you approve in args. **Rollback required** before fixes (`reports/bugs/backups/`); critical **security** fixes are exempt and kept on rollback.

**Skill catalog:** `chains/registry.yaml` also lists every skill (`skills:` section). `.grok/skills/` holds skill *content* only.

## Custom chains

When a user runs a **logical** multi-skill sequence not yet in the registry, `/chain` may **register** it after a successful run (Phase 5 in the chain skill):

1. Qualifies: logical order, resolvable invokes, reusable intent, within token budget, not duplicate.
2. Adds entry to `chains/registry.yaml` + row here.
3. Runs `bash scripts/chain-audit.sh`.

User can decline registration; one-off work stays with `/orchestrator`.

## Invocation

| Tool | Command |
|------|---------|
| Grok | `/chain session-start` or `/chain migrate users table safely` |
| Claude Code | `/chain` with intent or chain id |
| GitHub Copilot | `chain` skill (`.github/skills/chain/SKILL.md`) |

## Opt-out (user choice)

| Situation | Behaviour |
|-----------|-----------|
| User says "no chain", "skip chain", "just run X" | Run single skill or direct task — no multi-step chain |
| Ambiguous intent or `/chain` with no args | Show top 2 chains **plus** "No chain" — wait for reply |
| Low-confidence match | Confirm: `Run chain <id>? yes / no / other skill` |

## Handoff rules (token-efficient)

1. **One cache load** per chain — cite files once in the chain header.
2. **≤80 tokens** per step handoff (bullets or compact JSON).
3. **No source reads** until a step in the chain requires them.
4. **Skip optional steps** when `when` conditions are false (e.g. `code_changed: false`).
5. End with **Chain summary**: steps run, skipped, cache cited, next action.

## Adding a chain

**Manual:** edit `chains/registry.yaml` + this table + `chain-audit.sh`.

**Automatic:** `/chain` Phase 5 after a successful custom run (see Custom chains above).

Always: `bash scripts/chain-audit.sh` then `python3 scripts/sync_grok_to_github_claude.py` if skills changed.

## Related

- Loops (scheduled autonomy): `LOOP.md`, `/loop-engineering`
- Single-step cache mode: `/cache-efficient`
- Ad-hoc multi-agent plans: `/orchestrator`
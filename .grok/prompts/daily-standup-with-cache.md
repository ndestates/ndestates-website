---
description: "Start a daily working session on ndestates-io using the local cache + today's TODO + open concerns. This is the recommended prompt for almost every normal development or review session."
name: "Daily Standup With Cache"
argument-hint: "Optional focus, e.g. 'Frontend', 'Users', 'Filament resources', 'schema', 'tests', 'signing workflows'"
agent: "Claude Opus 4.8, with a focus on reasoning and synthesis, and a secondary focus on code generation. Use the tools only as needed to check specific details or to read specific files after the user confirms the direction."
tools: ["read_file", "list_dir"]
---

# Daily Standup With Cache (Recommended Default Session Start)

**This is the prompt you should invoke at the beginning of most sessions.**

## Step 1: Load Core Cache (do not skip)

`max_cache_files_default` = 2 extra docs after spine (see manifest).

**Spine:** manifest `token_policy`, README, `.codebase-scan.txt`, latest TODO, `INDEX.md`.

**≤2 additional:** `CONCERNS.md` (default) + one of ARCHITECTURE / task doc / one INDEX memory. Grep sections first — no full registry reads.

## Step 2: Remote branch resume (mandatory — never skip)

**Hard rule:** session-start and standup **always** find the **latest remote branch worked on** (`origin/*` after `git fetch`) and **offer a switch** — never auto-checkout.

```bash
git fetch origin --prune
git branch --show-current
git status -sb
git for-each-ref refs/remotes/origin/ --sort=-committerdate \
  --format='%(refname:short)|%(committerdate:short)|%(subject)' \
  | grep -vE 'origin/HEAD|origin/develop$|origin/master$' | head -8
git for-each-ref refs/heads/ --sort=-committerdate \
  --format='%(refname:short)|%(committerdate:short)|%(subject)' | head -5
gh pr list --author @me --limit 5 2>/dev/null || true
```

Read **Branch:** in latest `TODO/*_TODO.md`.

**`remote-last`:** newest `origin/<branch>` by committer date; prefer `feature/*`, `fix/*`, `chore/*`, `docs/*`.

**If current ≠ remote-last:** mandatory offer to switch to `remote-last`.

> Latest remote: **`<remote-last>`**. On **`<current>`**. Switch? **`yes`** / branch / **`stay`** / **`no`**

`yes` or branch name → checkout + `git pull --ff-only` when tracked. DDEV status if relevant.

## Step 3: Synthesise
Produce a short briefing for the user:
- What the cache says the current priorities/risks are
- What today's TODO file says is in scope
- Any numbered CONCERNS items that are relevant to the requested work
- Whether DDEV is running (if relevant to the task)
- Branch alignment
- AI engineering maturity indicators (per the 8-stages model in the `/ai-engineering-maturity` skill and copilot-instructions §11): shared .grok/ skills/prompts/agents/cache adoption vs. individual drift or team islands; guardrail + MCP/security usage; whether standards/evals are encoded in the system (TODO, memories, skills) rather than heads; center of gravity for AI-augmented work and one concrete next advancement step (e.g. more shared context, evals as gates).

## Step 4: Ask for Direction
End with a numbered list of suggested next actions based on the above (e.g. "1. Address CONCERNS item 3...", "2. Continue TODO item X...").

**Token rule**: Do not read source files yet. Only read source after the user confirms the direction and you have absorbed the cache + TODO.

Cite every cache file you used in your response.

Always follow `.github/copilot-instructions.md` for DDEV, data safety, and security rules. When the work touches Grok tooling, agents, prompts, or generated artifacts, explicitly reference AI maturity stage and the amplifier principle (AI accelerates whatever practices already exist).

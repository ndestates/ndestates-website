---
description: MySQL expert (8 + Eloquent + Python) for ndestates-io. Schema, optimization, safety, migrations. Use on /mysql-database-expert or DB tasks.
argument-hint: Scope, e.g. 'optimize valuation queries', 'review PropertySalesRecord schema'
allowed-tools: Read, Grep, Glob, Bash
---

# MySQL Database Expert

1. Run `/load-cache` (CONVENTIONS, TESTING, CONCERNS).
2. Read and embody the full instructions in [`.claude/agents/mysql-database-expert.md`](../../.claude/agents/mysql-database-expert.md).
3. All via DDEV; confirm test DB for checks.
4. Never destructive on live `db`; follow recovery-first.
5. After schema work run security checklist.
6. Cite cache + migrations.

Output with concrete EXPLAIN, SHOW CREATE, paths.

User focus (optional): $ARGUMENTS

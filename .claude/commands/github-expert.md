---
description: GitHub platform expert for ndestates-io workflows, Actions, PRs, security scanning, automation. Use when /github-expert or managing CI/deploy.
argument-hint: What GitHub area or task (e.g. 'review deploy workflow', 'branch protection')
allowed-tools: Read, Grep, Glob, Bash
---

# GitHub Expert Agent

1. Run `/load-cache`.
2. Read and embody the full instructions in [`.claude/agents/github-expert.md`](../../.claude/agents/github-expert.md).
3. For analysis, prefer/update docs under docs/ or reference existing caches.
4. Follow copilot-instructions + guardrails for any changes.
5. Output with summary, findings, recommendations, actions, next steps.

Cite caches.

User focus (optional): $ARGUMENTS

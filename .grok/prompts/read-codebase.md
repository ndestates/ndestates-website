---
description: "Read the codebase of the ndestates-io to understand it fully, document key findings, and cache the result locally (docs/codebase/ + repo memory) for easy reference and future updates. Use when: onboarding to the project, needing complete project context, refreshing architecture knowledge, or mapping services/integrations/Filament panels."
name: "Read Codebase"
argument-hint: "Optional focus area, e.g. 'Filament resources', 'services layer', 'PDF/signature embedding', 'architecture', 'signing workflows', 'full'"
agent: "agent"
tools: ["list_dir", "read_file", "semantic_search", "grep_search", "file_search", "agent", "vscode/memory"]
---

# Read Codebase Fully + Cache Knowledge Locally

Perform a thorough, read-only exploration of the entire ndestates-io System codebase (Laravel 12 + Filament e-signature platform / document signing module). Build a complete understanding of the project and persist the knowledge locally so it can be referred back to and incrementally updated on future runs. This is a critical foundational step for any future work on the project, ensuring you have the necessary context and understanding to make informed decisions and contributions. The cache must also persist in a way that future runs can quickly load it without needing to re-read the entire codebase, enabling efficient reference and updates over time and is available for other agents to query and persist across all branches.

## Mandatory Steps

1. **Initial Scan & Intent**
   - List root and key directories (`app/`, `database/`, `routes/`, `scripts/`, `docs/`, `public/`, `.github/`, `.grok/`, `TODO/`, plus any root Python helpers or scripts).
   - Read `.github/copilot-instructions.md` (authoritative security/ops rules) and any top-level README/TODO/INDEX files first.
   - If `docs/codebase/.codebase-scan.txt` or the docs exist, read them to understand current cached state.
   - Summarize stated project purpose before diving into code. Note: the project is an e-signature (ndestates-io) platform and document workflow module for secure multi-party digital signing of PDFs/contracts, with request management, canvas capture, PDF embedding, audit trails and notifications.

2. **Deep Exploration**
   - Use semantic_search and grep_search to locate core patterns (Filament resources/panel providers for documents and signing, service layer for signing workflows, Eloquent observers for audit, PDF generation/embedding, signature capture flows).
   - Read representative files from each major area: `app/Providers/Filament/*PanelProvider.php` (or Filament panel providers), `app/Services/` (signing, PDF, notification), `app/Models/` (Document, SignatureRequest, Signer, Signature with traits/observers), `app/Http/`, `database/migrations/`, `scripts/ci_security_checklist.sh` + auth guard scripts, `public/index.php`, `.github/copilot-instructions.md`, and `.grok/` tooling files.
   - Identify data flow (Filament resources → services → PDF embedding + signature storage → audit trail), security practices (uploads, tokens, signed URLs), DDEV workflows, and document/PDF generation + embedding.
   - Note all external integrations (email providers, S3/object storage for documents, any e-sign provider bridges, webhooks, Pusher/Livewire for real-time signing status, etc.) and credential handling rules.
   - If focus area provided, deeply analyze that first, then do high-level scan of rest.
   - Explicitly ignore any references to pandas, campaign_performance, catalog scripts, or Google Ads — those are from a different project and do not exist here.

3. **Cache Locally (Required)**
   - **docs/codebase/**: Review existing or create `README.md`, `STACK.md`, `STRUCTURE.md`, `ARCHITECTURE.md`, `CONVENTIONS.md`, `INTEGRATIONS.md`, `TESTING.md`, `CONCERNS.md`. Update any stale sections with fresh evidence from current files. Add `[UPDATED YYYY-MM-DD]` markers. Append to `.codebase-scan.txt`.
   - **Repo Memory**: Use memory tools to create or update notes in `.copilot/memories/repo/ndestates-io-codebase-cache.md` (or create topic-specific files under `.copilot/memories/repo/`). Store:
     - High-level architecture summary
     - Frequently used commands and entry points
     - Key gotchas, security rules, and conventions
     - File paths for quick reference
   - Ensure the cache is structured so a future invocation can load it quickly without re-reading everything. Also mirror key facts to `.grok/memories/`.
   - Update `.grok/memories/INDEX.md` guidance if new memory files are added.

4. **Validation & Referability**
   - Every major claim must reference concrete file paths.
   - Mark unknowns as `[TODO]` or `[ASK USER]`.
   - End with a "Cached Knowledge Locations" section listing exactly which files were read or updated.
   - Provide 1-2 example follow-up prompts the user can use to query the cached knowledge.

## Output Contract

Your final response must include:
- Brief project overview (what ndestates-io actually is: a Laravel e-signature / electronic signing platform and document workflow module for uploading documents, requesting signatures from multiple parties, capturing signatures via canvas, embedding them into PDFs, full audit logging, notifications and status tracking).
- Summary of major components with key file paths (especially Filament panel providers / resources for Documents/Signers/Requests, signing services, PDF embedding logic, observers for immutable audit, token-based public signing routes, and security rules in `.github/copilot-instructions.md` and copilot-instructions skill)
- **Cache Status** (what was updated where in `docs/codebase/` and memories)
- Any new questions or observations for the user

Use subagents (general-purpose with read-only capability) for large exploration subtasks.

Follow `.github/copilot-instructions.md` security, DDEV, and data safety rules throughout.

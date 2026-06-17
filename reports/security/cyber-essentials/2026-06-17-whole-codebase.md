# Cyber Essentials compliance report — ND Estates Website

**Project:** ND Estates Website  
**Date:** 2026-06-17  
**Scope:** whole codebase  
**Assessor:** cyber-security-essentials skill  
**Framework:** UK NCSC Cyber Essentials (five controls)

## Executive summary

Public Go marketing site with form capture (PII), CMS integration, and XML feeds. **Code/config readiness: partial.** Critical gaps: forced dev mode + hardcoded CMS bypass key, Turnstile test-key fallback, and hardcoded GDPR merge fields. No CI dependency scanning or Dependabot. No in-repo admin auth (public site) — control 3 largely N/A at app layer. Perimeter firewall, endpoint AV, and certification sign-off are organisational.

## Control summary

| Control | Code/config status | CE-critical | CE-high | Notes |
|---------|-------------------|-------------|---------|-------|
| 1. Firewalls | partial | 0 | 1 | Feed CORS `*`; no form rate limits; monitoring `:9099` |
| 2. Secure configuration | fail | 2 | 2 | Dev creds, CSP `unsafe-eval`, test Turnstile keys |
| 3. User access control | pass | 0 | 0 | Public read-only site; forms gated by Turnstile |
| 4. Malware protection | partial | 0 | 0 | `go.sum` present; no upload handler in app code |
| 5. Security update management | partial | 0 | 1 | No Dependabot; no `govulncheck` in CI |

## Findings

### CE-001 — Forced dev mode with hardcoded CMS bypass credentials

- **Control:** 2
- **Severity:** CE-critical
- **Location:** `cmd/main/main.go:45`, `cmd/main/main.go:263-291`
- **Evidence:** `POLITEPAGES_DEV_MODE` set `true` unconditionally; empty env falls back to `pp_sk_dev_bypass` and fixed environment UUID.
- **NCSC requirement:** Secure configuration — remove default credentials; least-privilege service accounts.
- **Remediation:** Only enable dev mode when `command != prod`; require prod env vars; remove hardcoded API key from source.
- **Out-of-code:** no

### CE-002 — Turnstile test keys used when env unset

- **Control:** 2
- **Severity:** CE-high
- **Location:** `cmd/main/main.go:195-198`
- **Evidence:** Empty `TURNSTILE_*` → Cloudflare documented test keys; forms accept submissions without real bot protection.
- **NCSC requirement:** Secure configuration — production services must not use test/bypass credentials.
- **Remediation:** Fail startup in `prod` if Turnstile keys missing; remove test-key fallback for prod.
- **Out-of-code:** no

### CE-003 — CSP allows unsafe-eval and unsafe-inline

- **Control:** 2
- **Severity:** CE-medium
- **Location:** `cmd/main/main.go:126-137`
- **Evidence:** `ScriptSrc` includes `CSPUnsafeEval` and `CSPUnsafeInline` for GTM/FB scripts.
- **NCSC requirement:** Secure configuration — harden web application headers.
- **Remediation:** Tighten CSP where analytics allow; document accepted risk for third-party tags.
- **Out-of-code:** no

### CE-004 — Public XML feeds with permissive CORS

- **Control:** 1
- **Severity:** CE-medium
- **Location:** `cmd/main/main.go:234-236`, `250-253`
- **Evidence:** `Access-Control-Allow-Origin: *`; `X-Frame-Options` removed on feed routes.
- **NCSC requirement:** Firewall / boundary — restrict unnecessary exposure.
- **Remediation:** Accept if syndication requires; else restrict to known portal origins.
- **Out-of-code:** no

### CE-005 — No dependency or vulnerability scanning in CI

- **Control:** 5
- **Severity:** CE-high
- **Location:** repo root — no `.github/workflows/`, no `dependabot.yml`
- **Evidence:** `cyber-essentials-scan.sh` WARN: no dependabot; no `govulncheck` / `go mod` audit automation.
- **NCSC requirement:** Security update management — timely patching of supported software.
- **Remediation:** Add Dependabot for `go.mod`; CI job with `govulncheck` on push.
- **Out-of-code:** no

### CE-006 — PII processing without documented retention/minimisation in code

- **Control:** 2 (GDPR slice)
- **Severity:** CE-medium
- **Location:** `actions/email/*.go`, `internal/mailchimp/member.go`
- **Evidence:** Forms collect name, email, phone, message; Mailchimp upsert stores merge fields; no retention hints in code.
- **NCSC requirement:** Personal data minimisation and lawful processing (UK GDPR).
- **Remediation:** Verify privacy policy matches processing; audit Mailchimp field mapping; delegate consent review to security-audit-agent.
- **Out-of-code:** partial — DPO/policy owner

### CE-007 — Mandrill falls back to stdout in prod if misconfigured

- **Control:** 2
- **Severity:** CE-medium
- **Location:** `cmd/main/main.go:169-190`
- **Evidence:** Missing `MANDRILL_*` → stdout provider; leads lost silently (with user success toast).
- **NCSC requirement:** Secure configuration — fail closed on security-sensitive paths.
- **Remediation:** Fail startup in `prod` when Mandrill unset.
- **Out-of-code:** no

## Organisational / infra gaps (out-of-code)

- Perimeter firewall rules for GCP/Cloud Run (or hosting) — ops
- Endpoint antivirus on admin workstations — organisational CE requirement
- Asset register and patch cadence for hosting OS — ops
- Cyber Essentials certification board sign-off and insurance — board
- Cloudflare Turnstile account and key rotation process — ops

## Handoff to other skills

| Finding theme | Delegate to |
|---------------|-------------|
| CE-006 consent/GDPR merge fields | security-audit-agent |
| CE-001–002 logic + prod guards | bug-hunter-agent (this chain) |
| CI/Dependabot gap | project-drift-guardian, github-expert |
| Deploy env validation | digitalocean-app-platform-docr-deploy |

## Cache cited

- `docs/codebase/CONCERNS.md`
- `docs/codebase/CONVENTIONS.md`
- `docs/codebase/TESTING.md`
- `docs/codebase/INTEGRATIONS.md`
- `TODO/TODO-2026-06-17.md`

## Certification readiness (code slice only)

**partial** — fix CE-001, CE-002, CE-005 before claiming deploy-ready.

## Next actions

1. Patch `cmd/main/main.go` — no dev mode / test keys in `prod`
2. Add Dependabot + `govulncheck` CI
3. `/security-audit-agent` on form consent + Mailchimp re-subscribe behaviour
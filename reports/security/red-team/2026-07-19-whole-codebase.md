# Red Team Assessment — ND Estates Website

**Date:** 2026-07-19  
**Branch:** `feature/laravel-migration-2026-06-18`  
**Mode:** Read-only static red team (no live exploit against production)  
**Stack:** Go 1.26 + Piko/Politepages SSR, SQLite registry, public marketing site  
**Assessor:** security-audit-agent + cyber-essentials + offensive review  
**Cache cited:** `docs/codebase/CONCERNS.md`, `INTEGRATIONS.md`, `ARCHITECTURE.md`; prior `reports/security/cyber-essentials/2026-06-17-whole-codebase.md`, `reports/bugs/2026-06-17-bug-hunt-whole-codebase.md`  
**Cache freshness:** last full scan 2026-06-17 (**stale** vs `cache_stale_days: 14`)

## Scope & rules of engagement

| In scope | Out of scope |
|----------|--------------|
| Application source, Docker, config-as-code | Live production exploitation without written auth |
| Form POST actions, feeds, CMS client bootstrap | Social engineering of staff |
| Secrets/hardcoded creds in repo | Physical / org process (CE organisational) |
| Dependency/CI security posture | Politepages CMS admin product (external) |

**Method:** Threat modelling + code review + CE static scan. Findings are **exploitability-rated** for a public attacker with network access to a misconfigured or correctly configured production binary.

## Executive summary

This is a **public marketing site** (no end-user auth). Primary attacker goals: spam/PII abuse, marketing consent abuse, bot form flooding, CMS credential misuse, and information leakage via feeds/monitoring.

| Severity | Count | Status |
|----------|------:|--------|
| Critical | 2 | Open (unchanged since 2026-06-17) |
| High | 5 | Open |
| Medium | 6 | Open |
| Low / Info | 5 | Open |

**Deploy readiness:** **Do not treat as production-hardened** until RT-001 and RT-002 are fixed and prod env is fail-closed. Docker `CMD … prod` does **not** disable forced Politepages dev mode.

**Overall residual risk:** **High** if secrets/Turnstile/Mandrill are missing at runtime; **Medium** if all env vars are correctly set (remaining: consent/GDPR, rate limits, CI, CSP).

## Attack surface map

```
Internet
  ├─ GET  /* (SSR pages, CMS content, filters via querystring)
  ├─ POST Piko actions: email.Contact | email.Booking | email.Valuation  [Turnstile]
  ├─ GET  /feeds/placesfile.xml , /feeds/ndefeed.xml  [CORS *]
  ├─ Monitoring :9099 (gRPC/OTel/watchdog) — if not firewalled
  └─ (dev only) pprof localhost:6060
External:
  ├─ Politepages gRPC (API key; TLS optional skip-verify)
  ├─ Mandrill transactional
  ├─ Mailchimp Marketing API
  └─ Slack watchdog webhook
```

Public actions (from `dist/actions/registry.go`): **only** the three email form handlers.

## Findings

### RT-001 — Forced Politepages dev mode + hardcoded CMS bypass (Critical)

- **CWE:** CWE-798 / CWE-1188  
- **Location:** `cmd/main/main.go:45`, `262-291`  
- **Evidence:**
  - `os.Setenv("POLITEPAGES_DEV_MODE", "true")` runs on **every** process start (including Docker `CMD ["/app/ndestates", "prod"]`).
  - When env empty under dev mode: API key `pp_sk_dev_bypass`, endpoint `localhost:50051`, fixed environment UUID.
- **Attack path:**
  1. Deploy with missing `POLITEPAGES_*` env (or rely on defaults).
  2. App treats itself as CMS-dev; may fail closed to dummy data **or** accept bypass key against a reachable CMS if endpoint is set incompletely.
  3. Blueprint sync on startup may talk to wrong environment with weak credentials.
- **Impact:** AuthN bypass against CMS integration; wrong-environment data; schema push with weak key.  
- **Likelihood:** High on misconfigured deploy; code always enables the flag.  
- **Remediation:**
  1. Remove unconditional `Setenv`; enable only when `command != prod` **and** explicit opt-in.
  2. In `prod`: require `POLITEPAGES_GRPC_ENDPOINT`, `POLITEPAGES_API_KEY`, `POLITEPAGES_ENVIRONMENT_ID`; **panic/fail startup** if missing.
  3. Remove hardcoded `pp_sk_dev_bypass` from source (or compile-tag out of release builds).
- **Verify:** Start with `prod` and empty CMS env → process must exit non-zero.

### RT-002 — Turnstile test keys when env unset (Critical)

- **CWE:** CWE-1188 / CWE-306  
- **Location:** `cmd/main/main.go:193-198`  
- **Evidence:** Cloudflare documented always-pass test keys (`1x000000…AA`) applied when `TURNSTILE_SITE_KEY` empty.  
- **Attack path:**
  1. Prod missing Turnstile secrets.
  2. Attacker POSTs to `email.Contact` / `Booking` / `Valuation` with captcha token that always verifies.
  3. Spam staff mailboxes + force Mailchimp upserts (see RT-003).
- **Impact:** Full bot protection bypass; lead spam; marketing list pollution.  
- **Remediation:** Fail startup in `prod` if Turnstile keys missing; never fall back to test keys outside `dev`/`dev-i`.

### RT-003 — Mailchimp force re-subscribe of opted-out users (High · GDPR)

- **CWE:** CWE-863 (logic) / privacy  
- **Location:** `internal/mailchimp/member.go:98-112`  
- **Evidence:** `Status: "subscribed"` and `StatusIfNew: "subscribed"`; comment documents re-subscribe of unsubscribed members.  
- **Attack path:**
  1. Attacker (or honest user) submits form with email of a previously unsubscribed contact.
  2. API PUT forces status back to subscribed.
- **Impact:** Unlawful marketing re-opt-in; regulatory exposure; reputational harm.  
- **Remediation:** Use `status_if_new` only; never overwrite existing `unsubscribed`/`cleaned`; or GET member first and skip/status=`pending`.

### RT-004 — Hardcoded T&Cs / Privacy = "Yes" in CRM fields (High · GDPR)

- **CWE:** CWE-345  
- **Location:** `actions/email/helpers.go:183-184`  
- **Evidence:** `MergeFieldTandCs` / `MergeFieldPrivacy` always `"Yes"`; `ConsentPrivacyTC` only `validate:"required"` (any non-empty string, including `"no"`).  
- **Attack path:** API client posts `consent_privacy_tc: "x"` without real acceptance UI → CRM records full consent.  
- **Impact:** False consent audit trail.  
- **Remediation:** Require exact accepted value (e.g. `"accepted"` / `"on"`); map fields from that value; reject otherwise.

### RT-005 — Email subject header injection / staff phishing (High)

- **CWE:** CWE-93  
- **Location:** `actions/email/helpers.go:24`, `41`, `54-57`  
- **Evidence:** User-controlled `FirstName`, `LastName`, `PropertyRef` concatenated into Mandrill subject with no CRLF stripping or length cap.  
- **Attack path:**
  1. Submit contact form with `FirstName` containing `\r\nBcc: victim@…` or long Unicode spoof.
  2. If email provider/stack does not fully sanitize headers, inject extra headers; otherwise still spoof staff UI with malicious subject text.
- **Impact:** Header injection (provider-dependent) + staff social engineering from “internal” mail.  
- **Remediation:** Strip `\r\n` and control chars; max length 64 on name fields; do not put free text in subject beyond allowlisted chars.

### RT-006 — Silent success despite mail/CRM failure (High · integrity)

- **CWE:** CWE-390  
- **Location:** `actions/email/contact.go:64-81` (same pattern booking/valuation)  
- **Evidence:** Errors `fmt.Printf` only; response always `Success: true` + success toast.  
- **Attack path (ops abuse):** Attacker floods forms; defender believes capture works while Mandrill/Mailchimp down → silent lead loss; attacker tests rate of success for timing attacks on integrations.  
- **Impact:** Data loss, false assurance, weak monitoring.  
- **Remediation:** Structured error logs + metrics/alerts; user-facing soft-fail when staff email fails; never claim success if both channels fail.

### RT-007 — No application rate limit on form actions (Medium)

- **CWE:** CWE-770  
- **Location:** `actions/email/*` (Turnstile only)  
- **Impact:** Even with valid captcha (or RT-002), quota burn on Mandrill/Mailchimp; staff inbox DoS.  
- **Remediation:** Edge rate limit (Cloudflare) per IP/action; app middleware 5–10/min/IP.

### RT-008 — Unbounded free-text fields (Medium)

- **CWE:** CWE-400  
- **Location:** `Message`, `Notes`, `Phone`, `Address`, etc. — no `max=` validation tags  
- **Impact:** Large payloads → email size abuse, Mailchimp field overflow errors, memory pressure.  
- **Remediation:** `validate:"required,max=2000"` (message), `max=100` names, etc.

### RT-009 — Client-controlled property metadata on booking (Medium)

- **CWE:** CWE-20  
- **Location:** `actions/email/booking.go` — `PropertyRef`, `PropertyPrice` from client; title resolved server-side but price is not re-fetched  
- **Impact:** Staff notification shows attacker-chosen price/ref → social engineering (“offer above asking”).  
- **Remediation:** Resolve price/title only from CMS by ref; ignore client price or mark as “user-stated”.

### RT-010 — Monitoring bind `:9099` always (Medium)

- **CWE:** CWE-200  
- **Location:** `cmd/main/main.go:97-98`  
- **Impact:** If container port published, metrics/profiling surface for recon.  
- **Remediation:** Bind loopback or private network only; require mTLS; do not expose in Cloud Run/GKE service.

### RT-011 — Weak CSP (`unsafe-inline` + `unsafe-eval`) (Medium)

- **CWE:** CWE-1021  
- **Location:** `cmd/main/main.go:126-137`  
- **Impact:** Weakens XSS containment if CMS/HTML injection ever reaches page.  
- **Remediation:** Nonce/hash CSP for first-party; document GTM exception.

### RT-012 — Prod fail-open for Mandrill (Medium)

- **Location:** `cmd/main/main.go:169-190`  
- **Impact:** Missing `MANDRILL_*` → stdout provider; leads discarded while UI shows success (pairs with RT-006).  
- **Remediation:** Fail startup in prod without Mandrill.

### RT-013 — Feed CORS `*` + frame options stripped (Low · accepted risk?)

- **Location:** `cmd/main/main.go:233-254`  
- **Impact:** Any origin can fetch listings XML in browser; intentional for portal syndication.  
- **Remediation:** Confirm business need; else allowlist portal origins.

### RT-014 — CMS-sourced URLs as `href` (Low · trust boundary)

- **Location:** `pages/properties/{slug}.pk` — VirtualTourURL, MapLocationURL, planning URL  
- **Impact:** Compromised CMS → open redirects / malicious links on brand site.  
- **Remediation:** Allowlist schemes `https:` only; optional host allowlist.

### RT-015 — Docker runtime as root + fat base image (Low · ops)

- **Location:** `Dockerfile` runtime stage `golang:1.26.0`, no `USER`  
- **Impact:** Container breakout impact amplified; larger CVEs in toolchain image.  
- **Remediation:** Distroless/static binary, non-root USER, minimal base.

### RT-016 — No CI security pipeline (High · process)

- **Evidence:** No `.github/workflows/`, no Dependabot, no `govulncheck` automation (CE-005 still open).  
- **Impact:** Vulnerable transitive deps ship unnoticed (`go.mod` pin alpha Piko packages).  
- **Remediation:** Dependabot for Go modules; CI `govulncheck ./...`; block merge on critical.

### RT-017 — `POLITEPAGES_TLS_SKIP_VERIFY` (Info / conditional High)

- **Location:** `cmd/main/main.go:301`  
- **Impact:** If set true in prod, gRPC MITM on CMS traffic (credentials + content).  
- **Remediation:** Forbid in prod; fail if set with `prod` mode.

## What looks solid

| Control | Notes |
|---------|--------|
| No end-user password store | Public site; auth surface is CMS API key + integrations |
| Captcha interface on all 3 actions | Correct design when real Turnstile keys set |
| pprof only on dev modes, localhost | Good |
| Mailchimp HTTPS + timeout + body limit | `client.go` 10s timeout, 1MiB response cap |
| XML feed via `encoding/xml` | Marshal escapes content; lower XXE risk than hand-built XML |
| Force HTTPS in prod mode | `internal/piko.go` `WithForceHTTPS(true)` |
| Trusted proxies private ranges only | `192.168.0.0/24`, `192.168.3.0/24` — **verify** against real LB CIDRs |
| No secrets committed | No `.env` / keys in git tree |
| Register form unwired | No backend for incomplete register UI (product gap, not open write) |

## Priority attack scenarios (red team narrative)

### Scenario A — “Misconfigured prod” (most severe)

1. Deploy image as shipped; forget Turnstile and/or Mandrill and/or CMS keys.  
2. RT-001 + RT-002 + RT-012 → bots pass captcha, CMS may use bypass defaults, email goes to stdout.  
3. Attacker floods forms; UI always green; CRM may still upsert if Mailchimp set.

### Scenario B — “Consent abuse” (legal)

1. Valid Turnstile + form with unsubscribed email.  
2. RT-003 re-subscribes; RT-004 stamps T&Cs/Privacy Yes.  
3. Marketing sends resume → GDPR complaint path.

### Scenario C — “Staff mailbox / CRM pollution” (ops)

1. Valid captcha; bulk unique emails or fixed target emails.  
2. RT-007/008 no rate/size limits → Mandrill + inbox DoS; RT-005 malicious subjects.  
3. RT-009 false property prices for sales-process confusion.

### Scenario D — “CMS trust pivot”

1. Steal or reuse weak CMS key (RT-001).  
2. Alter listing content / URLs (RT-014).  
3. Phish customers via trusted property pages.

## Cyber Essentials delta (vs 2026-06-17)

| Control | Status | Notes |
|---------|--------|-------|
| 1 Firewalls | partial | CORS *; :9099; no form rate limit |
| 2 Secure configuration | **fail** | RT-001, RT-002, RT-012 unchanged |
| 3 User access control | pass* | N/A for public site; Turnstile gate when configured |
| 4 Malware protection | partial | go.sum present; no upload handlers |
| 5 Security updates | partial | No Dependabot / govulncheck CI |

Certification readiness (code slice): **not ready**.

## Recommended fix order

1. **P0 (same PR):** RT-001, RT-002, RT-012, RT-017 — fail-closed prod bootstrap.  
2. **P0 (compliance):** RT-003, RT-004 — Mailchimp consent correctness.  
3. **P1:** RT-005, RT-006, RT-007, RT-008 — form hardening.  
4. **P1:** RT-016 — CI Dependabot + govulncheck.  
5. **P2:** RT-009–RT-015 — defence in depth / container.

## Live test checklist (authorize before use)

Only against staging or with written production approval:

- [ ] Confirm response headers (CSP, HSTS, X-Frame-Options) on `/` and feeds  
- [ ] POST action without Turnstile token → expect 4xx  
- [ ] POST with Cloudflare always-pass test token against **prod** → must fail  
- [ ] Confirm `:9099` not publicly reachable  
- [ ] Confirm `POLITEPAGES_DEV_MODE` not set / ignored in prod process env  
- [ ] Mailchimp: upsert previously unsubscribed address → must not re-subscribe  
- [ ] Subject with embedded `\r\n` → sanitized  
- [ ] `govulncheck ./...` clean or triaged  

## Handoffs

| Skill | Why |
|-------|-----|
| bug-hunt-fix | Implement P0/P1 code patches with tests |
| cyber-security-essentials | Re-score after fixes |
| project-drift-guardian | CI/Dependabot + deploy env policy |
| test-specialist | Action handler + merge-field unit tests |

## Artifacts

- This report: `reports/security/red-team/2026-07-19-whole-codebase.md`  
- Prior CE: `reports/security/cyber-essentials/2026-06-17-whole-codebase.md`  
- Prior bug hunt: `reports/bugs/2026-06-17-bug-hunt-whole-codebase.md`  
- CE scan run: 2026-07-19 (WARN: no dependabot.yml)

---

**Disclaimer:** Static analysis only. Exploitability of email header injection depends on Mandrill/Piko sanitization. No production systems were attacked.

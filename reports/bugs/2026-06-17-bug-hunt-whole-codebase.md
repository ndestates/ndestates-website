# Bug Hunt Report — whole codebase

**Date:** 2026-06-17  
**Mode:** scan (CE handoff)  
**Branch:** master  
**Backup ID:** n/a  
**Cache cited:** CONCERNS.md, INTEGRATIONS.md, CE report 2026-06-17

## Executive summary

- **11 findings:** 2 critical, 3 high, 4 medium, 2 low
- Top risks: prod dev-mode/CMS bypass (`cmd/main/main.go`), Mailchimp forced re-subscribe + hardcoded consent fields
- **Fixed:** 0 (scan-only)
- Tests: skipped (`go` not on host shell)

## Findings

| ID | Sev | Cat | Location | Summary | Status |
|----|-----|-----|----------|---------|--------|
| BH-001 | critical | security | cmd/main/main.go:45,263-291 | Dev mode forced; hardcoded CMS bypass key | open |
| BH-002 | critical | security | cmd/main/main.go:195-198 | Turnstile test keys when env empty | open |
| BH-003 | high | gdpr | internal/mailchimp/member.go:98-110 | Unsubscribed members re-subscribed on form submit | open |
| BH-004 | high | gdpr | actions/email/helpers.go:183-184 | TandCs/Privacy merge fields hardcoded "Yes" | open |
| BH-005 | high | logic | actions/email/contact.go:64-81 | Email/Mailchimp errors swallowed; user sees success | open |
| BH-006 | medium | security | cmd/main/main.go:169-190 | Prod can run with stdout email provider | open |
| BH-007 | medium | security | cmd/main/main.go:126-130 | CSP unsafe-eval weakens XSS mitigation | open |
| BH-008 | medium | logic | pages/register.pk | Register form has no backend action | open |
| BH-009 | low | security | cmd/main/main.go:234-236 | Feed CORS `*` (likely intentional) | open |
| BH-010 | low | testing | internal/ | Sparse tests; no action/feed coverage | open |
| BH-011 | medium | security | actions/email/* | No rate limiting on POST actions | open |

### BH-001 — Prod always runs in Politepages dev mode (critical)

- **Category:** security / config
- **Evidence:** `os.Setenv("POLITEPAGES_DEV_MODE", "true")` at startup; dev defaults include `pp_sk_dev_bypass` (`cmd/main/main.go:45`, `266`, `282-291`)
- **Impact:** Production may connect to dev CMS or use bypass credentials if env vars missing.
- **Reproduction:** Static analysis
- **Fix:** Gate dev mode on `command != prod`; panic if prod CMS env missing.
- **Tests:** none

### BH-002 — Turnstile bypass via test keys (critical)

- **Category:** security
- **Evidence:** `cmd/main/main.go:195-198` assigns Cloudflare test keys when env empty
- **Impact:** Bot submissions pass captcha in misconfigured prod.
- **Fix:** Require keys in prod; fail startup otherwise.
- **Tests:** none

### BH-003 — Mailchimp re-subscribes opted-out users (high)

- **Category:** gdpr / logic
- **Evidence:** `UpsertMember` sets `Status: "subscribed"`; comment says unsubscribed users re-subscribed (`internal/mailchimp/member.go:98-110`)
- **Impact:** GDPR/marketing consent violation if user previously unsubscribed.
- **Fix:** Use `pending` or skip upsert for unsubscribed; check member status first.
- **Tests:** extend `member_test.go`

### BH-004 — Hardcoded consent in Mailchimp merge fields (high)

- **Category:** gdpr
- **Evidence:** `baseMergeFields` sets `MergeFieldTandCs` and `MergeFieldPrivacy` to `"Yes"` always (`actions/email/helpers.go:183-184`) despite `ConsentPrivacyTC` validation on input
- **Impact:** CRM records show consent even if checkbox flow changes or validation bypassed.
- **Fix:** Map from `ConsentPrivacyTC` and communication consents explicitly.
- **Tests:** unit test merge field builder

### BH-005 — Silent integration failures (high)

- **Category:** logic / reliability
- **Evidence:** `fmt.Printf` on Mandrill/Mailchimp errors; returns `Success: true` (`actions/email/contact.go:64-81`)
- **Impact:** Lost leads; ops unaware; CE audit trail gap.
- **Fix:** Structured logging; optional user-facing degraded message; alert on failure.
- **Tests:** handler tests with mocked providers

### BH-006 — Stdout email fallback in production (medium)

- **Category:** security / config
- **Evidence:** `cmd/main/main.go:187-190`
- **Impact:** Staff never receive leads; no alert.
- **Fix:** Fail closed in prod.

### BH-007 — Weak CSP (medium)

- **Category:** security
- **Evidence:** `CSPUnsafeEval` in `cmd/main/main.go:129`
- **Impact:** Reduced XSS protection.
- **Fix:** Document risk or tighten for non-GTM scripts.

### BH-008 — Register form unwired (medium)

- **Category:** logic
- **Evidence:** `pages/register.pk` — no action handler; `dist/actions/registry.go` lists only 3 email actions
- **Impact:** User-facing broken feature; possible abandoned PII collection UI.
- **Fix:** Wire action or remove form.

### BH-009 — Feed CORS wildcard (low)

- **Category:** security
- **Evidence:** `cmd/main/main.go:234`
- **Impact:** Any origin can read property feed in browser context.
- **Fix:** Restrict if not required for syndication.

### BH-010 — Test coverage gaps (low)

- **Category:** testing
- **Evidence:** Only `internal/mailchimp/member_test.go` + filter benchmarks per `docs/codebase/TESTING.md`
- **Impact:** Regressions in forms/feeds undetected.

### BH-011 — No form rate limiting (medium)

- **Category:** security
- **Evidence:** `actions/email/*.go` — Turnstile only; no per-IP throttle
- **Impact:** Abuse/spam to Mandrill/Mailchimp even with captcha.
- **Fix:** Rate limit at edge (Cloudflare) or Piko middleware.

## Weaknesses (non-bugs)

| ID | Area | Risk | Recommendation |
|----|------|------|----------------|
| W-001 | Monitoring | `:9099` exposed if not firewalled | Restrict in infra |
| W-002 | pprof | Dev modes bind `localhost:6060` | OK; ensure prod uses `prod` arg |
| W-003 | Trusted proxies | Private ranges only (`internal/piko.go:54`) | Verify matches hosting LB |

## Scan artifacts

- `reports/bugs/scan-20260617.txt` (Laravel-oriented script; low signal for Go)
- `cyber-essentials-scan.sh` — no dependabot WARN

## Handoffs

- **security-audit-agent:** yes — BH-003, BH-004 consent/GDPR
- **test-specialist-agent:** yes — action handler + merge field tests
- **project-drift-guardian:** yes — CI/Dependabot gap (CE-005)

## Next actions

1. Fix BH-001/BH-002 before prod deploy (suggest-only per fix policy)
2. `/security-audit-agent` on Mailchimp consent flow
3. `/chain bug-hunt-fix` if user approves patches
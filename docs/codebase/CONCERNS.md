# Concerns [UPDATED 2026-06-17]

Numbered risks for triage. Cite path when acting.

## 1. POLITEPAGES_DEV_MODE forced true (High)

`os.Setenv("POLITEPAGES_DEV_MODE", "true")` on every start (`cmd/main/main.go:45`). Dev CMS defaults may apply in prod if env not overridden.

## 2. Hardcoded dev CMS credentials (High)

When dev mode + empty env: `pp_sk_dev_bypass` and fixed environment UUID (`cmd/main/main.go:263-291`). Must be overridden in production deploy.

## 3. Register form incomplete (Medium)

`pages/register.pk` has `p-on:submit.prevent=""` — no backend action. Only 3 email actions in `dist/actions/registry.go`. Alert subscription form (`partials/forms/alert_subscription_form.pk`) not wired.

## 4. Silent integration failures (Medium)

Email/Mailchimp errors only `fmt.Printf`; user sees success toast (`actions/email/contact.go:64-75`).

## 5. Turnstile test keys fallback (Medium)

Test keys used when env unset (`cmd/main/main.go:195-198`). Fine for dev; risky if prod misconfigured.

## 6. Feed CORS wide open (Low)

`Access-Control-Allow-Origin: *` on syndication endpoints (`cmd/main/main.go:234-236`). Intentional for portals.

## 7. CSP allows unsafe-eval (Low)

`unsafe-inline` + `unsafe-eval` in script-src (`cmd/main/main.go:129-130`).

## 8. Sparse test coverage (Low)

Only Mailchimp unit tests + filter benchmarks. See `TESTING.md`.

## 9. Docker build fragility (Ops)

Requires unpublished sibling `politepages-piko` (`Dockerfile:19-21`, `go.mod:109-111`).

## 10. Template skill drift (Info)

`.grok/skills/read-codebase` and `copilot-instructions.md` still reference Laravel/DDEV — not this Go repo. Use `docs/codebase/*` + manifest as source of truth.

## 11. symbols scaffold unused (Info)

`internal/symbols/provider.go` — empty interpreter extension point.
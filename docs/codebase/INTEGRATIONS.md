# Integrations [UPDATED 2026-06-17]

## Politepages CMS

- gRPC content provider (`internal/content/service.go`)
- Blueprint sync on startup (`cmd/main/main.go:75-78`, `syncBlueprintsToPolitepages`)
- Env: `POLITEPAGES_GRPC_ENDPOINT`, `POLITEPAGES_API_KEY`, `POLITEPAGES_ENVIRONMENT_ID`, `POLITEPAGES_TLS*`

## Mailchimp Marketing

- Member upsert + tags on form submit (`internal/mailchimp/member.go`)
- Tags: `contact`/`website`, `book-viewing`/`website`, `valuation`/`website` (`actions/email/*.go`)
- Env: `MAILCHIMP_API_KEY`, `MAILCHIMP_LIST_ID`
- Errors logged; form still succeeds (`actions/email/contact.go:68-75`)

## Mandrill (transactional)

- Staff notification emails (`actions/email/helpers.go`, `emails/*.pk`)
- Env: `MANDRILL_API_KEY`, `MANDRILL_FROM_EMAIL` (`internal/env/env.go`)
- Fallback: stdout provider when key unset (`cmd/main/main.go:169-191`)

## Cloudflare Turnstile

- All three form actions require captcha (`actions/email/*.go` `CaptchaConfig()`)
- Widget: `partials/forms/consent_checkboxes.pk`
- Env: `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` (test keys if unset — `cmd/main/main.go:195-198`)

## Property XML feeds

| Endpoint | Builder | Purpose |
|----------|---------|---------|
| `/feeds/placesfile.xml` | `internal/feed/placesfile.go` | Portal syndication |
| `/feeds/ndefeed.xml` | `internal/feed/ndefeed.go` | ND Estates feed |

Public CORS `*` on feed routes (`cmd/main/main.go:234-236`).

## Google Tag Manager

- Container `GTM-PCRXLD` (`cmd/main/main.go:163-166`)
- Allowed in CSP (`cmd/main/main.go:126-159`)

## Slack watchdog

- High/critical alerts via `SLACK_WATCHDOG_WEBHOOK_URL` (`cmd/main/main.go:355-430`)

## Deploy (GCP)

- Image: `europe-west4-docker.pkg.dev/polpix-prod/polpix/nd-estates-piko:v65` (`README.md`)
- Build requires sibling `politepages-piko` copied into Docker context (`Dockerfile:19-21`)
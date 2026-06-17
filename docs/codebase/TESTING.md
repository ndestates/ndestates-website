# Testing [UPDATED 2026-06-17]

## Command

```bash
go test ./...
```

Per `.github/project-manifest.yaml` `runtime.test_command`.

## Coverage today

| File | Type | Scope |
|------|------|-------|
| `internal/mailchimp/member_test.go` | Unit | `subscriberHash`, `extractDataCenter`, `UpsertMember` (body, tags, API errors) |
| `internal/filters/property_filters_bench_test.go` | Benchmark | Parse/apply filters, sync.Pool — no `Test*` funcs |

## Gaps [TODO]

- No tests for `actions/email/*` handlers
- No tests for `internal/feed/*` XML builders
- No tests for `internal/database/*` fallback logic
- No integration tests for pages or custom routes
- No `cmd/main` smoke tests

## Recommendations

1. Table-driven tests for feed XML output (golden files).
2. Handler tests with mocked Mandrill/Mailchimp/Turnstile.
3. `database` tests for CMS-unavailable → dummy fallback.
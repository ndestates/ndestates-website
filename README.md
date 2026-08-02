# ND Estates Website (Piko) — archived reference

**Status (2026-08-02):** **Archived — reference only.**  
Do not treat this as the active site. Active rebuild: Laravel + Filament in **`ndestates`** (`https://ndestates.ddev.site`).

Use this tree for:

- Page/route patterns (`pages/`, `partials/`)
- Design assets (`lib/`)
- XML feeds (`internal/feed/`)
- Form/email behaviour (`actions/email/`)
- Architecture notes (`docs/codebase/`)

**Not available here for local run:** sibling `politepages-piko`, Politepages API credentials, DDEV. Hosted CMS (read-only product): `https://politepages.ndestates.com`.

---

## Historical Docker build (PolitePixels)

```
rm -rf ./politepages-piko
cp -R ../politepages-piko ./politepages-piko
docker build -t europe-west4-docker.pkg.dev/polpix-prod/polpix/nd-estates-piko:v65 .
rm -rf ./politepages-piko
```

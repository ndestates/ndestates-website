# Laravel migration checklist — ND Estates website

**Purpose:** Request missing setup from PolitePixels / hosting, and track what to replicate when rebuilding in Laravel.

**Laravel target repo:** `/home/nickd/projects/ndestates`  
**Current Piko site (reference):** `/home/nickd/projects/ndestates-website`  
**Politepages admin (browser):** `https://politepages.ndestates.com` (password-gated)

---

## Access & repositories

- [ ] **`politepages-piko`** repo access (or prebuilt Go module / Docker image that includes it)
- [ ] **`ndestates-website`** — confirm canonical repo and deploy branch
- [ ] **`piko-nde`** — confirm whether needed (Piko framework fork only; not required for Laravel)
- [ ] **`ndestates`** (Laravel) — confirm canonical repo, branch flow, and deploy target
- [ ] GitHub / GCP / hosting admin access for deploys and secrets

---

## Politepages CMS (content)

- [ ] Confirm **`politepages.ndestates.com`** is the content admin (and staging URL if any)
- [ ] **CMS API credentials** for programmatic access:
  - [ ] `POLITEPAGES_GRPC_ENDPOINT` (host:port)
  - [ ] `POLITEPAGES_API_KEY`
  - [ ] `POLITEPAGES_ENVIRONMENT_ID` (prod vs staging)
  - [ ] TLS requirements (`POLITEPAGES_TLS`, certs)
- [ ] Whether content can be **exported** (API, JSON, CSV, backup) for Laravel import
- [ ] List of **content types**: properties, team, articles, services, site text, school catchments, etc.
- [ ] **Media/asset URLs** — where images/files are stored (`ndestates-cms.politepixels.io`, S3, etc.)
- [ ] Who owns content after migration (stay on Politepages vs move into Laravel DB)

---

## Current site behaviour (replicate in Laravel)

- [ ] **Public routes** — property listings (sale/rent), detail pages, team, services, articles, contact, book viewing, valuation
- [ ] **Forms** — contact, book viewing, valuation (fields, validation, consent checkboxes)
- [ ] **XML feeds** — `/feeds/placesfile.xml`, `/feeds/ndefeed.xml` (portal syndication; keep URLs if partners depend on them)
- [ ] **SEO** — titles, canonicals, OG images (per page type)
- [ ] **Design assets** — icons, images, CSS from Piko `lib/`; fonts; brand guidelines

---

## Integrations (credentials & docs)

- [ ] **Mailchimp Marketing** — API key, list ID, merge field mapping
- [ ] **Mandrill / transactional email** — API key, from address, sales vs lettings routing
- [ ] **Cloudflare Turnstile** — site key + secret (forms)
- [ ] **Google Tag Manager** — container ID (`GTM-PCRXLD` in current Piko code)
- [ ] **Slack watchdog** (if used) — webhook URL
- [ ] Other analytics (Facebook, GA, sGTM endpoints)

---

## Hosting & domains

- [ ] **Production URL(s)** for public site
- [ ] **Deploy process** today (GCP Artifact Registry `nd-estates-piko`, Cloud Run, etc.)
- [ ] DNS ownership — `ndestates.com`, `politepages.ndestates.com`, subdomains
- [ ] SSL / CDN (Cloudflare?) and who manages it
- [ ] **Environment variables** for prod (full list from running deploy)

---

## Data & compliance (Laravel rebuild)

- [ ] **Property data source** — Politepages only, or also CRM/feed import?
- [ ] **GDPR** — consent on forms; Mailchimp subscribe rules; privacy policy alignment
- [ ] **Retention** — how long form submissions / CRM records are kept
- [ ] Sample **anonymised export** of properties + team + articles for migration testing

---

## Cutover planning

- [ ] Target **go-live** approach (big bang vs parallel run)
- [ ] **Feed URL continuity** — same paths for property portals
- [ ] **Redirect map** — old URLs → new Laravel routes
- [ ] Rollback plan and who approves DNS cutover

---

## Nice to have

- [ ] Architecture diagram (website ↔ CMS ↔ email ↔ feeds)
- [ ] Technical support contact (PolitePixels / previous dev)
- [ ] Known gaps in current Piko site (register form unwired; dev-mode defaults in prod — see `docs/codebase/CONCERNS.md`)

---

## Laravel rebuild — priority order

1. CMS export or API access + integration credentials  
2. Property/team/content sample export for import prototyping  
3. Feed URL requirements from portal partners  
4. Design assets and route map from `ndestates-website`  
5. Skip `piko-nde` / `politepages-piko` unless keeping old stack in parallel  

**Piko reference cache:** `docs/codebase/` in `ndestates-website`
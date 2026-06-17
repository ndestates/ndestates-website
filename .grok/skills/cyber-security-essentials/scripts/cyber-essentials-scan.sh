#!/usr/bin/env bash
# cyber-essentials-scan.sh — static signals for UK Cyber Essentials code/config slice
# Run from repo root. Report-only; exit 0 always (findings are stdout).

set -euo pipefail

ROOT="${1:-.}"
cd "$ROOT"

echo "=== Cyber Essentials static scan ==="
echo "root: $(pwd)"
echo "date: $(date -u +%Y-%m-%dT%H:%MZ)"
echo

ce_section() { echo "--- $1 ---"; }

# 2. Secure configuration — secrets & debug
ce_section "Control 2: Secure configuration (secrets/debug)"
if command -v rg >/dev/null 2>&1; then
  rg -n --hidden -g '!.git' -g '!vendor' -g '!node_modules' \
    -e 'APP_DEBUG=true' -e 'APP_ENV=local' \
    -e '(password|api[_-]?key|secret|private[_-]?key)\s*=\s*['\''\"][^'\''\"]{8,}' \
    --glob '*.env*' --glob '*.php' --glob '*.py' --glob '*.js' --glob '*.ts' \
    --glob '*.yaml' --glob '*.yml' 2>/dev/null | head -30 || echo "(no matches or rg skipped)"
else
  grep -RInE 'APP_DEBUG=true|password\s*=\s*['\''\"]' . --exclude-dir=.git --exclude-dir=vendor 2>/dev/null | head -20 || true
fi
echo

# 1. Firewalls — CORS / bind
ce_section "Control 1: Firewalls (CORS / wide bind)"
if command -v rg >/dev/null 2>&1; then
  rg -n -e "allowedOrigins.*\*" -e '0\.0\.0\.0' -e 'cors.*\*' \
    --glob '*.{php,js,ts,yml,yaml,env*}' 2>/dev/null | head -20 || echo "(no matches)"
fi
echo

# 3. User access control — auth surface
ce_section "Control 3: User access control (auth hints)"
if command -v rg >/dev/null 2>&1; then
  rg -n -e 'withoutMiddleware' -e '->withoutMiddleware' -e 'canAccessPanel' \
    -e 'authorize\(' -e 'Gate::' -e 'Policy' \
    --glob '*.php' 2>/dev/null | head -25 || echo "(no php or no matches)"
fi
echo

# 4. Malware / supply chain
ce_section "Control 4: Malware protection (lockfiles / uploads)"
for f in composer.lock package-lock.json pnpm-lock.yaml yarn.lock requirements.txt Pipfile.lock; do
  [[ -f "$f" ]] && echo "OK lockfile: $f" || true
done
if command -v rg >/dev/null 2>&1; then
  rg -n -e 'getClientOriginalExtension|storeAs|move_uploaded' --glob '*.php' 2>/dev/null | head -15 || true
fi
echo

# 5. Security update management
ce_section "Control 5: Security update management"
[[ -f .github/dependabot.yml ]] && echo "OK: .github/dependabot.yml" || echo "WARN: no dependabot.yml"
[[ -f composer.json ]] && echo "hint: run composer audit (in DDEV for Laravel projects)"
[[ -f package.json ]] && echo "hint: run npm audit"
echo

ce_section "CI security signals"
for w in .github/workflows/*.yml .github/workflows/*.yaml; do
  [[ -f "$w" ]] || continue
  if grep -qE 'gitguardian|security|audit|dependabot' "$w" 2>/dev/null; then
    echo "OK workflow signal: $w"
  fi
done
echo
echo "=== Scan complete (review manually; not a certification tool) ==="
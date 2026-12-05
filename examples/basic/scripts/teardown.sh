#!/usr/bin/env bash
# Remove the Herd site, tenant aliases, and local SQLite files for this example.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=site.sh
source "$root/scripts/site.sh"

cd "$root"

if ! command -v herd >/dev/null 2>&1; then
	echo "error: herd not found on PATH. Install Laravel Herd and open a new shell." >&2
	exit 1
fi

echo "→ stop Herd app process (if running)"
herd processes:stop app 2>/dev/null || true

for alias in "${TENANT_ALIASES[@]}"; do
	echo "→ herd unlink ${alias}"
	herd unlink "$alias" 2>/dev/null || true
done

echo "→ herd unlink ${SITE_NAME}"
herd unlink "$SITE_NAME" 2>/dev/null || true

echo "→ remove storage/"
rm -rf storage

echo
echo "Tear down complete. Confirm with: herd links"

#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=site.sh
source "$root/scripts/site.sh"
cd "$root"

if ! command -v herd >/dev/null 2>&1; then
	echo "error: herd not found on PATH. Install Laravel Herd and open a new shell." >&2
	exit 1
fi

echo "→ stop Herd app servers for this example"
stop_herd_app_servers "$root"

echo "→ herd unlink ${SITE_NAME}"
herd unlink "$SITE_NAME" 2>/dev/null || true

echo "→ remove storage/"
rm -rf storage

echo
echo "Tear down complete. Confirm with: herd links"

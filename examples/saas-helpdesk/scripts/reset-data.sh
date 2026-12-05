#!/usr/bin/env bash
# Wipe local SQLite so the next start migrates and seeds again.
# Does not unlink Herd sites or tenant aliases — use teardown.sh for that.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=site.sh
source "$root/scripts/site.sh"
cd "$root"

echo "→ stop Herd app servers for this example"
stop_herd_app_servers "$root"

echo "→ remove storage/"
rm -rf storage

echo "Data reset. Next request to http://${SITE_NAME}.test/ will migrate and seed again."

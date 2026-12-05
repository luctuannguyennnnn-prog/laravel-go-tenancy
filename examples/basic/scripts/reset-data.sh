#!/usr/bin/env bash
# Wipe local SQLite so the next start migrates and seeds again.
# Does not unlink Herd sites or tenant aliases — use teardown.sh for that.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

echo "→ remove storage/"
rm -rf storage

echo "Data reset. Next request to http://tenancy-basic.test/ will migrate and seed again."

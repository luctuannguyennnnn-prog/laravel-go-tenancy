#!/usr/bin/env bash
# Register this example as a Laravel Herd site and tidy the Go module.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=site.sh
source "$root/scripts/site.sh"

cd "$root"

if ! command -v herd >/dev/null 2>&1; then
	echo "error: herd not found on PATH. Install Laravel Herd and open a new shell." >&2
	exit 1
fi

echo "→ go mod tidy"
go mod tidy

echo "→ herd link ${SITE_NAME}"
herd link "$SITE_NAME"

echo "→ herd which"
if ! driver="$(herd which 2>/dev/null)" || [[ -z "${driver// }" ]]; then
	echo "error: this directory is not a Herd site (herd which returned empty)." >&2
	exit 1
fi
echo "  driver: $driver"

# Drop every long-lived go run (one per linked hostname) so the first hit is fresh.
echo "→ stop Herd app servers for this example"
stop_herd_app_servers "$root"

cat <<EOF

Setup complete. Open:
  central  http://${SITE_NAME}.test/
  acme     http://acme.${APEX}.test/
  beta     http://beta.${APEX}.test/
(first request migrates, seeds tenants, and creates Herd aliases)

Tear down later with: ./scripts/teardown.sh
EOF



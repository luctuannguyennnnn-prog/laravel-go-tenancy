# Shared Herd site settings for the path example (single site; tenants are path prefixes).
APEX=laravel-go-tenancy-example-path.com
SITE_NAME="${APEX}"
TENANT_ALIASES=()

stop_herd_app_servers() {
	local root="${1:-}"
	if command -v herd >/dev/null 2>&1; then
		herd processes:stop app 2>/dev/null || true
	fi
	if [[ -n "$root" ]]; then
		pkill -f "$root" 2>/dev/null || true
	fi
	local cfg="${HOME}/Library/Application Support/Herd/config/app-servers.json"
	if [[ -f "$cfg" ]] && command -v python3 >/dev/null 2>&1; then
		SITE_NAME="$SITE_NAME" APP_SERVERS_JSON="$cfg" python3 - <<'PY'
import json, os
from pathlib import Path
p = Path(os.environ["APP_SERVERS_JSON"])
name = os.environ["SITE_NAME"]
data = json.loads(p.read_text())
sites = data.get("sites") or {}
if name in sites:
    del sites[name]
    data["sites"] = sites
    p.write_text(json.dumps(data))
PY
	fi
}

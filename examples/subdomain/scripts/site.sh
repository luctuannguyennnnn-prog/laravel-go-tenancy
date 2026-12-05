APEX=laravel-go-tenancy-example-subdomain.com
SITE_NAME="${APEX}"
TENANT_ALIASES=(acme.laravel-go-tenancy-example-subdomain.com beta.laravel-go-tenancy-example-subdomain.com)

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
		SITE_NAME="$SITE_NAME" TENANT_ALIASES="${TENANT_ALIASES[*]}" APP_SERVERS_JSON="$cfg" python3 - <<'PY'
import json, os
from pathlib import Path
p = Path(os.environ["APP_SERVERS_JSON"])
names = {os.environ["SITE_NAME"], *os.environ.get("TENANT_ALIASES", "").split()}
names = {n for n in names if n}
data = json.loads(p.read_text())
sites = data.get("sites") or {}
changed = False
for key in list(sites):
    if key in names:
        del sites[key]
        changed = True
if changed:
    data["sites"] = sites
    p.write_text(json.dumps(data))
PY
	fi
}

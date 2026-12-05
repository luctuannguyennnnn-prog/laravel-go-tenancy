# Shared Herd site settings for the saas-helpdesk example.
# Keep SITE_NAME / tenant aliases in sync with app.go (apex / centralHost) and .env (APP_URL).
# Herd appends .test: SITE_NAME → http://laravel-go-tenancy-example-saas-helpdesk.com.test/
APEX=laravel-go-tenancy-example-saas-helpdesk.com
SITE_NAME="${APEX}"
TENANT_ALIASES=(acme."${APEX}" beta."${APEX}")

# stop_herd_app_servers stops every Herd Go upstream for this example.
# Herd runs one process per linked site name (central + each tenant alias);
# `herd processes:stop app` only stops one of them.
# Binaries are often go-build cache paths, so matching on $root alone misses them —
# kill by the listen ports recorded in Herd's app-servers.json, then drop those entries.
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
import json, os, signal, subprocess
from pathlib import Path

p = Path(os.environ["APP_SERVERS_JSON"])
names = {os.environ["SITE_NAME"], *os.environ.get("TENANT_ALIASES", "").split()}
names = {n for n in names if n}
data = json.loads(p.read_text())
sites = data.get("sites") or {}
changed = False
pids = set()
for key in list(sites):
    if key not in names:
        continue
    upstream = str((sites.get(key) or {}).get("upstream") or "")
    port = upstream.rsplit(":", 1)[-1].strip()
    if port.isdigit():
        try:
            out = subprocess.check_output(
                ["lsof", f"-iTCP:{port}", "-sTCP:LISTEN", "-t"],
                text=True,
                stderr=subprocess.DEVNULL,
            )
            pids.update(int(x) for x in out.split() if x.isdigit())
        except (subprocess.CalledProcessError, FileNotFoundError):
            pass
    del sites[key]
    changed = True
for pid in sorted(pids):
    try:
        os.kill(pid, signal.SIGTERM)
    except ProcessLookupError:
        pass
if changed:
    data["sites"] = sites
    p.write_text(json.dumps(data))
PY
	fi
	# Drop FDs on replaced SQLite files (e.g. after rm -rf storage while a
	# process survived) by killing anything still holding $root/storage/*.
	if [[ -n "$root" ]] && command -v lsof >/dev/null 2>&1; then
		local storage="${root}/storage"
		if [[ -d "$storage" ]]; then
			# shellcheck disable=SC2038
			find "$storage" -maxdepth 1 -type f -print0 2>/dev/null \
				| xargs -0 lsof -t 2>/dev/null \
				| sort -u \
				| xargs kill 2>/dev/null \
				|| true
		fi
	fi
}

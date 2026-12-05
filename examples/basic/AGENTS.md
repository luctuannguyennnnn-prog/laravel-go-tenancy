# Example app agents

- Local module replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Human setup/usage: [docs/examples.md](../../docs/examples.md)
- Scripts: `./scripts/setup.sh`, `./scripts/reset-data.sh`, `./scripts/teardown.sh` (shared names in `scripts/site.sh`)
- Prefer Herd to start the app (`go run .` on request). Do not hardcode `SERVER_PORT` in `Options.Env` — omit `Options.Env` so process env + `.env` apply.
- Herd: one process per linked hostname. `stop_herd_app_servers` in `scripts/site.sh` must kill by listen port (and `storage/` FDs), not only `pkill -f` on the project path — otherwise a tenant host can keep reading a deleted SQLite inode after reset.
- Identification: `pkg.ByDomain()` (full hostname)
- Apex: `laravel-go-tenancy-example-basic.com` (central `….com.test`; tenants `acme.` / `beta.` + apex → `.test` aliases when Herd is active)
- Keep `SITE_NAME` / tenant aliases aligned across `scripts/site.sh`, `app.go` (`apex` / `centralHost`), and `.env` (`APP_URL`)
- Keep central and tenant routes from conflicting on the same method+path without `pkg.OnCentral` / `Domain(...)` or distinct paths.
- Run `go test ./...` here; CI runs every `examples/*/` module
- SQLite under `storage/` is gitignored; safe to delete between runs.

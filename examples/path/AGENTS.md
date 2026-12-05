# Path example agents

- Local replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Herd: one process per linked hostname (or the single site). `scripts/site.sh` → `stop_herd_app_servers` kills by Herd listen port and any process holding `storage/` FDs (go-build cache binaries miss a path-only pkill). Always use setup/reset-data/teardown after wiping SQLite.
- Identification: `pkg.ByPath()` with `Prefix("{tenant}")` (lookup by tenant id)
- Single Herd site (`scripts/site.sh`); no per-tenant aliases
- Keep `APEX` aligned across `site.sh`, `app.go` (`apex` / `centralHost`), `.env`
- Run `go test ./...` in this module; CI runs it from `.github/workflows/ci.yml`

# domain-or-subdomain example agents

- Local replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Herd: one process per linked hostname (or the single site). `scripts/site.sh` → `stop_herd_app_servers` kills by Herd listen port and any process holding `storage/` FDs (go-build cache binaries miss a path-only pkill). Always use setup/reset-data/teardown after wiping SQLite.
- Apex: `laravel-go-tenancy-example-domain-or-subdomain.com` — keep `scripts/site.sh`, `app.go`, and `.env` aligned
- Run `go test ./...` in this module; CI runs every `examples/*/` module

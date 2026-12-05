# Example app agents

- Local module replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Human setup/usage: [docs/examples.md](../../docs/examples.md) and this module’s [README.md](README.md)
- Scripts: `./scripts/setup.sh`, `./scripts/reset-data.sh`, `./scripts/teardown.sh` (shared names in `scripts/site.sh`)
- Prefer Herd to start the app (`go run .` on request). Do not hardcode `SERVER_PORT` in `Options.Env` — omit `Options.Env` so process env + `.env` apply.
- Herd: one process per linked hostname. `stop_herd_app_servers` in `scripts/site.sh` must kill by listen port (and `storage/` FDs), not only `pkill -f` on the project path — otherwise a tenant host can keep reading a deleted SQLite inode after reset.
- Product story: multi-tenant support desk (central marketing/signup vs per-org ticket inbox)
- Identification: `pkg.PreventCentral()` + `pkg.BySubdomain()`; central via `pkg.OnCentral`
- Apex: `laravel-go-tenancy-example-saas-helpdesk.com` (central `….com.test`; tenants `acme.` / `beta.` + apex → `.test` aliases when Herd is active)
- Keep `SITE_NAME` / tenant aliases aligned across `scripts/site.sh`, `app.go` (`apex` / `centralHost`), and `.env` (`APP_URL`)
- Tenant migration: `tickets` (subject, body, status). Seeded orgs `acme` and `beta` with distinct subjects for isolation tests.
- Central `/tickets` lists/closes tickets across tenant DBs via `pkg.Run`. Floating **DB** debug dialog dumps the active connection’s tables.
- Demo form POSTs use `Without(ValidateCSRFToken{})` for simplicity; production apps should keep CSRF.
- Run `go test ./...` here; CI runs every `examples/*/` module
- SQLite under `storage/` is gitignored; safe to delete between runs.

# Example app agents

- Local module replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Human setup/usage: [docs/examples.md](../../docs/examples.md)
- Scripts: `./scripts/setup.sh`, `./scripts/reset-data.sh`, `./scripts/teardown.sh` (shared names in `scripts/site.sh`)
- Prefer Herd to start the app (`go run .` on request). Do not hardcode `SERVER_PORT` in `Options.Env` — omit `Options.Env` so process env + `.env` apply.
- Seeded tenants: `acme.example.com` / `beta.example.com` → `.test` aliases when Herd is active
- Keep `SITE_NAME` / tenant aliases aligned across `scripts/site.sh`, `main.go` (`centralHost`), and `.env` (`APP_URL`)
- Keep central and tenant routes from conflicting on the same method+path without `Domain(...)` or distinct paths.
- SQLite under `storage/` is gitignored; safe to delete between runs.

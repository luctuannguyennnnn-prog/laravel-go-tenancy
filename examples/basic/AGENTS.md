# Example app agents

- Local module replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Human setup/usage: [docs/examples.md](../../docs/examples.md)
- Register the Herd site before first run: `herd link tenancy-basic` (central host `tenancy-basic.test`)
- Prefer Herd to start the app (`go run .` on request). Do not hardcode `SERVER_PORT` in `Options.Env` — omit `Options.Env` so process env + `.env` apply.
- Seeded tenants: `acme.example.com` / `beta.example.com` → `.test` aliases when Herd is active
- Keep central and tenant routes from conflicting on the same method+path without `Domain(...)` or distinct paths.
- SQLite under `storage/` is gitignored; safe to delete between runs.
- Tear down: `herd unlink` tenant aliases + `tenancy-basic`, then `rm -rf storage` (see docs/examples.md).

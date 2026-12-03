# Example app agents

- Local module replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Run: `go mod tidy && go run .` (listens on `127.0.0.1:3847`)
- Central: `http://localhost:3847/` — tenants: `http://acme.localhost:3847/app`, `http://beta.localhost:3847/app`
- Keep central and tenant routes from conflicting on the same method+path without `Domain(...)` or distinct paths.
- SQLite files under `storage/` are gitignored; safe to delete between runs.

# Path example agents

- Local replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Identification: `pkg.ByPath()` with `Prefix("{tenant}")` (lookup by tenant id)
- Single Herd site (`scripts/site.sh`); no per-tenant aliases
- Keep `APEX` aligned across `site.sh`, `app.go` (`apex` / `centralHost`), `.env`
- Run `go test ./...` in this module; CI runs it from `.github/workflows/ci.yml`

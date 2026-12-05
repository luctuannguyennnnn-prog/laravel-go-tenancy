# domain-or-subdomain example agents

- Local replace: `github.com/martinshaw/laravel-go-tenancy => ../..`
- Apex: `laravel-go-tenancy-example-domain-or-subdomain.com` — keep `scripts/site.sh`, `app.go`, and `.env` aligned
- Run `go test ./...` in this module; CI runs every `examples/*/` module

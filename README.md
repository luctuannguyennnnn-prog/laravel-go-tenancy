# <img src="docs/assets/logo.svg" alt="" width="28" height="28" /> laravel-go-tenancy

[![CI](https://github.com/martinshaw/laravel-go-tenancy/actions/workflows/ci.yml/badge.svg)](https://github.com/martinshaw/laravel-go-tenancy/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/martinshaw/laravel-go-tenancy.svg)](https://pkg.go.dev/github.com/martinshaw/laravel-go-tenancy)
[![Release](https://img.shields.io/github/v/release/martinshaw/laravel-go-tenancy)](https://github.com/martinshaw/laravel-go-tenancy/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/martinshaw/laravel-go-tenancy)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-GitHub%20Pages-5f6b3c)](https://martinshaw.github.io/laravel-go-tenancy/)

Multi-tenancy for [Laravel Go](https://laravel.com/go). Identify a tenant from the request, initialize a request-scoped tenant context, and keep tenant data isolated (by default with a dedicated database and pooled connections per tenant).

**Module:** `github.com/martinshaw/laravel-go-tenancy`

## Install

```bash
go get github.com/martinshaw/laravel-go-tenancy
```

List the package in `bootstrap/app.go`:

```go
import (
    laravel "go.laravel.com"
    "go.laravel.com/db"
    "go.laravel.com/db/postgres"

    "github.com/martinshaw/laravel-go-tenancy"
)

Packages: []laravel.Package{
    tenancy.New(func(cfg *tenancy.Config) {
        cfg.Drivers = []db.Driver{postgres.Driver} // same as Options.Drivers
        cfg.CentralDomains = []string{"localhost", "example.com"}
        cfg.TenantMigrations = tenantMigrations.All
    }),
},
```

Run central migrations (`tenants`, `domains` tables are registered by the package):

```bash
laravel migrate
```

## Quick start

1. Create a tenant and domain (single-domain mode shown):

```go
pkg := tenancy.From(ctx)
domain := "acme.example.com"
tenant := models.Tenant{ID: "acme", Domain: &domain}
if err := pkg.CreateTenant(ctx, &tenant); err != nil {
    return err
}
// On Laravel Herd (APP_ENV=local), *tenant.Domain will become "acme.example.com.test"
// when Herd is available so local redirects use the real hostname. See docs/herd.md.
```

2. Register central and tenant routes. When both use the same method+path,
   scope central hosts with `OnCentral` (covers every `CentralDomains` entry):

```go
pkg.OnCentral(route, func(route *routing.Router) {
    route.Get("/", central.Home)
})

route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
    route.Get("/", home.Show)
})
```

Or enable early identification and mark route modes:

```go
tenancy.New(func(cfg *tenancy.Config) {
    cfg.Identification.EarlyIdentification = true
    // DefaultRouteMode is tenant (fail closed). Mark exceptions:
})
route.Middleware(pkg.CentralRoute()).Get("/", central.Home)
route.Middleware(pkg.UniversalRoute()).Get("/status", status.Show)
route.Get("/app", tenant.Home) // unmarked → tenant required
```

Use `pkg.Universal()` on a single route when you want identify-or-continue without enabling early identification globally.

3. Inside a tenant request, queries use that tenant’s database pool. Use `tenancy.Central(ctx)` only when you intentionally need the central database.

## Security and isolation

- **Fail-closed:** unknown hosts, paths, or headers are denied (404 by default).
- **Multi-database (default):** each tenant gets its own DB; pooled `db.Open` connections are keyed by tenant id and closed on delete.
- **Single-database (opt-in):** `tenancy.BelongsToTenant` refuses to query without a tenant in context.
- **Cache / files / sessions / queues:** bootstrappers namespace keys and paths by tenant id; path helpers reject `..` escapes.
- **Central access:** only via `tenancy.Central(ctx)` after the database bootstrapper has run.

## Examples

Runnable Herd demos live under `examples/` (saas-helpdesk product demo;
  domain, path, subdomain, domain-or-subdomain, request-data, origin). Each
  module has tests; CI runs
them. Setup and usage: **[docs/examples.md](docs/examples.md)**.

## Documentation

Canonical guides live in [docs/](docs/). The [`pages/`](pages/) site publishes
them to GitHub Pages on each release:
https://martinshaw.github.io/laravel-go-tenancy/

- [Introduction](docs/introduction.md)
- [How it works](docs/how-it-works.md)
- [Getting started](docs/getting-started.md)
- [Configuration](docs/configuration.md)
- [Security and isolation](docs/security.md)
- [Tenants and domains](docs/tenants-and-domains.md)
- [Identification](docs/identification.md)
- [Bootstrappers](docs/bootstrappers.md)
- [Multi-database tenancy](docs/multi-database.md)
- [Single-database tenancy](docs/single-database.md)
- [Events and pipelines](docs/events.md)
- [Commands](docs/commands.md)
- [Testing](docs/testing.md)
- [Laravel Herd local aliases](docs/herd.md)
- [Example applications](docs/examples.md)

## Requirements

- Go 1.27+
- Laravel Go (`go.laravel.com`)

## License

MIT

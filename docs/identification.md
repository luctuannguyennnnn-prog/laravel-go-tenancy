# Identification

Pick how each HTTP request maps to a tenant before any tenant-scoped query runs.
Start with domain or subdomain for browser apps; reserve header/query/cookie
identification for trusted API clients. Pair domain-style middleware with
`PreventCentral` so <abbr title="hostnames that belong to the shared application, never to a tenant">central</abbr>
hosts cannot enter tenant route groups by accident.

| Helper | Source |
| --- | --- |
| `pkg.ByDomain()` | Full hostname |
| `pkg.BySubdomain()` | Subdomain of a central domain |
| `pkg.ByDomainOrSubdomain()` | Subdomain if applicable, else full host |
| `pkg.ByPath()` | `{tenant}` path parameter |
| `pkg.ByRequestData()` | Header, then query, then cookie |
| `pkg.ByOriginHeader()` | Host of the `Origin` header |
| `pkg.PreventCentral()` | Blocks central hosts on tenant groups |
| `pkg.Universal()` | Identify when possible; continue centrally on miss |
| `pkg.EarlyIdentify()` | Early ID middleware (prefer config flag below) |
| `pkg.CentralRoute()` | Mark route as central (early ID) |
| `pkg.TenantRoute()` | Mark route as tenant-required (early ID) |
| `pkg.UniversalRoute()` | Mark route as universal (early ID) |
| `pkg.EnsureTenant()` | Deny if tenancy was not initialized |

```go
route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
    // tenant routes
})
```

Runnable Herd demos for each helper live under `examples/` (see
[Examples](examples.md)).

Resolvers can cache successful lookups when `TENANCY_RESOLVER_CACHE=true`.
Invalidate with `identification.InvalidateTenant` after updates.

## Early identification

Opt in so tenancy initializes on the Web and API stacks **after** the router
matches a route (path parameters are available):

```go
tenancy.New(func(cfg *tenancy.Config) {
    cfg.Identification.EarlyIdentification = true
    cfg.Identification.EarlyStrategy = identification.StrategyDomain // or path, subdomain, …
    cfg.Identification.DefaultRouteMode = identification.ModeTenant  // fail-closed
})
```

Or set `TENANCY_EARLY_IDENTIFICATION=true`, `TENANCY_EARLY_STRATEGY`, and
`TENANCY_DEFAULT_ROUTE_MODE`.

Mark routes that should not follow the default mode:

```go
route.Middleware(pkg.CentralRoute()).Get("/", centralHome)
route.Middleware(pkg.UniversalRoute()).Get("/status", status)
route.Middleware(pkg.TenantRoute()).Get("/app", tenantApp)
// unmarked routes use DefaultRouteMode (default: tenant)
```

With early identification enabled, prefer mode markers over stacking
`ByDomain` / `ByPath` on the same routes (re-init would fail).

## Universal routes

Two options:

1. **Per route** without early ID: `route.Middleware(pkg.Universal()).Get(...)`.
2. **Early ID**: set `DefaultRouteMode` to `universal`, or mark routes with
   `pkg.UniversalRoute()`.

Unknown hosts continue in the central context instead of returning 404.
Tenant-only sections can still use `pkg.TenantRoute()` or `pkg.EnsureTenant()`.

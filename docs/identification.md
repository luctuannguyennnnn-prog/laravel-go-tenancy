# Identification

Middleware resolves a tenant, then calls `Initialize`.

| Helper | Source |
| --- | --- |
| `pkg.ByDomain()` | Full hostname |
| `pkg.BySubdomain()` | Subdomain of a central domain |
| `pkg.ByDomainOrSubdomain()` | Subdomain if applicable, else full host |
| `pkg.ByPath()` | `{tenant}` path parameter |
| `pkg.ByRequestData()` | Header, then query, then cookie |
| `pkg.ByOriginHeader()` | Host of the `Origin` header |
| `pkg.PreventCentral()` | Blocks central hosts on tenant groups |

Always pair domain-style middleware with `PreventCentral` on tenant-only route groups.

```go
route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
    // tenant routes
})
```

Resolvers can cache successful lookups when `TENANCY_RESOLVER_CACHE=true`. Invalidate with `identification.InvalidateTenant` after updates.

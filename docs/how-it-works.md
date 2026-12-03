# How it works

For a typical multi-database domain request:

1. A request hits a route that uses identification middleware (for example `ByDomain`).
2. The middleware normalizes the hostname and looks up the tenant on the **central** database.
3. On failure, the request is denied (default HTTP 404).
4. On success, `Package.Initialize` stores the tenant on the context and runs bootstrappers in order.
5. The database bootstrapper binds a pooled tenant `*db.DB` with `conn.Context(ctx)` so default queries use that tenant’s database.
6. The handler runs fully in the tenant context.
7. Optional `tenancy.End(ctx)` reverts bootstrappers (useful in commands and tests).

Manual initialization works the same way outside HTTP:

```go
err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
    // tenant-scoped work
    return nil
})
```

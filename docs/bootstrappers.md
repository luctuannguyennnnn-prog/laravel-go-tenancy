# Bootstrappers

Bootstrappers run on `Initialize` and revert in reverse order on `End`.

| Bootstrapper | Behavior |
| --- | --- |
| `bootstrappers.Database` | Pooled tenant DB via `db.Open` + `Context` |
| `bootstrappers.Cache` | Tenant-prefixed `*cache.Cache` on context |
| `bootstrappers.Filesystem` | `tenants/{id}/` storage prefix |
| `bootstrappers.Queue` | Exposes tenant id for job metadata |
| `bootstrappers.Session` | Session key namespace `tenant:{id}` |

Custom bootstrapper:

```go
type Bootstrapper interface {
    Bootstrap(ctx context.Context, tenant Tenant) (context.Context, error)
    Revert(ctx context.Context) context.Context
}
```

Do not store the current tenant in package-level variables—keep state on the returned context.

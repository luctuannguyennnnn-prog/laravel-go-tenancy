# Events and pipelines

Event structs live in package `events`:

- `TenantCreated`
- `TenantDeleted`
- `TenancyInitialized`
- `TenancyEnded`

Lifecycle work uses an ordered **pipeline** (`pipeline.Run`) rather than relying solely on model events, so create/migrate/delete stay explicit and testable.

```go
tenancy.New(func(cfg *tenancy.Config) {
    cfg.CreatePipeline = []tenancy.Job{
        // your jobs...
    }
})
```

Jobs implement:

```go
type Job interface {
    Name() string
    Handle(ctx context.Context, tenant Tenant) error
}
```

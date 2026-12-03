# Commands

| Command | Description |
| --- | --- |
| `tenants:list` | List tenants |
| `tenants:migrate` | Migrate tenant databases |
| `tenants:migrate-fresh` | Drop all tables on each tenant DB and remigrate |
| `tenants:seed` | Run `Config.TenantSeed` in each tenant context |

Filter tenants:

```bash
laravel tenants:migrate --tenants=acme,beta
```

Concurrency is capped by `TENANCY_MIGRATE_CONCURRENCY` (goroutine worker pool).

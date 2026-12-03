# Tenants and domains

## Tenant model

Central table `tenants`:

- `id` (string primary key — choose UUIDs or slugs in your app)
- `domain` (nullable, unique; used in single-domain mode)
- `data` (JSON bag for `tenancy_db_name`, `tenancy_db_url`, and your attributes)
- timestamps

```go
tenant := models.Tenant{ID: id}
tenant.SetDatabaseName("tenantacme")
```

## Domains

Multi-domain mode uses the `domains` table (`domain`, `tenant_id`). Create with:

```go
err := pkg.CreateDomain(ctx, tenant.ID, "acme.example.test")
```

Single-domain mode (`Identification.SingleDomainTenants = true`) stores the hostname on `tenants.domain` and skips the domains table for lookups.

Central domains listed in `CentralDomains` can never be assigned to tenants.

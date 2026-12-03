# Multi-database tenancy

Default mode. Each tenant has a database URL derived from:

1. `data.tenancy_db_url` if set, else
2. `TENANCY_DATABASE_TEMPLATE_URL` / `DATABASE_URL` with `{database}` or path rewrite, using `data.tenancy_db_name` or `NamePrefix + tenantID`

## Pooling

`database.Pool` keeps one `*db.DB` per tenant id with `MaxConnectionsPerTenant` (default 5). Connections open lazily. `DeleteTenant` closes the pool entry before dropping the database.

## Managers

`database.ManagerFor` selects Postgres, MySQL/MariaDB, or SQLite managers from the template URL scheme. SQLite treats each tenant as a separate file; create is a no-op until first connect.

## Provisioning

`CreateTenant` (when `AutoProvision`) runs:

1. `CreateDatabase`
2. `MigrateDatabase` with `Config.TenantMigrations`

Override with `Config.CreatePipeline` / `DeletePipeline`.

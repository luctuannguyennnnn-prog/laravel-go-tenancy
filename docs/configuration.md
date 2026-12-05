# Configuration

Settings come from environment variables and `tenancy.New(func(cfg *Config) { ... })`. Code configurators run after env values.

## Environment

| Variable | Purpose |
| --- | --- |
| `TENANCY_CENTRAL_DOMAINS` | Comma-separated central hostnames |
| `TENANCY_DATABASE_TEMPLATE_URL` | Tenant URL template; use `{database}` |
| `TENANCY_DATABASE_NAME_PREFIX` | Prefix for generated DB names (default `tenant`) |
| `TENANCY_DATABASE_MAX_CONNECTIONS` | Pool size per tenant (default `5`) |
| `TENANCY_MIGRATE_CONCURRENCY` | Parallelism for tenant migrate commands (default `4`) |
| `TENANCY_SINGLE_DATABASE` | Enable single-DB mode |
| `TENANCY_HEADER` | Request-data header (default `X-Tenant`) |
| `TENANCY_QUERY_PARAMETER` | Query key (default `tenant`) |
| `TENANCY_COOKIE` | Cookie name (default `tenant`) |
| `TENANCY_PATH_PARAMETER` | Path parameter (default `tenant`) |
| `TENANCY_TENANT_COLUMN` | Lookup column for path/request data (default `id`) |
| `TENANCY_RESOLVER_CACHE` | Cache successful resolves |
| `TENANCY_SINGLE_DOMAIN_TENANTS` | Store domain on `tenants.domain` |
| `TENANCY_EARLY_IDENTIFICATION` | Register early identify on Web/API stacks |
| `TENANCY_EARLY_STRATEGY` | Early/universal strategy (`domain`, `subdomain`, `domain_or_subdomain`, `path`, `request_data`, `origin`) |
| `TENANCY_DEFAULT_ROUTE_MODE` | Unmarked route mode (`tenant`, `central`, `universal`) |
| `TENANCY_HERD_ALIASES` | Automatic Laravel Herd domain rewrite/aliases (default `true`; effective when Herd is detected) |
| `TENANCY_HERD_BINARY` | Herd CLI name or path (default `herd`) |
| `TENANCY_HERD_TLD` | Local TLD appended to tenant hosts (default `test`) |
| `TENANCY_HERD_ENVIRONMENTS` | Comma-separated `APP_ENV` values where Herd aliases run (default `local` only) |

## Important fields

- `Drivers` — required for multi-database mode
- `TenantMigrations` — migrations applied to each tenant database
- `TenantSeed` — optional function for `tenants:seed`
- `Bootstrappers` — override the default set
- `CreatePipeline` / `DeletePipeline` — replace default provision/teardown jobs
- `AutoProvision` / `AutoTeardown` — default `true`
- `Identification.EarlyIdentification` — opt-in early ID (default `false`)
- `Identification.EarlyStrategy` — how early/universal resolve (default `domain`)
- `Identification.DefaultRouteMode` — unmarked routes (default `tenant`, fail closed)
- `Herd` — local Laravel Herd aliases; see [Herd](herd.md)

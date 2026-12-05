# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> Path identification example

Identifies tenants from a `/{tenant}/…` path parameter via `pkg.ByPath()`.

One Herd site is enough — tenants share the central hostname and differ only
by path. See **[docs/examples.md](../../docs/examples.md)** and
**[docs/identification.md](../../docs/identification.md)**.

## Quick start

```bash
cd examples/path
./scripts/setup.sh
```

| Role | URL |
| --- | --- |
| Central | http://laravel-go-tenancy-example-path.com.test/ |
| Tenant `acme` | http://laravel-go-tenancy-example-path.com.test/acme/ |
| Tenant `beta` | http://laravel-go-tenancy-example-path.com.test/beta/ |

```bash
./scripts/reset-data.sh
./scripts/teardown.sh
go test ./...
```

Herd may keep a separate Go process per linked hostname. After wiping `storage/`,
use `./scripts/reset-data.sh` or `./scripts/teardown.sh` so every upstream drops
stale SQLite file handles (same path, new inode).


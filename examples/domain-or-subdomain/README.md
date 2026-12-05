# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> domain-or-subdomain identification example

Tries subdomain of the central apex, then full hostname via `pkg.ByDomainOrSubdomain()`.

See **[docs/examples.md](../../docs/examples.md)** and
**[docs/identification.md](../../docs/identification.md)**.

```bash
cd examples/domain-or-subdomain
./scripts/setup.sh
go test ./...
./scripts/reset-data.sh
./scripts/teardown.sh
```

Herd may keep a separate Go process per linked hostname. After wiping `storage/`,
use `./scripts/reset-data.sh` or `./scripts/teardown.sh` so every upstream drops
stale SQLite file handles (same path, new inode).


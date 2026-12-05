# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> subdomain identification example

Identifies tenants from the subdomain of the central apex via `pkg.BySubdomain()`.

See **[docs/examples.md](../../docs/examples.md)** and
**[docs/identification.md](../../docs/identification.md)**.

```bash
cd examples/subdomain
./scripts/setup.sh
go test ./...
./scripts/reset-data.sh
./scripts/teardown.sh
```

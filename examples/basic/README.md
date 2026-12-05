# Basic tenancy example

Minimal multi-database domain-identification demo for Laravel Herd.

Full instructions: **[docs/examples.md](../../docs/examples.md)** (Basic section).

```bash
cd examples/basic
./scripts/setup.sh
# open http://tenancy-basic.test/

./scripts/reset-data.sh   # optional: wipe SQLite and reseed on next request
./scripts/teardown.sh     # unlink Herd site + aliases, remove storage/
```

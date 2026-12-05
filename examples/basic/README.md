# Basic tenancy example

Minimal multi-database domain-identification demo for Laravel Herd.

Setup, usage, and tear down: **[docs/examples.md](../../docs/examples.md)**
(Basic section).

```bash
cd examples/basic
go mod tidy
herd link tenancy-basic
# open http://tenancy-basic.test/

# later, remove the site and local data:
# herd unlink acme.example.com; herd unlink beta.example.com
# herd unlink tenancy-basic
# rm -rf storage
```

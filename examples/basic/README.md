# Basic tenancy example

Minimal Laravel for Go app demonstrating multi-database domain identification.

```bash
cd examples/basic
go mod tidy
go run .
```

Then open:

- `http://localhost:3847/` — central
- `http://acme.localhost:3847/app` — tenant acme
- `http://beta.localhost:3847/app` — tenant beta

SQLite files are written under `storage/`.

# Example applications

Runnable demos that show how to wire `laravel-go-tenancy` into a Laravel for
Go app. Each example lives under `examples/` as its **own Go module** (with a
local `replace` to the library at the repo root) so you can add more demos
without changing the published module path.

These examples target [Laravel Herd](https://herd.laravel.com): Herd builds and
starts the app on demand when you open the `.test` site. See also
[Laravel Herd local aliases](herd.md) for how tenant hostnames become site
aliases.

## Prerequisites

- [Laravel Herd](https://herd.laravel.com) with the Go runtime installed
  (Herd → Settings → Runtimes → Go)
- Go 1.27+ on your `PATH` (Herd can install this)
- This repository cloned locally

## Basic (`examples/basic`)

Minimal **multi-database** app with **domain** identification and automatic
Herd aliases for tenant hosts.

Site name and tenant aliases are defined in
`examples/basic/scripts/site.sh` (keep in sync with `main.go` / `.env`).

### Setup

```bash
cd examples/basic
./scripts/setup.sh
```

The script runs `go mod tidy`, `herd link tenancy-basic` (site at
`http://tenancy-basic.test`), and checks `herd which` for a Go driver.

### Use

Open the central site (Herd runs `go run .` on first request):

- Central: [http://tenancy-basic.test/](http://tenancy-basic.test/)

On startup the example migrates SQLite under `storage/`, seeds tenants `acme`
and `beta` with domains `acme.example.com` / `beta.example.com`, and — when
Herd aliases are active — rewrites them to `.test` and runs `herd link` for
each:

- Tenant acme: [http://acme.example.com.test/app](http://acme.example.com.test/app)
- Tenant beta: [http://beta.example.com.test/app](http://beta.example.com.test/app)

You should see `tenant acme — hello from acme` (and the same for beta).

List aliases:

```bash
herd links
```

### Reset data

Wipe local SQLite so the next start migrates and seeds again (Herd links stay):

```bash
cd examples/basic
./scripts/reset-data.sh
```

### Tear down

Remove the Herd site, tenant aliases, and local database files:

```bash
cd examples/basic
./scripts/teardown.sh
```

Confirm with `herd links` — `tenancy-basic`, `acme.example.com`, and
`beta.example.com` should no longer point at this directory.

### Without opening the browser first

You can still start the process yourself after setup:

```bash
cd examples/basic
go run .
```

Prefer letting Herd start it via the `.test` URL so `SERVER_PORT` comes from
Herd’s proxy.

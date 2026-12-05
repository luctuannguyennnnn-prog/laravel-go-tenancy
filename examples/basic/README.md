# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> Basic tenancy example

Minimal **multi-database** demo of [`laravel-go-tenancy`](../..) on
[Laravel Herd](https://herd.laravel.com). It identifies tenants by **full
hostname**, stores each tenant in its own SQLite file, and creates Herd site
aliases for tenant hosts when you run under Herd with `APP_ENV=local`.

Library-wide example notes also live in
**[docs/examples.md](../../docs/examples.md)**. Herd alias behaviour is
documented in **[docs/herd.md](../../docs/herd.md)**.

## Prerequisites

- [Laravel Herd](https://herd.laravel.com) with the Go runtime enabled
  (Herd → Settings → Runtimes → Go)
- Go 1.27+ on your `PATH` (Herd can install this)
- This repository cloned locally

This directory is its **own Go module** (`replace` → `../..`), so you can run
and tidy it without changing the published library module path.

## Quick start

```bash
cd examples/basic
./scripts/setup.sh
```

Then open the central site (Herd runs `go run .` on first request):

| Role | URL |
| --- | --- |
| Central | http://laravel-go-tenancy-example-basic.com.test/ |
| Tenant `acme` | http://acme.laravel-go-tenancy-example-basic.com.test/ |
| Tenant `beta` | http://beta.laravel-go-tenancy-example-basic.com.test/ |

Expected responses:

- Central: `central app — open acme.…test or beta.…test`
- Acme: `tenant acme — hello from acme`
- Beta: `tenant beta — hello from beta`

Confirm Herd links:

```bash
herd links
```

You should see `laravel-go-tenancy-example-basic.com` plus
`acme.` / `beta.` aliases pointing at this directory.

## What it demonstrates

| Piece | In this example |
| --- | --- |
| Package install | `tenancy.New(...)` in `Packages` |
| Central hosts | `CentralDomains = []string{"laravel-go-tenancy-example-basic.com.test"}` |
| Identification | `PreventCentral` + `ByDomain` (single-domain tenants) |
| Isolation | Multi-DB SQLite under `storage/` (`t{acme,beta}`, central DB) |
| Tenant schema | `notes` table via `TenantMigrations` |
| Local Herd | Domains rewritten to `.test` and `herd link` on create |

On startup the app:

1. Migrates the central SQLite DB (`storage/central.sqlite`)
2. Seeds tenants `acme` / `beta` with production-style domains
   `acme.laravel-go-tenancy-example-basic.com` and
   `beta.laravel-go-tenancy-example-basic.com`
3. When Herd aliases are active, rewrites those to `….test` and runs
   `herd link` for each so the tenant URLs above resolve

## Routing

Central and tenant both use `/`. They do not conflict because central `/` is
registered with `pkg.OnCentral` (Domain-scoped for each `CentralDomains` host)
while tenant `/` is on the any-host table with tenancy middleware. The router
prefers a matching domain host, then falls through.

Early identification is **not** required for this layout. Prefer
`pkg.OnCentral` / `Domain(...)` (or distinct paths) when central and tenant
share a method+path without early ID.

## Hostnames (keep in sync)

Apex and Herd link names are shared across:

| File | What to keep aligned |
| --- | --- |
| `scripts/site.sh` | `APEX`, `SITE_NAME`, `TENANT_ALIASES` |
| `main.go` | `apex`, `centralHost`, seed domains |
| `.env` | `APP_URL` |

Herd’s `link` argument must **not** already end in `.test` (Herd appends the
TLD). Stored tenant domains become `….com.test` when aliases are active.

## Scripts

| Script | Purpose |
| --- | --- |
| `./scripts/setup.sh` | `go mod tidy`, `herd link` the apex site, stop stale app servers |
| `./scripts/reset-data.sh` | Stop app servers, delete `storage/` (reseeds on next request; links stay) |
| `./scripts/teardown.sh` | Stop app servers, unlink apex + tenant aliases, delete `storage/` |

### Herd runs one Go process per linked hostname

Herd starts a separate Go process for the central site **and** for each tenant
alias (binaries often live in the go-build cache). After code or data changes,
stop **all** of them or a hostname may keep an old upstream — including an open
FD on a **deleted** SQLite file after `storage/` is wiped (symptom: central
shows an update, one tenant host still serves old rows).

`setup.sh`, `reset-data.sh`, and `teardown.sh` call `stop_herd_app_servers`
(kills by Herd listen port + anything holding `storage/` FDs). You can also run:

```bash
./scripts/reset-data.sh
# then hit the central URL again to migrate + seed
```

## Reset and tear down

```bash
./scripts/reset-data.sh   # wipe SQLite; next request migrates and seeds again
./scripts/teardown.sh     # unlink Herd sites + aliases, remove storage/
```

After teardown, `herd links` should no longer list
`laravel-go-tenancy-example-basic.com` or the `acme.` / `beta.` aliases for
this path.

## Run without the browser

After `./scripts/setup.sh`:

```bash
go run .
```

Prefer opening the `.test` URLs so Herd sets `SERVER_PORT` for its proxy.
Do not hardcode `SERVER_PORT` in `laravel.Options.Env` — omit `Options.Env` so
process env and `.env` apply.

# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> Request-data identification example

Identifies tenants from **request data** via `pkg.ByRequestData()`, in this
order:

1. Header `X-Tenant`
2. Query parameter `tenant`
3. Cookie `tenant`

The value is the **tenant id** (`acme` / `beta`), not a hostname. All traffic
uses the single central Herd site.

See **[docs/examples.md](../../docs/examples.md)** and
**[docs/identification.md](../../docs/identification.md)**.

## Why opening `/` is not enough

`ByRequestData` does **not** use the request’s `Host`. Central `/` only shows
help text. The tenant route is `/me`, and you must supply an id through header,
query, or cookie (or run `go test`).

## Setup

```bash
cd examples/request-data
./scripts/setup.sh
```

Load the central site once so Herd starts the app and seed runs:

http://laravel-go-tenancy-example-request-data.com.test/

You should see text telling you to `GET /me` with `X-Tenant`, `?tenant=`, or
cookie `tenant`.

## How to test manually

1. Request the **central** host path `/me`.
2. Identify the tenant with one of the three sources below (first match wins if
   more than one is present: header → query → cookie).
3. Missing id or unknown id → 404.

```bash
BASE=http://laravel-go-tenancy-example-request-data.com.test

# Header — expect: tenant acme — hello from acme
curl -sS -H 'X-Tenant: acme' "$BASE/me"

# Query — expect: tenant beta — hello from beta
curl -sS "$BASE/me?tenant=beta"

# Cookie — expect: tenant acme — hello from acme
curl -sS -b 'tenant=acme' "$BASE/me"

# Expect: HTTP 404 (no tenant data)
curl -sS -o /dev/null -w '%{http_code}\n' "$BASE/me"

# Expect: HTTP 404 (unknown id)
curl -sS -o /dev/null -w '%{http_code}\n' -H 'X-Tenant: missing' "$BASE/me"
```

Header wins over query when both are set:

```bash
# Still acme (X-Tenant overrides ?tenant=beta)
curl -sS -H 'X-Tenant: acme' "$BASE/me?tenant=beta"
```

## Automated test

```bash
cd examples/request-data
go test ./...
```

## Reset / tear down

```bash
./scripts/reset-data.sh   # wipe SQLite; next central hit reseeds
./scripts/teardown.sh     # unlink Herd site, remove storage/
```

Herd may keep a separate Go process per linked hostname. After wiping `storage/`,
use `./scripts/reset-data.sh` or `./scripts/teardown.sh` so every upstream drops
stale SQLite file handles (same path, new inode).


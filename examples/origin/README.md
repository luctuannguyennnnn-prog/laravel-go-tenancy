# <img src="../../docs/assets/logo.svg" alt="" width="28" height="28" /> Origin identification example

Identifies tenants from the **host of the `Origin` header** via
`pkg.ByOriginHeader()` (CORS / SPA → API style).

See **[docs/examples.md](../../docs/examples.md)** and
**[docs/identification.md](../../docs/identification.md)**.

## Why you cannot “just open the tenant URL”

`ByOriginHeader` does **not** use the request’s `Host`. It parses `Origin`
(for example `https://acme.example.test`) and looks up that hostname as the
tenant domain.

A normal browser visit to a page does not send `Origin` (or sends one that is
not how this demo is wired). So:

- Opening http://laravel-go-tenancy-example-origin.com.test/ only shows the
  central help text.
- Opening a tenant Herd alias in the browser does **not** exercise this
  middleware.
- You test by calling the **central** `/cors` route and setting `Origin`
  yourself (curl), or by running `go test`.

## Setup

```bash
cd examples/origin
./scripts/setup.sh
```

Load the central site once so Herd starts the app and seed runs:

http://laravel-go-tenancy-example-origin.com.test/

You should see text telling you to `GET /cors` with an `Origin` header.

## How to test manually

1. Request the **central** host path `/cors` (not the tenant host).
2. Set header `Origin` to a seeded tenant’s full local hostname
   (`https://acme.…origin.com.test` or `https://beta.…origin.com.test`).
3. The app extracts that host and initializes that tenant.

```bash
# Expect: tenant acme — hello from acme
curl -sS \
  -H 'Origin: https://acme.laravel-go-tenancy-example-origin.com.test' \
  http://laravel-go-tenancy-example-origin.com.test/cors

# Expect: tenant beta — hello from beta
curl -sS \
  -H 'Origin: https://beta.laravel-go-tenancy-example-origin.com.test' \
  http://laravel-go-tenancy-example-origin.com.test/cors

# Expect: HTTP 404 (unknown origin host)
curl -sS -o /dev/null -w '%{http_code}\n' \
  -H 'Origin: https://missing.laravel-go-tenancy-example-origin.com.test' \
  http://laravel-go-tenancy-example-origin.com.test/cors

# Expect: HTTP 404 (no Origin header)
curl -sS -o /dev/null -w '%{http_code}\n' \
  http://laravel-go-tenancy-example-origin.com.test/cors
```

Scheme in `Origin` (`https://` vs `http://`) does not matter for lookup; only
the host is used. The host **must** match the stored tenant domain (under Herd
that is the `….test` form after seed).

Tenant Herd aliases are still created so stored domains stay consistent with
other domain-style demos; you do not need to browse those aliases to test
identification.

## Automated test

```bash
cd examples/origin
go test ./...
```

## Reset / tear down

```bash
./scripts/reset-data.sh   # wipe SQLite; next central hit reseeds
./scripts/teardown.sh     # unlink Herd sites, remove storage/
```

Herd may keep a separate Go process per linked hostname. After wiping `storage/`,
use `./scripts/reset-data.sh` or `./scripts/teardown.sh` so every upstream drops
stale SQLite file handles (same path, new inode).


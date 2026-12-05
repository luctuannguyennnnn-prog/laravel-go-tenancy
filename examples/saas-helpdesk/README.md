# SaaS helpdesk example

A small **multi-tenant support desk** that shows *why* tenancy isolation
matters: the central host is marketing and signup; each customer organization
gets its own subdomain, SQLite database, and ticket inbox.

This is a product-shaped demo, not another identification-method sample.
Identification uses `PreventCentral` + `BySubdomain` (see
[Identification](../../docs/identification.md)). Central routes use
[`OnCentral`](../../docs/identification.md).

## What you can do

| Host | Routes | Database |
| --- | --- | --- |
| Central apex | Landing, org list, signup, cross-org ticket list/close | Central for orgs; tickets via `pkg.Run` into each tenant DB |
| `acme.` / `beta.` / new orgs | Dashboard, tickets CRUD (incl. close) | Tenant pool only |

**Isolation punchline:** Acme’s tickets never appear on Beta’s host. An unknown
subdomain returns **404**. Central’s “All tickets” page does not store ticket
rows — it walks each tenant DB with `pkg.Run` and can close there.

Every page has a **DB** button that opens a debug dialog of the connection for
that request (central tables on the apex, identified tenant tables on org hosts).

## Herd setup

```bash
cd examples/saas-helpdesk
./scripts/setup.sh
```

Then open:

- Central: http://laravel-go-tenancy-example-saas-helpdesk.com.test/
- Acme inbox: http://acme.laravel-go-tenancy-example-saas-helpdesk.com.test/
- Beta inbox: http://beta.laravel-go-tenancy-example-saas-helpdesk.com.test/

Reset SQLite (reseed on next hit): `./scripts/reset-data.sh`  
Unlink Herd sites: `./scripts/teardown.sh`

Herd starts **one Go process per hostname**. After wiping `storage/`, always use
`reset-data.sh` / `teardown.sh` so every alias drops its SQLite FDs — a leftover
beta process can keep serving an old deleted DB while central writes a new one.

## Tests

```bash
go test ./...
```

Covers central landing + tenant list, signup → tenant dashboard, cross-tenant
ticket isolation, and missing-subdomain 404.

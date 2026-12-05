# Agent guide — laravel-go-tenancy

Module: `github.com/martinshaw/laravel-go-tenancy`  
Package import root: `github.com/martinshaw/laravel-go-tenancy` (name `tenancy`)  
Framework: Laravel Go (`go.laravel.com` v0.1.x), Go **1.27+**

## What this repo is

A **library package** (not an app). Host apps install it with `go get` and `Packages: []laravel.Package{tenancy.New(...)}`.

Human docs live in `docs/`. Prefer those over inventing behavior. Do **not** rebrand or cite third-party PHP tenancy products in docs/README.

## Read first (cheap orientation)

| File | Why |
| --- | --- |
| [tenancy.go](tenancy.go) | `Package`, `Register`, lifecycle, middleware factories |
| [context.go](context.go) | `Initialize` / `End` / `TenantFrom` — context-only tenant state |
| [config.go](config.go) | `Config`, env keys |
| [security_test.go](security_test.go) | Isolation contracts you must not break |
| [docs/security.md](docs/security.md) | Security guarantees |

Skip bulk-reading all of `docs/` unless the task is documentation.

## Hard invariants

1. **Tenant state on `context.Context` only** — never package-level “current tenant.”
2. **Services for infrastructure** — `*tenancy.Package` (pool, config) via `app.Services` / `tenancy.From(ctx)`.
3. **Fail closed by default** — unknown identity → deny (404), not silent central.
4. **Central DB only via `tenancy.Central(ctx)`** after the database bootstrapper.
5. **`BelongsToTenant` must error** when no tenant is in context.
6. **Multi-DB needs `Config.Drivers`** (same drivers as host `Options.Drivers`).
7. Keep **pooled** per-tenant `*db.DB`; close on tenant delete.

## Layout map

```
tenancy.go, context.go, config.go, commands.go  # package surface
bootstrappers/   # Database, Cache, Filesystem, Queue, Session
identification/  # middleware + resolvers
database/        # Pool, managers, BelongsToTenant
models/ migrations/ jobs/ pipeline/ events/
docs/            # user-facing docs
pages/           # GitHub Pages marketing site (builds from docs/)
examples/*/      # Herd demos per identification method (replace → ../..)
*_test.go        # laraveltest; domain hosts use http://tenant.test/...
```

## Commands agents should run

```bash
export PATH=/usr/local/go/bin:$PATH   # if needed on Cloud VMs
go test ./...
go build ./...
# every example module (also run in CI):
for d in examples/*/; do (cd "$d" && go test ./... && go build -o /dev/null .); done
# example (Herd): see docs/examples.md
cd examples/basic && ./scripts/setup.sh
```

Herd demos: one Go process per linked hostname; example `scripts/site.sh`
`stop_herd_app_servers` must kill by listen port + `storage/` FDs (not only
`pkill` on the project path). Always use each example’s `reset-data.sh` /
`teardown.sh` after wiping SQLite — see [docs/examples.md](docs/examples.md).


## Out of scope unless explicitly requested

Postgres RLS, parallel PHP-style `-p` migrate (we already have bounded goroutine concurrency), resource syncing, pending tenants.

## Early identification / universal routes

- Opt-in via `Identification.EarlyIdentification` (or `TENANCY_EARLY_IDENTIFICATION`).
- Register installs `EarlyIdentify` on **Web and API** stacks (not Global) so path params work.
- Route modes: `CentralRoute` / `TenantRoute` / `UniversalRoute` markers; unmarked uses `DefaultRouteMode` (default `tenant`).
- Per-route without early ID: `pkg.Universal()`.
- Do not stack `ByDomain`/`ByPath` on the same routes as early ID (re-init fails).

## When changing behavior

- Update matching `docs/*.md` briefly, then any README that links or summarizes that doc (root + `examples/*/`).
- Keep the GitHub Pages site honest: `pages/` builds from `docs/` (see `pages/scripts/sync-docs.mjs`); adjust `pages/src/lib/docs.ts` nav when docs are added/removed, and update marketing copy/snippets in `pages/src` when public behavior claims change.
- Extend `security_test.go` for any isolation-sensitive change.
- Keep `Register` idempotent (Laravel may call it more than once).

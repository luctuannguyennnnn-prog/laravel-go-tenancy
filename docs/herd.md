# Laravel Herd local domain aliases

Local multi-tenant apps usually need each tenant hostname to resolve on the
developer machine. In production that is wildcard DNS; with
[Laravel Herd](https://herd.laravel.com) the equivalent is a **site alias**
(`herd link`) pointed at the same application directory.

This package can do that automatically when it detects Herd.

## What it does

When **Herd aliases are active** (see [When it runs](#when-it-runs)):

1. **Rewrite** the tenant hostname onto Herd’s TLD (default `.test`):
   - input: `tenant.example.com`
   - stored / used locally: `tenant.example.com.test`
2. **Link** the alias from the app root:
   - `herd link tenant.example.com`
   - Herd serves `http://tenant.example.com.test` for the same site
3. **Unlink** on domain or tenant delete:
   - `herd unlink tenant.example.com`

`CreateTenant` mutates `tenant.Domain` in place to the rewritten host before
insert, so redirects that use `*tenant.Domain` already target the real local
URL. `CreateDomain` returns the stored hostname for the same reason:

```go
pkg := tenancy.From(ctx)

domain := "tenant.example.com"
tenant := models.Tenant{ID: "acme", Domain: &domain}
if err := pkg.CreateTenant(ctx, &tenant); err != nil {
    return err
}
// With Herd active, *tenant.Domain is "tenant.example.com.test"
return web.Redirect(r, "https://"+*tenant.Domain+"/")

// Multi-domain mode:
stored, err := pkg.CreateDomain(ctx, tenant.ID, "tenant.example.com")
if err != nil {
    return err
}
return web.Redirect(r, "https://"+stored+"/")
```

Helpers:

| API | Purpose |
| --- | --- |
| `pkg.LocalDomain(host)` | Preview / apply the rewrite without creating a row |
| `pkg.HerdActive()` | Whether rewrite + CLI aliases are in effect right now |
| `pkg.DeleteDomain(host)` | Accepts production or local form (`tenant.example.com` or `….test`) |

## When it runs

All of the following must be true:

| Gate | Default |
| --- | --- |
| `Config.Herd.Enabled` | `true` (opt out with `TENANCY_HERD_ALIASES=false`) |
| `APP_ENV` in allowed list | only `local` (override with `TENANCY_HERD_ENVIRONMENTS`) |
| `herd` binary on `PATH` (or `TENANCY_HERD_BINARY`) | detected via `LookPath` |
| App root is a Herd site | `herd which` in `App.BasePath` returns a driver |

If Herd is not detected, domains are stored exactly as provided — no rewrite,
no CLI calls. Enabling the feature therefore **defaults to on when Herd is
present**, and is a no-op elsewhere.

CLI failures (link/unlink) are **soft**: domain rows are still created or
deleted; the error is reported through Laravel’s `Report` hook (or logged).

## Configuration

| Variable / field | Purpose | Default |
| --- | --- | --- |
| `TENANCY_HERD_ALIASES` / `Herd.Enabled` | Master switch | `true` |
| `TENANCY_HERD_BINARY` / `Herd.Binary` | CLI name or path | `herd` |
| `TENANCY_HERD_TLD` / `Herd.TLD` | Suffix appended to hosts | `test` |
| `TENANCY_HERD_ENVIRONMENTS` / `Herd.Environments` | Allowed `APP_ENV` values (comma-separated) | `local` only |

```go
tenancy.New(func(cfg *tenancy.Config) {
    cfg.Herd.Enabled = false // hard opt-out
    // cfg.Herd.TLD = "test"
    // cfg.Herd.Environments = []string{"local"}
})
```

## Herd CLI assumptions

Documented Herd behaviour this feature relies on:

- `herd link <name>` from the application directory registers an additional
  hostname `<name>.test` for that site (same for Windows/macOS CLI).
- Do **not** pass a name that already ends in `.test`, or Herd creates
  `name.test.test`.
- `herd unlink <name>` removes that linked hostname.
- `herd which` reports which driver serves the current working directory; a
  non-empty successful result means the path is a Herd site (parked or linked),
  including Laravel for Go apps (`go.mod` requires `go.laravel.com`).
- Many Herd commands support `--json`; this package only needs `which`,
  `link`, and `unlink`.

Central domains (`CentralDomains` / `TENANCY_CENTRAL_DOMAINS`) are never
assigned to tenants; the check runs on the **rewritten** local hostname.

## Single-domain vs multi-domain

- **Single-domain** (`Identification.SingleDomainTenants`): set `tenant.Domain`
  before `CreateTenant`. The package rewrites it when Herd is active.
- **Multi-domain**: call `CreateDomain`; use the returned string for redirects.
  `DeleteTenant` removes domain rows and unlinks every Herd alias for that
  tenant.

## Production

Keep `APP_ENV=production` (or anything other than the allowed Herd
environments). No rewrite occurs; store real public hostnames as usual.

## Manual verification on a Herd machine

```bash
# App must be a Herd site (parked or linked) with APP_ENV=local
cd /path/to/your-app
herd which          # non-empty driver name
# Create a tenant/domain through your app, then:
herd links          # should list tenant.example.com → this path
open http://tenant.example.com.test/
# Delete the domain through your app, then confirm unlink:
herd links
```

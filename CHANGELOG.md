# Changelog

## v0.1.1

- Fix Herd alias detection when Herd’s app server omits its bin from `PATH`
  (resolve CLI from default install locations; prepend bin so the shim finds
  `php`; ignore false-positive `herd which` output).
- Add `pkg.EnsureHerdAlias` for linking/rewriting local tenant hosts.
- Add identification example apps (`path`, `subdomain`, `domain-or-subdomain`,
  `request-data`, `origin`) with tests; expand `basic`; run all `examples/*/`
  in CI.
- Point the basic example at apex `laravel-go-tenancy-example-basic.com` and
  stop all per-alias Herd Go processes from example scripts.

## v0.1.0

First public release of `github.com/martinshaw/laravel-go-tenancy`.

- Context-scoped multi-tenancy for Laravel for Go
- Multi-database (default) with pooled connections; single-database opt-in
- Identification middleware, early/universal routes, bootstrappers
- Lifecycle commands, Herd local domain aliases, docs + basic example

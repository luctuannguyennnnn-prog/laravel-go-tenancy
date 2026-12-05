# Changelog

## v0.1.2

- Add `pkg.OnCentral` to register central routes for every `CentralDomains`
  host; adopt it in all example apps; cover multi-host routing in tests.
- Ship an Astro GitHub Pages marketing site (`pages/`) generated from `docs/`,
  with deploy-on-release workflow, docs syntax highlighting, and refreshed
  branding aligned with Laravel Go.
- Prefer “Laravel Go” naming in docs and READMEs; keep docs/README/Pages sync
  guidance in agent rules.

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

- Context-scoped multi-tenancy for Laravel Go
- Multi-database (default) with pooled connections; single-database opt-in
- Identification middleware, early/universal routes, bootstrappers
- Lifecycle commands, Herd local domain aliases, docs + basic example

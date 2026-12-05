# <img src="../docs/assets/logo.svg" alt="" width="28" height="28" /> Package marketing site (GitHub Pages)

Static marketing + documentation site for
[`laravel-go-tenancy`](https://github.com/martinshaw/laravel-go-tenancy).

Canonical content lives in the repo’s [`docs/`](../docs/) tree. A sync script
copies those markdown files into `doc-source/` before every build so the site
never drifts from package docs.

## Local development

```bash
cd pages
npm install
npm run dev
```

Open the printed localhost URL. With the default `base` of `/laravel-go-tenancy`,
paths look like `/laravel-go-tenancy/docs/introduction/`.

## Build

```bash
cd pages
npm run build
npm run preview
```

Output is written to `dist/`.

## Deploy

GitHub Actions workflow [`.github/workflows/pages.yml`](../.github/workflows/pages.yml)
builds this site and deploys to **GitHub Pages** when a **GitHub Release is
published** (and via `workflow_dispatch`).

One-time repo settings:

1. Settings → Pages → Build and deployment → Source: **GitHub Actions**
2. Publish a release (or run the workflow manually)

Site URL (project pages):
https://martinshaw.github.io/laravel-go-tenancy/

## Layout

Styling and navigation follow [laravel.com/go](https://laravel.com/go): light
sand marketing chrome with sticky section nav; dark docs shell with collapsible
sidebar groups.

| Path | Role |
| --- | --- |
| `/` | Marketing landing |
| `/docs/` | Redirects to introduction |
| `/docs/<slug>/` | One page per `docs/*.md` file |

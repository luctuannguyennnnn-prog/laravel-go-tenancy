package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

// apex is the shared production-style hostname (Herd serves apex.test).
const apex = "laravel-go-tenancy-example-basic.com"

// centralHost is the local Herd hostname for the linked site.
const centralHost = apex + ".test"

func newPackage(storageDir string) *tenancy.Package {
	return tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{centralHost}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(storageDir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.Identification.SingleDomainTenants = true
		cfg.TenantMigrations = []db.Migration{notesMigration()}
	})
}

func notesMigration() db.Migration {
	return db.Migration{
		Name: "2026_03_26_100000_create_notes_table",
		Run: func(ctx context.Context) error {
			return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
				table.ID()
				table.String("body")
				table.Timestamps()
			})
		},
	}
}

func registerRoutes(route *routing.Router, pkg *tenancy.Package) {
	// Domain-scoped central `/` and any-host tenant `/` can both exist:
	// the router prefers the matching Domain host, then falls through.
	pkg.OnCentral(route, func(route *routing.Router) {
		route.Get("/", func(r *web.Request) *web.Response {
			return web.Text("central app — open acme." + apex + ".test or beta." + apex + ".test")
		})
	})
	route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
		route.Get("/", tenantHome)
	})
}

func newApp(storageDir string) (*laravel.App, *tenancy.Package, error) {
	pkg := newPackage(storageDir)
	// Omit Options.Env so Laravel reads process env (Herd sets SERVER_PORT) and .env.
	app, err := laravel.New(laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				registerRoutes(route, pkg)
			},
		},
	})
	return app, pkg, err
}

func seed(ctx context.Context, app *laravel.App, pkg *tenancy.Package) error {
	out := console.New(os.Stdin, os.Stdout, os.Stderr)
	if err := app.Call(ctx, out, "migrate", "--force"); err != nil {
		return err
	}
	for _, item := range []struct{ id, domain, body string }{
		{"acme", "acme." + apex, "hello from acme"},
		{"beta", "beta." + apex, "hello from beta"},
	} {
		exists, err := model.Query[models.Tenant]().WhereEq("id", item.id).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			if err := ensureSeedDomain(ctx, pkg, item.id, item.domain); err != nil {
				return err
			}
			continue
		}
		d := item.domain
		tenant := models.Tenant{ID: item.id, Domain: &d}
		if err := pkg.CreateTenant(ctx, &tenant); err != nil {
			return err
		}
		if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", item.body)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func ensureSeedDomain(ctx context.Context, pkg *tenancy.Package, id, domain string) error {
	local := pkg.EnsureHerdAlias(ctx, domain)
	tenant, err := model.Query[models.Tenant]().WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if tenant.Domain != nil && *tenant.Domain == local {
		return nil
	}
	return model.Update(ctx, &tenant, db.Values{"domain": local})
}

func tenantHome(r *web.Request) *web.Response {
	t, _ := tenancy.TenantFrom(r)
	type note struct {
		Body string
	}
	n, err := db.SelectOne[note](r, "select body from notes order by id limit 1")
	if err != nil {
		return web.Text(fmt.Sprintf("tenant %s (no notes yet)", t.ID))
	}
	return web.Text(fmt.Sprintf("tenant %s — %s", t.ID, n.Body))
}

func printURLs(pkg *tenancy.Package) {
	if !pkg.HerdActive() {
		fmt.Fprintln(os.Stderr, "tenancy: Herd aliases inactive — run `herd link "+apex+"` from this directory first (APP_ENV=local, herd on PATH).")
		return
	}
	fmt.Println("Herd site ready:")
	fmt.Println("  central  http://" + centralHost + "/")
	fmt.Println("  acme     http://acme." + apex + ".test/")
	fmt.Println("  beta     http://beta." + apex + ".test/")
}

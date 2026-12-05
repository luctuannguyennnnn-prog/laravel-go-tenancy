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

const apex = "laravel-go-tenancy-example-domain-or-subdomain.com"
const centralHost = apex + ".test"
const customDomain = "beta.custom.test" // full-host tenant (not a subdomain of apex)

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
	pkg.OnCentral(route, func(route *routing.Router) {
		route.Get("/", func(r *web.Request) *web.Response {
			return web.Text("central — acme." + apex + ".test (subdomain) or " + customDomain + " (domain)")
		})
	})
	route.Middleware(pkg.PreventCentral(), pkg.ByDomainOrSubdomain()).Group(func(route *routing.Router) {
		route.Get("/", tenantHome)
	})
}

func newApp(storageDir string) (*laravel.App, *tenancy.Package, error) {
	pkg := newPackage(storageDir)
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
	if err := seedSubdomainTenant(ctx, pkg, "acme", "hello from acme"); err != nil {
		return err
	}
	if err := seedFullDomainTenant(ctx, pkg, "beta", customDomain, "hello from beta"); err != nil {
		return err
	}
	return nil
}

func seedSubdomainTenant(ctx context.Context, pkg *tenancy.Package, id, body string) error {
	exists, err := model.Query[models.Tenant]().WhereEq("id", id).Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		tenant := models.Tenant{ID: id}
		if err := pkg.CreateTenant(ctx, &tenant); err != nil {
			return err
		}
		if err := model.Update(ctx, &tenant, db.Values{"domain": id}); err != nil {
			return err
		}
		if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", body)
			return err
		}); err != nil {
			return err
		}
	} else {
		tenant, err := model.Query[models.Tenant]().WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		if tenant.Domain == nil || *tenant.Domain != id {
			if err := model.Update(ctx, &tenant, db.Values{"domain": id}); err != nil {
				return err
			}
		}
	}
	_ = pkg.EnsureHerdAlias(ctx, id+"."+apex)
	return nil
}

func seedFullDomainTenant(ctx context.Context, pkg *tenancy.Package, id, domain, body string) error {
	exists, err := model.Query[models.Tenant]().WhereEq("id", id).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		local := pkg.EnsureHerdAlias(ctx, domain)
		tenant, err := model.Query[models.Tenant]().WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		if tenant.Domain == nil || *tenant.Domain != local {
			return model.Update(ctx, &tenant, db.Values{"domain": local})
		}
		return nil
	}
	d := domain
	tenant := models.Tenant{ID: id, Domain: &d}
	if err := pkg.CreateTenant(ctx, &tenant); err != nil {
		return err
	}
	return pkg.Run(ctx, tenant, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", body)
		return err
	})
}

func tenantHome(r *web.Request) *web.Response {
	t, _ := tenancy.TenantFrom(r)
	type note struct{ Body string }
	n, err := db.SelectOne[note](r, "select body from notes order by id limit 1")
	if err != nil {
		return web.Text(fmt.Sprintf("tenant %s (no notes yet)", t.ID))
	}
	return web.Text(fmt.Sprintf("tenant %s — %s", t.ID, n.Body))
}

func printURLs(pkg *tenancy.Package) {
	fmt.Println("Domain-or-subdomain identification demo:")
	fmt.Println("  central     http://" + centralHost + "/")
	fmt.Println("  acme (sub)  http://acme." + apex + ".test/")
	if pkg.HerdActive() {
		fmt.Println("  beta (dom)  http://" + pkg.LocalDomain(customDomain) + "/")
	} else {
		fmt.Println("  beta (dom)  http://" + customDomain + "/")
	}
}

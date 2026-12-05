// Command basic is a minimal multi-tenant demo using laravel-go-tenancy on
// Laravel Herd.
//
//	cd examples/basic
//	herd link tenancy-basic
//	# then open http://tenancy-basic.test/ — Herd runs `go run .`
//
// Seeds acme / beta tenants. With Herd active they become
// acme.example.com.test and beta.example.com.test aliases on this site.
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

// centralHost is the Herd site hostname from `herd link tenancy-basic`.
const centralHost = "tenancy-basic.test"

func main() {
	dir := filepath.Join("storage")
	_ = os.MkdirAll(dir, 0o755)

	pkg := tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{centralHost}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.Identification.SingleDomainTenants = true
		cfg.TenantMigrations = []db.Migration{{
			Name: "2026_03_26_100000_create_notes_table",
			Run: func(ctx context.Context) error {
				return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
					table.ID()
					table.String("body")
					table.Timestamps()
				})
			},
		}}
	})

	// Omit Options.Env so Laravel reads process env (Herd sets SERVER_PORT) and .env.
	app, err := laravel.New(laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Domain(centralHost).Get("/", func(r *web.Request) *web.Response {
					return web.Text("central app — open acme.example.com.test or beta.example.com.test")
				})
				route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
					route.Get("/app", func(r *web.Request) *web.Response {
						t, _ := tenancy.TenantFrom(r)
						type note struct {
							Body string
						}
						n, err := db.SelectOne[note](r, "select body from notes order by id limit 1")
						if err != nil {
							return web.Text(fmt.Sprintf("tenant %s (no notes yet)", t.ID))
						}
						return web.Text(fmt.Sprintf("tenant %s — %s", t.ID, n.Body))
					})
				})
			},
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	if err := seed(ctx, app, pkg); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
	printURLs(pkg)

	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func seed(ctx context.Context, app *laravel.App, pkg *tenancy.Package) error {
	out := console.New(os.Stdin, os.Stdout, os.Stderr)
	if err := app.Call(ctx, out, "migrate", "--force"); err != nil {
		return err
	}
	for _, item := range []struct{ id, domain, body string }{
		{"acme", "acme.example.com", "hello from acme"},
		{"beta", "beta.example.com", "hello from beta"},
	} {
		exists, err := model.Query[models.Tenant]().WhereEq("id", item.id).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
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

func printURLs(pkg *tenancy.Package) {
	if !pkg.HerdActive() {
		fmt.Fprintln(os.Stderr, "tenancy: Herd aliases inactive — run `herd link tenancy-basic` from this directory first (APP_ENV=local, herd on PATH).")
		return
	}
	fmt.Println("Herd site ready:")
	fmt.Println("  central  http://" + centralHost + "/")
	fmt.Println("  acme     http://acme.example.com.test/app")
	fmt.Println("  beta     http://beta.example.com.test/app")
}

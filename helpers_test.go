package tenancy_test

import (
	"context"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

func tenantMigrations() []db.Migration {
	return []db.Migration{
		{Name: "2026_03_26_100000_create_notes_table", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
				table.ID()
				table.String("body")
				table.Timestamps()
			})
		}},
	}
}

func sharedNotesMigration() db.Migration {
	return db.Migration{Name: "2026_03_26_100100_create_shared_notes_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "shared_notes", func(table *schema.Blueprint) {
			table.ID()
			table.String("tenant_id")
			table.String("body")
			table.Timestamps()
			table.Index("tenant_id")
		})
	}}
}

type appConfig struct {
	configure func(*tenancy.Config)
	routes    func(route *routing.Router, pkg *tenancy.Package)
	env       map[string]string
	migrations []db.Migration
}

func defaultConfigure(dir string) func(*tenancy.Config) {
	return func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{"localhost", "central.test"}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.TenantMigrations = tenantMigrations()
		cfg.Identification.SingleDomainTenants = true
	}
}

func newTestApp(t testing.TB, dir string, opt appConfig, with ...laraveltest.Option) (*laraveltest.Client, *tenancy.Package) {
	t.Helper()
	configure := defaultConfigure(dir)
	pkg := tenancy.New(func(cfg *tenancy.Config) {
		configure(cfg)
		if opt.configure != nil {
			opt.configure(cfg)
		}
	})

	env := map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
	}
	for k, v := range opt.env {
		env[k] = v
	}

	routes := opt.routes
	if routes == nil {
		routes = defaultRoutes
	}

	migrations := opt.migrations

	with = append([]laraveltest.Option{
		laraveltest.Env(env),
		laraveltest.RefreshDatabase,
	}, with...)

	options := laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				routes(route, pkg)
			},
		},
	}
	if len(migrations) > 0 {
		options.Migrations = migrations
	}

	client := laraveltest.New(t, options, with...)
	return client, pkg
}

func defaultRoutes(route *routing.Router, pkg *tenancy.Package) {
	route.Get("/central", func(r *web.Request) *web.Response {
		return web.Text("central")
	})
	route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
		route.Get("/tenant", func(r *web.Request) *web.Response {
			tenant, ok := tenancy.TenantFrom(r)
			if !ok {
				return web.Text("missing")
			}
			return web.Text(tenant.ID)
		})
		route.Get("/note", func(r *web.Request) *web.Response {
			type note struct {
				ID   int64  `json:"id"`
				Body string `json:"body"`
			}
			n, err := db.SelectOne[note](r, "select id, body from notes order by id limit 1")
			if err != nil {
				return web.Fail(err)
			}
			return web.Text(n.Body)
		})
	})
	route.Middleware(pkg.ByRequestData()).Group(func(route *routing.Router) {
		route.Get("/by-header", func(r *web.Request) *web.Response {
			tenant, _ := tenancy.TenantFrom(r)
			return web.Text(tenant.ID)
		})
	})
	route.Middleware(pkg.ByPath()).Prefix("{tenant}").Group(func(route *routing.Router) {
		route.Get("/path", func(r *web.Request) *web.Response {
			tenant, _ := tenancy.TenantFrom(r)
			return web.Text(tenant.ID)
		})
	})
}

func newApp(t testing.TB, dir string, with ...laraveltest.Option) (*laraveltest.Client, *tenancy.Package) {
	t.Helper()
	return newTestApp(t, dir, appConfig{}, with...)
}

func createTenant(t testing.TB, client *laraveltest.Client, pkg *tenancy.Package, id, domain string) models.Tenant {
	t.Helper()
	ctx := client.Context()
	tenant := models.Tenant{ID: id}
	if domain != "" {
		d := domain
		tenant.Domain = &d
	}
	if err := pkg.CreateTenant(ctx, &tenant); err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	return tenant
}

func seedNote(t testing.TB, pkg *tenancy.Package, ctx context.Context, tenant models.Tenant, body string) {
	t.Helper()
	if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", body)
		return err
	}); err != nil {
		t.Fatalf("seed note: %v", err)
	}
}

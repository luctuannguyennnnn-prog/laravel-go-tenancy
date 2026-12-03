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

func newApp(t testing.TB, dir string, with ...laraveltest.Option) (*laraveltest.Client, *tenancy.Package) {
	t.Helper()
	pkg := tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{"localhost", "central.test"}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.TenantMigrations = tenantMigrations()
		cfg.Identification.SingleDomainTenants = true
	})

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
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
			},
		},
	}, with...)
	return client, pkg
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

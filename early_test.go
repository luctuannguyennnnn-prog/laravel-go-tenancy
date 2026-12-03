package tenancy_test

import (
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/identification"
)

func newEarlyApp(t testing.TB, dir string, mode identification.RouteMode, strategy identification.Strategy) (*laraveltest.Client, *tenancy.Package) {
	t.Helper()
	if strategy == "" {
		strategy = identification.StrategyDomain
	}
	if mode == "" {
		mode = identification.ModeTenant
	}
	pkg := tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{"localhost", "central.test"}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.TenantMigrations = tenantMigrations()
		cfg.Identification.SingleDomainTenants = true
		cfg.Identification.EarlyIdentification = true
		cfg.Identification.EarlyStrategy = strategy
		cfg.Identification.DefaultRouteMode = mode
	})

	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Middleware(pkg.CentralRoute()).Get("/central", func(r *web.Request) *web.Response {
					if tenancy.Initialized(r) {
						return web.Text("unexpected-tenant")
					}
					return web.Text("central")
				})
				route.Middleware(pkg.UniversalRoute()).Get("/whoami", func(r *web.Request) *web.Response {
					if t, ok := tenancy.TenantFrom(r); ok {
						return web.Text("tenant:" + t.ID)
					}
					return web.Text("central")
				})
				route.Middleware(pkg.TenantRoute()).Get("/tenant", func(r *web.Request) *web.Response {
					tenant, ok := tenancy.TenantFrom(r)
					if !ok {
						return web.Text("missing")
					}
					return web.Text(tenant.ID)
				})
				// Unmarked: uses DefaultRouteMode.
				route.Get("/default", func(r *web.Request) *web.Response {
					if t, ok := tenancy.TenantFrom(r); ok {
						return web.Text(t.ID)
					}
					return web.Text("central")
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
	}), laraveltest.RefreshDatabase)
	return client, pkg
}

func TestEarlyIdentificationTenantAndCentralRoutes(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newEarlyApp(t, dir, identification.ModeTenant, identification.StrategyDomain)
	_ = createTenant(t, client, pkg, "tenant-a", "a.test")

	client.Get("http://a.test/tenant").AssertOK().AssertSee("tenant-a")
	client.Get("http://missing.test/tenant").AssertNotFound()
	client.Get("http://central.test/central").AssertOK().AssertSee("central")
	client.Get("http://a.test/central").AssertOK().AssertSee("central")
	client.Get("http://a.test/default").AssertOK().AssertSee("tenant-a")
	client.Get("http://missing.test/default").AssertNotFound()
}

func TestEarlyIdentificationUniversalRoutes(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newEarlyApp(t, dir, identification.ModeTenant, identification.StrategyDomain)
	_ = createTenant(t, client, pkg, "tenant-a", "a.test")

	client.Get("http://a.test/whoami").AssertOK().AssertSee("tenant:tenant-a")
	client.Get("http://central.test/whoami").AssertOK().AssertSee("central")
	client.Get("http://missing.test/whoami").AssertOK().AssertSee("central")
}

func TestEarlyIdentificationDefaultUniversal(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newEarlyApp(t, dir, identification.ModeUniversal, identification.StrategyDomain)
	_ = createTenant(t, client, pkg, "tenant-a", "a.test")

	client.Get("http://a.test/default").AssertOK().AssertSee("tenant-a")
	client.Get("http://missing.test/default").AssertOK().AssertSee("central")
	client.Get("http://a.test/tenant").AssertOK().AssertSee("tenant-a")
	client.Get("http://missing.test/tenant").AssertNotFound()
}

func TestUniversalMiddlewareWithoutEarlyIdentification(t *testing.T) {
	dir := t.TempDir()
	pkg := tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{"localhost", "central.test"}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.TenantMigrations = tenantMigrations()
		cfg.Identification.SingleDomainTenants = true
		cfg.Identification.EarlyStrategy = identification.StrategyDomain
	})

	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Middleware(pkg.Universal()).Get("/whoami", func(r *web.Request) *web.Response {
					if t, ok := tenancy.TenantFrom(r); ok {
						return web.Text("tenant:" + t.ID)
					}
					return web.Text("central")
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
	}), laraveltest.RefreshDatabase)

	_ = createTenant(t, client, pkg, "tenant-a", "a.test")
	client.Get("http://a.test/whoami").AssertOK().AssertSee("tenant:tenant-a")
	client.Get("http://missing.test/whoami").AssertOK().AssertSee("central")
}

func TestEarlyPathStrategy(t *testing.T) {
	dir := t.TempDir()
	pkg := tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{"localhost"}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.TenantMigrations = tenantMigrations()
		cfg.Identification.SingleDomainTenants = true
		cfg.Identification.EarlyIdentification = true
		cfg.Identification.EarlyStrategy = identification.StrategyPath
		cfg.Identification.DefaultRouteMode = identification.ModeUniversal
	})

	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Prefix("{tenant}").Get("/dashboard", func(r *web.Request) *web.Response {
					if t, ok := tenancy.TenantFrom(r); ok {
						return web.Text("tenant:" + t.ID)
					}
					return web.Text("central")
				})
				route.Middleware(pkg.CentralRoute()).Get("/home", func(r *web.Request) *web.Response {
					return web.Text("home")
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
	}), laraveltest.RefreshDatabase)

	_ = createTenant(t, client, pkg, "tenant-a", "a.test")
	client.Get("/tenant-a/dashboard").AssertOK().AssertSee("tenant:tenant-a")
	client.Get("/missing/dashboard").AssertOK().AssertSee("central")
	client.Get("/home").AssertOK().AssertSee("home")
}

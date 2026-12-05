package tenancy_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
)

// Typical usage: domain middleware on a tenant route group.
func TestIdentifyByDomain(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	_ = createTenant(t, client, pkg, "acme", "acme.test")

	client.Get("http://acme.test/tenant").AssertOK().AssertSee("acme")
	client.Get("http://unknown.test/tenant").AssertNotFound()
	client.Get("http://central.test/tenant").AssertNotFound()
}

// Typical usage: acme.example.test with CentralDomains = ["example.test"].
func TestIdentifyBySubdomain(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.CentralDomains = []string{"example.test"}
			cfg.Identification.SingleDomainTenants = true
		},
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.PreventCentral(), pkg.BySubdomain()).Group(func(route *routing.Router) {
				route.Get("/app", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme")

	client.Get("http://acme.example.test/app").AssertOK().AssertSee("acme")
	client.Get("http://example.test/app").AssertNotFound()
	client.Get("http://missing.example.test/app").AssertNotFound()
}

// Typical usage: try subdomain first, then full host.
func TestIdentifyByDomainOrSubdomain(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.CentralDomains = []string{"example.test"}
			cfg.Identification.SingleDomainTenants = true
		},
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.PreventCentral(), pkg.ByDomainOrSubdomain()).Group(func(route *routing.Router) {
				route.Get("/app", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme")
	_ = createTenant(t, client, pkg, "beta", "beta.custom.test")

	client.Get("http://acme.example.test/app").AssertOK().AssertSee("acme")
	client.Get("http://beta.custom.test/app").AssertOK().AssertSee("beta")
	client.Get("http://example.test/app").AssertNotFound()
}

// Typical usage: /{tenant}/... path apps.
func TestIdentifyByPath(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	_ = createTenant(t, client, pkg, "acme", "acme.test")

	client.Get("/acme/path").AssertOK().AssertSee("acme")
	client.Get("/missing/path").AssertNotFound()
}

// Typical usage: SPA / API clients send X-Tenant (or query/cookie).
func TestIdentifyByRequestData(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.ByRequestData()).Group(func(route *routing.Router) {
				route.Get("/api/me", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme.test")

	client.WithHeader("X-Tenant", "acme").Get("/api/me").AssertOK().AssertSee("acme")
	client.Get("/api/me?tenant=acme").AssertOK().AssertSee("acme")
	client.WithCookie("tenant", "acme").Get("/api/me").AssertOK().AssertSee("acme")
	client.Get("/api/me").AssertNotFound()
	client.WithHeader("X-Tenant", "missing").Get("/api/me").AssertNotFound()
}

// Typical usage: CORS frontends identify via Origin host.
func TestIdentifyByOriginHeader(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.ByOriginHeader()).Group(func(route *routing.Router) {
				route.Get("/cors", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme.test")

	client.WithHeader("Origin", "https://acme.test").Get("/cors").AssertOK().AssertSee("acme")
	client.WithHeader("Origin", "https://missing.test").Get("/cors").AssertNotFound()
	client.WithHeader("Origin", "https://central.test").Get("/cors").AssertNotFound()
	client.Get("/cors").AssertNotFound()
}

// Typical usage: multi-domain table instead of tenants.domain.
func TestIdentifyMultiDomainTable(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Identification.SingleDomainTenants = false
			cfg.Drivers = []db.Driver{sqlite.Driver}
			cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		},
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
				route.Get("/app", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})

	tenant := createTenant(t, client, pkg, "acme", "")
	if _, err := pkg.CreateDomain(client.Context(), tenant.ID, "acme.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := pkg.CreateDomain(client.Context(), tenant.ID, "www.acme.test"); err != nil {
		t.Fatal(err)
	}

	client.Get("http://acme.test/app").AssertOK().AssertSee("acme")
	client.Get("http://www.acme.test/app").AssertOK().AssertSee("acme")
	client.Get("http://other.test/app").AssertNotFound()
}

func TestEnsureTenantAfterUniversal(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.Universal()).Group(func(route *routing.Router) {
				route.Get("/public", func(r *web.Request) *web.Response {
					if t, ok := tenancy.TenantFrom(r); ok {
						return web.Text("tenant:" + t.ID)
					}
					return web.Text("anon")
				})
				route.Middleware(pkg.EnsureTenant()).Get("/private", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text(tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme.test")

	client.Get("http://acme.test/public").AssertOK().AssertSee("tenant:acme")
	client.Get("http://missing.test/public").AssertOK().AssertSee("anon")
	client.Get("http://acme.test/private").AssertOK().AssertSee("acme")
	client.Get("http://missing.test/private").AssertNotFound()
}

// OnCentral registers the same routes under every CentralDomains host so
// central and tenant can share method+path without a manual Domain loop.
func TestOnCentralMultipleDomains(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.CentralDomains = []string{"example.com", "www.example.com"}
		},
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			pkg.OnCentral(route, func(route *routing.Router) {
				route.Get("/", func(r *web.Request) *web.Response {
					return web.Text("central:" + r.Hostname())
				})
			})
			route.Middleware(pkg.PreventCentral(), pkg.ByDomain()).Group(func(route *routing.Router) {
				route.Get("/", func(r *web.Request) *web.Response {
					tenant, _ := tenancy.TenantFrom(r)
					return web.Text("tenant:" + tenant.ID)
				})
			})
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme.example.com")

	client.Get("http://example.com/").AssertOK().AssertSee("central:example.com")
	client.Get("http://www.example.com/").AssertOK().AssertSee("central:www.example.com")
	client.Get("http://acme.example.com/").AssertOK().AssertSee("tenant:acme")
	client.Get("http://other.example.com/").AssertNotFound()
}

package tenancy_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

type sharedNote struct {
	ID       int64  `json:"id"`
	TenantID string `json:"tenant_id"`
	Body     string `json:"body"`
}

func (sharedNote) Table() string { return "shared_notes" }

// Typical usage: one shared schema, BelongsToTenant on every query.
func TestSingleDatabaseBelongsToTenant(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.SingleDatabase = true
			cfg.AutoProvision = false
			cfg.AutoTeardown = false
			cfg.TenantMigrations = nil
		},
		migrations: []db.Migration{sharedNotesMigration()},
		routes: func(route *routing.Router, pkg *tenancy.Package) {
			route.Middleware(pkg.ByDomain()).Group(func(route *routing.Router) {
				route.Get("/notes", func(r *web.Request) *web.Response {
					q, err := tenancy.BelongsToTenant[sharedNote](r, "tenant_id")
					if err != nil {
						return web.Fail(err)
					}
					notes, err := q.OrderBy("id").Get(r)
					if err != nil {
						return web.Fail(err)
					}
					out := ""
					for i, n := range notes {
						if i > 0 {
							out += ","
						}
						out += n.Body
					}
					return web.Text(out)
				})
			})
		},
	})

	a := createTenant(t, client, pkg, "acme", "acme.test")
	b := createTenant(t, client, pkg, "beta", "beta.test")
	ctx := client.Context()

	insert := func(tenant models.Tenant, body string) {
		t.Helper()
		if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
			note := sharedNote{TenantID: tenant.ID, Body: body}
			return model.Create(ctx, &note)
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(a, "acme-only")
	insert(b, "beta-only")

	client.Get("http://acme.test/notes").AssertOK().AssertSee("acme-only").AssertDontSee("beta-only")
	client.Get("http://beta.test/notes").AssertOK().AssertSee("beta-only").AssertDontSee("acme-only")

	_, err := tenancy.BelongsToTenant[sharedNote](ctx, "tenant_id")
	if err == nil {
		t.Fatal("expected fail-closed without tenant context")
	}
}

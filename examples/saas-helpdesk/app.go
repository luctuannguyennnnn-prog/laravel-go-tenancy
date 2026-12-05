package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

// apex is the shared production-style hostname (Herd serves apex.test).
const apex = "laravel-go-tenancy-example-saas-helpdesk.com"

// centralHost is the local Herd hostname for the linked site.
const centralHost = apex + ".test"

var orgIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

func newPackage(storageDir string) *tenancy.Package {
	return tenancy.New(func(cfg *tenancy.Config) {
		cfg.Drivers = []db.Driver{sqlite.Driver}
		cfg.CentralDomains = []string{centralHost}
		cfg.Database.TemplateURL = "sqlite:" + filepath.Join(storageDir, "{database}")
		cfg.Database.NamePrefix = "t"
		cfg.Identification.SingleDomainTenants = true
		cfg.TenantMigrations = []db.Migration{ticketsMigration()}
	})
}

func ticketsMigration() db.Migration {
	return db.Migration{
		Name: "2026_12_05_100000_create_tickets_table",
		Run: func(ctx context.Context) error {
			return schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
				table.ID()
				table.String("subject")
				table.Text("body")
				table.String("status") // open | closed
				table.Timestamps()
			})
		},
	}
}

func registerRoutes(route *routing.Router, pkg *tenancy.Package) {
	pkg.OnCentral(route, func(route *routing.Router) {
		route.Get("/", centralHome)
		route.Get("/tenants", centralTenants)
		route.Get("/tickets", centralTickets(pkg))
		route.Without(middleware.ValidateCSRFToken{}).Group(func(route *routing.Router) {
			route.Post("/signup", centralSignup(pkg))
			route.Post("/tickets/close", centralCloseTicket(pkg))
		})
	})

	route.Middleware(pkg.PreventCentral(), pkg.BySubdomain()).Group(func(route *routing.Router) {
		route.Get("/", tenantDashboard)
		route.Get("/tickets", tenantTickets)
		route.Get("/tickets/{id}", tenantShowTicket)
		route.Without(middleware.ValidateCSRFToken{}).Group(func(route *routing.Router) {
			route.Post("/tickets", tenantCreateTicket)
			route.Post("/tickets/{id}/close", tenantCloseTicket)
		})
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

	seeds := []struct {
		id      string
		tickets [][2]string // subject, body
	}{
		{
			id: "acme",
			tickets: [][2]string{
				{"Cannot reset password", "Users on the EU cluster cannot reset passwords after the SSO cutover."},
				{"Invoice PDF missing logo", "December invoices render without the Acme wordmark."},
			},
		},
		{
			id: "beta",
			tickets: [][2]string{
				{"Webhook retries stuck", "Payment webhooks sit in retrying for more than 2 hours."},
				{"Export CSV truncates notes", "Long internal notes are cut off at 255 characters in CSV export."},
				{"Dark mode contrast", "Closed ticket badges fail WCAG AA on charcoal backgrounds."},
			},
		},
	}

	for _, item := range seeds {
		exists, err := model.Query[models.Tenant]().WhereEq("id", item.id).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			tenant := models.Tenant{ID: item.id}
			if err := pkg.CreateTenant(ctx, &tenant); err != nil {
				return err
			}
			if err := model.Update(ctx, &tenant, db.Values{"domain": item.id}); err != nil {
				return err
			}
			if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
				for i, t := range item.tickets {
					status := "open"
					if i == len(item.tickets)-1 && item.id == "beta" {
						status = "closed"
					}
					if _, err := db.Exec(ctx,
						`insert into tickets (subject, body, status, created_at, updated_at)
						 values (?, ?, ?, datetime('now'), datetime('now'))`,
						t[0], t[1], status,
					); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				return err
			}
		} else if err := ensureSubdomainLabel(ctx, item.id); err != nil {
			return err
		}
		_ = pkg.EnsureHerdAlias(ctx, item.id+"."+apex)
	}
	return nil
}

func ensureSubdomainLabel(ctx context.Context, id string) error {
	tenant, err := model.Query[models.Tenant]().WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if tenant.Domain != nil && *tenant.Domain == id {
		return nil
	}
	return model.Update(ctx, &tenant, db.Values{"domain": id})
}

func printURLs(pkg *tenancy.Package) {
	if !pkg.HerdActive() {
		fmt.Fprintln(os.Stderr, "tenancy: Herd aliases inactive — run `herd link "+apex+"` from this directory first (APP_ENV=local, herd on PATH).")
		return
	}
	fmt.Println("Helpdesk SaaS demo:")
	fmt.Println("  central  http://" + centralHost + "/")
	fmt.Println("  acme     http://acme." + apex + ".test/")
	fmt.Println("  beta     http://beta." + apex + ".test/")
}

func normalizeOrgID(raw string) (string, error) {
	id := strings.ToLower(strings.TrimSpace(raw))
	if !orgIDPattern.MatchString(id) {
		return "", fmt.Errorf("use 2–32 chars: lowercase letters, numbers, hyphens (start with a letter)")
	}
	return id, nil
}

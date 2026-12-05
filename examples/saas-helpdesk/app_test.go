package main

import (
	"context"
	"net/url"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

func testClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	dir := t.TempDir()
	pkg := newPackage(dir)
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{pkg},
		Config:   laraveltest.Config(),
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				registerRoutes(route, pkg)
			},
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(dir, "central.sqlite"),
	}), laraveltest.RefreshDatabase)

	ctx := client.Context()
	seeds := []struct {
		id      string
		tickets [][3]string // subject, body, status
	}{
		{
			id: "acme",
			tickets: [][3]string{
				{"Cannot reset password", "Acme-only password issue", "open"},
				{"Invoice PDF missing logo", "Acme branding gap", "open"},
			},
		},
		{
			id: "beta",
			tickets: [][3]string{
				{"Webhook retries stuck", "Beta-only webhook issue", "open"},
				{"Export CSV truncates notes", "Beta export bug", "closed"},
			},
		},
	}
	for _, item := range seeds {
		tenant := models.Tenant{ID: item.id}
		if err := pkg.CreateTenant(ctx, &tenant); err != nil {
			t.Fatal(err)
		}
		if err := model.Update(ctx, &tenant, db.Values{"domain": item.id}); err != nil {
			t.Fatal(err)
		}
		if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
			for _, tk := range item.tickets {
				if _, err := db.Exec(ctx,
					`insert into tickets (subject, body, status, created_at, updated_at)
					 values (?, ?, ?, datetime('now'), datetime('now'))`,
					tk[0], tk[1], tk[2],
				); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	return client
}

func TestCentralLandingAndTenants(t *testing.T) {
	client := testClient(t)
	client.Get("http://"+centralHost+"/").
		AssertOK().
		AssertSee("Support desk for every customer org").
		AssertSee("acme." + apex)
	client.Get("http://"+centralHost+"/tenants").
		AssertOK().
		AssertSee("Organizations").
		AssertSee("acme").
		AssertSee("beta")
}

func TestSignupCreatesTenantInbox(t *testing.T) {
	client := testClient(t)
	client.Post("http://"+centralHost+"/signup", url.Values{"id": {"gamma"}}).
		AssertOK().
		AssertSee("Organization created").
		AssertSee("gamma")
	client.Get("http://gamma."+apex+".test/").
		AssertOK().
		AssertSee("gamma support inbox").
		AssertSee("Open")
	client.Get("http://gamma."+apex+".test/tickets").
		AssertOK().
		AssertSee("Welcome to gamma")
	client.Get("http://"+centralHost+"/tenants").
		AssertOK().
		AssertSee("gamma")
}

func TestTicketIsolationBetweenOrgs(t *testing.T) {
	client := testClient(t)

	client.Get("http://acme."+apex+".test/tickets").
		AssertOK().
		AssertSee("Cannot reset password").
		AssertSee("Invoice PDF missing logo").
		AssertDontSee("Webhook retries stuck").
		AssertDontSee("Export CSV truncates notes")

	client.Get("http://beta."+apex+".test/tickets").
		AssertOK().
		AssertSee("Webhook retries stuck").
		AssertSee("Export CSV truncates notes").
		AssertDontSee("Cannot reset password").
		AssertDontSee("Invoice PDF missing logo")

	client.Get("http://acme."+apex+".test/").
		AssertOK().
		AssertSee("2"). // open count for acme
		AssertSee("Open")
}

func TestMissingSubdomainIs404(t *testing.T) {
	client := testClient(t)
	client.Get("http://missing."+apex+".test/").AssertNotFound()
	client.Get("http://"+centralHost+"/").AssertOK()
}

func TestCreateTicketOnTenantHost(t *testing.T) {
	client := testClient(t)
	client.Post("http://acme."+apex+".test/tickets", url.Values{
		"subject": {"Printer jam"},
		"body":    {"Lobby printer jammed again"},
	}).AssertOK().AssertSee("Printer jam")

	client.Get("http://acme."+apex+".test/tickets").
		AssertOK().
		AssertSee("Printer jam")
	client.Get("http://beta."+apex+".test/tickets").
		AssertOK().
		AssertDontSee("Printer jam")
}

func TestCentralListsAndClosesTenantTickets(t *testing.T) {
	client := testClient(t)
	client.Get("http://"+centralHost+"/tickets").
		AssertOK().
		AssertSee("All tickets").
		AssertSee("Cannot reset password").
		AssertSee("Webhook retries stuck").
		AssertSee("Close in tenant DB")

	client.Post("http://"+centralHost+"/tickets/close", url.Values{
		"tenant": {"acme"},
		"id":     {"1"},
	}).AssertOK().AssertSee("closed")

	client.Get("http://acme."+apex+".test/tickets").
		AssertOK().
		AssertSee("Cannot reset password").
		AssertSee("closed")

	client.Get("http://"+centralHost+"/").
		AssertOK().
		AssertSee("DB debug").
		AssertSee("tenants")
	client.Get("http://acme."+apex+".test/").
		AssertOK().
		AssertSee("DB debug").
		AssertSee("tickets")
}

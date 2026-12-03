package tenancy_test

import (
	"context"
	"testing"

	"go.laravel.com/db"

	"github.com/martinshaw/laravel-go-tenancy"
)

// Typical usage: list tenants after onboarding.
func TestTenantsListCommand(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	_ = createTenant(t, client, pkg, "acme", "acme.test")
	_ = createTenant(t, client, pkg, "beta", "beta.test")

	client.Command("tenants:list").
		AssertSuccessful().
		AssertOutputContains("acme").
		AssertOutputContains("beta")
}

// Typical usage: re-run tenant migrations (idempotent when already applied).
func TestTenantsMigrateCommand(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	_ = createTenant(t, client, pkg, "acme", "acme.test")
	_ = createTenant(t, client, pkg, "beta", "beta.test")

	client.Command("tenants:migrate --tenants=acme").
		AssertSuccessful().
		AssertOutputContains("Migrating acme").
		AssertOutputMissing("Migrating beta")

	client.Command("tenants:migrate").
		AssertSuccessful().
		AssertOutputContains("Migrating acme").
		AssertOutputContains("Migrating beta")
}

func TestTenantsMigrateFreshAndSeed(t *testing.T) {
	dir := t.TempDir()
	seeded := false
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.TenantSeed = func(ctx context.Context) error {
				seeded = true
				_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", "seeded")
				return err
			}
		},
	})
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	seedNote(t, pkg, client.Context(), tenant, "old")

	client.Command("tenants:migrate-fresh --tenants=acme").
		AssertSuccessful().
		AssertOutputContains("Fresh migrate acme")

	client.Command("tenants:seed --tenants=acme").
		AssertSuccessful().
		AssertOutputContains("Seeding acme")
	if !seeded {
		t.Fatal("expected TenantSeed to run")
	}
	client.Get("http://acme.test/note").AssertOK().AssertSee("seeded").AssertDontSee("old")
}

func TestTenantsSeedWithoutConfigIsNoop(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	_ = createTenant(t, client, pkg, "acme", "acme.test")
	client.Command("tenants:seed --tenants=acme").
		AssertSuccessful().
		AssertOutputContains("No TenantSeed configured")
}

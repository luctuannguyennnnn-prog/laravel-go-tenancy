package tenancy_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

// Typical usage: create tenant → provision DB → run work → tear down.
func TestCreateProvisionRunAndDelete(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	ctx := client.Context()

	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	if tenant.DatabaseName() == "" {
		t.Fatal("expected provisioned database name")
	}

	seedNote(t, pkg, ctx, tenant, "hello acme")
	client.Get("http://acme.test/note").AssertOK().AssertSee("hello acme")

	if err := pkg.DeleteTenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	exists, err := model.Query[models.Tenant]().WhereEq("id", "acme").Exists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("tenant row should be deleted")
	}
	client.Get("http://acme.test/tenant").AssertNotFound()
}

func TestCreateTenantRequiresID(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	err := pkg.CreateTenant(client.Context(), &models.Tenant{})
	if err == nil {
		t.Fatal("expected error for empty tenant id")
	}
}

func TestCreateDomainRejectsCentralHost(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Identification.SingleDomainTenants = false
		},
	})
	tenant := createTenant(t, client, pkg, "acme", "")
	if _, err := pkg.CreateDomain(client.Context(), tenant.ID, "central.test"); err == nil {
		t.Fatal("expected rejection of central domain")
	}
	if _, err := pkg.CreateDomain(client.Context(), tenant.ID, "acme.test"); err != nil {
		t.Fatal(err)
	}
}

func TestInitializeEndAndDoubleInit(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	ctx := client.Context()

	ctx, err := pkg.Initialize(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if !tenancy.Initialized(ctx) {
		t.Fatal("expected initialized")
	}
	got, ok := tenancy.TenantFrom(ctx)
	if !ok || got.ID != "acme" {
		t.Fatalf("got %#v", got)
	}
	if _, err := pkg.Initialize(ctx, tenant); !errors.Is(err, tenancy.ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized, got %v", err)
	}

	ctx = tenancy.End(ctx)
	if tenancy.Initialized(ctx) {
		t.Fatal("expected ended")
	}
}

func TestRunRestoresCentralContext(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	ctx := client.Context()

	var inside bool
	if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
		inside = tenancy.Initialized(ctx)
		_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", "via-run")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !inside {
		t.Fatal("expected tenant context inside Run")
	}
	if tenancy.Initialized(ctx) {
		t.Fatal("caller context should remain uninitialized")
	}
}

func TestFromResolvesPackageService(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	got := tenancy.From(client.Context())
	if got != pkg {
		t.Fatal("From(ctx) should return the installed package")
	}
}

func TestCustomCreatePipelineJob(t *testing.T) {
	dir := t.TempDir()
	var ran bool
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.CreatePipeline = []tenancy.Job{
				pipelineJob{name: "MarkProvisioned", fn: func(ctx context.Context, tenant models.Tenant) error {
					ran = true
					return nil
				}},
			}
		},
	})
	_ = createTenant(t, client, pkg, "acme", "acme.test")
	if !ran {
		t.Fatal("expected custom create pipeline job to run")
	}
}

type pipelineJob struct {
	name string
	fn   func(context.Context, models.Tenant) error
}

func (j pipelineJob) Name() string { return j.name }
func (j pipelineJob) Handle(ctx context.Context, tenant models.Tenant) error {
	return j.fn(ctx, tenant)
}

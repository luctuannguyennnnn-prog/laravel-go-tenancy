package tenancy_test

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

func TestHerdRewritesDomainOnCreateAndDelete(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "LaravelGoValetDriver"}
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Identification.SingleDomainTenants = false
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
			cfg.Drivers = []db.Driver{sqlite.Driver}
			cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
		},
	})
	ctx := client.Context()
	tenant := createTenant(t, client, pkg, "acme", "")

	stored, err := pkg.CreateDomain(ctx, tenant.ID, "tenant.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if stored != "tenant.example.com.test" {
		t.Fatalf("stored domain = %q", stored)
	}
	if got := fake.lastOp("link"); got != "tenant.example.com" {
		t.Fatalf("expected herd link tenant.example.com, got %q (calls=%v)", got, fake.ops())
	}

	// Delete by production hostname should resolve the local form.
	if err := pkg.DeleteDomain(ctx, "tenant.example.com"); err != nil {
		t.Fatal(err)
	}
	if got := fake.lastOp("unlink"); got != "tenant.example.com" {
		t.Fatalf("expected herd unlink tenant.example.com, got %q", got)
	}
	exists, err := model.Query[models.Domain]().WhereEq("domain", "tenant.example.com.test").Exists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("domain row should be deleted")
	}
}

func TestHerdRewritesCreateTenantDomainForRedirects(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver"}
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
		},
	})
	domain := "tenant.example.com"
	tenant := models.Tenant{ID: "acme", Domain: &domain}
	if err := pkg.CreateTenant(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	if tenant.Domain == nil || *tenant.Domain != "tenant.example.com.test" {
		t.Fatalf("tenant.Domain = %v, want rewritten local host for redirects", tenant.Domain)
	}
	if got := fake.lastOp("link"); got != "tenant.example.com" {
		t.Fatalf("expected herd link tenant.example.com, got %q (calls=%v)", got, fake.ops())
	}
}

func TestHerdAliasRemovedOnDeleteTenant(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver"}
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Identification.SingleDomainTenants = false
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
		},
	})
	ctx := client.Context()
	tenant := createTenant(t, client, pkg, "acme", "")
	if _, err := pkg.CreateDomain(ctx, tenant.ID, "acme.example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := pkg.CreateDomain(ctx, tenant.ID, "www.acme.example.com"); err != nil {
		t.Fatal(err)
	}
	if err := pkg.DeleteTenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	unlinks := fake.opsFor("unlink")
	if len(unlinks) != 2 {
		t.Fatalf("expected 2 unlinks, got %v", unlinks)
	}
}

func TestHerdInactiveWithoutDetection(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver"}
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Herd.Runner = fake
			// Default Environments is local-only; APP_ENV in laraveltest is testing.
		},
	})
	domain := "tenant.example.com"
	tenant := models.Tenant{ID: "acme", Domain: &domain}
	if err := pkg.CreateTenant(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	if *tenant.Domain != "tenant.example.com" {
		t.Fatalf("domain should be unchanged when Herd inactive, got %q", *tenant.Domain)
	}
	if pkg.HerdActive() {
		t.Fatal("HerdActive should be false")
	}
	if len(fake.ops()) != 0 {
		t.Fatalf("expected no herd calls, got %v", fake.ops())
	}
}

func TestHerdAliasOptOut(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver"}
	client, pkg := newTestApp(t, dir, appConfig{
		env: map[string]string{
			"TENANCY_HERD_ALIASES": "false",
		},
		configure: func(cfg *tenancy.Config) {
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
		},
	})
	domain := "tenant.example.com"
	tenant := models.Tenant{ID: "acme", Domain: &domain}
	if err := pkg.CreateTenant(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	if pkg.Config().Herd.Enabled {
		t.Fatal("expected Herd aliases disabled via env")
	}
	if *tenant.Domain != "tenant.example.com" {
		t.Fatalf("opt-out should not rewrite, got %q", *tenant.Domain)
	}
	if len(fake.ops()) != 0 {
		t.Fatalf("expected no herd calls when disabled, got %v", fake.ops())
	}
}

func TestHerdAliasSoftFailsCLIErrors(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver", linkErr: errors.New("busy")}
	client, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Identification.SingleDomainTenants = false
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
		},
	})
	tenant := createTenant(t, client, pkg, "acme", "")
	stored, err := pkg.CreateDomain(client.Context(), tenant.ID, "tenant.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if stored != "tenant.example.com.test" {
		t.Fatalf("stored = %q", stored)
	}
	exists, err := model.Query[models.Domain]().WhereEq("domain", stored).Exists(client.Context())
	if err != nil || !exists {
		t.Fatalf("domain should exist after soft-fail link, exists=%v err=%v", exists, err)
	}
}

func TestLocalDomainHelper(t *testing.T) {
	dir := t.TempDir()
	fake := &recordingHerd{path: "/bin/herd", which: "Driver"}
	_, pkg := newTestApp(t, dir, appConfig{
		configure: func(cfg *tenancy.Config) {
			cfg.Herd.Runner = fake
			cfg.Herd.Environments = []string{"testing"}
		},
	})
	if got := pkg.LocalDomain("tenant.example.com"); got != "tenant.example.com.test" {
		t.Fatalf("LocalDomain = %q", got)
	}
}

type recordingHerd struct {
	mu        sync.Mutex
	path      string
	which     string
	linkErr   error
	unlinkErr error
	calls     [][]string
}

func (r *recordingHerd) LookPath(string) (string, error) {
	return r.path, nil
}

func (r *recordingHerd) Run(_ string, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := append([]string(nil), args...)
	r.calls = append(r.calls, cp)
	if len(args) == 0 {
		return "", errors.New("no args")
	}
	switch args[0] {
	case "which":
		return r.which, nil
	case "link":
		return "", r.linkErr
	case "unlink":
		return "", r.unlinkErr
	default:
		return "", errors.New("unknown")
	}
}

func (r *recordingHerd) ops() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([][]string, len(r.calls))
	copy(out, r.calls)
	return out
}

func (r *recordingHerd) lastOp(name string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.calls) - 1; i >= 0; i-- {
		c := r.calls[i]
		if len(c) >= 2 && c[0] == name {
			return c[1]
		}
	}
	return ""
}

func (r *recordingHerd) opsFor(name string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, c := range r.calls {
		if len(c) >= 2 && c[0] == name {
			out = append(out, c[1])
		}
	}
	return out
}

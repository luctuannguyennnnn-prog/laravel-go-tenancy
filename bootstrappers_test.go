package tenancy_test

import (
	"testing"
	"time"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/bootstrappers"
)

// Typical usage: cache keys are tenant-prefixed so acme cannot read beta's entries.
func TestCacheBootstrapperIsolatesKeys(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	a := createTenant(t, client, pkg, "acme", "acme.test")
	b := createTenant(t, client, pkg, "beta", "beta.test")
	ctx := client.Context()

	ctxA, err := pkg.Initialize(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	cA := tenancy.TenantCache(ctxA)
	if cA == nil {
		t.Fatal("expected tenant cache")
	}
	if err := cA.Put(ctxA, "greeting", "hello-acme", time.Hour); err != nil {
		t.Fatal(err)
	}
	ctxA = tenancy.End(ctxA)

	ctxB, err := pkg.Initialize(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	cB := tenancy.TenantCache(ctxB)
	if cB == nil {
		t.Fatal("expected tenant cache for beta")
	}
	if _, ok, err := cB.Get[string](ctxB, "greeting"); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("beta must not see acme cache key")
	}
	if err := cB.Put(ctxB, "greeting", "hello-beta", time.Hour); err != nil {
		t.Fatal(err)
	}
	ctxB = tenancy.End(ctxB)

	ctxA, err = pkg.Initialize(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	cA = tenancy.TenantCache(ctxA)
	val, ok, err := cA.Get[string](ctxA, "greeting")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || val != "hello-acme" {
		t.Fatalf("acme greeting = %v ok=%v", val, ok)
	}
	_ = tenancy.End(ctxA)
}

func TestSessionAndQueueBootstrappers(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")

	ctx, err := pkg.Initialize(client.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	if got := bootstrappers.SessionPrefix(ctx); got != "tenant:acme" {
		t.Fatalf("session prefix = %q", got)
	}
	id, ok := bootstrappers.QueueTenantID(ctx)
	if !ok || id != "acme" {
		t.Fatalf("queue tenant = %q ok=%v", id, ok)
	}

	ctx = tenancy.End(ctx)
	if bootstrappers.SessionPrefix(ctx) != "" {
		t.Fatal("session prefix should clear on End")
	}
	if _, ok := bootstrappers.QueueTenantID(ctx); ok {
		t.Fatal("queue tenant should clear on End")
	}
}

func TestFilesystemBootstrapperPaths(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	ctx, err := pkg.Initialize(client.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}

	path, err := tenancy.StoragePath(ctx, "uploads/logo.png")
	if err != nil {
		t.Fatal(err)
	}
	if path != "tenants/acme/uploads/logo.png" {
		t.Fatalf("got %q", path)
	}
	for _, bad := range []string{"../x", "a/../../b"} {
		if _, err := tenancy.StoragePath(ctx, bad); err == nil {
			t.Fatalf("expected reject for %q", bad)
		}
	}
	_ = tenancy.End(ctx)
}

func TestCentralHelperUsesBootstrappedConnection(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	ctx, err := pkg.Initialize(client.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	// Central should still be usable for tenant lookups while initialized.
	central := tenancy.Central(ctx)
	finder := pkg.Finder()
	got, err := finder.ByID(central, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "acme" {
		t.Fatalf("got %#v", got)
	}
	_ = tenancy.End(ctx)
}

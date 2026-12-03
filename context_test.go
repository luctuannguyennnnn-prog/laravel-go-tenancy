package tenancy_test

import (
	"testing"

	"github.com/martinshaw/laravel-go-tenancy"
)

func TestMustTenantPanicsWithoutTenant(t *testing.T) {
	dir := t.TempDir()
	client, _ := newApp(t, dir)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	_ = tenancy.MustTenant(client.Context())
}

func TestMustTenantReturnsCurrent(t *testing.T) {
	dir := t.TempDir()
	client, pkg := newApp(t, dir)
	tenant := createTenant(t, client, pkg, "acme", "acme.test")
	ctx, err := pkg.Initialize(client.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	got := tenancy.MustTenant(ctx)
	if got.ID != "acme" {
		t.Fatalf("got %#v", got)
	}
	_ = tenancy.End(ctx)
}

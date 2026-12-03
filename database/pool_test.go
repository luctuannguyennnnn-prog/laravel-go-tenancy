package database

import "testing"

func TestDefaultDatabaseName(t *testing.T) {
	if got := DefaultDatabaseName("t", "acme-01"); got != "tacme01" {
		t.Fatalf("got %q", got)
	}
	if got := DefaultDatabaseName("", "Acme"); got != "tenantAcme" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildURL(t *testing.T) {
	got, err := BuildURL("sqlite:/tmp/{database}", "", "tacme")
	if err != nil {
		t.Fatal(err)
	}
	if got != "sqlite:/tmp/tacme" {
		t.Fatalf("got %q", got)
	}

	got, err = BuildURL("postgres://u:p@localhost:5432/central", "", "tenant_acme")
	if err != nil {
		t.Fatal(err)
	}
	if got != "postgres://u:p@localhost:5432/tenant_acme" {
		t.Fatalf("got %q", got)
	}

	if _, err := BuildURL("", "", ""); err == nil {
		t.Fatal("expected error for empty name")
	}
}

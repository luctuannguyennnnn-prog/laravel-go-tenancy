package main

import (
	"context"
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

func TestDomainOrSubdomainIdentification(t *testing.T) {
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

	acme := models.Tenant{ID: "acme"}
	if err := pkg.CreateTenant(ctx, &acme); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &acme, db.Values{"domain": "acme"}); err != nil {
		t.Fatal(err)
	}
	if err := pkg.Run(ctx, acme, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", "hello from acme")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	domain := customDomain
	beta := models.Tenant{ID: "beta", Domain: &domain}
	if err := pkg.CreateTenant(ctx, &beta); err != nil {
		t.Fatal(err)
	}
	if err := pkg.Run(ctx, beta, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", "hello from beta")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("http://"+centralHost+"/").AssertOK().AssertSee("central")
	client.Get("http://acme."+apex+".test/").AssertOK().AssertSee("tenant acme — hello from acme")
	client.Get("http://"+customDomain+"/").AssertOK().AssertSee("tenant beta — hello from beta")
	client.Get("http://missing."+apex+".test/").AssertNotFound()
}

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

func TestSubdomainIdentification(t *testing.T) {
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
	for _, id := range []string{"acme", "beta"} {
		tenant := models.Tenant{ID: id}
		if err := pkg.CreateTenant(ctx, &tenant); err != nil {
			t.Fatal(err)
		}
		if err := model.Update(ctx, &tenant, db.Values{"domain": id}); err != nil {
			t.Fatal(err)
		}
		if err := pkg.Run(ctx, tenant, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "insert into notes (body, created_at, updated_at) values (?, datetime('now'), datetime('now'))", "hello from "+id)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("http://"+centralHost+"/").AssertOK().AssertSee("central app")
	client.Get("http://acme."+apex+".test/").AssertOK().AssertSee("tenant acme — hello from acme")
	client.Get("http://beta."+apex+".test/").AssertOK().AssertSee("tenant beta — hello from beta")
	client.Get("http://missing."+apex+".test/").AssertNotFound()
	client.Get("http://"+centralHost+"/").AssertOK() // central still reachable
}

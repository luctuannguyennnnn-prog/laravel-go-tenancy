package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"github.com/martinshaw/laravel-go-tenancy/database"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

// CreateDatabase creates the tenant's database using the configured manager.
type CreateDatabase struct {
	Manager  database.Manager
	NameFor  func(tenant models.Tenant) string
	URLFor   func(tenant models.Tenant) (string, error)
	Persist  func(ctx context.Context, tenant models.Tenant) error
}

func (CreateDatabase) Name() string { return "CreateDatabase" }

func (j CreateDatabase) Handle(ctx context.Context, tenant models.Tenant) error {
	if j.Manager == nil {
		return fmt.Errorf("CreateDatabase: manager is nil")
	}
	name := tenant.DatabaseName()
	if name == "" && j.NameFor != nil {
		name = j.NameFor(tenant)
		tenant.SetDatabaseName(name)
	}
	if name == "" {
		return fmt.Errorf("CreateDatabase: no database name for tenant %s", tenant.ID)
	}
	if err := j.Manager.CreateDatabase(ctx, name); err != nil {
		return err
	}
	if j.URLFor != nil {
		u, err := j.URLFor(tenant)
		if err != nil {
			return err
		}
		if tenant.Data.V == nil {
			tenant.Data.V = models.DataBag{}
		}
		tenant.Data.V["tenancy_db_url"] = u
	}
	if j.Persist != nil {
		return j.Persist(ctx, tenant)
	}
	return nil
}

// MigrateDatabase runs tenant migrations against the tenant database.
type MigrateDatabase struct {
	Open       func(ctx context.Context, tenant models.Tenant) (*db.DB, error)
	Migrations []db.Migration
}

func (MigrateDatabase) Name() string { return "MigrateDatabase" }

func (j MigrateDatabase) Handle(ctx context.Context, tenant models.Tenant) error {
	if j.Open == nil {
		return fmt.Errorf("MigrateDatabase: Open is nil")
	}
	conn, err := j.Open(ctx, tenant)
	if err != nil {
		return err
	}
	_, err = db.Migrator{DB: conn, Migrations: j.Migrations}.Migrate(ctx)
	return err
}

// SeedDatabase runs an optional seeder against the tenant database.
type SeedDatabase struct {
	Open func(ctx context.Context, tenant models.Tenant) (*db.DB, error)
	Seed func(ctx context.Context) error
}

func (SeedDatabase) Name() string { return "SeedDatabase" }

func (j SeedDatabase) Handle(ctx context.Context, tenant models.Tenant) error {
	if j.Seed == nil {
		return nil
	}
	conn, err := j.Open(ctx, tenant)
	if err != nil {
		return err
	}
	return j.Seed(conn.Context(ctx))
}

// DeleteDatabase drops the tenant database and closes its pool entry.
type DeleteDatabase struct {
	Manager database.Manager
	NameFor func(tenant models.Tenant) string
	Close   func(tenantID string) error
}

func (DeleteDatabase) Name() string { return "DeleteDatabase" }

func (j DeleteDatabase) Handle(ctx context.Context, tenant models.Tenant) error {
	if j.Close != nil {
		_ = j.Close(tenant.ID)
	}
	if j.Manager == nil {
		return nil
	}
	name := tenant.DatabaseName()
	if name == "" && j.NameFor != nil {
		name = j.NameFor(tenant)
	}
	if name == "" {
		return nil
	}
	return j.Manager.DeleteDatabase(ctx, name)
}

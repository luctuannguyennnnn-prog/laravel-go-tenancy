package tenancy

import (
	"context"
	"flag"
	"fmt"
	"sync"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

// ListTenants lists tenants in the central database.
type ListTenants struct {
	Package *Package
}

func (*ListTenants) Name() string        { return "tenants:list" }
func (*ListTenants) Description() string { return "List all tenants" }

func (c *ListTenants) Run(ctx context.Context, out *console.Console) error {
	tenants, err := model.Query[models.Tenant]().OrderBy("created_at").Get(Central(ctx))
	if err != nil {
		return err
	}
	if len(tenants) == 0 {
		out.Line("No tenants.")
		return nil
	}
	for _, t := range tenants {
		domain := ""
		if t.Domain != nil {
			domain = *t.Domain
		}
		out.Line(fmt.Sprintf("%s\tdb=%s\tdomain=%s", t.ID, t.DatabaseName(), domain))
	}
	return nil
}

// MigrateTenants runs tenant migrations for all (or selected) tenants.
type MigrateTenants struct {
	Package *Package
	Tenants string
}

func (*MigrateTenants) Name() string        { return "tenants:migrate" }
func (*MigrateTenants) Description() string { return "Run migrations for tenant databases" }

func (c *MigrateTenants) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Tenants, "tenants", "", "Comma-separated tenant ids (default: all)")
}

func (c *MigrateTenants) Run(ctx context.Context, out *console.Console) error {
	tenants, err := c.Package.loadTenants(Central(ctx), c.Tenants)
	if err != nil {
		return err
	}
	return c.Package.forEachTenant(ctx, tenants, func(ctx context.Context, t models.Tenant) error {
		out.Line("Migrating " + t.ID)
		conn, err := c.Package.openTenant(ctx, t)
		if err != nil {
			return err
		}
		_, err = db.Migrator{DB: conn, Migrations: c.Package.cfg.TenantMigrations}.Migrate(conn.Context(ctx))
		return err
	})
}

// MigrateFreshTenants drops all tables on each tenant database and re-migrates.
type MigrateFreshTenants struct {
	Package *Package
	Tenants string
}

func (*MigrateFreshTenants) Name() string { return "tenants:migrate-fresh" }
func (*MigrateFreshTenants) Description() string {
	return "Drop all tables on tenant databases and re-run migrations"
}

func (c *MigrateFreshTenants) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Tenants, "tenants", "", "Comma-separated tenant ids (default: all)")
}

func (c *MigrateFreshTenants) Run(ctx context.Context, out *console.Console) error {
	tenants, err := c.Package.loadTenants(Central(ctx), c.Tenants)
	if err != nil {
		return err
	}
	return c.Package.forEachTenant(ctx, tenants, func(ctx context.Context, t models.Tenant) error {
		out.Line("Fresh migrate " + t.ID)
		conn, err := c.Package.openTenant(ctx, t)
		if err != nil {
			return err
		}
		_, err = db.Migrator{DB: conn, Migrations: c.Package.cfg.TenantMigrations}.Fresh(conn.Context(ctx))
		return err
	})
}

// SeedTenants runs Config.TenantSeed inside each tenant context.
type SeedTenants struct {
	Package *Package
	Tenants string
}

func (*SeedTenants) Name() string        { return "tenants:seed" }
func (*SeedTenants) Description() string { return "Seed tenant databases using Config.TenantSeed" }

func (c *SeedTenants) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Tenants, "tenants", "", "Comma-separated tenant ids (default: all)")
}

func (c *SeedTenants) Run(ctx context.Context, out *console.Console) error {
	seed := c.Package.cfg.TenantSeed
	if seed == nil {
		out.Line("No TenantSeed configured.")
		return nil
	}
	tenants, err := c.Package.loadTenants(Central(ctx), c.Tenants)
	if err != nil {
		return err
	}
	return c.Package.forEachTenant(ctx, tenants, func(ctx context.Context, t models.Tenant) error {
		out.Line("Seeding " + t.ID)
		return c.Package.Run(ctx, t, seed)
	})
}

func (p *Package) loadTenants(ctx context.Context, filter string) ([]models.Tenant, error) {
	ids := splitCSV(filter)
	q := model.Query[models.Tenant]()
	if len(ids) > 0 {
		q = q.WhereIn("id", ids)
	}
	return q.OrderBy("id").Get(ctx)
}

func (p *Package) forEachTenant(ctx context.Context, tenants []models.Tenant, fn func(context.Context, models.Tenant) error) error {
	n := p.cfg.MigrateConcurrency
	if n < 1 {
		n = 1
	}
	if n == 1 || len(tenants) <= 1 {
		for _, t := range tenants {
			if err := fn(ctx, t); err != nil {
				return fmt.Errorf("tenant %s: %w", t.ID, err)
			}
		}
		return nil
	}

	sem := make(chan struct{}, n)
	var wg sync.WaitGroup
	errCh := make(chan error, len(tenants))
	for _, t := range tenants {
		t := t
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if err := fn(ctx, t); err != nil {
				errCh <- fmt.Errorf("tenant %s: %w", t.ID, err)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

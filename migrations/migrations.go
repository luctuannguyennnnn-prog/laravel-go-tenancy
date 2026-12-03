package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All are the central-database migrations registered by the package.
var All = []db.Migration{
	{Name: "2026_03_26_000010_create_tenants_table", Run: createTenantsTable},
	{Name: "2026_03_26_000020_create_domains_table", Run: createDomainsTable},
}

func createTenantsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.String("domain").Nullable().Unique()
		table.JSON("data").Nullable()
		table.Timestamps()
	})
}

func createDomainsTable(ctx context.Context) error {
	return schema.Create(ctx, "domains", func(table *schema.Blueprint) {
		table.ID()
		table.String("domain").Unique()
		table.String("tenant_id")
		table.Timestamps()
		table.Index("tenant_id")
	})
}

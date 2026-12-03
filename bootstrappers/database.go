package bootstrappers

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"github.com/martinshaw/laravel-go-tenancy/database"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

type tenantDBKey struct{}
type priorDBKey struct{}
type centralDBKey struct{}

// DatabaseURLFunc resolves a tenant's database URL.
type DatabaseURLFunc func(tenant models.Tenant) (string, error)

// Database switches the context's default database to the tenant's pooled
// connection while preserving access to the central connection.
type Database struct {
	Pool *database.Pool
	URL  DatabaseURLFunc
}

// Bootstrap opens (or reuses) the tenant pool and binds it to ctx.
func (b *Database) Bootstrap(ctx context.Context, tenant models.Tenant) (context.Context, error) {
	if b.Pool == nil {
		return ctx, fmt.Errorf("database bootstrapper: pool is nil")
	}
	if b.URL == nil {
		return ctx, fmt.Errorf("database bootstrapper: URL resolver is nil")
	}
	url, err := b.URL(tenant)
	if err != nil {
		return ctx, err
	}
	conn, err := b.Pool.Get(tenant.ID, url)
	if err != nil {
		return ctx, err
	}

	// Preserve the connection that was active before tenancy (usually central).
	var prior *db.DB
	func() {
		defer func() { _ = recover() }()
		prior = db.From(ctx)
	}()

	ctx = context.WithValue(ctx, priorDBKey{}, prior)
	if prior != nil {
		ctx = context.WithValue(ctx, centralDBKey{}, prior)
	}
	ctx = context.WithValue(ctx, tenantDBKey{}, conn)
	return conn.Context(ctx), nil
}

// Revert restores the prior (central) database connection on the context.
func (b *Database) Revert(ctx context.Context) context.Context {
	if prior, ok := ctx.Value(priorDBKey{}).(*db.DB); ok && prior != nil {
		return prior.Context(ctx)
	}
	return ctx
}

// CentralFrom returns the preserved central *db.DB if present.
func CentralFrom(ctx context.Context) (*db.DB, bool) {
	c, ok := ctx.Value(centralDBKey{}).(*db.DB)
	return c, ok && c != nil
}

// TenantDBFrom returns the tenant *db.DB if present.
func TenantDBFrom(ctx context.Context) (*db.DB, bool) {
	c, ok := ctx.Value(tenantDBKey{}).(*db.DB)
	return c, ok && c != nil
}

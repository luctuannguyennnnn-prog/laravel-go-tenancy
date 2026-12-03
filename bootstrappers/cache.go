package bootstrappers

import (
	"context"
	"fmt"

	"go.laravel.com/cache"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

type tenantCacheKey struct{}

// Cache scopes cache access to the current tenant by wrapping the application's
// cache store with a tenant-specific key prefix.
type Cache struct{}

// Bootstrap stores a tenant-prefixed *cache.Cache on the context.
func (Cache) Bootstrap(ctx context.Context, tenant models.Tenant) (context.Context, error) {
	if tenant.ID == "" {
		return ctx, fmt.Errorf("cache bootstrapper: empty tenant id")
	}
	store := appCacheStore(ctx)
	if store == nil {
		store = cache.NewMemoryStore()
	}
	prefixed := cache.New(store, "tenant:"+tenant.ID+":")
	return context.WithValue(ctx, tenantCacheKey{}, prefixed), nil
}

// Revert clears the tenant cache from context.
func (Cache) Revert(ctx context.Context) context.Context {
	return context.WithValue(ctx, tenantCacheKey{}, (*cache.Cache)(nil))
}

// CacheFrom returns the tenant-scoped cache, or nil when not bootstrapped.
func CacheFrom(ctx context.Context) *cache.Cache {
	c, _ := ctx.Value(tenantCacheKey{}).(*cache.Cache)
	return c
}

func appCacheStore(ctx context.Context) cache.Store {
	type cacher interface {
		Cache() *cache.Cache
	}
	// Prefer the application's default cache store when available.
	defer func() { recover() }()
	c := cache.Memo(ctx)
	if c == nil {
		return nil
	}
	return c.Store()
}

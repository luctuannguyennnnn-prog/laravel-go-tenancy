package bootstrappers

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

type storagePrefixKey struct{}

// Filesystem scopes storage object keys under tenants/{id}/.
type Filesystem struct{}

// Bootstrap records the tenant storage prefix on the context.
func (Filesystem) Bootstrap(ctx context.Context, tenant models.Tenant) (context.Context, error) {
	if tenant.ID == "" {
		return ctx, fmt.Errorf("filesystem bootstrapper: empty tenant id")
	}
	if strings.Contains(tenant.ID, "..") || strings.ContainsAny(tenant.ID, `/\`) {
		return ctx, fmt.Errorf("filesystem bootstrapper: tenant id contains path separators")
	}
	prefix := path.Join("tenants", tenant.ID)
	return context.WithValue(ctx, storagePrefixKey{}, prefix), nil
}

// Revert clears the storage prefix.
func (Filesystem) Revert(ctx context.Context) context.Context {
	return context.WithValue(ctx, storagePrefixKey{}, "")
}

// StoragePrefix returns the tenant storage prefix, or "" in central context.
func StoragePrefix(ctx context.Context) string {
	p, _ := ctx.Value(storagePrefixKey{}).(string)
	return p
}

// StoragePath joins the tenant prefix with a relative object key. It rejects
// paths that escape the tenant prefix via ".." segments.
func StoragePath(ctx context.Context, key string) (string, error) {
	prefix := StoragePrefix(ctx)
	if prefix == "" {
		return "", fmt.Errorf("tenancy: no filesystem tenant prefix in context")
	}
	if key == "" || strings.Contains(key, "\\") {
		return "", fmt.Errorf("tenancy: invalid storage key")
	}
	// Reject any ".." segment before cleaning so escapes cannot normalize away.
	for _, part := range strings.Split(key, "/") {
		if part == ".." {
			return "", fmt.Errorf("tenancy: storage key escapes tenant prefix")
		}
	}
	clean := path.Clean("/" + key)
	clean = strings.TrimPrefix(clean, "/")
	if clean == "." {
		clean = ""
	}
	return path.Join(prefix, clean), nil
}

package database

import (
	"context"
	"fmt"

	"go.laravel.com/model"
)

// TenantIDFunc extracts the current tenant id from context.
type TenantIDFunc func(ctx context.Context) (string, bool)

// Scoped returns a model query constrained to tenant_id for the current tenant.
// It fails closed: if no tenant is in context, it returns an error instead of
// an unscoped query.
func Scoped[T any](ctx context.Context, tenantID TenantIDFunc, column string) (*model.Builder[T], error) {
	if column == "" {
		column = "tenant_id"
	}
	id, ok := tenantID(ctx)
	if !ok || id == "" {
		return nil, fmt.Errorf("tenancy: refusing unscoped query: no tenant in context")
	}
	return model.Query[T]().WhereEq(column, id), nil
}

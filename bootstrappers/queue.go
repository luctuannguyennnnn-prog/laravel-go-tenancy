package bootstrappers

import (
	"context"
	"fmt"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

type queueTenantKey struct{}

// Queue records the current tenant id for queued work. Job payloads should
// include TenantID and workers should call Initialize before Handle.
type Queue struct{}

// Bootstrap stores the tenant id for queue metadata helpers.
func (Queue) Bootstrap(ctx context.Context, tenant models.Tenant) (context.Context, error) {
	if tenant.ID == "" {
		return ctx, fmt.Errorf("queue bootstrapper: empty tenant id")
	}
	return context.WithValue(ctx, queueTenantKey{}, tenant.ID), nil
}

// Revert clears queue tenant metadata.
func (Queue) Revert(ctx context.Context) context.Context {
	return context.WithValue(ctx, queueTenantKey{}, "")
}

// QueueTenantID returns the tenant id that should be stamped onto jobs.
func QueueTenantID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(queueTenantKey{}).(string)
	return id, ok && id != ""
}

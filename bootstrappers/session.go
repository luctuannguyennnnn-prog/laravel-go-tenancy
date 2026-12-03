package bootstrappers

import (
	"context"
	"fmt"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

type sessionPrefixKey struct{}

// Session scopes session keys/cookies conceptually to a tenant prefix. Host
// applications should namespace session keys with SessionPrefix when storing
// tenant-specific session data in a shared store.
type Session struct{}

// Bootstrap records the session prefix for the tenant.
func (Session) Bootstrap(ctx context.Context, tenant models.Tenant) (context.Context, error) {
	if tenant.ID == "" {
		return ctx, fmt.Errorf("session bootstrapper: empty tenant id")
	}
	return context.WithValue(ctx, sessionPrefixKey{}, "tenant:"+tenant.ID), nil
}

// Revert clears the session prefix.
func (Session) Revert(ctx context.Context) context.Context {
	return context.WithValue(ctx, sessionPrefixKey{}, "")
}

// SessionPrefix returns the tenant session namespace, or "" centrally.
func SessionPrefix(ctx context.Context) string {
	p, _ := ctx.Value(sessionPrefixKey{}).(string)
	return p
}

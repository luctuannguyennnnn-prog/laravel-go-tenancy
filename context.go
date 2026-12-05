package tenancy

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/event"

	"github.com/martinshaw/laravel-go-tenancy/events"
)

type tenantKey struct{}
type bootstrappedKey struct{}

// ErrNoTenant is returned when tenant context is required but missing.
var ErrNoTenant = errors.New("tenancy: no tenant in context")

// ErrAlreadyInitialized is returned when Initialize is called on a context that
// already carries a tenant.
var ErrAlreadyInitialized = errors.New("tenancy: tenancy is already initialized")

// TenantFrom returns the current tenant and whether one is present.
func TenantFrom(ctx context.Context) (Tenant, bool) {
	t, ok := ctx.Value(tenantKey{}).(Tenant)
	if !ok || t.ID == "" {
		return Tenant{}, false
	}
	return t, true
}

// MustTenant returns the current tenant or panics.
func MustTenant(ctx context.Context) Tenant {
	t, ok := TenantFrom(ctx)
	if !ok {
		panic(ErrNoTenant)
	}
	return t
}

// Initialized reports whether ctx is in a tenant context.
func Initialized(ctx context.Context) bool {
	_, ok := TenantFrom(ctx)
	return ok
}

// Initialize enters the tenant context by running configured bootstrappers.
func (p *Package) Initialize(ctx context.Context, tenant Tenant) (context.Context, error) {
	if tenant.ID == "" {
		return ctx, fmt.Errorf("tenancy: tenant id is required")
	}
	if _, ok := TenantFrom(ctx); ok {
		return ctx, ErrAlreadyInitialized
	}

	ctx = context.WithValue(ctx, tenantKey{}, tenant)
	bootstrapped := make([]Bootstrapper, 0, len(p.cfg.Bootstrappers))

	for _, b := range p.cfg.Bootstrappers {
		if b == nil {
			continue
		}
		next, err := b.Bootstrap(ctx, tenant)
		if err != nil {
			for i := len(bootstrapped) - 1; i >= 0; i-- {
				ctx = bootstrapped[i].Revert(ctx)
			}
			ctx = context.WithValue(ctx, tenantKey{}, Tenant{})
			return ctx, fmt.Errorf("tenancy: bootstrap %T: %w", b, err)
		}
		ctx = next
		bootstrapped = append(bootstrapped, b)
	}
	ctx = context.WithValue(ctx, bootstrappedKey{}, bootstrapped)
	_ = event.Dispatch(ctx, events.TenancyInitialized{Tenant: tenant})
	return ctx, nil
}

// End leaves the tenant context, reverting bootstrappers in reverse order.
func End(ctx context.Context) context.Context {
	tenantID := ""
	if t, ok := TenantFrom(ctx); ok {
		tenantID = t.ID
	}
	if bs, ok := ctx.Value(bootstrappedKey{}).([]Bootstrapper); ok {
		for i := len(bs) - 1; i >= 0; i-- {
			ctx = bs[i].Revert(ctx)
		}
	}
	ctx = context.WithValue(ctx, tenantKey{}, Tenant{})
	ctx = context.WithValue(ctx, bootstrappedKey{}, []Bootstrapper(nil))
	if tenantID != "" {
		_ = event.Dispatch(ctx, events.TenancyEnded{TenantID: tenantID})
	}
	return ctx
}

// Run initializes tenancy for tenant, runs fn, then ends tenancy.
func (p *Package) Run(ctx context.Context, tenant Tenant, fn func(ctx context.Context) error) (err error) {
	ctx, err = p.Initialize(ctx, tenant)
	if err != nil {
		return err
	}
	defer func() { ctx = End(ctx) }()
	return fn(ctx)
}

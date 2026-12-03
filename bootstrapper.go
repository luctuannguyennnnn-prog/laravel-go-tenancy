package tenancy

import "context"

// Bootstrapper switches one application concern into (and out of) tenant
// context. Implementations must be safe for concurrent use across requests and
// must not store the current tenant in package-level mutable state.
type Bootstrapper interface {
	Bootstrap(ctx context.Context, tenant Tenant) (context.Context, error)
	Revert(ctx context.Context) context.Context
}

// Job is a step in a tenant lifecycle pipeline.
type Job interface {
	Name() string
	Handle(ctx context.Context, tenant Tenant) error
}

// JobFunc adapts a function into a Job.
type JobFunc struct {
	Label string
	Fn    func(ctx context.Context, tenant Tenant) error
}

func (j JobFunc) Name() string { return j.Label }

func (j JobFunc) Handle(ctx context.Context, tenant Tenant) error {
	return j.Fn(ctx, tenant)
}

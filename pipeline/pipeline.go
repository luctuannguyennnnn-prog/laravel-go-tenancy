package pipeline

import (
	"context"
	"fmt"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

// Job is a lifecycle step.
type Job interface {
	Name() string
	Handle(ctx context.Context, tenant models.Tenant) error
}

// Run executes jobs in order, stopping on the first error.
func Run(ctx context.Context, tenant models.Tenant, jobs []Job) error {
	for _, job := range jobs {
		if job == nil {
			continue
		}
		if err := job.Handle(ctx, tenant); err != nil {
			return fmt.Errorf("tenancy pipeline %s: %w", job.Name(), err)
		}
	}
	return nil
}

package events

import "github.com/martinshaw/laravel-go-tenancy/models"

// TenantCreated is dispatched after a tenant record is created and (optionally)
// provisioned.
type TenantCreated struct {
	Tenant models.Tenant
}

// TenantDeleted is dispatched after a tenant is torn down and deleted.
type TenantDeleted struct {
	Tenant models.Tenant
}

// TenancyInitialized is dispatched after bootstrappers complete.
type TenancyInitialized struct {
	Tenant models.Tenant
}

// TenancyEnded is dispatched after tenancy is reverted.
type TenancyEnded struct {
	TenantID string
}

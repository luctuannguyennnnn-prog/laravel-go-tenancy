package models

import (
	"time"

	"go.laravel.com/db"
)

// Tenant is the central-database record for a tenant.
type Tenant struct {
	ID        string            `json:"id"`
	Domain    *string           `json:"domain,omitempty"` // used when single-domain mode is on
	Data      db.JSON[DataBag] `json:"data"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Table returns the tenants table name.
func (Tenant) Table() string { return "tenants" }

// DataBag is the JSON bag stored on tenants.data.
type DataBag map[string]any

// DatabaseName returns a stored tenancy_db_name from Data, if present.
func (t Tenant) DatabaseName() string {
	if t.Data.V == nil {
		return ""
	}
	if v, ok := t.Data.V["tenancy_db_name"].(string); ok {
		return v
	}
	return ""
}

// SetDatabaseName stores the tenant database name in Data.
func (t *Tenant) SetDatabaseName(name string) {
	if t.Data.V == nil {
		t.Data.V = DataBag{}
	}
	t.Data.V["tenancy_db_name"] = name
}

// DatabaseURL returns a stored tenancy_db_url from Data, if present.
func (t Tenant) DatabaseURL() string {
	if t.Data.V == nil {
		return ""
	}
	if v, ok := t.Data.V["tenancy_db_url"].(string); ok {
		return v
	}
	return ""
}

// Domain is a hostname that maps to a tenant (multi-domain mode).
type Domain struct {
	ID        int64     `json:"id"`
	Domain    string    `json:"domain"`
	TenantID  string    `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Table returns the domains table name.
func (Domain) Table() string { return "domains" }

package identification

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

// Finder loads tenants from the central database.
type Finder struct {
	// Column used for path/request-data lookup when not id (e.g. slug).
	Column string
	// SingleDomain looks up tenants.domain instead of the domains table.
	SingleDomain bool
	Cache        bool
	CacheTTL     time.Duration
}

func (f Finder) cacheTTL() time.Duration {
	if f.CacheTTL > 0 {
		return f.CacheTTL
	}
	return time.Hour
}

func (f Finder) getCached(ctx context.Context, key string) (models.Tenant, bool) {
	if !f.Cache {
		return models.Tenant{}, false
	}
	defer func() { recover() }()
	t, ok, err := cache.Get[models.Tenant](ctx, key)
	if err != nil || !ok {
		return models.Tenant{}, false
	}
	return t, true
}

func (f Finder) putCached(ctx context.Context, key string, tenant models.Tenant) {
	if !f.Cache {
		return
	}
	defer func() { recover() }()
	_ = cache.Put(ctx, key, tenant, f.cacheTTL())
}

// InvalidateTenant removes cached resolves for a tenant id and domain keys.
func InvalidateTenant(ctx context.Context, tenant models.Tenant, domains ...string) {
	defer func() { recover() }()
	_ = cache.Forget(ctx, "tenancy:id:"+tenant.ID)
	if tenant.Domain != nil {
		_ = cache.Forget(ctx, "tenancy:domain:"+strings.ToLower(*tenant.Domain))
	}
	for _, d := range domains {
		_ = cache.Forget(ctx, "tenancy:domain:"+strings.ToLower(d))
	}
}

// ByID finds a tenant by primary key (or configured column).
func (f Finder) ByID(ctx context.Context, value string) (models.Tenant, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 191 {
		return models.Tenant{}, fmt.Errorf("invalid tenant identifier")
	}
	column := f.Column
	if column == "" {
		column = "id"
	}
	if err := validateColumn(column); err != nil {
		return models.Tenant{}, err
	}
	cacheKey := "tenancy:col:" + column + ":" + value
	if t, ok := f.getCached(ctx, cacheKey); ok {
		return t, nil
	}
	tenant, err := model.Query[models.Tenant]().WhereEq(column, value).First(ctx)
	if err != nil {
		return models.Tenant{}, err
	}
	f.putCached(ctx, cacheKey, tenant)
	f.putCached(ctx, "tenancy:id:"+tenant.ID, tenant)
	return tenant, nil
}

// ByDomain finds a tenant by hostname (domains table or tenants.domain).
func (f Finder) ByDomain(ctx context.Context, host string) (models.Tenant, error) {
	host = NormalizeHost(host)
	if host == "" || len(host) > 253 {
		return models.Tenant{}, fmt.Errorf("invalid host")
	}
	cacheKey := "tenancy:domain:" + host
	if t, ok := f.getCached(ctx, cacheKey); ok {
		return t, nil
	}

	if f.SingleDomain {
		tenant, err := model.Query[models.Tenant]().WhereEq("domain", host).First(ctx)
		if err != nil {
			return models.Tenant{}, err
		}
		f.putCached(ctx, cacheKey, tenant)
		return tenant, nil
	}

	domain, err := model.Query[models.Domain]().WhereEq("domain", host).First(ctx)
	if err != nil {
		return models.Tenant{}, err
	}
	tenant, err := model.Query[models.Tenant]().WhereEq("id", domain.TenantID).First(ctx)
	if err != nil {
		return models.Tenant{}, err
	}
	f.putCached(ctx, cacheKey, tenant)
	return tenant, nil
}

// NormalizeHost lowercases a hostname and strips a trailing port / brackets.
func NormalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	// Reject obvious spoofing / header injection.
	if strings.ContainsAny(host, " \t\r\n/") {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	return strings.ToLower(host)
}

// ParseOriginHost extracts the host from an Origin header value.
func ParseOriginHost(origin string) string {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return ""
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return ""
	}
	return NormalizeHost(u.Host)
}

// IsCentral reports whether host is in the central domain list.
func IsCentral(host string, central []string) bool {
	host = NormalizeHost(host)
	for _, c := range central {
		if host == NormalizeHost(c) {
			return true
		}
	}
	return false
}

// SubdomainOf returns the subdomain label if host is a subdomain of a central
// domain, otherwise "".
func SubdomainOf(host string, central []string) string {
	host = NormalizeHost(host)
	for _, c := range central {
		c = NormalizeHost(c)
		suffix := "." + c
		if strings.HasSuffix(host, suffix) {
			sub := strings.TrimSuffix(host, suffix)
			if sub != "" && !strings.Contains(sub, ".") {
				return sub
			}
		}
	}
	return ""
}

func validateColumn(column string) error {
	for _, r := range column {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return fmt.Errorf("invalid tenant column %q", column)
	}
	return nil
}

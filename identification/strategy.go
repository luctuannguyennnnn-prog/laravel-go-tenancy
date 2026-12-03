package identification

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

// Strategy selects how early identification (and universal helpers) resolve a tenant.
type Strategy string

const (
	StrategyDomain            Strategy = "domain"
	StrategySubdomain         Strategy = "subdomain"
	StrategyDomainOrSubdomain Strategy = "domain_or_subdomain"
	StrategyPath              Strategy = "path"
	StrategyRequestData       Strategy = "request_data"
	StrategyOrigin            Strategy = "origin"
)

// ResolveConfig configures ResolveTenant.
type ResolveConfig struct {
	Strategy       Strategy
	Finder         Finder
	CentralDomains []string
	PathParameter  string
	Header         string
	QueryParameter string
	Cookie         string
	CentralCtx     func(context.Context) context.Context
}

// ResolveTenant attempts to identify a tenant without initializing tenancy.
// ok is false when no tenant could be identified (not an error). err is set
// only for unexpected failures.
func ResolveTenant(r *web.Request, cfg ResolveConfig) (tenant models.Tenant, ok bool, err error) {
	ctx := r.Context()
	if cfg.CentralCtx != nil {
		ctx = cfg.CentralCtx(ctx)
	}
	switch cfg.Strategy {
	case StrategyDomain, "":
		host := NormalizeHost(r.Hostname())
		if host == "" || IsCentral(host, cfg.CentralDomains) {
			return models.Tenant{}, false, nil
		}
		return lookupDomain(ctx, cfg.Finder, host)
	case StrategySubdomain:
		if len(cfg.CentralDomains) == 0 {
			return models.Tenant{}, false, errCentralRequired
		}
		sub := SubdomainOf(NormalizeHost(r.Hostname()), cfg.CentralDomains)
		if sub == "" {
			return models.Tenant{}, false, nil
		}
		return lookupDomain(ctx, cfg.Finder, sub)
	case StrategyDomainOrSubdomain:
		host := NormalizeHost(r.Hostname())
		if host == "" {
			return models.Tenant{}, false, nil
		}
		if sub := SubdomainOf(host, cfg.CentralDomains); sub != "" {
			t, ok, err := lookupDomain(ctx, cfg.Finder, sub)
			if ok || err != nil {
				return t, ok, err
			}
		}
		if IsCentral(host, cfg.CentralDomains) {
			return models.Tenant{}, false, nil
		}
		return lookupDomain(ctx, cfg.Finder, host)
	case StrategyPath:
		param := cfg.PathParameter
		if param == "" {
			param = "tenant"
		}
		value := strings.TrimSpace(r.PathValue(param))
		if value == "" || strings.Contains(value, "/") || len(value) > 191 {
			return models.Tenant{}, false, nil
		}
		return lookupID(ctx, cfg.Finder, value)
	case StrategyRequestData:
		value := ""
		if cfg.Header != "" {
			value = strings.TrimSpace(r.Header.Get(cfg.Header))
		}
		if value == "" && cfg.QueryParameter != "" {
			value = strings.TrimSpace(r.URL.Query().Get(cfg.QueryParameter))
		}
		if value == "" && cfg.Cookie != "" {
			value = strings.TrimSpace(r.CookieValue(cfg.Cookie))
		}
		if value == "" || len(value) > 191 {
			return models.Tenant{}, false, nil
		}
		return lookupID(ctx, cfg.Finder, value)
	case StrategyOrigin:
		host := ParseOriginHost(r.Header.Get("Origin"))
		if host == "" || IsCentral(host, cfg.CentralDomains) {
			return models.Tenant{}, false, nil
		}
		return lookupDomain(ctx, cfg.Finder, host)
	default:
		return models.Tenant{}, false, fmt.Errorf("tenancy: unknown identification strategy %q", cfg.Strategy)
	}
}

func lookupDomain(ctx context.Context, finder Finder, host string) (models.Tenant, bool, error) {
	tenant, err := finder.ByDomain(ctx, host)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Tenant{}, false, nil
		}
		return models.Tenant{}, false, err
	}
	return tenant, true, nil
}

func lookupID(ctx context.Context, finder Finder, id string) (models.Tenant, bool, error) {
	tenant, err := finder.ByID(ctx, id)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Tenant{}, false, nil
		}
		return models.Tenant{}, false, err
	}
	return tenant, true, nil
}

package identification

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy/models"
)

// Initializer initializes tenancy for a resolved tenant.
type Initializer func(ctx context.Context, tenant models.Tenant) (context.Context, error)

// OnFail handles identification failures. Default is HTTP 404.
type OnFail func(r *web.Request) *web.Response

func defaultFail(r *web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
}

// base holds shared identification middleware settings.
type base struct {
	Finder     Finder
	Initialize Initializer
	Central    []string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (b base) fail(r *web.Request) *web.Response {
	if b.Fail != nil {
		return b.Fail(r)
	}
	return defaultFail(r)
}

func (b base) central(ctx context.Context) context.Context {
	if b.CentralCtx != nil {
		return b.CentralCtx(ctx)
	}
	return ctx
}

// InitializeTenancyByDomain identifies tenants by full hostname.
type InitializeTenancyByDomain struct {
	Finder     Finder
	Initialize Initializer
	Central    []string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (m InitializeTenancyByDomain) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Central: m.Central, Fail: m.Fail, CentralCtx: m.CentralCtx}
	host := NormalizeHost(r.Hostname())
	if host == "" || IsCentral(host, m.Central) {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByDomain(b.central(r.Context()), host)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// InitializeTenancyBySubdomain identifies tenants by subdomain of central domains.
type InitializeTenancyBySubdomain struct {
	Finder     Finder
	Initialize Initializer
	Central    []string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (m InitializeTenancyBySubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Central: m.Central, Fail: m.Fail, CentralCtx: m.CentralCtx}
	if len(m.Central) == 0 {
		return web.Fail(errCentralRequired)
	}
	host := NormalizeHost(r.Hostname())
	sub := SubdomainOf(host, m.Central)
	if sub == "" {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByDomain(b.central(r.Context()), sub)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// InitializeTenancyByDomainOrSubdomain tries subdomain first, then full domain.
type InitializeTenancyByDomainOrSubdomain struct {
	Finder     Finder
	Initialize Initializer
	Central    []string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (m InitializeTenancyByDomainOrSubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Central: m.Central, Fail: m.Fail, CentralCtx: m.CentralCtx}
	host := NormalizeHost(r.Hostname())
	if host == "" {
		return b.fail(r)
	}
	ctx := b.central(r.Context())
	if sub := SubdomainOf(host, m.Central); sub != "" {
		tenant, err := m.Finder.ByDomain(ctx, sub)
		if err == nil {
			return finish(r, next, b, tenant)
		}
		if !db.IsNotFound(err) {
			return web.Fail(err)
		}
	}
	if IsCentral(host, m.Central) {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByDomain(ctx, host)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// InitializeTenancyByPath identifies tenants from a path parameter.
type InitializeTenancyByPath struct {
	Finder     Finder
	Initialize Initializer
	Parameter  string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (m InitializeTenancyByPath) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Fail: m.Fail, CentralCtx: m.CentralCtx}
	param := m.Parameter
	if param == "" {
		param = "tenant"
	}
	value := strings.TrimSpace(r.PathValue(param))
	if value == "" || strings.Contains(value, "/") {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByID(b.central(r.Context()), value)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// InitializeTenancyByRequestData identifies tenants from header, query, or cookie.
type InitializeTenancyByRequestData struct {
	Finder         Finder
	Initialize     Initializer
	Header         string
	QueryParameter string
	Cookie         string
	Fail           OnFail
	CentralCtx     func(ctx context.Context) context.Context
}

func (m InitializeTenancyByRequestData) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Fail: m.Fail, CentralCtx: m.CentralCtx}
	value := ""
	if m.Header != "" {
		value = strings.TrimSpace(r.Header.Get(m.Header))
	}
	if value == "" && m.QueryParameter != "" {
		value = strings.TrimSpace(r.URL.Query().Get(m.QueryParameter))
	}
	if value == "" && m.Cookie != "" {
		value = strings.TrimSpace(r.CookieValue(m.Cookie))
	}
	if value == "" || len(value) > 191 {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByID(b.central(r.Context()), value)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// InitializeTenancyByOriginHeader identifies tenants from the Origin header host.
type InitializeTenancyByOriginHeader struct {
	Finder     Finder
	Initialize Initializer
	Central    []string
	Fail       OnFail
	CentralCtx func(ctx context.Context) context.Context
}

func (m InitializeTenancyByOriginHeader) Handle(r *web.Request, next web.Next) *web.Response {
	b := base{Finder: m.Finder, Initialize: m.Initialize, Central: m.Central, Fail: m.Fail, CentralCtx: m.CentralCtx}
	host := ParseOriginHost(r.Header.Get("Origin"))
	if host == "" || IsCentral(host, m.Central) {
		return b.fail(r)
	}
	tenant, err := m.Finder.ByDomain(b.central(r.Context()), host)
	if err != nil {
		if db.IsNotFound(err) {
			return b.fail(r)
		}
		return web.Fail(err)
	}
	return finish(r, next, b, tenant)
}

// PreventAccessFromUnwantedDomains blocks requests whose host is central (or in
// Denied) from tenant route groups.
type PreventAccessFromUnwantedDomains struct {
	Central []string
	Denied  []string
	Fail    OnFail
}

func (m PreventAccessFromUnwantedDomains) Handle(r *web.Request, next web.Next) *web.Response {
	host := NormalizeHost(r.Hostname())
	if IsCentral(host, m.Central) || IsCentral(host, m.Denied) {
		if m.Fail != nil {
			return m.Fail(r)
		}
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

func finish(r *web.Request, next web.Next, b base, tenant models.Tenant) *web.Response {
	if b.Initialize == nil {
		return web.Abort(http.StatusInternalServerError)
	}
	ctx, err := b.Initialize(b.central(r.Context()), tenant)
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(ctx))
}

type centralRequiredError struct{}

func (centralRequiredError) Error() string {
	return "tenancy: subdomain identification requires CentralDomains"
}

func (centralRequiredError) StatusCode() int { return http.StatusInternalServerError }

var errCentralRequired = centralRequiredError{}

package identification

import (
	"context"
	"net/http"

	"go.laravel.com/web"
)

// EarlyIdentify identifies the tenant before route handlers run, using the
// matched route's mode markers (CentralRoute / TenantRoute / UniversalRoute)
// or DefaultMode when unmarked.
//
// Register this on the Web and API middleware stacks (after routing has
// matched) so path-parameter strategies can read PathValue. Prefer
// app.Middleware / package Register rather than the Global stack for path ID.
type EarlyIdentify struct {
	Finder         Finder
	Initialize     Initializer
	Strategy       Strategy
	Central        []string
	PathParameter  string
	Header         string
	QueryParameter string
	Cookie         string
	// DefaultMode applies when the route has no mode marker (default ModeTenant).
	DefaultMode RouteMode
	Fail        OnFail
	CentralCtx  func(context.Context) context.Context
	// AlreadyInitialized reports whether tenancy is already active (skip re-init).
	AlreadyInitialized func(context.Context) bool
}

func (m EarlyIdentify) Handle(r *web.Request, next web.Next) *web.Response {
	mode := EffectiveMode(r, m.DefaultMode)
	switch mode {
	case ModeCentral:
		return next(r)
	case ModeUniversal:
		return m.try(r, next, false)
	default: // ModeTenant
		return m.try(r, next, true)
	}
}

func (m EarlyIdentify) try(r *web.Request, next web.Next, required bool) *web.Response {
	if m.AlreadyInitialized != nil && m.AlreadyInitialized(r.Context()) {
		return next(r)
	}
	tenant, ok, err := ResolveTenant(r, ResolveConfig{
		Strategy:       m.Strategy,
		Finder:         m.Finder,
		CentralDomains: m.Central,
		PathParameter:  m.PathParameter,
		Header:         m.Header,
		QueryParameter: m.QueryParameter,
		Cookie:         m.Cookie,
		CentralCtx:     m.CentralCtx,
	})
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		if required {
			return m.fail(r)
		}
		return next(r)
	}
	return finish(r, next, base{
		Finder:     m.Finder,
		Initialize: m.Initialize,
		Fail:       m.Fail,
		CentralCtx: m.CentralCtx,
	}, tenant)
}

func (m EarlyIdentify) fail(r *web.Request) *web.Response {
	if m.Fail != nil {
		return m.Fail(r)
	}
	return defaultFail(r)
}

// Universal identifies a tenant when possible and continues in the central
// context when none is found. Use on specific routes without enabling
// EarlyIdentification globally.
type Universal struct {
	Finder         Finder
	Initialize     Initializer
	Strategy       Strategy
	Central        []string
	PathParameter  string
	Header         string
	QueryParameter string
	Cookie         string
	CentralCtx     func(context.Context) context.Context
	AlreadyInitialized func(context.Context) bool
}

func (m Universal) Handle(r *web.Request, next web.Next) *web.Response {
	early := EarlyIdentify{
		Finder:             m.Finder,
		Initialize:         m.Initialize,
		Strategy:           m.Strategy,
		Central:            m.Central,
		PathParameter:      m.PathParameter,
		Header:             m.Header,
		QueryParameter:     m.QueryParameter,
		Cookie:             m.Cookie,
		DefaultMode:        ModeUniversal,
		CentralCtx:         m.CentralCtx,
		AlreadyInitialized: m.AlreadyInitialized,
	}
	return early.try(r, next, false)
}

// EnsureInitialized denies the request unless Check reports an active tenant.
// Pair with EarlyIdentify (default tenant mode) or Universal when a nested
// group must require tenancy after a universal parent. Prefer
// tenancy.Package.EnsureTenant, which wires Check to Initialized.
type EnsureInitialized struct {
	Check func(context.Context) bool
	Fail  OnFail
}

func (m EnsureInitialized) Handle(r *web.Request, next web.Next) *web.Response {
	if m.Check != nil && m.Check(r.Context()) {
		return next(r)
	}
	if m.Fail != nil {
		return m.Fail(r)
	}
	return web.Abort(http.StatusNotFound)
}

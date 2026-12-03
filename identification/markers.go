package identification

import (
	"go.laravel.com/web"
)

// CentralRoute marks a route as central. Used with early identification so the
// early middleware skips tenancy init for this route. The middleware itself is
// a no-op beyond recording the mode on the context for nested checks.
type CentralRoute struct{}

func (CentralRoute) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(WithRouteMode(r.Context(), ModeCentral)))
}

// TenantRoute marks a route as tenant-required under early identification.
type TenantRoute struct{}

func (TenantRoute) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(WithRouteMode(r.Context(), ModeTenant)))
}

// UniversalRoute marks a route as universal: identify when possible, otherwise
// continue in the central context.
type UniversalRoute struct{}

func (UniversalRoute) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(WithRouteMode(r.Context(), ModeUniversal)))
}

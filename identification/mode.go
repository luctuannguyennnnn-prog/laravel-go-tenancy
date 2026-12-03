package identification

import (
	"context"
	"strings"

	"go.laravel.com/web"
)

// RouteMode controls whether a request must run in tenant context, central
// context, or either (universal).
type RouteMode string

const (
	// ModeTenant requires a tenant to be identified or the request is denied.
	ModeTenant RouteMode = "tenant"
	// ModeCentral keeps the request in the central context (no tenancy init).
	ModeCentral RouteMode = "central"
	// ModeUniversal initializes tenancy when a tenant is found and continues
	// centrally when none is found.
	ModeUniversal RouteMode = "universal"
)

type routeModeKey struct{}

// WithRouteMode stores an explicit route mode on the context.
func WithRouteMode(ctx context.Context, mode RouteMode) context.Context {
	return context.WithValue(ctx, routeModeKey{}, mode)
}

// RouteModeFrom returns an explicit mode from context, if set by marker middleware.
func RouteModeFrom(ctx context.Context) (RouteMode, bool) {
	mode, ok := ctx.Value(routeModeKey{}).(RouteMode)
	return mode, ok && mode != ""
}

// Marker type names as reported on web.Route.Middleware (PkgPath.Name).
const (
	markerCentral   = "github.com/martinshaw/laravel-go-tenancy/identification.CentralRoute"
	markerTenant    = "github.com/martinshaw/laravel-go-tenancy/identification.TenantRoute"
	markerUniversal = "github.com/martinshaw/laravel-go-tenancy/identification.UniversalRoute"
)

// ModeFromRoute inspects the matched route's middleware list for mode markers.
// The last matching marker wins. If none are present, ok is false.
func ModeFromRoute(r *web.Request) (RouteMode, bool) {
	names := r.Route().Middleware
	var mode RouteMode
	found := false
	for _, name := range names {
		switch name {
		case markerCentral:
			mode, found = ModeCentral, true
		case markerTenant:
			mode, found = ModeTenant, true
		case markerUniversal:
			mode, found = ModeUniversal, true
		default:
			// Also accept suffix matches if the module path is vendored oddly.
			if strings.HasSuffix(name, ".CentralRoute") {
				mode, found = ModeCentral, true
			} else if strings.HasSuffix(name, ".TenantRoute") {
				mode, found = ModeTenant, true
			} else if strings.HasSuffix(name, ".UniversalRoute") {
				mode, found = ModeUniversal, true
			}
		}
	}
	return mode, found
}

// EffectiveMode returns the route marker mode, or fallback when unmarked.
func EffectiveMode(r *web.Request, fallback RouteMode) RouteMode {
	if mode, ok := ModeFromRoute(r); ok {
		return mode
	}
	if mode, ok := RouteModeFrom(r.Context()); ok {
		return mode
	}
	if fallback == "" {
		return ModeTenant
	}
	return fallback
}

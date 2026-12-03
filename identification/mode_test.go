package identification

import (
	"net/http"
	"testing"

	"go.laravel.com/web"
)

func TestEffectiveModeFallsBack(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	r := web.NewRequest(req)
	if got := EffectiveMode(r, ModeUniversal); got != ModeUniversal {
		t.Fatalf("got %q want universal", got)
	}
	if got := EffectiveMode(r, ""); got != ModeTenant {
		t.Fatalf("got %q want tenant", got)
	}
}

func TestModeFromRouteDetectsMarkers(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	r := web.NewRequest(req)
	r.SetRoute(web.Route{
		Middleware: []string{
			"go.laravel.com/middleware.StartSession",
			markerUniversal,
			"app/routes.handler",
		},
	})
	mode, ok := ModeFromRoute(r)
	if !ok || mode != ModeUniversal {
		t.Fatalf("got %q ok=%v", mode, ok)
	}

	r.SetRoute(web.Route{
		Middleware: []string{markerCentral, markerTenant},
	})
	mode, ok = ModeFromRoute(r)
	if !ok || mode != ModeTenant {
		t.Fatalf("last marker should win: got %q", mode)
	}
}

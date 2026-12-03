package identification

import (
	"net/http"
	"testing"

	"go.laravel.com/web"
)

func mustRequest(t *testing.T, method, rawURL string, headers map[string]string) *web.Request {
	t.Helper()
	req, err := http.NewRequest(method, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return web.NewRequest(req)
}

func TestNormalizeHost(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Acme.Example.TEST", "acme.example.test"},
		{"acme.example.test:443", "acme.example.test"},
		{"[::1]:8080", "::1"},
		{"  spaced.host  ", "spaced.host"},
		{"evil/host", ""},
		{"host with space", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := NormalizeHost(tt.in); got != tt.want {
			t.Fatalf("NormalizeHost(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
}

func TestIsCentralAndSubdomainOf(t *testing.T) {
	central := []string{"Example.TEST", "localhost"}
	if !IsCentral("example.test", central) {
		t.Fatal("expected central")
	}
	if IsCentral("acme.example.test", central) {
		t.Fatal("subdomain is not central")
	}
	if got := SubdomainOf("acme.example.test", central); got != "acme" {
		t.Fatalf("got %q", got)
	}
	if got := SubdomainOf("a.b.example.test", central); got != "" {
		t.Fatalf("multi-label subdomain should be empty, got %q", got)
	}
	if got := SubdomainOf("example.test", central); got != "" {
		t.Fatalf("apex should be empty, got %q", got)
	}
}

func TestParseOriginHost(t *testing.T) {
	if got := ParseOriginHost("https://Acme.TEST:8443/path"); got != "acme.test" {
		t.Fatalf("got %q", got)
	}
	if got := ParseOriginHost("not a url"); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := ParseOriginHost(""); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveTenantStrategiesWithoutDB(t *testing.T) {
	// Central hosts and empty values resolve as misses without hitting the DB.
	r := mustRequest(t, "GET", "http://central.test/", map[string]string{})
	_, ok, err := ResolveTenant(r, ResolveConfig{
		Strategy:       StrategyDomain,
		CentralDomains: []string{"central.test"},
	})
	if err != nil || ok {
		t.Fatalf("central host should miss: ok=%v err=%v", ok, err)
	}

	r = mustRequest(t, "GET", "http://example.test/", nil)
	_, ok, err = ResolveTenant(r, ResolveConfig{
		Strategy:       StrategySubdomain,
		CentralDomains: nil,
	})
	if err == nil {
		t.Fatal("subdomain without central domains should error")
	}
}

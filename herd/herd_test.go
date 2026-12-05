package herd_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/config"

	"github.com/martinshaw/laravel-go-tenancy/herd"
)

func TestAliasName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		host, tld, want string
		ok              bool
	}{
		{"acme.test", "test", "acme", true},
		{"tenant.example.com.test", "test", "tenant.example.com", true},
		{"www.acme.test", "test", "www.acme", true},
		{"Acme.TEST", "test", "acme", true},
		{"tenant.example.com", "test", "", false},
		{"acme", "test", "", false},
		{".test", "test", "", false},
	}
	for _, tc := range cases {
		got, ok := herd.AliasName(tc.host, tc.tld)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("AliasName(%q,%q)=(%q,%v), want (%q,%v)", tc.host, tc.tld, got, ok, tc.want, tc.ok)
		}
	}
}

func TestEnsureTLD(t *testing.T) {
	t.Parallel()
	if got := herd.EnsureTLD("tenant.example.com", "test"); got != "tenant.example.com.test" {
		t.Fatalf("got %q", got)
	}
	if got := herd.EnsureTLD("tenant.example.com.test", "test"); got != "tenant.example.com.test" {
		t.Fatalf("idempotent got %q", got)
	}
}

func TestLocalDomainRewritesWhenActive(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "LaravelGoValetDriver"}
	s := &herd.Syncer{
		Enabled:  true,
		Env:      config.Local,
		BasePath: "/app",
		TLD:      "test",
		Runner:   fake,
	}
	if got := s.LocalDomain("tenant.example.com"); got != "tenant.example.com.test" {
		t.Fatalf("LocalDomain = %q", got)
	}
	if !s.Active() {
		t.Fatal("expected Active")
	}
}

func TestLocalDomainUnchangedWhenInactive(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{pathErr: errors.New("missing")}
	s := &herd.Syncer{Enabled: true, Env: config.Local, Runner: fake, BasePath: "/app"}
	if got := s.LocalDomain("tenant.example.com"); got != "tenant.example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestEnsureLinksRewrittenHost(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "LaravelGoValetDriver"}
	s := &herd.Syncer{
		Enabled:  true,
		Env:      config.Local,
		BasePath: "/app",
		TLD:      "test",
		Runner:   fake,
	}
	host := s.LocalDomain("tenant.example.com")
	if err := s.Ensure(host); err != nil {
		t.Fatal(err)
	}
	if fake.last("link") != "tenant.example.com" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

func TestEnsureNoopsOutsideLocal(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "Driver"}
	s := &herd.Syncer{Enabled: true, Env: config.Production, Runner: fake, BasePath: "/app"}
	if err := s.Ensure("acme.test"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected no CLI calls, got %#v", fake.calls)
	}
}

func TestEnsureNoopsWhenDisabled(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "Driver"}
	s := &herd.Syncer{Enabled: false, Env: config.Local, Runner: fake, BasePath: "/app"}
	if s.LocalDomain("tenant.example.com") != "tenant.example.com" {
		t.Fatal("disabled should not rewrite")
	}
	if err := s.Ensure("tenant.example.com.test"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected no CLI calls, got %#v", fake.calls)
	}
}

func TestEnsureNoopsWhenBinaryMissing(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{pathErr: errors.New("not found")}
	s := &herd.Syncer{Enabled: true, Env: config.Local, Runner: fake, BasePath: "/app"}
	if err := s.Ensure("acme.test"); err != nil {
		t.Fatal(err)
	}
	if len(fake.lookups) != 1 {
		t.Fatalf("lookups = %#v", fake.lookups)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected no run calls, got %#v", fake.calls)
	}
}

func TestEnsureNoopsWhenNotHerdSite(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", whichErr: errors.New("no driver")}
	s := &herd.Syncer{Enabled: true, Env: config.Local, Runner: fake, BasePath: "/app"}
	if err := s.Ensure("acme.test"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 1 || fake.calls[0].args[0] != "which" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

func TestEnsureAllowsCustomEnvironments(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "Driver"}
	s := &herd.Syncer{
		Enabled:      true,
		Env:          config.Testing,
		Environments: []string{"testing"},
		Runner:       fake,
		BasePath:     "/app",
	}
	host := s.LocalDomain("acme.example.com")
	if host != "acme.example.com.test" {
		t.Fatalf("host = %q", host)
	}
	if err := s.Ensure(host); err != nil {
		t.Fatal(err)
	}
	if fake.last("link") != "acme.example.com" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

func TestRemoveUnlinks(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{path: "/usr/bin/herd", which: "Driver"}
	s := &herd.Syncer{Enabled: true, Env: config.Local, Runner: fake, BasePath: "/app"}
	if err := s.Remove("tenant.example.com.test"); err != nil {
		t.Fatal(err)
	}
	if fake.last("unlink") != "tenant.example.com" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

func TestEnsureSoftFailsCLIError(t *testing.T) {
	t.Parallel()
	fake := &fakeRunner{
		path:    "/usr/bin/herd",
		which:   "Driver",
		linkErr: errors.New("already linked"),
	}
	s := &herd.Syncer{Enabled: true, Env: config.Local, Runner: fake, BasePath: "/app"}
	err := s.Ensure("acme.test")
	if err == nil || !strings.Contains(err.Error(), "link") {
		t.Fatalf("expected link error, got %v", err)
	}
}

func TestNamedRunnerFallsBackToInstallPath(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "herd")
	// Echo PATH's first entry so we can assert the bin dir was prepended.
	script := "#!/bin/sh\nif [ \"$1\" = \"which\" ]; then echo \"Driver PATH_PREFIX=${PATH%%:*}\" ; exit 0; fi\necho \"unexpected: $*\" >&2; exit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	prev := herd.InstallPathsForTest(func(string) []string { return []string{bin} })
	defer herd.InstallPathsForTest(prev)

	t.Setenv("PATH", dir+"/missing") // force PATH miss; fallback must win
	r := herd.NamedRunner{Binary: "herd"}
	got, err := r.LookPath("herd")
	if err != nil || got != bin {
		t.Fatalf("LookPath = %q, %v; want %q", got, err, bin)
	}
	out, err := r.Run(dir, "which")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Driver") {
		t.Fatalf("Run which = %q", out)
	}
	if !strings.Contains(out, "PATH_PREFIX="+dir) {
		t.Fatalf("expected Herd bin prepended to PATH, got %q", out)
	}
}


type fakeRunner struct {
	path      string
	pathErr   error
	which     string
	whichErr  error
	linkErr   error
	unlinkErr error
	lookups   []string
	calls     []runCall
}

type runCall struct {
	dir  string
	args []string
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	f.lookups = append(f.lookups, file)
	if f.pathErr != nil {
		return "", f.pathErr
	}
	return f.path, nil
}

func (f *fakeRunner) Run(dir string, args ...string) (string, error) {
	cp := append([]string(nil), args...)
	f.calls = append(f.calls, runCall{dir: dir, args: cp})
	if len(args) == 0 {
		return "", errors.New("no args")
	}
	switch args[0] {
	case "which":
		return f.which, f.whichErr
	case "link":
		return "", f.linkErr
	case "unlink":
		return "", f.unlinkErr
	default:
		return "", errors.New("unknown " + args[0])
	}
}

func (f *fakeRunner) last(name string) string {
	for i := len(f.calls) - 1; i >= 0; i-- {
		c := f.calls[i]
		if len(c.args) >= 2 && c.args[0] == name {
			return c.args[1]
		}
	}
	return ""
}

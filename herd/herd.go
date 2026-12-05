// Package herd manages optional Laravel Herd site aliases for tenant domains.
//
// Local developer convenience: when aliases are enabled (default), APP_ENV is
// allowed (default local), the herd binary is resolvable (PATH, configured
// path, or Herd's default install location), and the application root is a
// Herd site (parked or linked), tenant domains are rewritten onto Herd's TLD
// and linked with `herd link`.
//
// Example: creating tenant.example.com stores tenant.example.com.test and runs
// `herd link tenant.example.com` so Herd serves that hostname. Deleting the
// domain runs `herd unlink`. Failures never abort domain CRUD.
package herd

import (
	"fmt"
	"strings"
	"sync"

	"go.laravel.com/config"
)

// Runner executes Herd CLI commands. Tests substitute a fake implementation.
type Runner interface {
	// LookPath resolves the herd binary, matching exec.LookPath semantics.
	LookPath(file string) (string, error)
	// Run executes herd with args in dir and returns combined stdout/stderr text.
	Run(dir string, args ...string) (string, error)
}

// Syncer rewrites tenant hostnames onto the Herd TLD and manages site aliases.
type Syncer struct {
	Enabled      bool
	Binary       string
	TLD          string
	Env          config.Environment
	Environments []string
	BasePath     string
	Runner       Runner

	mu     sync.Mutex
	probed bool
	active bool
}

// Active reports whether Herd alias support will rewrite domains and call the
// CLI: enabled, allowed environment, herd binary present, and app root is a
// Herd site.
func (s *Syncer) Active() bool {
	if s == nil || !s.Enabled || !s.envAllowed() {
		return false
	}
	return s.isActive()
}

// LocalDomain returns the hostname that should be stored and used for local
// redirects when Herd aliases are active. tenant.example.com becomes
// tenant.example.com.test. When inactive, host is returned unchanged.
func (s *Syncer) LocalDomain(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" || !s.Active() {
		return host
	}
	return EnsureTLD(host, s.tld())
}

// Ensure creates a Herd alias for the (possibly already rewritten) host.
// Callers should pass LocalDomain(host). Soft-skip when inactive.
func (s *Syncer) Ensure(host string) error {
	return s.sync(host, true)
}

// Remove deletes a Herd alias for host when active.
func (s *Syncer) Remove(host string) error {
	return s.sync(host, false)
}

func (s *Syncer) sync(host string, add bool) error {
	if s == nil || !s.Enabled || !s.envAllowed() {
		return nil
	}
	if !s.isActive() {
		return nil
	}
	alias, ok := AliasName(host, s.tld())
	if !ok {
		return nil
	}
	dir := s.BasePath
	if dir == "" {
		dir = "."
	}
	var args []string
	if add {
		args = []string{"link", alias}
	} else {
		args = []string{"unlink", alias}
	}
	if _, err := s.runner().Run(dir, args...); err != nil {
		op := "link"
		if !add {
			op = "unlink"
		}
		return fmt.Errorf("herd %s %s: %w", op, alias, err)
	}
	return nil
}

func (s *Syncer) isActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.probed {
		return s.active
	}
	s.probed = true
	s.active = s.probeLocked()
	return s.active
}

func (s *Syncer) probeLocked() bool {
	r := s.runner()
	path, err := r.LookPath(s.binary())
	if err != nil || strings.TrimSpace(path) == "" {
		return false
	}
	dir := s.BasePath
	if dir == "" {
		dir = "."
	}
	out, err := r.Run(dir, "which")
	if err != nil {
		return false
	}
	return looksLikeHerdWhich(out)
}

// looksLikeHerdWhich reports whether herd which output indicates a site driver.
// The herd bash shim exits 0 with an "Error finding executable PHP" message when
// php is missing from PATH; treat that as inactive.
func looksLikeHerdWhich(out string) bool {
	out = strings.TrimSpace(out)
	if out == "" {
		return false
	}
	lower := strings.ToLower(out)
	if strings.Contains(lower, "error finding") || strings.Contains(lower, "command not found") {
		return false
	}
	return strings.Contains(out, "served by") ||
		strings.Contains(out, `"driver"`) ||
		strings.Contains(out, "Driver")
}

func (s *Syncer) envAllowed() bool {
	allowed := s.Environments
	if len(allowed) == 0 {
		return s.Env == config.Local
	}
	cur := string(s.Env)
	for _, e := range allowed {
		if strings.EqualFold(strings.TrimSpace(e), cur) {
			return true
		}
	}
	return false
}

func (s *Syncer) binary() string {
	if s.Binary != "" {
		return s.Binary
	}
	return "herd"
}

func (s *Syncer) tld() string {
	if s.TLD != "" {
		return strings.ToLower(strings.TrimPrefix(s.TLD, "."))
	}
	return "test"
}

func (s *Syncer) runner() Runner {
	if s.Runner != nil {
		return s.Runner
	}
	return NamedRunner{Binary: s.binary()}
}

// EnsureTLD appends .<tld> when host does not already end with that suffix.
func EnsureTLD(host, tld string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	tld = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tld), "."))
	if host == "" || tld == "" {
		return host
	}
	suffix := "." + tld
	if strings.HasSuffix(host, suffix) {
		return host
	}
	return host + suffix
}

// AliasName returns the Herd link/unlink argument for a hostname on the Herd
// TLD. Herd appends the TLD itself: `herd link tenant.example.com` serves
// tenant.example.com.test. Hosts that do not end in `.<tld>` return false.
func AliasName(host, tld string) (string, bool) {
	host = strings.ToLower(strings.TrimSpace(host))
	tld = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tld), "."))
	if host == "" || tld == "" {
		return "", false
	}
	suffix := "." + tld
	if !strings.HasSuffix(host, suffix) {
		return "", false
	}
	name := strings.TrimSuffix(host, suffix)
	if name == "" || strings.ContainsAny(name, "/\\") {
		return "", false
	}
	return name, true
}

// ResetProbe clears the cached binary/site probe. Intended for tests.
func (s *Syncer) ResetProbe() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.probed = false
	s.active = false
}

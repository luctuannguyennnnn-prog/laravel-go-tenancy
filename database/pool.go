package database

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.laravel.com/db"
)

// Pool reuses per-tenant *db.DB connections safely across requests.
type Pool struct {
	mu      sync.Mutex
	conns   map[string]*db.DB
	drivers []db.Driver
	max     int
	idle    time.Duration
	base    string // application base path for sqlite relatives
}

// NewPool creates an empty tenant connection pool.
func NewPool(drivers []db.Driver, maxConnections int, idle time.Duration, basePath string) *Pool {
	if maxConnections < 1 {
		maxConnections = 5
	}
	if idle <= 0 {
		idle = 5 * time.Minute
	}
	return &Pool{
		conns:   map[string]*db.DB{},
		drivers: drivers,
		max:     maxConnections,
		idle:    idle,
		base:    basePath,
	}
}

// Get returns a pooled connection for tenantID, opening one for databaseURL if needed.
func (p *Pool) Get(tenantID, databaseURL string) (*db.DB, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("database pool: tenant id is required")
	}
	if databaseURL == "" {
		return nil, fmt.Errorf("database pool: database URL is required for tenant %s", tenantID)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if conn, ok := p.conns[tenantID]; ok {
		return conn, nil
	}

	conn, err := db.Open(db.Config{
		URL:            databaseURL,
		BasePath:       p.base,
		MaxConnections: p.max,
		IdleTimeout:    p.idle,
		Name:           "tenant:" + tenantID,
	}, p.drivers...)
	if err != nil {
		return nil, err
	}
	p.conns[tenantID] = conn
	return conn, nil
}

// CloseTenant closes and removes a tenant's pool entry.
func (p *Pool) CloseTenant(tenantID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	conn, ok := p.conns[tenantID]
	if !ok {
		return nil
	}
	delete(p.conns, tenantID)
	return conn.Close()
}

// CloseAll closes every pooled connection.
func (p *Pool) CloseAll() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var errs []error
	for id, conn := range p.conns {
		if err := conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", id, err))
		}
		delete(p.conns, id)
	}
	if len(errs) == 0 {
		return nil
	}
	return errorsJoin(errs)
}

func errorsJoin(errs []error) error {
	if len(errs) == 1 {
		return errs[0]
	}
	msgs := make([]string, len(errs))
	for i, e := range errs {
		msgs[i] = e.Error()
	}
	return fmt.Errorf("%s", strings.Join(msgs, "; "))
}

// BuildURL replaces the database name in templateURL (or derives from baseURL).
func BuildURL(templateURL, baseURL, databaseName string) (string, error) {
	if databaseName == "" {
		return "", fmt.Errorf("database name is required")
	}
	src := templateURL
	if src == "" {
		src = baseURL
	}
	if src == "" {
		return "", fmt.Errorf("no database template URL configured")
	}
	if strings.Contains(src, "{database}") {
		return strings.ReplaceAll(src, "{database}", databaseName), nil
	}

	// sqlite: rewrite path
	if strings.HasPrefix(src, "sqlite:") {
		return "sqlite:" + databaseName + ".sqlite", nil
	}

	u, err := url.Parse(src)
	if err != nil {
		return "", fmt.Errorf("parse database URL: %w", err)
	}
	switch u.Scheme {
	case "postgres", "postgresql", "mysql", "mariadb":
		u.Path = "/" + databaseName
		return u.String(), nil
	default:
		return "", fmt.Errorf("unsupported database URL scheme %q", u.Scheme)
	}
}

// DefaultDatabaseName builds tenant{id} with non-alphanumerics stripped.
func DefaultDatabaseName(prefix, tenantID string) string {
	if prefix == "" {
		prefix = "tenant"
	}
	var b strings.Builder
	b.WriteString(prefix)
	for _, r := range tenantID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

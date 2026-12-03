package database

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/db"
)

// Manager creates and drops tenant databases on a server.
type Manager interface {
	CreateDatabase(ctx context.Context, name string) error
	DeleteDatabase(ctx context.Context, name string) error
	DatabaseExists(ctx context.Context, name string) (bool, error)
}

// ManagerFor returns a manager for the given central/template URL scheme.
func ManagerFor(central *db.DB, templateURL string) (Manager, error) {
	scheme := schemeOf(templateURL)
	if scheme == "" && central != nil {
		switch central.Dialect() {
		case db.Postgres:
			scheme = "postgres"
		case db.MySQL:
			scheme = "mysql"
		case db.MariaDB:
			scheme = "mariadb"
		case db.SQLite:
			scheme = "sqlite"
		}
	}
	switch strings.ToLower(scheme) {
	case "postgres", "postgresql", "pgx":
		return PostgresManager{DB: central}, nil
	case "mysql", "mariadb":
		return MySQLManager{DB: central}, nil
	case "sqlite":
		return SQLiteManager{}, nil
	default:
		return nil, fmt.Errorf("no tenant database manager for scheme %q", scheme)
	}
}

func schemeOf(raw string) string {
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "sqlite:") {
		return "sqlite"
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Scheme
}

// PostgresManager manages PostgreSQL databases.
type PostgresManager struct{ DB *db.DB }

func (m PostgresManager) CreateDatabase(ctx context.Context, name string) error {
	if err := validateIdent(name); err != nil {
		return err
	}
	_, err := m.DB.Exec(ctx, "create database "+quotePG(name))
	return err
}

func (m PostgresManager) DeleteDatabase(ctx context.Context, name string) error {
	if err := validateIdent(name); err != nil {
		return err
	}
	_, _ = m.DB.Exec(ctx, "select pg_terminate_backend(pid) from pg_stat_activity where datname = ? and pid <> pg_backend_pid()", name)
	_, err := m.DB.Exec(ctx, "drop database if exists "+quotePG(name))
	return err
}

func (m PostgresManager) DatabaseExists(ctx context.Context, name string) (bool, error) {
	n, err := db.SelectOne[int64](m.DB.Context(ctx), "select count(*) from pg_database where datname = ?", name)
	return n > 0, err
}

// MySQLManager manages MySQL/MariaDB databases.
type MySQLManager struct{ DB *db.DB }

func (m MySQLManager) CreateDatabase(ctx context.Context, name string) error {
	if err := validateIdent(name); err != nil {
		return err
	}
	_, err := m.DB.Exec(ctx, "create database if not exists "+quoteMy(name))
	return err
}

func (m MySQLManager) DeleteDatabase(ctx context.Context, name string) error {
	if err := validateIdent(name); err != nil {
		return err
	}
	_, err := m.DB.Exec(ctx, "drop database if exists "+quoteMy(name))
	return err
}

func (m MySQLManager) DatabaseExists(ctx context.Context, name string) (bool, error) {
	n, err := db.SelectOne[int64](m.DB.Context(ctx), "select count(*) from information_schema.schemata where schema_name = ?", name)
	return n > 0, err
}

// SQLiteManager treats each tenant database as a separate file; creation is a
// no-op because the file appears on first connection.
type SQLiteManager struct{}

func (SQLiteManager) CreateDatabase(context.Context, string) error { return nil }

func (SQLiteManager) DeleteDatabase(context.Context, string) error {
	// File removal is left to the caller that knows the path; pool Close is enough for tests.
	return nil
}

func (SQLiteManager) DatabaseExists(context.Context, string) (bool, error) { return false, nil }

func validateIdent(name string) error {
	if name == "" {
		return fmt.Errorf("database name is empty")
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return fmt.Errorf("database name %q contains invalid characters", name)
	}
	return nil
}

func quotePG(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quoteMy(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

# Testing

Use `laraveltest` with the package installed:

```go
pkg := tenancy.New(func(cfg *tenancy.Config) {
    cfg.Drivers = []db.Driver{sqlite.Driver}
    cfg.CentralDomains = []string{"localhost"}
    cfg.Database.TemplateURL = "sqlite:" + filepath.Join(dir, "{database}")
    cfg.TenantMigrations = migrations
    cfg.Identification.SingleDomainTenants = true
})

client := laraveltest.New(t, laravel.Options{
    Drivers:  []db.Driver{sqlite.Driver},
    Packages: []laravel.Package{pkg},
    Config:   laraveltest.Config(),
}, laraveltest.RefreshDatabase)
```

Drive domain identification with absolute URLs (`http://acme.test/…`) so `Request.Host` is set.

Call `tenancy.End(ctx)` between manual `Initialize` calls when a test must return to the central context.

See `security_test.go` for isolation examples.

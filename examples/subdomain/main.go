// Command subdomain demonstrates subdomain tenant identification
// (acme.{apex}.test) with laravel-go-tenancy on Laravel Herd.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir := filepath.Join("storage")
	_ = os.MkdirAll(dir, 0o755)

	app, pkg, err := newApp(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	if err := seed(ctx, app, pkg); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
	printURLs(pkg)

	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Command path demonstrates path-parameter tenant identification
// (/{tenant}/...) with laravel-go-tenancy on Laravel Herd.
//
//	cd examples/path && ./scripts/setup.sh
//	# open http://laravel-go-tenancy-example-path.com.test/acme/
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
	printURLs()

	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

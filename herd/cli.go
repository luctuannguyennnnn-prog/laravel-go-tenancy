package herd

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// NamedRunner invokes a Herd CLI binary via os/exec.
type NamedRunner struct {
	// Binary is the executable name or path (default "herd").
	Binary string
}

// LookPath resolves the configured binary on PATH.
func (n NamedRunner) LookPath(file string) (string, error) {
	bin := n.Binary
	if bin == "" {
		bin = file
	}
	if bin == "" {
		bin = "herd"
	}
	return exec.LookPath(bin)
}

// Run executes the configured binary with args in dir.
func (n NamedRunner) Run(dir string, args ...string) (string, error) {
	bin := n.Binary
	if bin == "" {
		bin = "herd"
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	out := strings.TrimSpace(buf.String())
	if err != nil {
		if out != "" {
			return out, fmt.Errorf("%w: %s", err, out)
		}
		return out, err
	}
	return out, nil
}

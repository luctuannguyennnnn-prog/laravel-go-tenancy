package herd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// NamedRunner invokes a Herd CLI binary via os/exec.
type NamedRunner struct {
	// Binary is the executable name or path (default "herd").
	Binary string
}

// installPaths is the list of absolute paths checked after PATH lookup fails.
// Tests may override this via InstallPathsForTest; production uses defaultInstallPaths.
var installPaths = defaultInstallPaths

// InstallPathsForTest replaces install-path candidates and returns the previous
// function. Pass nil to restore defaults. Intended for tests only.
func InstallPathsForTest(fn func(binName string) []string) func(binName string) []string {
	prev := installPaths
	if fn == nil {
		installPaths = defaultInstallPaths
	} else {
		installPaths = fn
	}
	return prev
}

// LookPath resolves the configured binary on PATH, then well-known Herd
// install locations. Herd's app server often launches Go apps with a PATH that
// omits its own bin directory, so PATH-only resolution is not enough.
func (n NamedRunner) LookPath(file string) (string, error) {
	return n.resolve(file)
}

// Run executes the configured binary with args in dir. The Herd bin directory
// is prepended to PATH so the herd shim can locate php and sibling tools.
func (n NamedRunner) Run(dir string, args ...string) (string, error) {
	bin, err := n.resolve("")
	if err != nil {
		return "", err
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = withHerdBinOnPath(os.Environ(), filepath.Dir(bin))
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	out := strings.TrimSpace(buf.String())
	if err != nil {
		if out != "" {
			return out, fmt.Errorf("%w: %s", err, out)
		}
		return out, err
	}
	return out, nil
}

func (n NamedRunner) resolve(hint string) (string, error) {
	bin := n.Binary
	if bin == "" {
		bin = hint
	}
	if bin == "" {
		bin = "herd"
	}
	if filepath.IsAbs(bin) {
		if err := executableOK(bin); err != nil {
			return "", err
		}
		return bin, nil
	}
	if path, err := exec.LookPath(bin); err == nil {
		return path, nil
	}
	var last error = exec.ErrNotFound
	for _, candidate := range installPaths(bin) {
		if err := executableOK(candidate); err != nil {
			last = err
			continue
		}
		return candidate, nil
	}
	return "", fmt.Errorf("herd binary %q not found on PATH or in default install locations: %w", bin, last)
}

func executableOK(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	return nil
}

func defaultInstallPaths(binName string) []string {
	if binName == "" {
		binName = "herd"
	}
	// Absolute configured paths are handled before installPaths is consulted.
	if filepath.IsAbs(binName) {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	switch runtime.GOOS {
	case "darwin":
		return []string{filepath.Join(home, "Library", "Application Support", "Herd", "bin", binName)}
	case "windows":
		base := filepath.Join(home, ".config", "herd", "bin")
		return []string{
			filepath.Join(base, binName+".exe"),
			filepath.Join(base, binName),
		}
	default:
		return nil
	}
}

// withHerdBinOnPath copies env and ensures herdBinDir is the first PATH entry.
// The herd CLI is a bash shim that invokes `php` from the same directory.
func withHerdBinOnPath(env []string, herdBinDir string) []string {
	if herdBinDir == "" {
		return env
	}
	out := make([]string, len(env))
	copy(out, env)
	prefix := herdBinDir + string(os.PathListSeparator)
	for i, e := range out {
		if strings.HasPrefix(e, "PATH=") {
			path := strings.TrimPrefix(e, "PATH=")
			if path == "" {
				out[i] = "PATH=" + herdBinDir
				return out
			}
			// Already first?
			if path == herdBinDir || strings.HasPrefix(path, prefix) {
				return out
			}
			out[i] = "PATH=" + prefix + path
			return out
		}
	}
	return append(out, "PATH="+herdBinDir)
}

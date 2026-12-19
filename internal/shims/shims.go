package shims

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/ycftbwc/rpac/internal/detect"
	"github.com/ycftbwc/rpac/internal/registry"
)

// DefaultUserDir returns ~/.local/share/rpac/shims (respecting XDG_DATA_HOME).
func DefaultUserDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "rpac", "shims")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".local", "share", "rpac", "shims")
	}
	return filepath.Join(home, ".local", "share", "rpac", "shims")
}

// DefaultSystemDir returns the system-wide shim directory.
const DefaultSystemDir = "/usr/local/lib/rpac/shims"

// EnableResult summarizes symlink creation.
type EnableResult struct {
	Dir     string
	Created []string
	Skipped []string
}

// Enable creates multicall symlinks inside dir pointing to rpacBin ONLY for
// package managers that do NOT already exist natively on PATH.
func Enable(dir, rpacBin string, env detect.Env) (*EnableResult, error) {
	absBin, err := filepath.Abs(rpacBin)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absBin); err == nil {
		absBin = resolved
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	envCopy := env
	envCopy.SelfExe = absBin
	envCopy.SkipDirs = append(append([]string{}, env.SkipDirs...), dir)

	res := &EnableResult{Dir: dir}
	for _, name := range registry.AllFrontendNames() {
		if detect.FindRealBinary(name, envCopy) != "" {
			res.Skipped = append(res.Skipped, name)
			continue
		}
		linkPath := filepath.Join(dir, name)
		if info, err := os.Lstat(linkPath); err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				if isPointingTo(linkPath, absBin) {
					res.Created = append(res.Created, name)
					continue
				}
			}
			// Do not clobber an unrelated binary/file in dir.
			res.Skipped = append(res.Skipped, name)
			continue
		}
		if err := os.Symlink(absBin, linkPath); err != nil {
			return res, fmt.Errorf("symlink %s -> %s: %w", linkPath, absBin, err)
		}
		res.Created = append(res.Created, name)
	}
	return res, nil
}

// Disable removes only symlinks in dir that resolve to rpacBin.
func Disable(dir, rpacBin string) ([]string, error) {
	absBin, err := filepath.Abs(rpacBin)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absBin); err == nil {
		absBin = resolved
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var removed []string
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		info, err := os.Lstat(p)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if isPointingTo(p, absBin) {
			if err := os.Remove(p); err != nil {
				return removed, err
			}
			removed = append(removed, e.Name())
		}
	}
	sort.Strings(removed)
	return removed, nil
}

// Status lists all active rpac symlinks inside dir.
func Status(dir, rpacBin string) ([]string, error) {
	absBin, err := filepath.Abs(rpacBin)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absBin); err == nil {
		absBin = resolved
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var active []string
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		info, err := os.Lstat(p)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if isPointingTo(p, absBin) {
			active = append(active, e.Name())
		}
	}
	sort.Strings(active)
	return active, nil
}

// FindPassThrough returns a real native binary for name, skipping shim dirs and symlinks to rpac.
func FindPassThrough(name, rpacBin string, env detect.Env) string {
	envCopy := env
	if rpacBin != "" {
		if r, err := filepath.EvalSymlinks(rpacBin); err == nil {
			envCopy.SelfExe = r
		} else {
			envCopy.SelfExe = rpacBin
		}
	}
	return detect.FindRealBinary(name, envCopy)
}

func isPointingTo(linkPath, absBin string) bool {
	resolved, err := filepath.EvalSymlinks(linkPath)
	if err != nil {
		return false
	}
	return filepath.Clean(resolved) == filepath.Clean(absBin)
}

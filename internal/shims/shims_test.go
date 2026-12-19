package shims

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ycftbwc/rpac/internal/detect"
)

func TestEnableSkipsNativeAndDisableOnlyRemovesOwnSymlinks(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	shimDir := filepath.Join(tmp, "shims")
	_ = os.MkdirAll(binDir, 0o755)
	_ = os.MkdirAll(shimDir, 0o755)

	rpacBin := filepath.Join(tmp, "rpac")
	if err := os.WriteFile(rpacBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Fake native pacman binary.
	nativePacman := filepath.Join(binDir, "pacman")
	if err := os.WriteFile(nativePacman, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Foreign symlink inside shimDir pointing to another tool.
	otherBin := filepath.Join(tmp, "other")
	_ = os.WriteFile(otherBin, []byte("#!/bin/sh\nexit 0\n"), 0o755)
	_ = os.Symlink(otherBin, filepath.Join(shimDir, "custom-tool"))

	env := detect.Env{PATH: shimDir + string(os.PathListSeparator) + binDir, SelfExe: rpacBin}
	res, err := Enable(shimDir, rpacBin, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) == 0 {
		t.Fatal("expected foreign PM symlinks to be created")
	}
	if _, err := os.Lstat(filepath.Join(shimDir, "pacman")); !os.IsNotExist(err) {
		t.Fatal("native pacman must NOT be shimmed")
	}
	if _, err := os.Lstat(filepath.Join(shimDir, "apt")); err != nil {
		t.Fatalf("expected foreign apt shim to exist: %v", err)
	}

	// Pass-through must locate real pacman despite shimDir coming first in PATH.
	if got := FindPassThrough("pacman", rpacBin, env); got != nativePacman {
		t.Fatalf("FindPassThrough(pacman) = %q, want %q", got, nativePacman)
	}

	// Disable must remove rpac symlinks but preserve custom-tool symlink.
	removed, err := Disable(shimDir, rpacBin)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != len(res.Created) {
		t.Fatalf("removed %d, want %d", len(removed), len(res.Created))
	}
	if _, err := os.Lstat(filepath.Join(shimDir, "custom-tool")); err != nil {
		t.Fatalf("disable removed unrelated symlink: %v", err)
	}
}

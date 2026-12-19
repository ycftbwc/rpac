package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func makeExec(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDetectDistrosAndSpecialCases(t *testing.T) {
	t.Run("arch_os_release", func(t *testing.T) {
		tmp := t.TempDir()
		bin := filepath.Join(tmp, "bin")
		_ = os.MkdirAll(bin, 0o755)
		makeExec(t, bin, "pacman")
		makeExec(t, bin, "yay") // must prefer pacman over AUR helper
		osr := filepath.Join(tmp, "os-release")
		_ = os.WriteFile(osr, []byte("ID=cachyos\nID_LIKE=arch\n"), 0o644)

		got := DetectTarget(Env{OSReleasePath: osr, PATH: bin, GOOS: "linux"})
		if got != "pacman" {
			t.Fatalf("got %q, want pacman", got)
		}
	})

	t.Run("fedora_dnf5_symlink", func(t *testing.T) {
		tmp := t.TempDir()
		bin := filepath.Join(tmp, "bin")
		_ = os.MkdirAll(bin, 0o755)
		dnf5 := makeExec(t, bin, "dnf5")
		_ = os.Symlink(dnf5, filepath.Join(bin, "dnf"))
		osr := filepath.Join(tmp, "os-release")
		_ = os.WriteFile(osr, []byte("ID=fedora\n"), 0o644)

		got := DetectTarget(Env{OSReleasePath: osr, PATH: bin, GOOS: "linux"})
		if got != "dnf5" {
			t.Fatalf("got %q, want dnf5", got)
		}
	})

	t.Run("rocky_dnf4", func(t *testing.T) {
		tmp := t.TempDir()
		bin := filepath.Join(tmp, "bin")
		_ = os.MkdirAll(bin, 0o755)
		makeExec(t, bin, "dnf")
		osr := filepath.Join(tmp, "os-release")
		_ = os.WriteFile(osr, []byte("ID=rocky\nID_LIKE=\"rhel centos fedora\"\n"), 0o644)

		got := DetectTarget(Env{OSReleasePath: osr, PATH: bin, GOOS: "linux"})
		if got != "dnf" {
			t.Fatalf("got %q, want dnf", got)
		}
	})

	t.Run("ostree_immutable", func(t *testing.T) {
		tmp := t.TempDir()
		bin := filepath.Join(tmp, "bin")
		_ = os.MkdirAll(bin, 0o755)
		makeExec(t, bin, "rpm-ostree")
		makeExec(t, bin, "dnf5")
		ostree := filepath.Join(tmp, "ostree-booted")
		_ = os.WriteFile(ostree, nil, 0o644)

		got := DetectTarget(Env{OSTreePath: ostree, PATH: bin, GOOS: "linux"})
		if got != "rpm-ostree" {
			t.Fatalf("got %q, want rpm-ostree", got)
		}
	})

	t.Run("skips_self_symlinks_and_shim_dir", func(t *testing.T) {
		tmp := t.TempDir()
		shimDir := filepath.Join(tmp, "shims")
		realDir := filepath.Join(tmp, "bin")
		_ = os.MkdirAll(shimDir, 0o755)
		_ = os.MkdirAll(realDir, 0o755)
		self := makeExec(t, tmp, "rpac")
		_ = os.Symlink(self, filepath.Join(shimDir, "apt"))
		_ = os.Symlink(self, filepath.Join(realDir, "dnf"))
		makeExec(t, realDir, "apk")

		env := Env{
			PATH:     shimDir + string(os.PathListSeparator) + realDir,
			SelfExe:  self,
			SkipDirs: []string{shimDir},
			GOOS:     "linux",
		}
		if FindRealBinary("apt", env) != "" {
			t.Fatal("should skip shim dir apt")
		}
		if FindRealBinary("dnf", env) != "" {
			t.Fatal("should skip symlink pointing to SelfExe")
		}
		if got := DetectTarget(env); got != "apk" {
			t.Fatalf("got %q, want apk", got)
		}
	})

	t.Run("env_and_config_priority", func(t *testing.T) {
		env := Env{EnvTarget: "paru", ConfigTarget: "yay", GOOS: "linux"}
		if got := DetectTarget(env); got != "paru" {
			t.Fatalf("got %q, want paru", got)
		}
		env.EnvTarget = ""
		if got := DetectTarget(env); got != "yay" {
			t.Fatalf("got %q, want yay", got)
		}
	})
}

package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderHooksContainKeyFeatures(t *testing.T) {
	bash := RenderBash()
	for _, want := range []string{
		markerStart,
		markerEnd,
		"command_not_found_handle",
		"__rpac_prev_cnf_handle",
		"sudo()",
		"doas()",
		"apt|apt-cache",
		"rpac exec --elevated --",
	} {
		if !strings.Contains(bash, want) {
			t.Errorf("RenderBash missing %q", want)
		}
	}

	zsh := RenderZsh()
	for _, want := range []string{
		"command_not_found_handler",
		"__rpac_prev_cnf_handler",
		"sudo()",
		"doas()",
	} {
		if !strings.Contains(zsh, want) {
			t.Errorf("RenderZsh missing %q", want)
		}
	}

	fish := RenderFish()
	for _, want := range []string{
		"fish_command_not_found",
		"__rpac_prev_cnf",
		"function sudo",
		"function doas",
		"contains -- $argv[1] $__rpac_pms",
	} {
		if !strings.Contains(fish, want) {
			t.Errorf("RenderFish missing %q", want)
		}
	}

	nu := RenderNushell()
	if !strings.Contains(nu, "command_not_found:") {
		t.Errorf("RenderNushell missing hook definition")
	}
}

func TestInstallAndUninstallIdempotent(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, ".config")
	bashrc := filepath.Join(home, ".bashrc")
	if err := os.WriteFile(bashrc, []byte("# existing config\nexport FOO=bar\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := InstallAll(home, xdg, []string{"bash", "zsh", "fish"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 3 {
		t.Fatalf("expected 3 results, got %d", len(res))
	}
	for _, r := range res {
		if !r.Changed {
			t.Errorf("expected %s to report Changed=true on first install", r.Shell)
		}
	}

	// Second install must be idempotent (Changed=false).
	res2, err := InstallAll(home, xdg, []string{"bash", "zsh", "fish"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res2 {
		if r.Changed {
			t.Errorf("expected %s to report Changed=false on second install", r.Shell)
		}
	}

	// Uninstall preserves existing user lines.
	removed, err := UninstallAll(home, xdg)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 3 {
		t.Fatalf("expected 3 removals, got %d", len(removed))
	}
	afterBytes, err := os.ReadFile(bashrc)
	if err != nil {
		t.Fatal(err)
	}
	after := string(afterBytes)
	if !strings.Contains(after, "export FOO=bar") {
		t.Fatalf("uninstall destroyed user content: %q", after)
	}
	if strings.Contains(after, markerStart) {
		t.Fatalf("uninstall left marker behind: %q", after)
	}
}

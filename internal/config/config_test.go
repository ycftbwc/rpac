package config

import (
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rpac", "config.toml")

	// Missing file returns defaults.
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AutoSudo != "auto" || cfg.Color != "auto" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}

	cfg.Target = "pacman"
	cfg.Confirm = true
	cfg.OnlineResolve = true
	cfg.AutoSudo = "always"
	cfg.Color = "never"
	cfg.Quiet = true
	if err := cfg.Set("package_map.foo-dev", "foo-custom"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Target != "pacman" || !reloaded.Confirm || !reloaded.OnlineResolve ||
		reloaded.AutoSudo != "always" || reloaded.Color != "never" || !reloaded.Quiet {
		t.Fatalf("roundtrip mismatch: %+v", reloaded)
	}
	if reloaded.PackageMap["foo-dev"] != "foo-custom" {
		t.Fatalf("package_map mismatch: %+v", reloaded.PackageMap)
	}
}

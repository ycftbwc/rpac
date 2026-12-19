package runner

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ycftbwc/rpac/internal/config"
)

func mockLook(available ...string) func(string) (string, error) {
	m := make(map[string]bool)
	for _, a := range available {
		m[a] = true
	}
	return func(name string) (string, error) {
		if m[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func TestEndToEndCrossDistroTranslations(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		args     []string
		target   string
		euid     int
		sudoUser string
		wantCmds [][]string
		wantWarn bool
	}{
		{
			name:     "apt_on_arch_install_with_sudo",
			source:   "apt",
			args:     []string{"install", "-y", "build-essential", "libssl-dev"},
			target:   "pacman",
			euid:     1000,
			wantCmds: [][]string{{"sudo", "pacman", "-S", "--noconfirm", "base-devel", "openssl"}},
		},
		{
			name:     "apt_search_on_arch_no_sudo",
			source:   "apt",
			args:     []string{"search", "ripgrep"},
			target:   "pacman",
			euid:     1000,
			wantCmds: [][]string{{"pacman", "-Ss", "ripgrep"}},
		},
		{
			name:     "pacman_Syu_on_debian_as_root",
			source:   "pacman",
			args:     []string{"-Syu"},
			target:   "apt",
			euid:     0,
			wantCmds: [][]string{{"apt", "update"}, {"apt", "upgrade"}},
		},
		{
			name:     "pacman_S_on_debian_maps_packages",
			source:   "pacman",
			args:     []string{"-S", "base-devel", "openssl"},
			target:   "apt",
			euid:     0,
			wantCmds: [][]string{{"apt", "install", "build-essential", "libssl-dev"}},
		},
		{
			name:     "apt_on_fedora_dnf5",
			source:   "apt",
			args:     []string{"install", "-y", "build-essential", "libssl-dev"},
			target:   "dnf5",
			euid:     0,
			wantCmds: [][]string{{"dnf5", "install", "-y", "@development-tools", "openssl-devel"}},
		},
		{
			name:     "dnf_on_alpine",
			source:   "dnf",
			args:     []string{"install", "gcc", "openssl-devel"},
			target:   "apk",
			euid:     0,
			wantCmds: [][]string{{"apk", "add", "gcc", "openssl-dev"}},
		},
		{
			name:     "brew_on_ubuntu",
			source:   "brew",
			args:     []string{"install", "ripgrep", "fd"},
			target:   "apt",
			euid:     1000,
			wantCmds: [][]string{{"sudo", "apt", "install", "ripgrep", "fd-find"}},
		},
		{
			name:     "zypper_on_fedora",
			source:   "zypper",
			args:     []string{"in", "-y", "libopenssl-devel"},
			target:   "dnf5",
			euid:     0,
			wantCmds: [][]string{{"dnf5", "install", "-y", "openssl-devel"}},
		},
		{
			name:     "emerge_on_arch",
			source:   "emerge",
			args:     []string{"-avuDN", "@world"},
			target:   "pacman",
			euid:     0,
			wantCmds: [][]string{{"pacman", "-Syu"}},
		},
		{
			name:     "xbps_on_debian",
			source:   "xbps-install",
			args:     []string{"-Suy"},
			target:   "apt",
			euid:     0,
			wantCmds: [][]string{{"apt", "update"}, {"apt", "upgrade", "-y"}},
		},
		{
			name:     "apt_version_pin_stripped_on_arch",
			source:   "apt",
			args:     []string{"install", "curl=8.5.0-1"},
			target:   "pacman",
			euid:     0,
			wantCmds: [][]string{{"pacman", "-S", "curl"}},
			wantWarn: true,
		},
		{
			name:     "apt_version_pin_kept_on_apt",
			source:   "apt",
			args:     []string{"install", "curl=8.5.0-1"},
			target:   "apt-get",
			euid:     0,
			wantCmds: [][]string{{"apt-get", "install", "curl=8.5.0-1"}},
		},
		{
			name:     "aur_helper_drops_root_to_sudo_user",
			source:   "apt",
			args:     []string{"install", "ripgrep"},
			target:   "paru",
			euid:     0,
			sudoUser: "alice",
			wantCmds: [][]string{{"sudo", "-u", "alice", "--", "paru", "-S", "ripgrep"}},
		},
		{
			name:     "doas_fallback_when_no_sudo",
			source:   "apt",
			args:     []string{"install", "vim"},
			target:   "pacman",
			euid:     1000,
			wantCmds: [][]string{{"doas", "pacman", "-S", "vim"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			look := mockLook("sudo")
			if tc.name == "doas_fallback_when_no_sudo" {
				look = mockLook("doas")
			}
			plan, err := BuildPlan(tc.source, tc.args, Options{
				Target:   tc.target,
				Config:   config.Default(),
				EUID:     tc.euid,
				SudoUser: tc.sudoUser,
				LookPath: look,
			})
			if err != nil {
				t.Fatalf("BuildPlan failed: %v", err)
			}
			gotCmds := make([][]string, len(plan.Commands))
			for i, c := range plan.Commands {
				gotCmds[i] = c.Args
			}
			if !reflect.DeepEqual(gotCmds, tc.wantCmds) {
				t.Errorf("commands = %v, want %v", gotCmds, tc.wantCmds)
			}
			if tc.wantWarn && len(plan.Warnings) == 0 {
				t.Errorf("expected warning, got none")
			}
		})
	}
}

func TestAllSkippedPackagesReturnsEmptyPlan(t *testing.T) {
	plan, err := BuildPlan("apt", []string{"install", "python3-venv"}, Options{
		Target:   "pacman",
		Config:   config.Default(),
		EUID:     1000,
		LookPath: mockLook("sudo"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Commands) != 0 {
		t.Fatalf("expected 0 commands when all packages skipped, got %+v", plan.Commands)
	}
	var buf bytes.Buffer
	WriteBanner(&buf, plan, false)
	if !strings.Contains(buf.String(), "skipped") {
		t.Fatalf("expected skipped notice in banner: %s", buf.String())
	}
}

func TestMarshalPlanJSON(t *testing.T) {
	plan, err := BuildPlan("apt", []string{"install", "-y", "libssl-dev"}, Options{
		Target:   "pacman",
		Config:   config.Default(),
		EUID:     0,
		LookPath: mockLook("sudo"),
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalPlanJSON(plan)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, `"target": "pacman"`) || !strings.Contains(s, `"openssl"`) {
		t.Fatalf("unexpected JSON: %s", s)
	}
}

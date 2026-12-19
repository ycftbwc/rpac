package frontend

import (
	"reflect"
	"testing"

	"github.com/ycftbwc/rpac/internal/ir"
	"github.com/ycftbwc/rpac/internal/registry"
)

func TestAllRegisteredFrontendsHaveParser(t *testing.T) {
	for _, f := range registry.AllFrontends() {
		if !HasParser(f.Name) {
			t.Errorf("registered frontend %q has no parser", f.Name)
		}
	}
}

func TestAll60FrontendsParseCommonCommand(t *testing.T) {
	cases := []struct {
		pm   string
		args []string
		op   ir.Op
		pkgs []string
	}{
		// Debian/Ubuntu/APT (8)
		{"apt", []string{"install", "-y", "vim"}, ir.OpInstall, []string{"vim"}},
		{"apt-get", []string{"dist-upgrade", "-y"}, ir.OpDistUpgrade, nil},
		{"apt-cache", []string{"search", "curl"}, ir.OpSearch, []string{"curl"}},
		{"apt-mark", []string{"manual", "git"}, ir.OpMarkManual, []string{"git"}},
		{"apt-file", []string{"search", "libssl.so"}, ir.OpOwnsFile, []string{"libssl.so"}},
		{"dpkg", []string{"-i", "foo.deb"}, ir.OpInstallLocal, []string{"foo.deb"}},
		{"nala", []string{"install", "neovim"}, ir.OpInstall, []string{"neovim"}},
		{"aptitude", []string{"safe-upgrade"}, ir.OpUpgradeAll, nil},

		// Arch/AUR/Manjaro (7)
		{"pacman", []string{"-Syu"}, ir.OpUpgradeAll, nil},
		{"yay", []string{}, ir.OpUpgradeAll, nil},
		{"paru", []string{"ripgrep"}, ir.OpSearch, []string{"ripgrep"}},
		{"pamac", []string{"install", "htop"}, ir.OpInstall, []string{"htop"}},
		{"trizen", []string{"-S", "jq"}, ir.OpInstall, []string{"jq"}},
		{"pikaur", []string{"-Ss", "fd"}, ir.OpSearch, []string{"fd"}},
		{"aura", []string{"-Rns", "nano"}, ir.OpPurge, []string{"nano"}},

		// Fedora/RHEL/RPM/Mageia (10)
		{"dnf", []string{"install", "-y", "git"}, ir.OpInstall, []string{"git"}},
		{"dnf5", []string{"list", "--installed"}, ir.OpListInstalled, nil},
		{"yum", []string{"search", "nginx"}, ir.OpSearch, []string{"nginx"}},
		{"rpm", []string{"-Uvh", "pkg.rpm"}, ir.OpInstallLocal, []string{"pkg.rpm"}},
		{"microdnf", []string{"install", "curl"}, ir.OpInstall, []string{"curl"}},
		{"rpm-ostree", []string{"install", "tmux"}, ir.OpInstall, []string{"tmux"}},
		{"urpmi", []string{"--auto", "vim"}, ir.OpInstall, []string{"vim"}},
		{"urpme", []string{"--auto-orphans"}, ir.OpAutoRemove, nil},
		{"urpmq", []string{"-i", "bash"}, ir.OpInfo, []string{"bash"}},
		{"urpmf", []string{"/usr/bin/git"}, ir.OpOwnsFile, []string{"/usr/bin/git"}},

		// openSUSE & Alpine (2)
		{"zypper", []string{"in", "-y", "vim"}, ir.OpInstall, []string{"vim"}},
		{"apk", []string{"add", "--no-cache", "curl"}, ir.OpInstall, []string{"curl"}},

		// Void & Gentoo (6)
		{"xbps-install", []string{"-Suy"}, ir.OpUpgradeAll, nil},
		{"xbps-remove", []string{"-Ro", "vim"}, ir.OpRemove, []string{"vim"}},
		{"xbps-query", []string{"-Rs", "ripgrep"}, ir.OpSearch, []string{"ripgrep"}},
		{"emerge", []string{"-avuDN", "@world"}, ir.OpUpgradeAll, nil},
		{"equery", []string{"belongs", "/usr/bin/ls"}, ir.OpOwnsFile, []string{"/usr/bin/ls"}},
		{"eix", []string{"neovim"}, ir.OpSearch, []string{"neovim"}},

		// Nix & Guix (4)
		{"nix", []string{"profile", "install", "nixpkgs#ripgrep"}, ir.OpInstall, []string{"ripgrep"}},
		{"nix-env", []string{"-iA", "nixpkgs.jq"}, ir.OpInstall, []string{"jq"}},
		{"nix-channel", []string{"--update"}, ir.OpUpdateIndex, nil},
		{"guix", []string{"install", "emacs"}, ir.OpInstall, []string{"emacs"}},

		// Other Linux (11)
		{"eopkg", []string{"update-repo"}, ir.OpUpdateIndex, nil},
		{"swupd", []string{"bundle-add", "curl"}, ir.OpInstall, []string{"curl"}},
		{"slackpkg", []string{"upgrade-all"}, ir.OpUpgradeAll, nil},
		{"opkg", []string{"find", "wget"}, ir.OpSearch, []string{"wget"}},
		{"cards", []string{"sync"}, ir.OpUpdateIndex, nil},
		{"kiss", []string{"i", "vim"}, ir.OpInstall, []string{"vim"}},
		{"pisi", []string{"it", "git"}, ir.OpInstall, []string{"git"}},
		{"tazpkg", []string{"get-install", "htop"}, ir.OpInstall, []string{"htop"}},
		{"prt-get", []string{"sysup"}, ir.OpUpgradeAll, nil},
		{"scratch", []string{"install", "nano"}, ir.OpInstall, []string{"nano"}},
		{"pkcon", []string{"install", "git"}, ir.OpInstall, []string{"git"}},

		// BSD/macOS/Universal/Windows (12)
		{"brew", []string{"install", "--cask", "firefox"}, ir.OpInstall, []string{"firefox"}},
		{"port", []string{"selfupdate"}, ir.OpUpdateIndex, nil},
		{"pkg", []string{"install", "-y", "vim"}, ir.OpInstall, []string{"vim"}},
		{"pkg_add", []string{"-u"}, ir.OpUpgradeAll, nil},
		{"pkg_delete", []string{"-a"}, ir.OpAutoRemove, nil},
		{"pkg_info", []string{"-L", "vim"}, ir.OpListFiles, []string{"vim"}},
		{"pkgin", []string{"full-upgrade"}, ir.OpDistUpgrade, nil},
		{"flatpak", []string{"install", "flathub", "org.mozilla.firefox"}, ir.OpInstall, []string{"org.mozilla.firefox"}},
		{"snap", []string{"install", "--classic", "code"}, ir.OpInstall, []string{"code"}},
		{"winget", []string{"upgrade", "--all"}, ir.OpUpgradeAll, nil},
		{"choco", []string{"upgrade", "all"}, ir.OpUpgradeAll, nil},
		{"scoop", []string{"update", "*"}, ir.OpUpgradeAll, nil},
	}

	seen := make(map[string]bool)
	for _, tc := range cases {
		seen[tc.pm] = true
		t.Run(tc.pm, func(t *testing.T) {
			got, err := Parse(tc.pm, tc.args)
			if err != nil {
				t.Fatalf("Parse(%q, %v) failed: %v", tc.pm, tc.args, err)
			}
			if got.Op != tc.op {
				t.Errorf("Op = %v, want %v", got.Op, tc.op)
			}
			if len(tc.pkgs) == 0 && len(got.Packages) != 0 {
				t.Errorf("Packages = %v, want empty", got.Packages)
			} else if len(tc.pkgs) > 0 && !reflect.DeepEqual(got.Packages, tc.pkgs) {
				t.Errorf("Packages = %v, want %v", got.Packages, tc.pkgs)
			}
		})
	}
	if len(seen) != len(registry.AllFrontends()) {
		t.Errorf("test covered %d frontends, registry has %d", len(seen), len(registry.AllFrontends()))
	}
}

func TestEdgeCases(t *testing.T) {
	t.Run("pacman_Sy_with_pkg_sets_refresh", func(t *testing.T) {
		got, err := Parse("pacman", []string{"-Sy", "--noconfirm", "curl"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpInstall || !got.Flags.Refresh || !got.Flags.Yes {
			t.Fatalf("unexpected IR: %+v", got)
		}
	})

	t.Run("pacman_Scc_sets_clean_all", func(t *testing.T) {
		got, err := Parse("pacman", []string{"-Scc"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpCleanCache || !got.Flags.CleanAll {
			t.Fatalf("unexpected IR: %+v", got)
		}
	})

	t.Run("pacman_Qdtq_maps_autoremove", func(t *testing.T) {
		got, err := Parse("pacman", []string{"-Qdtq"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpAutoRemove {
			t.Fatalf("Op = %v, want autoremove", got.Op)
		}
	})

	t.Run("pacman_Sii_maps_rdeps", func(t *testing.T) {
		got, err := Parse("pacman", []string{"-Sii", "glibc"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpRDeps {
			t.Fatalf("Op = %v, want rdeps", got.Op)
		}
	})

	t.Run("dpkg_flags", func(t *testing.T) {
		cases := []struct {
			flag string
			op   ir.Op
		}{
			{"-r", ir.OpRemove},
			{"-P", ir.OpPurge},
			{"-L", ir.OpListFiles},
			{"-S", ir.OpOwnsFile},
			{"-s", ir.OpInfo},
		}
		for _, tc := range cases {
			got, err := Parse("dpkg", []string{tc.flag, "git"})
			if err != nil {
				t.Fatalf("dpkg %s: %v", tc.flag, err)
			}
			if got.Op != tc.op {
				t.Errorf("dpkg %s Op = %v, want %v", tc.flag, got.Op, tc.op)
			}
		}
	})

	t.Run("rpm_queries", func(t *testing.T) {
		cases := []struct {
			args []string
			op   ir.Op
		}{
			{[]string{"-qa"}, ir.OpListInstalled},
			{[]string{"-qi", "bash"}, ir.OpInfo},
			{[]string{"-ql", "bash"}, ir.OpListFiles},
			{[]string{"-qf", "/bin/sh"}, ir.OpOwnsFile},
			{[]string{"-qR", "bash"}, ir.OpDeps},
		}
		for _, tc := range cases {
			got, err := Parse("rpm", tc.args)
			if err != nil {
				t.Fatalf("rpm %v: %v", tc.args, err)
			}
			if got.Op != tc.op {
				t.Errorf("rpm %v Op = %v, want %v", tc.args, got.Op, tc.op)
			}
		}
	})

	t.Run("xbps_query_flags", func(t *testing.T) {
		cases := []struct {
			args []string
			op   ir.Op
		}{
			{[]string{"-RS", "vim"}, ir.OpInfo},
			{[]string{"-Ro", "/usr/bin/vim"}, ir.OpOwnsFile},
			{[]string{"-l"}, ir.OpListInstalled},
			{[]string{"-m"}, ir.OpListExplicit},
			{[]string{"-f", "vim"}, ir.OpListFiles},
			{[]string{"-x", "vim"}, ir.OpDeps},
			{[]string{"-X", "vim"}, ir.OpRDeps},
		}
		for _, tc := range cases {
			got, err := Parse("xbps-query", tc.args)
			if err != nil {
				t.Fatalf("xbps-query %v: %v", tc.args, err)
			}
			if got.Op != tc.op {
				t.Errorf("xbps-query %v Op = %v, want %v", tc.args, got.Op, tc.op)
			}
		}
	})

	t.Run("emerge_flags", func(t *testing.T) {
		got, err := Parse("emerge", []string{"-1a", "sys-apps/ripgrep"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpInstall || !got.Flags.AsDeps {
			t.Fatalf("unexpected IR: %+v", got)
		}
		got, err = Parse("emerge", []string{"--depclean"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpAutoRemove {
			t.Fatalf("expected autoremove, got %v", got.Op)
		}
	})

	t.Run("apk_info_flags", func(t *testing.T) {
		cases := []struct {
			flag string
			op   ir.Op
		}{
			{"-L", ir.OpListFiles},
			{"-W", ir.OpOwnsFile},
			{"-R", ir.OpDeps},
			{"-r", ir.OpRDeps},
		}
		for _, tc := range cases {
			got, err := Parse("apk", []string{"info", tc.flag, "curl"})
			if err != nil {
				t.Fatal(err)
			}
			if got.Op != tc.op {
				t.Errorf("apk info %s = %v, want %v", tc.flag, got.Op, tc.op)
			}
		}
	})

	t.Run("apt_purge_autoremove", func(t *testing.T) {
		got, err := Parse("apt", []string{"autoremove", "--purge", "-y", "nginx"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpPurge || !got.Flags.Recursive || !got.Flags.Purge || !got.Flags.Yes {
			t.Fatalf("unexpected IR: %+v", got)
		}
	})

	t.Run("dnf_repoquery_whatrequires", func(t *testing.T) {
		got, err := Parse("dnf", []string{"repoquery", "--whatrequires", "openssl"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Op != ir.OpRDeps || !reflect.DeepEqual(got.Packages, []string{"openssl"}) {
			t.Fatalf("unexpected IR: %+v", got)
		}
	})
}

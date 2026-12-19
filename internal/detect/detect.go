package detect

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ycftbwc/rpac/internal/registry"
)

// Env abstracts host filesystem/env lookups for deterministic testing.
type Env struct {
	OSReleasePath string
	OSTreePath    string
	PATH          string
	Prefix        string
	GOOS          string
	EnvTarget     string
	ConfigTarget  string
	SelfExe       string
	SkipDirs      []string
}

// DefaultEnv constructs an Env from the live runtime environment.
func DefaultEnv(configTarget string) Env {
	selfExe, _ := os.Executable()
	if resolved, err := filepath.EvalSymlinks(selfExe); err == nil {
		selfExe = resolved
	}
	return Env{
		OSReleasePath: "/etc/os-release",
		OSTreePath:    "/run/ostree-booted",
		PATH:          os.Getenv("PATH"),
		Prefix:        os.Getenv("PREFIX"),
		GOOS:          runtime.GOOS,
		EnvTarget:     os.Getenv("RPAC_TARGET"),
		ConfigTarget:  configTarget,
		SelfExe:       selfExe,
		SkipDirs:      DefaultShimDirs(),
	}
}

// DefaultShimDirs returns known rpac shim directories to exclude from native PM probing.
func DefaultShimDirs() []string {
	var dirs []string
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		dirs = append(dirs, filepath.Join(xdg, "rpac", "shims"))
	} else if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "rpac", "shims"))
	}
	dirs = append(dirs, "/usr/local/lib/rpac/shims")
	return dirs
}

// OSRelease holds parsed fields from /etc/os-release.
type OSRelease struct {
	ID         string
	IDLike     []string
	PrettyName string
}

// ParseOSRelease parses an os-release file at path.
func ParseOSRelease(path string) OSRelease {
	var out OSRelease
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		k := strings.TrimSpace(line[:eq])
		v := strings.Trim(strings.TrimSpace(line[eq+1:]), `"'`)
		switch k {
		case "ID":
			out.ID = strings.ToLower(v)
		case "ID_LIKE":
			for _, tok := range strings.Fields(strings.ToLower(v)) {
				out.IDLike = append(out.IDLike, tok)
			}
		case "PRETTY_NAME":
			out.PrettyName = v
		}
	}
	return out
}

// FindRealBinary searches env.PATH for bin while skipping shim directories and symlinks pointing to rpac.
func FindRealBinary(bin string, env Env) string {
	if bin == "" || env.PATH == "" {
		return ""
	}
	skip := make(map[string]struct{}, len(env.SkipDirs))
	for _, d := range env.SkipDirs {
		if d != "" {
			skip[filepath.Clean(d)] = struct{}{}
		}
	}
	selfResolved := ""
	if env.SelfExe != "" {
		if r, err := filepath.EvalSymlinks(env.SelfExe); err == nil {
			selfResolved = r
		} else {
			selfResolved = filepath.Clean(env.SelfExe)
		}
	}

	for _, dir := range filepath.SplitList(env.PATH) {
		if dir == "" {
			continue
		}
		cleanDir := filepath.Clean(dir)
		if _, ok := skip[cleanDir]; ok {
			continue
		}
		cand := filepath.Join(cleanDir, bin)
		info, err := os.Stat(cand)
		if err != nil || info.IsDir() {
			continue
		}
		if info.Mode()&0o111 == 0 {
			continue
		}
		if selfResolved != "" {
			resolved, err := filepath.EvalSymlinks(cand)
			if err != nil {
				resolved = filepath.Clean(cand)
			}
			if resolved == selfResolved {
				continue
			}
		}
		return cand
	}
	return ""
}

// DetectTarget determines the host's primary package manager backend ID.
// Priority: RPAC_TARGET -> config target -> Termux -> OSTree -> os-release -> PATH probe.
func DetectTarget(env Env) string {
	if t := normalizeTarget(env.EnvTarget); t != "" && registry.IsBackend(t) {
		return t
	}
	if t := normalizeTarget(env.ConfigTarget); t != "" && registry.IsBackend(t) {
		return t
	}

	// Termux Android environment.
	if strings.Contains(env.Prefix, "com.termux") && FindRealBinary("pkg", env) != "" {
		return "pkg-termux"
	}

	// Immutable OSTree / Fedora Silverblue / Kinoite / Bazzite.
	if env.OSTreePath != "" {
		if _, err := os.Stat(env.OSTreePath); err == nil && FindRealBinary("rpm-ostree", env) != "" {
			return "rpm-ostree"
		}
	}

	osr := ParseOSRelease(env.OSReleasePath)
	tokens := append([]string{}, osr.ID)
	tokens = append(tokens, osr.IDLike...)

	for _, id := range tokens {
		if id == "" {
			continue
		}
		for _, cand := range distroCandidates(id, env) {
			if cand == "dnf5" {
				if isDNF5(env) {
					return "dnf5"
				}
				continue
			}
			if cand == "dnf" {
				if FindRealBinary("dnf", env) != "" {
					if isDNF5(env) {
						return "dnf5"
					}
					return "dnf"
				}
				continue
			}
			if cand == "pkg-termux" {
				continue
			}
			b, ok := registry.LookupBackend(cand)
			if ok && FindRealBinary(b.Binary, env) != "" {
				return cand
			}
		}
	}

	// OS-family fallbacks.
	switch env.GOOS {
	case "darwin":
		if FindRealBinary("brew", env) != "" {
			return "brew"
		}
		if FindRealBinary("port", env) != "" {
			return "port"
		}
	case "freebsd":
		if FindRealBinary("pkg", env) != "" {
			return "pkg"
		}
	case "netbsd":
		if FindRealBinary("pkgin", env) != "" {
			return "pkgin"
		}
		if FindRealBinary("pkg_add", env) != "" {
			return "pkg_add"
		}
	case "openbsd":
		if FindRealBinary("pkg_add", env) != "" {
			return "pkg_add"
		}
	}

	// Ordered PATH probe fallback (prefer pacman over AUR helpers on Arch).
	probeOrder := []string{
		"pacman", "apt", "apt-get", "dnf5", "dnf", "yum", "microdnf",
		"zypper", "apk", "xbps", "emerge", "eopkg", "nix", "nix-env",
		"guix", "swupd", "slackpkg", "opkg", "urpmi", "cards", "kiss",
		"pisi", "tazpkg", "prt-get", "brew", "port", "pkgin", "pkg",
		"pkg_add", "flatpak", "snap",
	}
	for _, cand := range probeOrder {
		if cand == "dnf5" {
			if isDNF5(env) {
				return "dnf5"
			}
			continue
		}
		b, ok := registry.LookupBackend(cand)
		if ok && FindRealBinary(b.Binary, env) != "" {
			return cand
		}
	}
	return ""
}

// ListNativeFrontends returns all recognized frontend PM command names that exist natively on PATH.
func ListNativeFrontends(env Env) []string {
	var out []string
	for _, f := range registry.AllFrontends() {
		if FindRealBinary(f.Name, env) != "" {
			out = append(out, f.Name)
		}
	}
	return out
}

func isDNF5(env Env) bool {
	if FindRealBinary("dnf5", env) != "" {
		return true
	}
	dnfPath := FindRealBinary("dnf", env)
	if dnfPath == "" {
		return false
	}
	target, err := os.Readlink(dnfPath)
	if err == nil && strings.Contains(strings.ToLower(target), "dnf5") {
		return true
	}
	resolved, err := filepath.EvalSymlinks(dnfPath)
	if err == nil && strings.Contains(strings.ToLower(resolved), "dnf5") {
		return true
	}
	return false
}

func distroCandidates(id string, env Env) []string {
	switch id {
	case "arch", "archarm", "arch32", "cachyos", "endeavouros", "manjaro", "garuda", "artix", "arcolinux", "steam":
		return []string{"pacman"}
	case "debian", "ubuntu", "linuxmint", "pop", "kali", "raspbian", "elementary", "zorin", "devuan", "deepin", "parrot", "mx", "antix", "bodhi", "sparky", "bazzite-deb", "kali-rolling":
		return []string{"apt", "apt-get"}
	case "fedora", "nobara", "ultramarine", "rhel", "centos", "rocky", "almalinux", "ol", "amzn", "eurolinux", "scientific":
		return []string{"dnf5", "dnf", "yum", "microdnf"}
	case "mageia", "openmandriva", "rosa":
		return []string{"dnf5", "dnf", "urpmi"}
	case "opensuse", "opensuse-tumbleweed", "opensuse-leap", "sles", "suse", "microos":
		return []string{"zypper"}
	case "alpine", "postmarketos":
		return []string{"apk"}
	case "void":
		return []string{"xbps"}
	case "gentoo", "funtoo", "calculate":
		return []string{"emerge"}
	case "solus":
		return []string{"eopkg"}
	case "nixos":
		return []string{"nix", "nix-env"}
	case "guix":
		return []string{"guix"}
	case "clear-linux-os":
		return []string{"swupd"}
	case "slackware":
		return []string{"slackpkg"}
	case "openwrt", "lede":
		return []string{"opkg"}
	case "nutyx":
		return []string{"cards"}
	case "kiss":
		return []string{"kiss"}
	case "pisi", "pardus":
		if FindRealBinary("apt", env) != "" {
			return []string{"apt"}
		}
		return []string{"pisi"}
	case "slitaz":
		return []string{"tazpkg"}
	case "crux":
		return []string{"prt-get"}
	case "freebsd", "ghostbsd", "nomadbsd":
		return []string{"pkg"}
	case "netbsd":
		return []string{"pkgin", "pkg_add"}
	case "openbsd":
		return []string{"pkg_add"}
	default:
		return nil
	}
}

func normalizeTarget(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "xbps-install", "xbps-remove", "xbps-query":
		return "xbps"
	case "dnf4":
		return "dnf"
	default:
		return s
	}
}

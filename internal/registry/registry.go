package registry

import (
	"sort"

	"github.com/ycftbwc/rpac/internal/ir"
)

// RootPolicy controls privilege elevation/dropping when executing a backend.
type RootPolicy int

const (
	// RootRequiredForMutating requires elevated privileges for mutating operations.
	RootRequiredForMutating RootPolicy = iota
	// RootForbidden indicates the tool must run as a regular user (AUR helpers, brew, nix, etc.).
	RootForbidden
	// RootNever indicates no root escalation is ever applied (e.g. Termux, flatpak user, scoop).
	RootNever
)

// FrontendInfo describes a supported source package manager command name.
type FrontendInfo struct {
	Name        string
	Family      ir.Family
	Description string
}

// BackendInfo describes a supported target package manager emitter.
type BackendInfo struct {
	Name        string
	Binary      string
	Family      ir.Family
	RootPolicy  RootPolicy
	Description string
}

var frontends = []FrontendInfo{
	// Debian/Ubuntu/APT (8)
	{Name: "apt", Family: ir.FamilyDebian, Description: "Debian/Ubuntu APT frontend"},
	{Name: "apt-get", Family: ir.FamilyDebian, Description: "Debian/Ubuntu APT plumbing CLI"},
	{Name: "apt-cache", Family: ir.FamilyDebian, Description: "Debian/Ubuntu APT cache query tool"},
	{Name: "apt-mark", Family: ir.FamilyDebian, Description: "Debian/Ubuntu package state marker"},
	{Name: "apt-file", Family: ir.FamilyDebian, Description: "Debian/Ubuntu repo file search"},
	{Name: "dpkg", Family: ir.FamilyDebian, Description: "Debian low-level package tool"},
	{Name: "nala", Family: ir.FamilyDebian, Description: "Modern frontend for libapt-pkg"},
	{Name: "aptitude", Family: ir.FamilyDebian, Description: "High-level Debian package manager"},

	// Arch/AUR/Manjaro (7)
	{Name: "pacman", Family: ir.FamilyArch, Description: "Arch Linux package manager"},
	{Name: "yay", Family: ir.FamilyArch, Description: "AUR helper with pacman syntax"},
	{Name: "paru", Family: ir.FamilyArch, Description: "Feature-packed AUR helper"},
	{Name: "pamac", Family: ir.FamilyArch, Description: "Manjaro libalpm/AUR CLI"},
	{Name: "trizen", Family: ir.FamilyArch, Description: "Lightweight AUR helper"},
	{Name: "pikaur", Family: ir.FamilyArch, Description: "AUR helper with minimal deps"},
	{Name: "aura", Family: ir.FamilyArch, Description: "Secure Arch/AUR helper"},

	// Fedora/RHEL/RPM/Mageia (10)
	{Name: "dnf", Family: ir.FamilyFedora, Description: "Fedora/RHEL DNF package manager"},
	{Name: "dnf5", Family: ir.FamilyFedora, Description: "Fedora DNF5 package manager"},
	{Name: "yum", Family: ir.FamilyFedora, Description: "Legacy RHEL/CentOS package manager"},
	{Name: "rpm", Family: ir.FamilyFedora, Description: "Low-level RPM package tool"},
	{Name: "microdnf", Family: ir.FamilyFedora, Description: "Lightweight C DNF for containers"},
	{Name: "rpm-ostree", Family: ir.FamilyFedora, Description: "Hybrid image/package system"},
	{Name: "urpmi", Family: ir.FamilyFedora, Description: "Mageia/Mandriva installer"},
	{Name: "urpme", Family: ir.FamilyFedora, Description: "Mageia/Mandriva remover"},
	{Name: "urpmq", Family: ir.FamilyFedora, Description: "Mageia/Mandriva query tool"},
	{Name: "urpmf", Family: ir.FamilyFedora, Description: "Mageia/Mandriva file finder"},

	// openSUSE & Alpine (2)
	{Name: "zypper", Family: ir.FamilySUSE, Description: "openSUSE/SLES package manager"},
	{Name: "apk", Family: ir.FamilyAlpine, Description: "Alpine Package Keeper"},

	// Void & Gentoo (6)
	{Name: "xbps-install", Family: ir.FamilyVoid, Description: "Void Linux XBPS installer"},
	{Name: "xbps-remove", Family: ir.FamilyVoid, Description: "Void Linux XBPS remover"},
	{Name: "xbps-query", Family: ir.FamilyVoid, Description: "Void Linux XBPS query tool"},
	{Name: "emerge", Family: ir.FamilyGentoo, Description: "Gentoo Portage CLI"},
	{Name: "equery", Family: ir.FamilyGentoo, Description: "Gentoo gentoolkit query tool"},
	{Name: "eix", Family: ir.FamilyGentoo, Description: "Gentoo indexed package search"},

	// Nix & Guix (4)
	{Name: "nix", Family: ir.FamilyNix, Description: "Modern Nix CLI (profile/search)"},
	{Name: "nix-env", Family: ir.FamilyNix, Description: "Classic Nix user environment manager"},
	{Name: "nix-channel", Family: ir.FamilyNix, Description: "Nix channel management tool"},
	{Name: "guix", Family: ir.FamilyGuix, Description: "GNU Guix package manager"},

	// Other Linux (11)
	{Name: "eopkg", Family: ir.FamilySolus, Description: "Solus package manager"},
	{Name: "swupd", Family: ir.FamilyClear, Description: "Clear Linux bundle manager"},
	{Name: "slackpkg", Family: ir.FamilySlackware, Description: "Slackware package manager"},
	{Name: "opkg", Family: ir.FamilyOpenWrt, Description: "OpenWrt/embedded package manager"},
	{Name: "cards", Family: ir.FamilyOther, Description: "NuTyX package manager"},
	{Name: "kiss", Family: ir.FamilyOther, Description: "KISS Linux package manager"},
	{Name: "pisi", Family: ir.FamilyOther, Description: "Pardus/Pisi Linux package manager"},
	{Name: "tazpkg", Family: ir.FamilyOther, Description: "SliTaz package manager"},
	{Name: "prt-get", Family: ir.FamilyOther, Description: "CRUX ports manager"},
	{Name: "scratch", Family: ir.FamilyOther, Description: "Venom Linux package manager"},
	{Name: "pkcon", Family: ir.FamilyUniversal, Description: "PackageKit CLI client"},

	// BSD/macOS/Universal/Windows (12)
	{Name: "brew", Family: ir.FamilyMacOS, Description: "Homebrew package manager"},
	{Name: "port", Family: ir.FamilyMacOS, Description: "MacPorts package manager"},
	{Name: "pkg", Family: ir.FamilyBSD, Description: "FreeBSD/Termux pkg CLI"},
	{Name: "pkg_add", Family: ir.FamilyBSD, Description: "OpenBSD/NetBSD package installer"},
	{Name: "pkg_delete", Family: ir.FamilyBSD, Description: "OpenBSD/NetBSD package remover"},
	{Name: "pkg_info", Family: ir.FamilyBSD, Description: "OpenBSD/NetBSD package query tool"},
	{Name: "pkgin", Family: ir.FamilyBSD, Description: "NetBSD/pkgsrc binary manager"},
	{Name: "flatpak", Family: ir.FamilyUniversal, Description: "Flatpak sandboxed apps"},
	{Name: "snap", Family: ir.FamilyUniversal, Description: "Ubuntu Snap package manager"},
	{Name: "winget", Family: ir.FamilyWindows, Description: "Windows Package Manager"},
	{Name: "choco", Family: ir.FamilyWindows, Description: "Chocolatey for Windows"},
	{Name: "scoop", Family: ir.FamilyWindows, Description: "Scoop for Windows"},
}

var backends = []BackendInfo{
	{Name: "pacman", Binary: "pacman", Family: ir.FamilyArch, RootPolicy: RootRequiredForMutating, Description: "Arch Linux pacman"},
	{Name: "paru", Binary: "paru", Family: ir.FamilyArch, RootPolicy: RootForbidden, Description: "Arch AUR helper paru"},
	{Name: "yay", Binary: "yay", Family: ir.FamilyArch, RootPolicy: RootForbidden, Description: "Arch AUR helper yay"},
	{Name: "pamac", Binary: "pamac", Family: ir.FamilyArch, RootPolicy: RootForbidden, Description: "Manjaro pamac"},
	{Name: "apt", Binary: "apt", Family: ir.FamilyDebian, RootPolicy: RootRequiredForMutating, Description: "Debian/Ubuntu apt"},
	{Name: "apt-get", Binary: "apt-get", Family: ir.FamilyDebian, RootPolicy: RootRequiredForMutating, Description: "Debian/Ubuntu apt-get"},
	{Name: "nala", Binary: "nala", Family: ir.FamilyDebian, RootPolicy: RootRequiredForMutating, Description: "Debian/Ubuntu nala"},
	{Name: "dnf5", Binary: "dnf5", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "Fedora DNF5"},
	{Name: "dnf", Binary: "dnf", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "Fedora/RHEL DNF4"},
	{Name: "yum", Binary: "yum", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "RHEL/CentOS yum"},
	{Name: "microdnf", Binary: "microdnf", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "Container microdnf"},
	{Name: "rpm-ostree", Binary: "rpm-ostree", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "Immutable Fedora rpm-ostree"},
	{Name: "zypper", Binary: "zypper", Family: ir.FamilySUSE, RootPolicy: RootRequiredForMutating, Description: "openSUSE/SLES zypper"},
	{Name: "apk", Binary: "apk", Family: ir.FamilyAlpine, RootPolicy: RootRequiredForMutating, Description: "Alpine apk"},
	{Name: "xbps", Binary: "xbps-install", Family: ir.FamilyVoid, RootPolicy: RootRequiredForMutating, Description: "Void Linux XBPS"},
	{Name: "emerge", Binary: "emerge", Family: ir.FamilyGentoo, RootPolicy: RootRequiredForMutating, Description: "Gentoo Portage"},
	{Name: "eopkg", Binary: "eopkg", Family: ir.FamilySolus, RootPolicy: RootRequiredForMutating, Description: "Solus eopkg"},
	{Name: "nix", Binary: "nix", Family: ir.FamilyNix, RootPolicy: RootForbidden, Description: "Modern Nix profile CLI"},
	{Name: "nix-env", Binary: "nix-env", Family: ir.FamilyNix, RootPolicy: RootForbidden, Description: "Classic Nix env CLI"},
	{Name: "guix", Binary: "guix", Family: ir.FamilyGuix, RootPolicy: RootForbidden, Description: "GNU Guix"},
	{Name: "swupd", Binary: "swupd", Family: ir.FamilyClear, RootPolicy: RootRequiredForMutating, Description: "Clear Linux swupd"},
	{Name: "slackpkg", Binary: "slackpkg", Family: ir.FamilySlackware, RootPolicy: RootRequiredForMutating, Description: "Slackware slackpkg"},
	{Name: "opkg", Binary: "opkg", Family: ir.FamilyOpenWrt, RootPolicy: RootRequiredForMutating, Description: "OpenWrt opkg"},
	{Name: "urpmi", Binary: "urpmi", Family: ir.FamilyFedora, RootPolicy: RootRequiredForMutating, Description: "Mageia urpmi"},
	{Name: "cards", Binary: "cards", Family: ir.FamilyOther, RootPolicy: RootRequiredForMutating, Description: "NuTyX cards"},
	{Name: "kiss", Binary: "kiss", Family: ir.FamilyOther, RootPolicy: RootRequiredForMutating, Description: "KISS Linux kiss"},
	{Name: "pisi", Binary: "pisi", Family: ir.FamilyOther, RootPolicy: RootRequiredForMutating, Description: "Pisi Linux pisi"},
	{Name: "tazpkg", Binary: "tazpkg", Family: ir.FamilyOther, RootPolicy: RootRequiredForMutating, Description: "SliTaz tazpkg"},
	{Name: "prt-get", Binary: "prt-get", Family: ir.FamilyOther, RootPolicy: RootRequiredForMutating, Description: "CRUX prt-get"},
	{Name: "brew", Binary: "brew", Family: ir.FamilyMacOS, RootPolicy: RootForbidden, Description: "Homebrew"},
	{Name: "port", Binary: "port", Family: ir.FamilyMacOS, RootPolicy: RootRequiredForMutating, Description: "MacPorts"},
	{Name: "pkg", Binary: "pkg", Family: ir.FamilyBSD, RootPolicy: RootRequiredForMutating, Description: "FreeBSD pkg"},
	{Name: "pkg-termux", Binary: "pkg", Family: ir.FamilyDebian, RootPolicy: RootNever, Description: "Termux pkg"},
	{Name: "pkgin", Binary: "pkgin", Family: ir.FamilyBSD, RootPolicy: RootRequiredForMutating, Description: "NetBSD pkgin"},
	{Name: "pkg_add", Binary: "pkg_add", Family: ir.FamilyBSD, RootPolicy: RootRequiredForMutating, Description: "OpenBSD/NetBSD pkg_add"},
	{Name: "flatpak", Binary: "flatpak", Family: ir.FamilyUniversal, RootPolicy: RootNever, Description: "Flatpak"},
	{Name: "snap", Binary: "snap", Family: ir.FamilyUniversal, RootPolicy: RootRequiredForMutating, Description: "Snap"},
}

var (
	frontendMap map[string]FrontendInfo
	backendMap  map[string]BackendInfo
)

func init() {
	frontendMap = make(map[string]FrontendInfo, len(frontends))
	for _, f := range frontends {
		frontendMap[f.Name] = f
	}
	backendMap = make(map[string]BackendInfo, len(backends))
	for _, b := range backends {
		backendMap[b.Name] = b
	}
}

// IsFrontend reports whether name is a recognized source package manager CLI.
func IsFrontend(name string) bool {
	_, ok := frontendMap[name]
	return ok
}

// LookupFrontend returns metadata for a frontend CLI name.
func LookupFrontend(name string) (FrontendInfo, bool) {
	f, ok := frontendMap[name]
	return f, ok
}

// IsBackend reports whether name is a supported target backend emitter.
func IsBackend(name string) bool {
	_, ok := backendMap[name]
	return ok
}

// LookupBackend returns metadata for a backend target name.
func LookupBackend(name string) (BackendInfo, bool) {
	b, ok := backendMap[name]
	return b, ok
}

// AllFrontends returns a copy of all registered frontends sorted by name.
func AllFrontends() []FrontendInfo {
	out := make([]FrontendInfo, len(frontends))
	copy(out, frontends)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// AllFrontendNames returns all recognized frontend command names sorted alphabetically.
func AllFrontendNames() []string {
	out := make([]string, len(frontends))
	for i, f := range frontends {
		out[i] = f.Name
	}
	sort.Strings(out)
	return out
}

// AllBackends returns a copy of all registered backends sorted by name.
func AllBackends() []BackendInfo {
	out := make([]BackendInfo, len(backends))
	copy(out, backends)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

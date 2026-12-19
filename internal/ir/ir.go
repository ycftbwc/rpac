package ir

import "fmt"

// Op represents a canonical package management operation.
type Op int

const (
	OpUnknown Op = iota
	OpInstall
	OpInstallLocal
	OpReinstall
	OpRemove
	OpPurge
	OpUpdateIndex
	OpUpgradeAll
	OpDistUpgrade
	OpUpgradePkg
	OpSearch
	OpSearchLocal
	OpInfo
	OpListInstalled
	OpListExplicit
	OpListUpgradable
	OpListFiles
	OpOwnsFile
	OpAutoRemove
	OpCleanCache
	OpDownload
	OpDeps
	OpRDeps
	OpMarkManual
	OpMarkAuto
	OpHold
	OpUnhold
	OpHistory
	OpVerify
	OpRepoList
	OpGroupInstall
)

// String returns a human-readable identifier for the operation.
func (o Op) String() string {
	switch o {
	case OpInstall:
		return "install"
	case OpInstallLocal:
		return "install-local"
	case OpReinstall:
		return "reinstall"
	case OpRemove:
		return "remove"
	case OpPurge:
		return "purge"
	case OpUpdateIndex:
		return "update-index"
	case OpUpgradeAll:
		return "upgrade-all"
	case OpDistUpgrade:
		return "dist-upgrade"
	case OpUpgradePkg:
		return "upgrade-pkg"
	case OpSearch:
		return "search"
	case OpSearchLocal:
		return "search-local"
	case OpInfo:
		return "info"
	case OpListInstalled:
		return "list-installed"
	case OpListExplicit:
		return "list-explicit"
	case OpListUpgradable:
		return "list-upgradable"
	case OpListFiles:
		return "list-files"
	case OpOwnsFile:
		return "owns-file"
	case OpAutoRemove:
		return "autoremove"
	case OpCleanCache:
		return "clean-cache"
	case OpDownload:
		return "download"
	case OpDeps:
		return "deps"
	case OpRDeps:
		return "rdeps"
	case OpMarkManual:
		return "mark-manual"
	case OpMarkAuto:
		return "mark-auto"
	case OpHold:
		return "hold"
	case OpUnhold:
		return "unhold"
	case OpHistory:
		return "history"
	case OpVerify:
		return "verify"
	case OpRepoList:
		return "repo-list"
	case OpGroupInstall:
		return "group-install"
	default:
		return "unknown"
	}
}

// IsMutating reports whether the operation modifies system package state or caches.
func (o Op) IsMutating() bool {
	switch o {
	case OpInstall, OpInstallLocal, OpReinstall, OpRemove, OpPurge,
		OpUpdateIndex, OpUpgradeAll, OpDistUpgrade, OpUpgradePkg,
		OpAutoRemove, OpCleanCache, OpMarkManual, OpMarkAuto,
		OpHold, OpUnhold, OpGroupInstall:
		return true
	default:
		return false
	}
}

// SupportsPkgMap reports whether package names should be translated for this operation.
func (o Op) SupportsPkgMap() bool {
	switch o {
	case OpInstall, OpReinstall, OpRemove, OpPurge, OpUpgradePkg,
		OpInfo, OpDownload, OpDeps, OpRDeps, OpListFiles,
		OpMarkManual, OpMarkAuto, OpHold, OpUnhold:
		return true
	default:
		return false
	}
}

// Family identifies a package manager ecosystem family.
type Family string

const (
	FamilyDebian    Family = "debian"
	FamilyArch      Family = "arch"
	FamilyFedora    Family = "fedora"
	FamilySUSE      Family = "suse"
	FamilyAlpine    Family = "alpine"
	FamilyVoid      Family = "void"
	FamilyGentoo    Family = "gentoo"
	FamilyNix       Family = "nix"
	FamilyGuix      Family = "guix"
	FamilySolus     Family = "solus"
	FamilyClear     Family = "clear"
	FamilySlackware Family = "slackware"
	FamilyOpenWrt   Family = "openwrt"
	FamilyBSD       Family = "bsd"
	FamilyMacOS     Family = "macos"
	FamilyUniversal Family = "universal"
	FamilyWindows   Family = "windows"
	FamilyOther     Family = "other"
)

// PkgMapColumn maps a Family to its column key in pkgmap db.tsv.
func (f Family) PkgMapColumn() string {
	switch f {
	case FamilyDebian:
		return "debian"
	case FamilyArch:
		return "arch"
	case FamilyFedora:
		return "fedora"
	case FamilySUSE:
		return "suse"
	case FamilyAlpine:
		return "alpine"
	case FamilyVoid:
		return "void"
	case FamilyGentoo:
		return "gentoo"
	case FamilyMacOS:
		return "brew"
	case FamilyBSD:
		return "freebsd"
	default:
		return ""
	}
}

// Flags captures normalized cross-distro modifier flags.
type Flags struct {
	Yes           bool `json:"yes,omitempty"`
	DryRun        bool `json:"dry_run,omitempty"`
	Purge         bool `json:"purge,omitempty"`
	Recursive     bool `json:"recursive,omitempty"`
	Force         bool `json:"force,omitempty"`
	Reinstall     bool `json:"reinstall,omitempty"`
	DownloadOnly  bool `json:"download_only,omitempty"`
	Verbose       bool `json:"verbose,omitempty"`
	Quiet         bool `json:"quiet,omitempty"`
	AsDeps        bool `json:"as_deps,omitempty"`
	AsExplicit    bool `json:"as_explicit,omitempty"`
	NoRecommends  bool `json:"no_recommends,omitempty"`
	Refresh       bool `json:"refresh,omitempty"`
	ExactMatch    bool `json:"exact_match,omitempty"`
	InstalledOnly bool `json:"installed_only,omitempty"`
	CleanAll      bool `json:"clean_all,omitempty"`
	Cask          bool `json:"cask,omitempty"`
	SystemWide    bool `json:"system_wide,omitempty"`
}

// CommandIR is the normalized intermediate representation produced by frontends.
type CommandIR struct {
	SourcePM     string   `json:"source_pm"`
	SourceFamily Family   `json:"source_family"`
	Op           Op       `json:"op"`
	Packages     []string `json:"packages,omitempty"`
	Flags        Flags    `json:"flags"`
	UnknownFlags []string `json:"unknown_flags,omitempty"`
	Notes        []string `json:"notes,omitempty"`
	RawArgs      []string `json:"raw_args"`
}

// PkgMapping records how a single package name was translated.
type PkgMapping struct {
	Source  string   `json:"source"`
	Targets []string `json:"targets,omitempty"`
	Tier    string   `json:"tier"` // override, db, heuristic, repology, skip
	Note    string   `json:"note,omitempty"`
}

// PlannedCmd represents one concrete command invocation emitted by a backend.
type PlannedCmd struct {
	Args []string `json:"args"`
}

// Plan represents the full translated execution plan.
type Plan struct {
	SourcePM     string       `json:"source_pm"`
	SourceFamily Family       `json:"source_family"`
	Target       string       `json:"target"`
	TargetFamily Family       `json:"target_family"`
	Op           string       `json:"op"`
	RawArgs      []string     `json:"raw_args"`
	Commands     []PlannedCmd `json:"commands"`
	Mappings     []PkgMapping `json:"mappings,omitempty"`
	Notes        []string     `json:"notes,omitempty"`
	Warnings     []string     `json:"warnings,omitempty"`
	NeedsRoot    bool         `json:"needs_root,omitempty"`
	DropToUser   bool         `json:"drop_to_user,omitempty"`
}

// UnsupportedError is returned when a target backend cannot express an operation.
type UnsupportedError struct {
	Target string
	Op     Op
	Hint   string
}

func (e *UnsupportedError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("%s does not support operation %q: %s", e.Target, e.Op.String(), e.Hint)
	}
	return fmt.Sprintf("%s does not support operation %q", e.Target, e.Op.String())
}

// ParseError is returned when a frontend cannot interpret the given command arguments.
type ParseError struct {
	SourcePM string
	Msg      string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s: %s", e.SourcePM, e.Msg)
}

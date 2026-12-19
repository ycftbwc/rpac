package frontend

import (
	"fmt"
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
	"github.com/ycftbwc/rpac/internal/registry"
)

// Parser converts a package manager's raw CLI args into a normalized CommandIR.
type Parser func(pm string, args []string) (*ir.CommandIR, error)

var parsers = map[string]Parser{
	// Debian/Ubuntu/APT
	"apt":       parseAPT,
	"apt-get":   parseAPT,
	"apt-cache": parseAPTCache,
	"apt-mark":  parseAPTMark,
	"apt-file":  parseAPTFile,
	"dpkg":      parseDPKG,
	"nala":      parseAPT,
	"aptitude":  parseAPT,

	// Arch/AUR/Manjaro
	"pacman": parsePacman,
	"yay":    parsePacman,
	"paru":   parsePacman,
	"pamac":  parsePamac,
	"trizen": parsePacman,
	"pikaur": parsePacman,
	"aura":   parsePacman,

	// Fedora/RHEL/RPM/Mageia
	"dnf":        parseDNF,
	"dnf5":       parseDNF,
	"yum":        parseDNF,
	"rpm":        parseRPM,
	"microdnf":   parseDNF,
	"rpm-ostree": parseRPMOstree,
	"urpmi":      parseURPMI,
	"urpme":      parseURPME,
	"urpmq":      parseURPMQ,
	"urpmf":      parseURPMF,

	// openSUSE & Alpine
	"zypper": parseZypper,
	"apk":    parseAPK,

	// Void & Gentoo
	"xbps-install": parseXBPSInstall,
	"xbps-remove":  parseXBPSRemove,
	"xbps-query":   parseXBPSQuery,
	"emerge":       parseEmerge,
	"equery":       parseEquery,
	"eix":          parseEix,

	// Nix & Guix
	"nix":         parseNix,
	"nix-env":     parseNixEnv,
	"nix-channel": parseNixChannel,
	"guix":        parseGuix,

	// Other Linux
	"eopkg":    parseEopkg,
	"swupd":    parseSwupd,
	"slackpkg": parseSlackpkg,
	"opkg":     parseOpkg,
	"cards":    parseCards,
	"kiss":     parseKiss,
	"pisi":     parsePisi,
	"tazpkg":   parseTazpkg,
	"prt-get":  parsePrtGet,
	"scratch":  parseScratch,
	"pkcon":    parsePkcon,

	// BSD/macOS/Universal/Windows
	"brew":       parseBrew,
	"port":       parsePort,
	"pkg":        parsePkg,
	"pkg_add":    parsePkgAdd,
	"pkg_delete": parsePkgDelete,
	"pkg_info":   parsePkgInfo,
	"pkgin":      parsePkgin,
	"flatpak":    parseFlatpak,
	"snap":       parseSnap,
	"winget":     parseWinget,
	"choco":      parseChoco,
	"scoop":      parseScoop,
}

// Parse dispatches pm and args to the matching frontend parser.
func Parse(pm string, args []string) (*ir.CommandIR, error) {
	p, ok := parsers[pm]
	if !ok {
		return nil, fmt.Errorf("unknown frontend package manager %q", pm)
	}
	res, err := p(pm, args)
	if err != nil {
		return nil, err
	}
	if res.SourcePM == "" {
		res.SourcePM = pm
	}
	if res.SourceFamily == "" {
		if info, found := registry.LookupFrontend(pm); found {
			res.SourceFamily = info.Family
		} else {
			res.SourceFamily = ir.FamilyOther
		}
	}
	if res.RawArgs == nil {
		raw := make([]string, len(args))
		copy(raw, args)
		res.RawArgs = raw
	}
	return res, nil
}

// HasParser reports whether a frontend parser exists for pm.
func HasParser(pm string) bool {
	_, ok := parsers[pm]
	return ok
}

func newIR(pm string, args []string) *ir.CommandIR {
	info, _ := registry.LookupFrontend(pm)
	raw := make([]string, len(args))
	copy(raw, args)
	return &ir.CommandIR{
		SourcePM:     pm,
		SourceFamily: info.Family,
		RawArgs:      raw,
	}
}

func isLocalFileArg(s string) bool {
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") || strings.Contains(s, "://") {
		return true
	}
	lower := strings.ToLower(s)
	for _, ext := range []string{".deb", ".rpm", ".pkg.tar.zst", ".pkg.tar.xz", ".apk", ".xbps", ".ipk", ".flatpak", ".snap"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func allLocalFiles(pkgs []string) bool {
	if len(pkgs) == 0 {
		return false
	}
	for _, p := range pkgs {
		if !isLocalFileArg(p) {
			return false
		}
	}
	return true
}

func splitLongFlag(arg string) (flag, val string, hasEq bool) {
	if i := strings.IndexByte(arg, '='); i >= 0 {
		return arg[:i], arg[i+1:], true
	}
	return arg, "", false
}

func isShortFlagCluster(arg string) bool {
	return len(arg) >= 2 && arg[0] == '-' && arg[1] != '-'
}

func hasFlagValueArg(flag string, valueFlags map[string]bool) bool {
	return valueFlags[flag]
}

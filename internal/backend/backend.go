package backend

import (
	"fmt"

	"github.com/ycftbwc/rpac/internal/ir"
)

// Result holds emitted commands plus backend-specific notes/warnings.
type Result struct {
	Commands []ir.PlannedCmd
	Notes    []string
	Warnings []string
}

// Emitter translates a mapped CommandIR into one or more concrete native commands.
type Emitter func(target string, cmd *ir.CommandIR) (*Result, error)

var emitters = map[string]Emitter{
	"pacman":     emitPacman,
	"paru":       emitPacman,
	"yay":        emitPacman,
	"pamac":      emitPamac,
	"apt":        emitAPT,
	"apt-get":    emitAPT,
	"nala":       emitNala,
	"dnf5":       emitDNF,
	"dnf":        emitDNF,
	"yum":        emitDNF,
	"microdnf":   emitMicroDNF,
	"rpm-ostree": emitRPMOstree,
	"urpmi":      emitURPMI,
	"zypper":     emitZypper,
	"apk":        emitAPK,
	"xbps":       emitXBPS,
	"emerge":     emitEmerge,
	"eopkg":      emitEopkg,
	"nix":        emitNix,
	"nix-env":    emitNixEnv,
	"guix":       emitGuix,
	"swupd":      emitSwupd,
	"slackpkg":   emitSlackpkg,
	"opkg":       emitOpkg,
	"cards":      emitCards,
	"kiss":       emitKiss,
	"pisi":       emitPisi,
	"tazpkg":     emitTazpkg,
	"prt-get":    emitPrtGet,
	"brew":       emitBrew,
	"port":       emitPort,
	"pkg":        emitFreeBSDPkg,
	"pkg-termux": emitTermuxPkg,
	"pkgin":      emitPkgin,
	"pkg_add":    emitPkgAdd,
	"flatpak":    emitFlatpak,
	"snap":       emitSnap,
}

// Emit dispatches cmd to the emitter for target.
func Emit(target string, cmd *ir.CommandIR) (*Result, error) {
	em, ok := emitters[target]
	if !ok {
		return nil, fmt.Errorf("unknown backend target %q", target)
	}
	return em(target, cmd)
}

// HasEmitter reports whether an emitter is registered for target.
func HasEmitter(target string) bool {
	_, ok := emitters[target]
	return ok
}

func one(args ...string) *Result {
	return &Result{Commands: []ir.PlannedCmd{{Args: args}}}
}

func appendPkgs(base []string, pkgs []string) []string {
	out := make([]string, 0, len(base)+len(pkgs))
	out = append(out, base...)
	out = append(out, pkgs...)
	return out
}

func requirePkgs(target string, cmd *ir.CommandIR) error {
	if len(cmd.Packages) == 0 {
		return &ir.ParseError{SourcePM: cmd.SourcePM, Msg: fmt.Sprintf("operation %q requires at least one package name", cmd.Op.String())}
	}
	return nil
}

func unsupported(target string, op ir.Op, hint string) (*Result, error) {
	return nil, &ir.UnsupportedError{Target: target, Op: op, Hint: hint}
}

package runner

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/ycftbwc/rpac/internal/backend"
	"github.com/ycftbwc/rpac/internal/config"
	"github.com/ycftbwc/rpac/internal/frontend"
	"github.com/ycftbwc/rpac/internal/ir"
	"github.com/ycftbwc/rpac/internal/pkgmap"
	"github.com/ycftbwc/rpac/internal/registry"
)

// Options controls translation and execution behavior.
type Options struct {
	Target   string
	Config   *config.Config
	Mapper   *pkgmap.Mapper
	Online   bool
	DryRun   bool
	Elevated bool // user originally invoked via sudo/doas wrapper
	Quiet    bool
	NoColor  bool
	Confirm  bool
	EUID     int
	SudoUser string
	LookPath func(string) (string, error)
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	UseExec  bool // use syscall.Exec when running a single command
}

// BuildPlan parses sourcePM+args, maps package names, emits backend commands,
// and attaches privilege policy metadata without executing anything.
func BuildPlan(sourcePM string, args []string, opts Options) (*ir.Plan, error) {
	if opts.Config == nil {
		opts.Config = config.Default()
	}
	if opts.Mapper == nil {
		opts.Mapper = pkgmap.New(pkgmap.Options{Overrides: opts.Config.PackageMap})
	}
	if opts.LookPath == nil {
		opts.LookPath = exec.LookPath
	}

	parsed, err := frontend.Parse(sourcePM, args)
	if err != nil {
		return nil, err
	}

	target := opts.Target
	bInfo, ok := registry.LookupBackend(target)
	if !ok {
		return nil, fmt.Errorf("unknown target package manager %q", target)
	}

	plan := &ir.Plan{
		SourcePM:     parsed.SourcePM,
		SourceFamily: parsed.SourceFamily,
		Target:       target,
		TargetFamily: bInfo.Family,
		Op:           parsed.Op.String(),
		RawArgs:      parsed.RawArgs,
		Notes:        append([]string{}, parsed.Notes...),
	}

	if len(parsed.UnknownFlags) > 0 {
		plan.Notes = append(plan.Notes, "ignored unrecognized flags: "+strings.Join(parsed.UnknownFlags, " "))
	}

	// Strip APT version (=1.2.3) or release (/bookworm-backports) qualifiers for non-APT targets.
	pkgs := make([]string, len(parsed.Packages))
	copy(pkgs, parsed.Packages)
	if parsed.SourceFamily == ir.FamilyDebian && bInfo.Family != ir.FamilyDebian && parsed.Op.SupportsPkgMap() {
		for i, p := range pkgs {
			if stripped, reason := stripAPTQualifier(p); reason != "" {
				pkgs[i] = stripped
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("stripped %s from %q -> %q", reason, p, stripped))
			}
		}
	}

	// Package name mapping (Tier 0 -> Tier 1 -> Tier 3 -> Tier 2).
	if parsed.Op.SupportsPkgMap() && len(pkgs) > 0 {
		online := opts.Online || opts.Config.OnlineResolve
		mapped, records := opts.Mapper.MapPackages(pkgs, parsed.SourceFamily, bInfo.Family, online)
		plan.Mappings = records
		pkgs = mapped
		if len(pkgs) == 0 {
			for _, r := range records {
				if r.Tier == "skip" {
					plan.Notes = append(plan.Notes, fmt.Sprintf("skipped %s (%s)", r.Source, r.Note))
				}
			}
			plan.Notes = append(plan.Notes, "all requested packages were skipped because they are unnecessary or unavailable on "+target)
			return plan, nil
		}
	}
	parsed.Packages = pkgs

	emitted, err := backend.Emit(target, parsed)
	if err != nil {
		return nil, err
	}
	plan.Notes = append(plan.Notes, emitted.Notes...)
	plan.Warnings = append(plan.Warnings, emitted.Warnings...)

	// Privilege escalation or dropping.
	needsRoot := false
	dropToUser := false
	switch bInfo.RootPolicy {
	case registry.RootRequiredForMutating:
		if parsed.Op.IsMutating() {
			if opts.EUID != 0 && opts.Config.AutoSudo != "never" {
				needsRoot = true
			}
			if opts.Config.AutoSudo == "always" && opts.EUID != 0 {
				needsRoot = true
			}
		}
	case registry.RootForbidden:
		if opts.EUID == 0 {
			if opts.SudoUser != "" && opts.SudoUser != "root" {
				dropToUser = true
				plan.Notes = append(plan.Notes, fmt.Sprintf("%s refuses to run as root; dropping privileges to %s", target, opts.SudoUser))
			} else {
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s should not be run as root", target))
			}
		}
	case registry.RootNever:
		// Never escalate.
	}
	plan.NeedsRoot = needsRoot
	plan.DropToUser = dropToUser

	elevCmd := ""
	if needsRoot {
		elevCmd = findElevator(opts.LookPath)
	}

	plan.Commands = make([]ir.PlannedCmd, 0, len(emitted.Commands))
	for _, c := range emitted.Commands {
		cmdArgs := append([]string{}, c.Args...)
		if dropToUser && opts.SudoUser != "" {
			cmdArgs = append([]string{"sudo", "-u", opts.SudoUser, "--"}, cmdArgs...)
		} else if needsRoot && elevCmd != "" {
			cmdArgs = append([]string{elevCmd}, cmdArgs...)
		}
		plan.Commands = append(plan.Commands, ir.PlannedCmd{Args: cmdArgs})
	}
	return plan, nil
}

// Execute builds a plan, displays the banner, optionally prompts, and executes it.
func Execute(sourcePM string, args []string, opts Options) int {
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	if opts.Stdin == nil {
		opts.Stdin = os.Stdin
	}

	plan, err := BuildPlan(sourcePM, args, opts)
	if err != nil {
		fmt.Fprintf(opts.Stderr, "[rpac] error: %v\n", err)
		return 1
	}

	quiet := opts.Quiet || (opts.Config != nil && opts.Config.Quiet) || os.Getenv("RPAC_QUIET") == "1"
	useColor := shouldUseColor(opts.NoColor, opts.Config, opts.Stderr)
	if !quiet {
		WriteBanner(opts.Stderr, plan, useColor)
	}

	if len(plan.Commands) == 0 {
		return 0
	}
	if opts.DryRun {
		return 0
	}

	// Only ask confirmation for mutating operations when configured.
	parsed, _ := frontend.Parse(sourcePM, args)
	needConfirm := opts.Confirm || (opts.Config != nil && opts.Config.Confirm)
	if needConfirm && parsed != nil && parsed.Op.IsMutating() && !parsed.Flags.Yes {
		if !promptConfirm(opts.Stdin, opts.Stderr) {
			fmt.Fprintln(opts.Stderr, "[rpac] aborted")
			return 130
		}
	}

	if err := os.Setenv("RPAC_ACTIVE", "1"); err != nil {
		// non-fatal
		_ = err
	}

	if opts.UseExec && len(plan.Commands) == 1 {
		cmdArgs := plan.Commands[0].Args
		look := opts.LookPath
		if look == nil {
			look = exec.LookPath
		}
		binPath, err := look(cmdArgs[0])
		if err != nil {
			fmt.Fprintf(opts.Stderr, "[rpac] executable not found: %s\n", cmdArgs[0])
			return 127
		}
		if err := syscall.Exec(binPath, cmdArgs, os.Environ()); err != nil {
			fmt.Fprintf(opts.Stderr, "[rpac] exec failed: %v\n", err)
			return 126
		}
		return 0
	}

	for _, c := range plan.Commands {
		cmd := exec.Command(c.Args[0], c.Args[1:]...)
		cmd.Stdin = opts.Stdin
		cmd.Stdout = opts.Stdout
		cmd.Stderr = opts.Stderr
		cmd.Env = append(os.Environ(), "RPAC_ACTIVE=1")
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				return exitErr.ExitCode()
			}
			fmt.Fprintf(opts.Stderr, "[rpac] failed to run %s: %v\n", c.Args[0], err)
			return 127
		}
	}
	return 0
}

// WriteBanner formats the human-readable translation preview to w.
func WriteBanner(w io.Writer, plan *ir.Plan, color bool) {
	dim := ""
	cyan := ""
	green := ""
	yellow := ""
	reset := ""
	if color {
		dim = "\x1b[2m"
		cyan = "\x1b[36m"
		green = "\x1b[32m"
		yellow = "\x1b[33m"
		reset = "\x1b[0m"
	}

	orig := strings.TrimSpace(plan.SourcePM + " " + shellJoin(plan.RawArgs))
	fmt.Fprintf(w, "%s[rpac]%s %s\n", cyan, reset, orig)
	for _, c := range plan.Commands {
		fmt.Fprintf(w, "    %s->%s %s%s%s\n", dim, reset, green, shellJoin(c.Args), reset)
	}
	if len(plan.Mappings) > 0 {
		var parts []string
		for _, m := range plan.Mappings {
			if m.Tier == "skip" {
				parts = append(parts, fmt.Sprintf("%s (skipped: %s)", m.Source, m.Note))
				continue
			}
			rhs := strings.Join(m.Targets, " ")
			tag := ""
			if m.Tier == "heuristic" || m.Tier == "repology" || m.Tier == "override" {
				tag = " [" + m.Tier + "]"
			}
			parts = append(parts, fmt.Sprintf("%s -> %s%s", m.Source, rhs, tag))
		}
		fmt.Fprintf(w, "    %smapped:%s %s\n", dim, reset, strings.Join(parts, ", "))
	}
	for _, note := range plan.Notes {
		fmt.Fprintf(w, "    %snote:%s %s\n", dim, reset, note)
	}
	for _, warn := range plan.Warnings {
		fmt.Fprintf(w, "    %swarning:%s %s\n", yellow, reset, warn)
	}
}

// MarshalPlanJSON encodes plan as indented JSON.
func MarshalPlanJSON(plan *ir.Plan) ([]byte, error) {
	return json.MarshalIndent(plan, "", "  ")
}

func stripAPTQualifier(pkg string) (string, string) {
	if strings.HasPrefix(pkg, "/") || strings.HasPrefix(pkg, "./") || strings.Contains(pkg, "://") {
		return pkg, ""
	}
	if i := strings.IndexByte(pkg, '='); i > 0 {
		return pkg[:i], "version pin " + pkg[i:]
	}
	if i := strings.IndexByte(pkg, '/'); i > 0 {
		return pkg[:i], "release pin " + pkg[i:]
	}
	return pkg, ""
}

func findElevator(look func(string) (string, error)) string {
	for _, cand := range []string{"sudo", "doas", "pkexec"} {
		if _, err := look(cand); err == nil {
			return cand
		}
	}
	return ""
}

func shouldUseColor(noColor bool, cfg *config.Config, w io.Writer) bool {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	if cfg != nil {
		if cfg.Color == "always" {
			return true
		}
		if cfg.Color == "never" {
			return false
		}
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func promptConfirm(in io.Reader, out io.Writer) bool {
	fmt.Fprint(out, "[rpac] Run translated command? [Y/n] ")
	br := bufio.NewReader(in)
	line, _ := br.ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "" || ans == "y" || ans == "yes"
}

func shellJoin(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\n'\"$`\\|&;<>()*?[]") {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		} else {
			out[i] = a
		}
	}
	return strings.Join(out, " ")
}

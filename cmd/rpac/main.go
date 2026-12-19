package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ycftbwc/rpac/internal/config"
	"github.com/ycftbwc/rpac/internal/detect"
	"github.com/ycftbwc/rpac/internal/ir"
	"github.com/ycftbwc/rpac/internal/pkgmap"
	"github.com/ycftbwc/rpac/internal/registry"
	"github.com/ycftbwc/rpac/internal/runner"
	"github.com/ycftbwc/rpac/internal/shell"
	"github.com/ycftbwc/rpac/internal/shims"
)

// Version is overridden at link time via -ldflags "-X main.Version=...".
var Version = "dev"

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	base := filepath.Base(argv[0])
	args := argv[1:]

	cfgPath := config.DefaultPath()
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] warning: failed to load %s: %v\n", cfgPath, err)
		cfg = config.Default()
	}

	env := detect.DefaultEnv(cfg.Target)
	selfExe, _ := os.Executable()

	// Multicall BusyBox-style shim dispatch when invoked as e.g. `apt`, `dnf`, `pacman`.
	if base != "rpac" && base != "rpac.exe" && registry.IsFrontend(base) {
		if os.Getenv("RPAC_ACTIVE") != "1" {
			if realBin := shims.FindPassThrough(base, selfExe, env); realBin != "" {
				_ = syscall.Exec(realBin, append([]string{base}, args...), os.Environ())
			}
		}
		target := detect.DetectTarget(env)
		if target == "" {
			fmt.Fprintf(os.Stderr, "[rpac] error: could not detect a native package manager on this system\n")
			return 1
		}
		opts := buildOpts(target, cfg)
		opts.UseExec = true
		return runner.Execute(base, args, opts)
	}

	if len(args) == 0 {
		printHelp()
		return 0
	}

	switch args[0] {
	case "translate", "t", "explain":
		return cmdTranslate(args[1:], cfg, env)
	case "exec", "run":
		return cmdExec(args[1:], cfg, env)
	case "map":
		return cmdMap(args[1:], cfg, env)
	case "detect":
		return cmdDetect(args[1:], cfg, cfgPath, env)
	case "list":
		return cmdList(args[1:])
	case "setup":
		return cmdSetup(args[1:], selfExe, env)
	case "shims":
		return cmdShims(args[1:], selfExe, env)
	case "config":
		return cmdConfig(args[1:], cfg, cfgPath)
	case "doctor":
		return cmdDoctor(cfg, cfgPath, selfExe, env)
	case "uninstall":
		return cmdUninstall(selfExe)
	case "version", "--version", "-v", "-V":
		fmt.Printf("rpac %s\n", Version)
		return 0
	case "help", "--help", "-h":
		printHelp()
		return 0
	default:
		// Convenience: allow `rpac apt install vim` directly when first arg is a known frontend.
		if registry.IsFrontend(args[0]) {
			return cmdExec(args, cfg, env)
		}
		fmt.Fprintf(os.Stderr, "[rpac] unknown command %q (run 'rpac help')\n", args[0])
		return 2
	}
}

func buildOpts(target string, cfg *config.Config) runner.Options {
	rep := pkgmap.NewRepologyClient(Version)
	return runner.Options{
		Target:   target,
		Config:   cfg,
		Mapper:   pkgmap.New(pkgmap.Options{Overrides: cfg.PackageMap, Repology: rep}),
		EUID:     os.Geteuid(),
		SudoUser: os.Getenv("SUDO_USER"),
		LookPath: exec.LookPath,
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
	}
}

func parseExecFlags(args []string) (target string, asJSON, online, dryRun, elevated, quiet, noColor, confirm bool, pm string, pmArgs []string, err error) {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		switch {
		case a == "--to" && i+1 < len(args):
			target = args[i+1]
			i += 2
		case strings.HasPrefix(a, "--to="):
			target = strings.TrimPrefix(a, "--to=")
			i++
		case a == "--json":
			asJSON = true
			i++
		case a == "--online":
			online = true
			i++
		case a == "--dry-run" || a == "-n":
			dryRun = true
			i++
		case a == "--elevated":
			elevated = true
			i++
		case a == "--quiet" || a == "-q":
			quiet = true
			i++
		case a == "--no-color":
			noColor = true
			i++
		case a == "--confirm":
			confirm = true
			i++
		case strings.HasPrefix(a, "-"):
			return "", false, false, false, false, false, false, false, "", nil, fmt.Errorf("unknown rpac flag %q (put package manager args after --)", a)
		default:
			goto doneFlags
		}
	}
doneFlags:
	if i >= len(args) {
		return "", false, false, false, false, false, false, false, "", nil, fmt.Errorf("missing package manager command")
	}
	return target, asJSON, online, dryRun, elevated, quiet, noColor, confirm, args[i], args[i+1:], nil
}

func cmdTranslate(args []string, cfg *config.Config, env detect.Env) int {
	target, asJSON, online, _, elevated, _, noColor, _, pm, pmArgs, err := parseExecFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
		return 2
	}
	if target == "" {
		target = detect.DetectTarget(env)
	}
	if target == "" {
		fmt.Fprintln(os.Stderr, "[rpac] error: could not detect target package manager (use --to <target>)")
		return 1
	}
	opts := buildOpts(target, cfg)
	opts.Online = online
	opts.Elevated = elevated
	opts.NoColor = noColor
	plan, err := runner.BuildPlan(pm, pmArgs, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
		return 1
	}
	if asJSON {
		data, err := runner.MarshalPlanJSON(plan)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
			return 1
		}
		fmt.Println(string(data))
		return 0
	}
	runner.WriteBanner(os.Stdout, plan, false)
	return 0
}

func cmdExec(args []string, cfg *config.Config, env detect.Env) int {
	target, _, online, dryRun, elevated, quiet, noColor, confirm, pm, pmArgs, err := parseExecFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
		return 2
	}
	if target == "" {
		target = detect.DetectTarget(env)
	}
	if target == "" {
		fmt.Fprintln(os.Stderr, "[rpac] error: could not detect target package manager (use --to <target>)")
		return 1
	}
	opts := buildOpts(target, cfg)
	opts.Online = online
	opts.DryRun = dryRun
	opts.Elevated = elevated
	opts.Quiet = quiet
	opts.NoColor = noColor
	opts.Confirm = confirm
	opts.UseExec = !confirm && !dryRun
	return runner.Execute(pm, pmArgs, opts)
}

func cmdMap(args []string, cfg *config.Config, env detect.Env) int {
	from := ir.FamilyDebian
	to := ir.Family("")
	online := false
	var pkgs []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--from":
			if i+1 < len(args) {
				from = ir.Family(strings.ToLower(args[i+1]))
				i++
			}
		case "--to":
			if i+1 < len(args) {
				to = ir.Family(strings.ToLower(args[i+1]))
				i++
			}
		case "--online":
			online = true
		default:
			pkgs = append(pkgs, args[i])
		}
	}
	if len(pkgs) == 0 {
		fmt.Fprintln(os.Stderr, "usage: rpac map [--from <family>] [--to <family>] [--online] <pkg...>")
		return 2
	}
	mapper := pkgmap.New(pkgmap.Options{
		Overrides: cfg.PackageMap,
		Repology:  pkgmap.NewRepologyClient(Version),
	})
	if to == "" {
		if t := detect.DetectTarget(env); t != "" {
			if b, ok := registry.LookupBackend(t); ok {
				to = b.Family
			}
		}
	}
	if to == "" {
		for _, p := range pkgs {
			row, ok := mapper.LookupAll(p, from)
			if !ok {
				fmt.Printf("%s: (no curated entry)\n", p)
				continue
			}
			fmt.Printf("%s:\n", p)
			for _, col := range mapper.Columns() {
				if v := row[col]; v != "" && v != "-" {
					fmt.Printf("  %-8s %s\n", col, v)
				}
			}
		}
		return 0
	}
	for _, p := range pkgs {
		targets, rec := mapper.MapOne(p, from, to, online)
		if rec == nil {
			fmt.Printf("%s -> %s (unchanged)\n", p, strings.Join(targets, " "))
		} else if rec.Tier == "skip" {
			fmt.Printf("%s -> (skipped: %s)\n", p, rec.Note)
		} else {
			fmt.Printf("%s -> %s [%s]\n", p, strings.Join(targets, " "), rec.Tier)
		}
	}
	return 0
}

func cmdDetect(args []string, cfg *config.Config, cfgPath string, env detect.Env) int {
	asJSON := false
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		}
	}
	target := detect.DetectTarget(env)
	osr := detect.ParseOSRelease(env.OSReleasePath)
	natives := detect.ListNativeFrontends(env)
	var fam ir.Family
	var binPath string
	if b, ok := registry.LookupBackend(target); ok {
		fam = b.Family
		binPath = detect.FindRealBinary(b.Binary, env)
	}
	if asJSON {
		out := map[string]any{
			"target":     target,
			"family":     fam,
			"binary":     binPath,
			"os_id":      osr.ID,
			"os_like":    osr.IDLike,
			"os_name":    osr.PrettyName,
			"native_pms": natives,
			"config":     cfgPath,
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(data))
		return 0
	}
	if target == "" {
		fmt.Println("target: (none detected)")
		return 1
	}
	fmt.Printf("target:     %s\n", target)
	fmt.Printf("family:     %s\n", fam)
	if binPath != "" {
		fmt.Printf("binary:     %s\n", binPath)
	}
	if osr.PrettyName != "" {
		fmt.Printf("os:         %s\n", osr.PrettyName)
	}
	fmt.Printf("native_pms: %s\n", strings.Join(natives, ", "))
	fmt.Printf("config:     %s\n", cfgPath)
	_ = cfg
	return 0
}

func cmdList(args []string) int {
	mode := "all"
	if len(args) > 0 {
		mode = args[0]
	}
	if mode == "all" || mode == "frontends" {
		fmt.Printf("Frontends (%d):\n", len(registry.AllFrontends()))
		for _, f := range registry.AllFrontends() {
			fmt.Printf("  %-14s %-10s %s\n", f.Name, f.Family, f.Description)
		}
	}
	if mode == "all" {
		fmt.Println()
	}
	if mode == "all" || mode == "backends" {
		fmt.Printf("Backends (%d):\n", len(registry.AllBackends()))
		for _, b := range registry.AllBackends() {
			fmt.Printf("  %-14s %-10s %s\n", b.Name, b.Family, b.Description)
		}
	}
	return 0
}

func cmdSetup(args []string, selfExe string, env detect.Env) int {
	selectedShell := "all"
	enableShims := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--shell":
			if i+1 < len(args) {
				selectedShell = args[i+1]
				i++
			}
		case "--shims":
			enableShims = true
		default:
			fmt.Fprintf(os.Stderr, "[rpac] unknown setup flag %q\n", args[i])
			return 2
		}
	}
	if selectedShell == "nu" || selectedShell == "nushell" {
		fmt.Print(shell.RenderNushell())
		return 0
	}
	var shells []string
	switch selectedShell {
	case "all":
		shells = []string{"bash", "zsh", "fish"}
	case "bash", "zsh", "fish":
		shells = []string{selectedShell}
	default:
		fmt.Fprintf(os.Stderr, "[rpac] unsupported shell %q (use bash|zsh|fish|nu|all)\n", selectedShell)
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
		return 1
	}
	results, err := shell.InstallAll(home, os.Getenv("XDG_CONFIG_HOME"), shells)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] setup error: %v\n", err)
		return 1
	}
	for _, r := range results {
		state := "unchanged"
		if r.Changed {
			state = "installed"
		}
		fmt.Printf("[rpac] %s hook %s: %s\n", r.Shell, state, r.Path)
	}
	if enableShims {
		return cmdShims([]string{"enable", "--user"}, selfExe, env)
	}
	fmt.Println("[rpac] Safe shell hooks active on next shell start (no PATH pollution).")
	fmt.Println("[rpac] Optional: run 'rpac shims enable' if you also want non-interactive multicall symlinks.")
	return 0
}

func cmdShims(args []string, selfExe string, env detect.Env) int {
	if len(args) == 0 {
		args = []string{"status"}
	}
	action := args[0]
	dir := shims.DefaultUserDir()
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--system":
			dir = shims.DefaultSystemDir
		case "--user":
			dir = shims.DefaultUserDir()
		case "--dir":
			if i+1 < len(args) {
				dir = args[i+1]
				i++
			}
		}
	}
	switch action {
	case "enable":
		res, err := shims.Enable(dir, selfExe, env)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] shims enable failed: %v\n", err)
			return 1
		}
		fmt.Printf("[rpac] enabled %d shim(s) in %s (skipped %d native/existing)\n", len(res.Created), res.Dir, len(res.Skipped))
		if !pathContains(os.Getenv("PATH"), res.Dir) {
			fmt.Printf("[rpac] add to PATH: export PATH=\"%s:$PATH\"\n", res.Dir)
		}
		return 0
	case "disable":
		removed, err := shims.Disable(dir, selfExe)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] shims disable failed: %v\n", err)
			return 1
		}
		fmt.Printf("[rpac] removed %d shim(s) from %s\n", len(removed), dir)
		return 0
	case "status":
		active, err := shims.Status(dir, selfExe)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] shims status failed: %v\n", err)
			return 1
		}
		fmt.Printf("shim_dir: %s\nactive:   %d\n", dir, len(active))
		if len(active) > 0 {
			fmt.Printf("commands: %s\n", strings.Join(active, ", "))
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "usage: rpac shims <enable|disable|status> [--user|--system|--dir <dir>]\n")
		return 2
	}
}

func cmdConfig(args []string, cfg *config.Config, cfgPath string) int {
	if len(args) == 0 || args[0] == "show" {
		fmt.Printf("config_path:    %s\n", cfgPath)
		fmt.Printf("target:         %s\n", cfg.Target)
		fmt.Printf("confirm:        %t\n", cfg.Confirm)
		fmt.Printf("online_resolve: %t\n", cfg.OnlineResolve)
		fmt.Printf("auto_sudo:      %s\n", cfg.AutoSudo)
		fmt.Printf("color:          %s\n", cfg.Color)
		fmt.Printf("quiet:          %t\n", cfg.Quiet)
		if len(cfg.PackageMap) > 0 {
			fmt.Println("[package_map]")
			for k, v := range cfg.PackageMap {
				fmt.Printf("  %s = %s\n", k, v)
			}
		}
		return 0
	}
	switch args[0] {
	case "path":
		fmt.Println(cfgPath)
		return 0
	case "get":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: rpac config get <key>")
			return 2
		}
		val, ok := cfg.Get(args[1])
		if !ok {
			fmt.Fprintf(os.Stderr, "[rpac] unknown key %q\n", args[1])
			return 1
		}
		fmt.Println(val)
		return 0
	case "set":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: rpac config set <key> <value>")
			return 2
		}
		if err := cfg.Set(args[1], args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] error: %v\n", err)
			return 1
		}
		if err := cfg.Save(cfgPath); err != nil {
			fmt.Fprintf(os.Stderr, "[rpac] error saving %s: %v\n", cfgPath, err)
			return 1
		}
		fmt.Printf("[rpac] updated %s = %s\n", args[1], args[2])
		return 0
	default:
		fmt.Fprintln(os.Stderr, "usage: rpac config <show|path|get|set>")
		return 2
	}
}

func cmdDoctor(cfg *config.Config, cfgPath, selfExe string, env detect.Env) int {
	target := detect.DetectTarget(env)
	fmt.Printf("version:    %s\n", Version)
	fmt.Printf("binary:     %s\n", selfExe)
	fmt.Printf("config:     %s\n", cfgPath)
	if target == "" {
		fmt.Println("target:     MISSING (no supported native package manager detected)")
	} else {
		b, _ := registry.LookupBackend(target)
		realBin := detect.FindRealBinary(b.Binary, env)
		fmt.Printf("target:     %s (%s) -> %s\n", target, b.Family, realBin)
	}
	home, _ := os.UserHomeDir()
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	fmt.Printf("bash_hook:  %t (%s)\n", shell.IsInstalled(filepath.Join(home, ".bashrc")), filepath.Join(home, ".bashrc"))
	fmt.Printf("zsh_hook:   %t (%s)\n", shell.IsInstalled(filepath.Join(home, ".zshrc")), filepath.Join(home, ".zshrc"))
	fmt.Printf("fish_hook:  %t (%s)\n", shell.IsInstalled(filepath.Join(xdg, "fish", "conf.d", "rpac.fish")), filepath.Join(xdg, "fish", "conf.d", "rpac.fish"))
	active, _ := shims.Status(shims.DefaultUserDir(), selfExe)
	fmt.Printf("user_shims: %d (%s)\n", len(active), shims.DefaultUserDir())
	fmt.Printf("native_pms: %s\n", strings.Join(detect.ListNativeFrontends(env), ", "))
	fmt.Printf("pkgmap_db:  %d curated packages\n", pkgmap.New(pkgmap.Options{}).RowCount())
	_ = cfg
	return 0
}

func cmdUninstall(selfExe string) int {
	home, _ := os.UserHomeDir()
	removedHooks, err := shell.UninstallAll(home, os.Getenv("XDG_CONFIG_HOME"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "[rpac] error removing hooks: %v\n", err)
		return 1
	}
	for _, r := range removedHooks {
		fmt.Printf("[rpac] removed %s hook from %s\n", r.Shell, r.Path)
	}
	removedShims, err := shims.Disable(shims.DefaultUserDir(), selfExe)
	if err == nil && len(removedShims) > 0 {
		fmt.Printf("[rpac] removed %d user shim(s) from %s\n", len(removedShims), shims.DefaultUserDir())
	}
	fmt.Println("[rpac] uninstall complete (remove the rpac binary manually if desired).")
	return 0
}

func pathContains(pathEnv, dir string) bool {
	target := filepath.Clean(dir)
	for _, p := range filepath.SplitList(pathEnv) {
		if filepath.Clean(p) == target {
			return true
		}
	}
	return false
}

func printHelp() {
	fmt.Printf(`rpac %s — cross-distro package manager syntax translator and shim

Usage:
  rpac translate [--to <target>] [--json] [--online] -- <pm> <args...>
  rpac exec      [--to <target>] [--dry-run] [--online] [--quiet] -- <pm> <args...>
  rpac map       [--from <family>] [--to <family>] [--online] <pkg...>
  rpac detect    [--json]
  rpac list      [frontends|backends|all]
  rpac setup     [--shell bash|zsh|fish|nu|all] [--shims]
  rpac shims     <enable|disable|status> [--user|--system|--dir <dir>]
  rpac config    <show|path|get|set>
  rpac doctor
  rpac uninstall
  rpac version

Examples:
  rpac translate -- apt install -y build-essential libssl-dev
  rpac exec -- pacman -Syu
  rpac map --from debian --to arch build-essential python3-venv libssl-dev
  rpac setup --shell all
`, Version)
}

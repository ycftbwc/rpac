package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseBrew(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--cask":
			cmd.Flags.Cask = true
		case "--dry-run", "-n":
			cmd.Flags.DryRun = true
		case "--force", "-f":
			cmd.Flags.Force = true
		case "--verbose", "-v":
			cmd.Flags.Verbose = true
		case "--quiet", "-q":
			cmd.Flags.Quiet = true
		case "--formula":
			// default
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "reinstall":
		cmd.Op = ir.OpReinstall
	case "uninstall", "remove", "rm":
		cmd.Op = ir.OpRemove
	case "update":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list", "ls":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "outdated":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "leaves":
		cmd.Op = ir.OpListExplicit
		cmd.Packages = nil
	case "autoremove":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "cleanup":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "deps":
		cmd.Op = ir.OpDeps
	case "uses":
		cmd.Op = ir.OpRDeps
	case "fetch":
		cmd.Op = ir.OpDownload
	case "pin":
		cmd.Op = ir.OpHold
	case "unpin":
		cmd.Op = ir.OpUnhold
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePort(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-v":
			cmd.Flags.Verbose = true
		case "-q":
			cmd.Flags.Quiet = true
		case "-f":
			cmd.Flags.Force = true
		case "-y":
			cmd.Flags.DryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "uninstall":
		cmd.Op = ir.OpRemove
	case "selfupdate", "sync":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade":
		if len(cmd.Packages) == 0 || (len(cmd.Packages) == 1 && cmd.Packages[0] == "outdated") {
			cmd.Op = ir.OpUpgradeAll
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "installed":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "outdated":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "contents":
		cmd.Op = ir.OpListFiles
	case "provides":
		cmd.Op = ir.OpOwnsFile
	case "deps":
		cmd.Op = ir.OpDeps
	case "rdeps":
		cmd.Op = ir.OpRDeps
	case "reclaim":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "clean":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePkg(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagAll bool
	for _, arg := range args {
		switch arg {
		case "-y", "--yes":
			cmd.Flags.Yes = true
		case "-n", "--dry-run":
			cmd.Flags.DryRun = true
		case "-f", "--force":
			cmd.Flags.Force = true
		case "-a", "--all":
			flagAll = true
		case "-q", "--quiet":
			cmd.Flags.Quiet = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install", "add":
		if allLocalFiles(cmd.Packages) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "remove", "delete", "uninstall":
		cmd.Op = ir.OpRemove
	case "update":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info", "show":
		if flagAll && len(cmd.Packages) == 0 {
			cmd.Op = ir.OpListInstalled
		} else {
			cmd.Op = ir.OpInfo
		}
	case "list-installed":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "autoremove":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "clean":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "fetch":
		cmd.Op = ir.OpDownload
	case "which":
		cmd.Op = ir.OpOwnsFile
	case "lock":
		cmd.Op = ir.OpHold
	case "unlock":
		cmd.Op = ir.OpUnhold
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePkgAdd(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagUpgrade bool
	for _, arg := range args {
		switch arg {
		case "-u":
			flagUpgrade = true
		case "-n":
			cmd.Flags.DryRun = true
		case "-v":
			cmd.Flags.Verbose = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	cmd.Packages = pos
	if flagUpgrade && len(pos) == 0 {
		cmd.Op = ir.OpUpgradeAll
	} else if flagUpgrade {
		cmd.Op = ir.OpUpgradePkg
	} else if len(pos) > 0 {
		cmd.Op = ir.OpInstall
	} else {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing package name or -u"}
	}
	return cmd, nil
}

func parsePkgDelete(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagUnused bool
	for _, arg := range args {
		switch arg {
		case "-a":
			flagUnused = true
		case "-n":
			cmd.Flags.DryRun = true
		case "-v":
			cmd.Flags.Verbose = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	cmd.Packages = pos
	if flagUnused && len(pos) == 0 {
		cmd.Op = ir.OpAutoRemove
	} else {
		cmd.Op = ir.OpRemove
	}
	return cmd, nil
}

func parsePkgInfo(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagListFiles, flagSearch bool
	for _, arg := range args {
		switch arg {
		case "-L":
			flagListFiles = true
		case "-Q":
			flagSearch = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	cmd.Packages = pos
	switch {
	case flagListFiles:
		cmd.Op = ir.OpListFiles
	case flagSearch:
		cmd.Op = ir.OpSearch
	case len(pos) == 0:
		cmd.Op = ir.OpListInstalled
	default:
		cmd.Op = ir.OpInfo
	}
	return cmd, nil
}

func parsePkgin(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-y":
			cmd.Flags.Yes = true
		case "-n":
			cmd.Flags.DryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install", "in":
		cmd.Op = ir.OpInstall
	case "remove", "rm":
		cmd.Op = ir.OpRemove
	case "update", "up":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade", "ug":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "full-upgrade", "fug":
		cmd.Op = ir.OpDistUpgrade
		cmd.Packages = nil
	case "search", "se":
		cmd.Op = ir.OpSearch
	case "show-deps":
		cmd.Op = ir.OpDeps
	case "show-rev-deps":
		cmd.Op = ir.OpRDeps
	case "list", "ls":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "autoremove", "ar":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "clean", "cl":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

var knownFlatpakRemotes = map[string]bool{
	"flathub":       true,
	"flathub-beta":  true,
	"fedora":        true,
	"gnome-nightly": true,
	"kdeapps":       true,
	"origin":        true,
}

func parseFlatpak(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-y", "--assumeyes":
			cmd.Flags.Yes = true
		case "--system":
			cmd.Flags.SystemWide = true
		case "--user":
			cmd.Flags.SystemWide = false
		case "--unused":
			cmd.Flags.Recursive = true
		case "--reinstall":
			cmd.Flags.Reinstall = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	rest := pos[1:]
	if (sub == "install" || sub == "add") && len(rest) >= 2 && knownFlatpakRemotes[strings.ToLower(rest[0])] {
		cmd.Notes = append(cmd.Notes, "stripped flatpak remote "+rest[0])
		rest = rest[1:]
	}
	cmd.Packages = rest
	switch sub {
	case "install":
		if cmd.Flags.Reinstall {
			cmd.Op = ir.OpReinstall
		} else {
			cmd.Op = ir.OpInstall
		}
	case "uninstall", "remove":
		if cmd.Flags.Recursive && len(rest) == 0 {
			cmd.Op = ir.OpAutoRemove
		} else {
			cmd.Op = ir.OpRemove
		}
	case "update":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "remotes":
		cmd.Op = ir.OpRepoList
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseSnap(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--classic", "--devmode", "--edge", "--beta", "--candidate", "--stable":
			cmd.Notes = append(cmd.Notes, "ignored snap confinement/channel flag "+arg)
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "remove":
		cmd.Op = ir.OpRemove
	case "refresh":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "find":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseWinget(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagAll bool
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--all", "-r":
			flagAll = true
		case "-e", "--exact":
			cmd.Flags.ExactMatch = true
		case "--id", "--source", "-s":
			if i+1 < len(args) {
				i++
			}
		case "--accept-package-agreements", "--accept-source-agreements", "--silent", "-h":
			cmd.Flags.Yes = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install", "add":
		cmd.Op = ir.OpInstall
	case "uninstall", "remove", "rm":
		cmd.Op = ir.OpRemove
	case "upgrade", "update":
		if flagAll || len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search", "find":
		cmd.Op = ir.OpSearch
	case "show", "view":
		cmd.Op = ir.OpInfo
	case "list", "ls":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseChoco(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-y", "--yes", "--confirm":
			cmd.Flags.Yes = true
		case "--force", "-f":
			cmd.Flags.Force = true
		case "--whatif", "--noop":
			cmd.Flags.DryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	rest := pos[1:]
	cmd.Packages = rest
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "uninstall":
		cmd.Op = ir.OpRemove
	case "upgrade":
		if len(rest) == 0 || (len(rest) == 1 && strings.EqualFold(rest[0], "all")) {
			cmd.Op = ir.OpUpgradeAll
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search", "find":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "outdated":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseScoop(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
		} else {
			pos = append(pos, arg)
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	rest := pos[1:]
	cmd.Packages = rest
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "uninstall":
		cmd.Op = ir.OpRemove
	case "update":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpdateIndex
		} else if len(rest) == 1 && (rest[0] == "*" || strings.EqualFold(rest[0], "all")) {
			cmd.Op = ir.OpUpgradeAll
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "status":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "cleanup":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "hold":
		cmd.Op = ir.OpHold
	case "unhold":
		cmd.Op = ir.OpUnhold
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

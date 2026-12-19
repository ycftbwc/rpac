package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseEopkg(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-y", "--yes-all":
			cmd.Flags.Yes = true
		case "-n", "--dry-run":
			cmd.Flags.DryRun = true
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
	cmd.Packages = pos[1:]
	switch sub {
	case "install", "it":
		if cmd.Flags.Reinstall {
			cmd.Op = ir.OpReinstall
		} else {
			cmd.Op = ir.OpInstall
		}
	case "remove", "rm":
		cmd.Op = ir.OpRemove
	case "remove-orphans", "rmo":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "upgrade", "up":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "update-repo", "ur":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "search", "sr":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list-installed", "li":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "list-upgrades", "lu":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "list-repo", "lr":
		cmd.Op = ir.OpRepoList
		cmd.Packages = nil
	case "delete-cache", "dc":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "history", "hs":
		cmd.Op = ir.OpHistory
		cmd.Packages = nil
	case "check":
		cmd.Op = ir.OpVerify
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseSwupd(pm string, args []string) (*ir.CommandIR, error) {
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
	cmd.Packages = pos[1:]
	switch sub {
	case "bundle-add":
		cmd.Op = ir.OpInstall
	case "bundle-remove":
		cmd.Op = ir.OpRemove
	case "bundle-list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "update":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "check-update":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "search", "search-file":
		cmd.Op = ir.OpSearch
	case "clean":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "verify":
		cmd.Op = ir.OpVerify
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseSlackpkg(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if arg == "-batch=on" || arg == "-default_answer=y" {
			cmd.Flags.Yes = true
		} else if strings.HasPrefix(arg, "-") {
			cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
		} else {
			pos = append(pos, arg)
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
	case "remove":
		cmd.Op = ir.OpRemove
	case "upgrade":
		cmd.Op = ir.OpUpgradePkg
	case "upgrade-all":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "update":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "search":
		cmd.Op = ir.OpSearch
	case "file-search":
		cmd.Op = ir.OpOwnsFile
	case "info":
		cmd.Op = ir.OpInfo
	case "clean-system":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseOpkg(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--force-overwrite", "--force-depends", "--force-reinstall":
			cmd.Flags.Force = true
		case "--autoremove":
			cmd.Flags.Recursive = true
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
		if allLocalFiles(cmd.Packages) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "remove":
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
	case "find":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list-installed":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "list-upgradable":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "files":
		cmd.Op = ir.OpListFiles
	case "search":
		cmd.Op = ir.OpOwnsFile
	case "depends":
		cmd.Op = ir.OpDeps
	case "whatdepends":
		cmd.Op = ir.OpRDeps
	case "download":
		cmd.Op = ir.OpDownload
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseCards(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagUpgrade bool
	for _, arg := range args {
		switch arg {
		case "-u", "--upgrade":
			flagUpgrade = true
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
		if flagUpgrade {
			cmd.Op = ir.OpUpgradePkg
		} else {
			cmd.Op = ir.OpInstall
		}
	case "remove":
		cmd.Op = ir.OpRemove
	case "sync":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "search":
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

func parseKiss(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	if len(args) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := args[0]
	cmd.Packages = args[1:]
	switch sub {
	case "i", "install", "b", "build":
		cmd.Op = ir.OpInstall
	case "r", "remove":
		cmd.Op = ir.OpRemove
	case "u", "update":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "s", "search":
		cmd.Op = ir.OpSearch
	case "l", "list":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "d", "download":
		cmd.Op = ir.OpDownload
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePisi(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if arg == "-y" || arg == "--yes-all" {
			cmd.Flags.Yes = true
		} else if strings.HasPrefix(arg, "-") {
			cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
		} else {
			pos = append(pos, arg)
		}
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := pos[0]
	cmd.Packages = pos[1:]
	switch sub {
	case "install", "it":
		cmd.Op = ir.OpInstall
	case "remove", "rm":
		cmd.Op = ir.OpRemove
	case "upgrade", "up":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "update-repo", "ur":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "search", "sr":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list-installed", "li":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "delete-cache", "dc":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseTazpkg(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	if len(args) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := args[0]
	cmd.Packages = args[1:]
	switch sub {
	case "get-install", "-gi":
		cmd.Op = ir.OpInstall
	case "install", "-i":
		cmd.Op = ir.OpInstallLocal
	case "remove", "-r":
		cmd.Op = ir.OpRemove
	case "recharge":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade", "up":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "search", "-s":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list", "-l":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "clean-cache":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePrtGet(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	if len(args) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := args[0]
	cmd.Packages = args[1:]
	switch sub {
	case "install", "depinst":
		cmd.Op = ir.OpInstall
	case "remove":
		cmd.Op = ir.OpRemove
	case "update":
		cmd.Op = ir.OpUpgradePkg
	case "sysup":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "listinst":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseScratch(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	if len(args) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := args[0]
	cmd.Packages = args[1:]
	switch sub {
	case "install":
		cmd.Op = ir.OpInstall
	case "remove":
		cmd.Op = ir.OpRemove
	case "sync":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "sysup":
		cmd.Op = ir.OpUpgradeAll
		cmd.Packages = nil
	case "upgrade":
		cmd.Op = ir.OpUpgradePkg
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "installed":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parsePkcon(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-y", "--noninteractive":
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
	case "install":
		cmd.Op = ir.OpInstall
	case "remove":
		cmd.Op = ir.OpRemove
	case "refresh":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "update":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		if len(cmd.Packages) > 1 && (cmd.Packages[0] == "name" || cmd.Packages[0] == "details") {
			cmd.Packages = cmd.Packages[1:]
		}
		cmd.Op = ir.OpSearch
	case "get-details":
		cmd.Op = ir.OpInfo
	case "get-packages":
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case "get-updates":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "what-provides":
		cmd.Op = ir.OpOwnsFile
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

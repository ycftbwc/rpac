package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseDNF(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	valueFlags := map[string]bool{
		"--repo": true, "--enablerepo": true, "--disablerepo": true,
		"--setopt": true, "--releasever": true, "--exclude": true, "-x": true,
		"--destdir": true, "--installroot": true,
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "--") {
			flag, val, hasEq := splitLongFlag(arg)
			switch flag {
			case "--assumeyes", "--yes":
				cmd.Flags.Yes = true
			case "--assumeno":
				cmd.Flags.DryRun = true
			case "--dry-run":
				cmd.Flags.DryRun = true
			case "--refresh":
				cmd.Flags.Refresh = true
			case "--downloadonly":
				cmd.Flags.DownloadOnly = true
			case "--allowerasing":
				cmd.Flags.Force = true
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--quiet":
				cmd.Flags.Quiet = true
			case "--installed":
				cmd.Flags.InstalledOnly = true
			case "--upgrades":
				cmd.Op = ir.OpListUpgradable
			case "--userinstalled":
				cmd.Op = ir.OpListExplicit
			case "--whatrequires":
				cmd.Op = ir.OpRDeps
			case "--requires":
				cmd.Op = ir.OpDeps
			case "--setopt":
				if !hasEq && i+1 < len(args) {
					val = args[i+1]
					i++
				}
				if strings.Contains(val, "tsflags=test") {
					cmd.Flags.DryRun = true
				}
			default:
				if valueFlags[flag] && !hasEq && i+1 < len(args) {
					i++
				} else {
					cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
				}
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'y':
					cmd.Flags.Yes = true
				case 'q':
					cmd.Flags.Quiet = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'C':
					// cacheonly
				case 'x':
					if j == len(arg)-1 && i+1 < len(args) {
						i++
					}
					j = len(arg)
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}

	sub := pos[0]
	rest := pos[1:]
	cmd.Packages = rest

	switch sub {
	case "install", "in":
		if cmd.Flags.DownloadOnly {
			cmd.Op = ir.OpDownload
		} else if allLocalFiles(rest) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "localinstall":
		cmd.Op = ir.OpInstallLocal
	case "reinstall", "rei":
		cmd.Op = ir.OpReinstall
	case "remove", "rm", "erase":
		cmd.Op = ir.OpRemove
	case "autoremove":
		cmd.Op = ir.OpAutoRemove
		cmd.Packages = nil
	case "upgrade", "up", "update":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "distro-sync", "dsync":
		cmd.Op = ir.OpDistUpgrade
	case "check-update", "check-upgrade":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "makecache":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "search", "se":
		cmd.Op = ir.OpSearch
	case "info", "if":
		cmd.Op = ir.OpInfo
	case "list", "ls":
		if cmd.Op == ir.OpListUpgradable || cmd.Op == ir.OpListExplicit {
			cmd.Packages = nil
			break
		}
		if cmd.Flags.InstalledOnly || (len(rest) > 0 && rest[0] == "installed") {
			cmd.Op = ir.OpListInstalled
			cmd.Packages = nil
		} else if len(rest) > 0 && (rest[0] == "updates" || rest[0] == "upgrades") {
			cmd.Op = ir.OpListUpgradable
			cmd.Packages = nil
		} else if len(rest) > 0 {
			cmd.Op = ir.OpInfo
		} else {
			cmd.Op = ir.OpListInstalled
		}
	case "provides", "whatprovides", "wp":
		cmd.Op = ir.OpOwnsFile
	case "download":
		cmd.Op = ir.OpDownload
	case "clean":
		cmd.Op = ir.OpCleanCache
		if len(rest) > 0 && rest[0] == "all" {
			cmd.Flags.CleanAll = true
		}
		cmd.Packages = nil
	case "repoquery", "rq":
		if cmd.Op == ir.OpRDeps || cmd.Op == ir.OpDeps || cmd.Op == ir.OpListExplicit {
			break
		}
		cmd.Op = ir.OpInfo
	case "deplist":
		cmd.Op = ir.OpDeps
	case "mark":
		if len(rest) == 0 {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "mark requires subcommand (install/user/remove/dependency)"}
		}
		markSub := rest[0]
		cmd.Packages = rest[1:]
		switch markSub {
		case "install", "user":
			cmd.Op = ir.OpMarkManual
		case "remove", "dependency":
			cmd.Op = ir.OpMarkAuto
		default:
			return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported mark subcommand " + markSub}
		}
	case "group", "groupinstall":
		if sub == "groupinstall" {
			cmd.Op = ir.OpGroupInstall
		} else if len(rest) >= 2 && rest[0] == "install" {
			cmd.Op = ir.OpGroupInstall
			cmd.Packages = rest[1:]
		} else {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported group subcommand"}
		}
	case "repolist":
		cmd.Op = ir.OpRepoList
		cmd.Packages = nil
	case "history":
		cmd.Op = ir.OpHistory
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseRPM(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var mode byte
	var qA, qI, qL, qF, qR, qWhatRequires bool

	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			switch arg {
			case "--force", "--nodeps":
				cmd.Flags.Force = true
			case "--test":
				cmd.Flags.DryRun = true
			case "--whatrequires":
				qWhatRequires = true
			case "--requires":
				qR = true
			case "--verify":
				mode = 'V'
			case "--erase":
				mode = 'e'
			case "--install":
				mode = 'i'
			case "--upgrade":
				mode = 'U'
			case "--query":
				mode = 'q'
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'i':
					if mode == 'q' {
						qI = true
					} else {
						mode = 'i'
					}
				case 'U', 'F':
					mode = arg[j]
				case 'e':
					mode = 'e'
				case 'q':
					mode = 'q'
				case 'V':
					mode = 'V'
				case 'a':
					qA = true
				case 'l':
					qL = true
				case 'f':
					qF = true
				case 'R':
					qR = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'h':
					// hash progress
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}
	cmd.Packages = pos

	switch mode {
	case 'i', 'U', 'F':
		if allLocalFiles(pos) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case 'e':
		cmd.Op = ir.OpRemove
	case 'V':
		cmd.Op = ir.OpVerify
	case 'q':
		switch {
		case qWhatRequires:
			cmd.Op = ir.OpRDeps
		case qR:
			cmd.Op = ir.OpDeps
		case qF:
			cmd.Op = ir.OpOwnsFile
		case qL:
			cmd.Op = ir.OpListFiles
		case qI:
			cmd.Op = ir.OpInfo
		case qA:
			if len(pos) > 0 {
				cmd.Op = ir.OpSearchLocal
			} else {
				cmd.Op = ir.OpListInstalled
			}
		default:
			if len(pos) > 0 {
				cmd.Op = ir.OpInfo
			} else {
				cmd.Op = ir.OpListInstalled
			}
		}
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "could not determine rpm operation"}
	}
	return cmd, nil
}

func parseRPMOstree(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if arg == "-y" || arg == "--assumeyes" {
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
	case "uninstall":
		cmd.Op = ir.OpRemove
	case "upgrade", "update":
		cmd.Op = ir.OpUpgradeAll
	case "search":
		cmd.Op = ir.OpSearch
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseURPMI(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	autoUpdate := false
	for _, arg := range args {
		switch arg {
		case "--auto":
			cmd.Flags.Yes = true
		case "--auto-update":
			autoUpdate = true
		case "--test":
			cmd.Flags.DryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if autoUpdate && len(pos) == 0 {
		cmd.Op = ir.OpUpgradeAll
		cmd.Flags.Refresh = true
		return cmd, nil
	}
	if len(pos) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing package name"}
	}
	cmd.Op = ir.OpInstall
	cmd.Packages = pos
	return cmd, nil
}

func parseURPME(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--auto":
			cmd.Flags.Yes = true
		case "--auto-orphans":
			cmd.Op = ir.OpAutoRemove
		default:
			if strings.HasPrefix(arg, "-") {
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			} else {
				pos = append(pos, arg)
			}
		}
	}
	if cmd.Op == ir.OpAutoRemove {
		return cmd, nil
	}
	cmd.Op = ir.OpRemove
	cmd.Packages = pos
	return cmd, nil
}

func parseURPMQ(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	info := false
	deps := false
	for _, arg := range args {
		switch arg {
		case "-i":
			info = true
		case "--requires":
			deps = true
		case "-y", "--fuzzy":
			// search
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
	case deps:
		cmd.Op = ir.OpDeps
	case info:
		cmd.Op = ir.OpInfo
	default:
		cmd.Op = ir.OpSearch
	}
	return cmd, nil
}

func parseURPMF(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
		}
	}
	cmd.Op = ir.OpOwnsFile
	cmd.Packages = pos
	return cmd, nil
}

package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseXBPSInstall(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagSync, flagUpdate bool
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "--") {
			flag, _, hasEq := splitLongFlag(arg)
			switch flag {
			case "--sync":
				flagSync = true
				cmd.Flags.Refresh = true
			case "--update":
				flagUpdate = true
			case "--yes":
				cmd.Flags.Yes = true
			case "--dry-run":
				cmd.Flags.DryRun = true
			case "--force":
				cmd.Flags.Force = true
				cmd.Flags.Reinstall = true
			case "--download-only":
				cmd.Flags.DownloadOnly = true
			case "--repository":
				if !hasEq && i+1 < len(args) {
					i++
				}
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'S':
					flagSync = true
					cmd.Flags.Refresh = true
				case 'u':
					flagUpdate = true
				case 'y':
					cmd.Flags.Yes = true
				case 'n':
					cmd.Flags.DryRun = true
				case 'f':
					cmd.Flags.Force = true
					cmd.Flags.Reinstall = true
				case 'D':
					cmd.Flags.DownloadOnly = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'R':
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
	cmd.Packages = pos

	switch {
	case cmd.Flags.DownloadOnly:
		cmd.Op = ir.OpDownload
	case flagUpdate && len(pos) == 0:
		cmd.Op = ir.OpUpgradeAll
	case flagUpdate && len(pos) > 0:
		cmd.Op = ir.OpUpgradePkg
	case flagSync && len(pos) == 0:
		cmd.Op = ir.OpUpdateIndex
	case len(pos) > 0:
		if cmd.Flags.Reinstall {
			cmd.Op = ir.OpReinstall
		} else {
			cmd.Op = ir.OpInstall
		}
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing package or operation flag"}
	}
	return cmd, nil
}

func parseXBPSRemove(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagOrphans, flagClean bool
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			switch arg {
			case "--recursive":
				cmd.Flags.Recursive = true
			case "--remove-orphans":
				flagOrphans = true
			case "--clean-cache":
				flagClean = true
			case "--yes":
				cmd.Flags.Yes = true
			case "--dry-run":
				cmd.Flags.DryRun = true
			case "--force-revdeps":
				cmd.Flags.Force = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'R':
					cmd.Flags.Recursive = true
				case 'o':
					flagOrphans = true
				case 'O':
					flagClean = true
				case 'y':
					cmd.Flags.Yes = true
				case 'n':
					cmd.Flags.DryRun = true
				case 'F':
					cmd.Flags.Force = true
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}
	cmd.Packages = pos
	switch {
	case flagClean && len(pos) == 0 && !flagOrphans:
		cmd.Op = ir.OpCleanCache
	case flagOrphans && len(pos) == 0:
		cmd.Op = ir.OpAutoRemove
	case len(pos) > 0:
		cmd.Op = ir.OpRemove
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing package or flag (-o/-O)"}
	}
	return cmd, nil
}

func parseXBPSQuery(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var hasR, hasS, hasBigS, hasL, hasM, hasF, hasO, hasX, hasBigX bool
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			switch arg {
			case "--repository":
				hasR = true
			case "--search":
				hasS = true
			case "--show":
				hasBigS = true
			case "--list-pkgs":
				hasL = true
			case "--list-manual-pkgs":
				hasM = true
			case "--files":
				hasF = true
			case "--ownedby":
				hasO = true
			case "--deps":
				hasX = true
			case "--revdeps":
				hasBigX = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'R':
					hasR = true
				case 's':
					hasS = true
				case 'S':
					hasBigS = true
				case 'l':
					hasL = true
				case 'm':
					hasM = true
				case 'f':
					hasF = true
				case 'o':
					hasO = true
				case 'x':
					hasX = true
				case 'X':
					hasBigX = true
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}
	cmd.Packages = pos
	switch {
	case hasO:
		cmd.Op = ir.OpOwnsFile
	case hasF:
		cmd.Op = ir.OpListFiles
	case hasBigX:
		cmd.Op = ir.OpRDeps
	case hasX:
		cmd.Op = ir.OpDeps
	case hasM:
		cmd.Op = ir.OpListExplicit
		cmd.Packages = nil
	case hasL:
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	case hasR && hasS:
		cmd.Op = ir.OpSearch
	case hasS:
		cmd.Op = ir.OpSearchLocal
	case hasBigS:
		cmd.Op = ir.OpInfo
	default:
		if len(pos) > 0 {
			cmd.Op = ir.OpInfo
		} else {
			cmd.Op = ir.OpListInstalled
		}
	}
	return cmd, nil
}

func parseEmerge(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagSync, flagUpdate, flagSearch, flagRemove, flagDepclean, flagInfo, flagFetchOnly bool

	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			flag, _, _ := splitLongFlag(arg)
			switch flag {
			case "--sync":
				flagSync = true
			case "--update":
				flagUpdate = true
			case "--search", "--searchdesc":
				flagSearch = true
			case "--unmerge":
				flagRemove = true
			case "--depclean":
				flagDepclean = true
			case "--info":
				flagInfo = true
			case "--fetchonly":
				flagFetchOnly = true
				cmd.Flags.DownloadOnly = true
			case "--pretend":
				cmd.Flags.DryRun = true
			case "--ask":
				cmd.Flags.Yes = false
			case "--oneshot":
				cmd.Flags.AsDeps = true
			case "--select":
				cmd.Flags.AsExplicit = true
			case "--deep", "--newuse", "--changed-use":
				// modifier for world/pkg upgrades
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--quiet":
				cmd.Flags.Quiet = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'a':
					cmd.Flags.Yes = false
				case 'p':
					cmd.Flags.DryRun = true
				case 'u':
					flagUpdate = true
				case 's', 'S':
					flagSearch = true
				case 'C':
					flagRemove = true
				case 'c':
					flagDepclean = true
				case 'f':
					flagFetchOnly = true
					cmd.Flags.DownloadOnly = true
				case '1':
					cmd.Flags.AsDeps = true
				case 'w':
					cmd.Flags.AsExplicit = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'q':
					cmd.Flags.Quiet = true
				case 'D', 'N', 'U':
					// deep/newuse/changed-use
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}

	// Filter @world / world for upgrade-all detection.
	var pkgs []string
	hasWorld := false
	for _, p := range pos {
		if p == "@world" || p == "world" {
			hasWorld = true
			continue
		}
		pkgs = append(pkgs, p)
	}
	cmd.Packages = pkgs

	switch {
	case flagSync:
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case flagSearch:
		cmd.Op = ir.OpSearch
	case flagInfo:
		cmd.Op = ir.OpInfo
	case flagRemove:
		cmd.Op = ir.OpRemove
	case flagDepclean:
		if len(pkgs) == 0 {
			cmd.Op = ir.OpAutoRemove
		} else {
			cmd.Op = ir.OpRemove
		}
	case flagFetchOnly:
		cmd.Op = ir.OpDownload
	case flagUpdate && (hasWorld || len(pkgs) == 0):
		cmd.Op = ir.OpUpgradeAll
	case flagUpdate:
		cmd.Op = ir.OpUpgradePkg
	case cmd.Flags.AsExplicit && len(pkgs) > 0:
		cmd.Op = ir.OpMarkManual
	case len(pkgs) > 0:
		cmd.Op = ir.OpInstall
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing emerge action or package"}
	}
	return cmd, nil
}

func parseEquery(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	if len(args) == 0 {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}
	sub := args[0]
	cmd.Packages = args[1:]
	switch sub {
	case "belongs", "b":
		cmd.Op = ir.OpOwnsFile
	case "files", "f":
		cmd.Op = ir.OpListFiles
	case "depends", "d":
		cmd.Op = ir.OpRDeps
	case "depgraph", "g":
		cmd.Op = ir.OpDeps
	case "list", "l":
		cmd.Op = ir.OpListInstalled
	case "meta", "m":
		cmd.Op = ir.OpInfo
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseEix(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var sync, installed bool
	for _, arg := range args {
		switch arg {
		case "-I", "--installed":
			installed = true
		case "-S", "--description":
		case "--sync":
			sync = true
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
	case sync:
		cmd.Op = ir.OpUpdateIndex
	case installed && len(pos) == 0:
		cmd.Op = ir.OpListInstalled
	case installed:
		cmd.Op = ir.OpSearchLocal
	default:
		cmd.Op = ir.OpSearch
	}
	return cmd, nil
}

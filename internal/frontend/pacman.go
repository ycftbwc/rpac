package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parsePacman(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	isAUR := pm == "yay" || pm == "paru" || pm == "trizen" || pm == "pikaur" || pm == "aura"

	if len(args) == 0 {
		if isAUR {
			cmd.Op = ir.OpUpgradeAll
			return cmd, nil
		}
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing operation flag (e.g. -S, -R, -Q)"}
	}

	var mode byte
	var yCount, sCount, cCount, iCount, tCount int
	var hasU, hasW, hasL, hasE, hasD, hasO, hasM, hasN, hasA, hasS, hasQ bool
	var pkgs []string

	afterDashDash := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if afterDashDash {
			pkgs = append(pkgs, arg)
			continue
		}
		if arg == "--" {
			afterDashDash = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			flag, _, hasEq := splitLongFlag(arg)
			switch flag {
			case "--sync":
				mode = 'S'
			case "--remove":
				mode = 'R'
			case "--query":
				mode = 'Q'
			case "--upgrade":
				mode = 'U'
			case "--database":
				mode = 'D'
			case "--files":
				mode = 'F'
			case "--refresh":
				yCount++
			case "--sysupgrade":
				hasU = true
			case "--search":
				sCount++
				hasS = true
			case "--info":
				iCount++
			case "--clean":
				cCount++
			case "--downloadonly":
				hasW = true
				cmd.Flags.DownloadOnly = true
			case "--list":
				hasL = true
			case "--owns":
				hasO = true
			case "--explicit":
				hasE = true
			case "--deps":
				hasD = true
			case "--unrequired":
				tCount++
			case "--foreign":
				hasM = true
			case "--nosave":
				hasN = true
				cmd.Flags.Purge = true
			case "--recursive":
				cmd.Flags.Recursive = true
			case "--noconfirm":
				cmd.Flags.Yes = true
			case "--confirm":
				cmd.Flags.Yes = false
			case "--print", "--print-format":
				cmd.Flags.DryRun = true
				if flag == "--print-format" && !hasEq && i+1 < len(args) {
					i++
				}
			case "--needed":
				// Natural default on most managers.
			case "--asdeps":
				cmd.Flags.AsDeps = true
			case "--asexplicit":
				cmd.Flags.AsExplicit = true
			case "--quiet":
				cmd.Flags.Quiet = true
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--overwrite", "--ignore", "--ignoregroup", "--dbpath", "--root", "--cachedir", "--config", "--hookdir":
				if !hasEq && i+1 < len(args) {
					i++
				}
				if flag == "--overwrite" {
					cmd.Flags.Force = true
				}
			case "--nodeps":
				cmd.Flags.Force = true
			case "--upgrades":
				hasU = true
			case "--aur", "-a":
				hasA = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				ch := arg[j]
				switch ch {
				case 'S', 'R', 'Q', 'U', 'D', 'F':
					mode = ch
				case 'y':
					yCount++
				case 'u':
					hasU = true
				case 's':
					sCount++
					hasS = true
				case 'i':
					iCount++
				case 'c':
					cCount++
				case 'w':
					hasW = true
					cmd.Flags.DownloadOnly = true
				case 'l':
					hasL = true
				case 'o':
					hasO = true
				case 'e':
					hasE = true
				case 'd':
					hasD = true
				case 't':
					tCount++
				case 'm':
					hasM = true
				case 'n':
					hasN = true
					cmd.Flags.Purge = true
				case 'q':
					hasQ = true
					cmd.Flags.Quiet = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'p':
					cmd.Flags.DryRun = true
				case 'a':
					hasA = true
				case 'k':
					cmd.Op = ir.OpVerify
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(ch))
				}
			}
			continue
		}
		pkgs = append(pkgs, arg)
	}

	_ = hasA
	_ = hasQ
	cmd.Packages = pkgs

	switch mode {
	case 'S':
		if cCount >= 2 {
			cmd.Op = ir.OpCleanCache
			cmd.Flags.CleanAll = true
			cmd.Packages = nil
		} else if cCount == 1 {
			cmd.Op = ir.OpCleanCache
			cmd.Packages = nil
		} else if sCount > 0 && hasS {
			cmd.Op = ir.OpSearch
		} else if iCount >= 2 {
			cmd.Op = ir.OpRDeps
		} else if iCount == 1 {
			cmd.Op = ir.OpInfo
		} else if hasW {
			cmd.Op = ir.OpDownload
		} else if hasU && len(pkgs) == 0 {
			cmd.Op = ir.OpUpgradeAll
			if yCount > 0 {
				cmd.Flags.Refresh = true
			}
		} else if hasU && len(pkgs) > 0 {
			cmd.Op = ir.OpInstall
			cmd.Flags.Refresh = yCount > 0
		} else if yCount > 0 && len(pkgs) == 0 {
			cmd.Op = ir.OpUpdateIndex
		} else if hasL {
			cmd.Op = ir.OpListInstalled
			cmd.Notes = append(cmd.Notes, "pacman -Sl approximated as package listing")
		} else if len(pkgs) > 0 {
			cmd.Op = ir.OpInstall
			cmd.Flags.Refresh = yCount > 0
		} else {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "incomplete -S operation"}
		}
	case 'R':
		if hasN && hasS {
			cmd.Op = ir.OpPurge
			cmd.Flags.Purge = true
			cmd.Flags.Recursive = true
		} else if hasN {
			cmd.Op = ir.OpPurge
			cmd.Flags.Purge = true
		} else if hasS {
			cmd.Op = ir.OpRemove
			cmd.Flags.Recursive = true
		} else {
			cmd.Op = ir.OpRemove
		}
		if len(pkgs) == 1 && pkgs[0] == "-" {
			cmd.Op = ir.OpAutoRemove
			cmd.Packages = nil
		}
	case 'Q':
		if cmd.Op == ir.OpVerify {
			break
		}
		if hasU {
			cmd.Op = ir.OpListUpgradable
		} else if hasD && tCount > 0 {
			cmd.Op = ir.OpAutoRemove
			cmd.Notes = append(cmd.Notes, "pacman -Qdt lists orphan packages; translated to autoremove/orphan check")
		} else if hasE {
			cmd.Op = ir.OpListExplicit
		} else if hasS {
			cmd.Op = ir.OpSearchLocal
		} else if iCount >= 2 {
			cmd.Op = ir.OpRDeps
		} else if iCount == 1 {
			cmd.Op = ir.OpInfo
		} else if hasL {
			cmd.Op = ir.OpListFiles
		} else if hasO {
			cmd.Op = ir.OpOwnsFile
		} else if hasM {
			cmd.Op = ir.OpListExplicit
			cmd.Notes = append(cmd.Notes, "foreign packages (-Qm) have no direct cross-distro equivalent")
		} else {
			cmd.Op = ir.OpListInstalled
		}
	case 'U':
		cmd.Op = ir.OpInstallLocal
	case 'D':
		if cmd.Flags.AsExplicit {
			cmd.Op = ir.OpMarkManual
		} else if cmd.Flags.AsDeps {
			cmd.Op = ir.OpMarkAuto
		} else {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "pacman -D requires --asexplicit or --asdeps"}
		}
	case 'F':
		if yCount > 0 && len(pkgs) == 0 {
			cmd.Op = ir.OpUpdateIndex
		} else if hasL {
			cmd.Op = ir.OpListFiles
		} else {
			cmd.Op = ir.OpOwnsFile
		}
	case 0:
		if isAUR && len(pkgs) > 0 {
			cmd.Op = ir.OpSearch
			cmd.Notes = append(cmd.Notes, pm+" with bare arguments defaults to interactive search")
		} else if cmd.Op != ir.OpUnknown {
			return cmd, nil
		} else {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "missing pacman operation flag (-S, -R, -Q, -U, -D, -F)"}
		}
	}
	return cmd, nil
}

func parsePamac(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--no-confirm":
			cmd.Flags.Yes = true
		case "--dry-run", "-d":
			cmd.Flags.DryRun = true
		case "--orphans", "-o":
			cmd.Flags.Recursive = true
		case "--installed", "-i":
			cmd.Flags.InstalledOnly = true
		case "--force-refresh":
			cmd.Flags.Refresh = true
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
	case "install", "build":
		if allLocalFiles(cmd.Packages) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "reinstall":
		cmd.Op = ir.OpReinstall
	case "remove":
		if cmd.Flags.Recursive && len(cmd.Packages) == 0 {
			cmd.Op = ir.OpAutoRemove
		} else {
			cmd.Op = ir.OpRemove
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		cmd.Op = ir.OpInfo
	case "list":
		if cmd.Flags.Recursive {
			cmd.Op = ir.OpAutoRemove
		} else {
			cmd.Op = ir.OpListInstalled
		}
	case "checkupdates":
		cmd.Op = ir.OpListUpgradable
	case "update", "upgrade":
		cmd.Op = ir.OpUpgradeAll
	case "clean":
		cmd.Op = ir.OpCleanCache
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

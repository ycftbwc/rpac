package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseZypper(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagInstalled, flagUnneeded, flagCleanDeps bool

	for _, arg := range args {
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "--") {
			flag, _, _ := splitLongFlag(arg)
			switch flag {
			case "--non-interactive", "--no-confirm", "--auto-agree-with-licenses":
				cmd.Flags.Yes = true
			case "--dry-run":
				cmd.Flags.DryRun = true
			case "--download-only":
				cmd.Flags.DownloadOnly = true
			case "--force":
				cmd.Flags.Force = true
			case "--clean-deps":
				flagCleanDeps = true
				cmd.Flags.Recursive = true
			case "--installed-only":
				flagInstalled = true
				cmd.Flags.InstalledOnly = true
			case "--unneeded":
				flagUnneeded = true
			case "--no-recommends":
				cmd.Flags.NoRecommends = true
			case "--quiet":
				cmd.Flags.Quiet = true
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--all":
				cmd.Flags.CleanAll = true
			case "--details":
				cmd.Flags.Verbose = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'n', 'y':
					cmd.Flags.Yes = true
				case 'd':
					cmd.Flags.DownloadOnly = true
				case 'f':
					cmd.Flags.Force = true
				case 'u':
					flagCleanDeps = true
					cmd.Flags.Recursive = true
				case 'i':
					flagInstalled = true
					cmd.Flags.InstalledOnly = true
				case 'q':
					cmd.Flags.Quiet = true
				case 'v':
					cmd.Flags.Verbose = true
				case 'D':
					cmd.Flags.DryRun = true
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

	// Parse short flags embedded after subcommand too (handled above already, e.g. zypper se -i).
	_ = flagCleanDeps
	switch sub {
	case "install", "in":
		if cmd.Flags.DownloadOnly {
			cmd.Op = ir.OpDownload
		} else if cmd.Flags.Force {
			cmd.Op = ir.OpReinstall
		} else if allLocalFiles(rest) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "remove", "rm":
		cmd.Op = ir.OpRemove
	case "refresh", "ref":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "update", "up":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "dist-upgrade", "dup":
		cmd.Op = ir.OpDistUpgrade
		cmd.Packages = nil
	case "search", "se":
		if flagInstalled && len(rest) == 0 {
			cmd.Op = ir.OpListInstalled
		} else if flagInstalled {
			cmd.Op = ir.OpSearchLocal
		} else {
			cmd.Op = ir.OpSearch
		}
	case "info", "if":
		cmd.Op = ir.OpInfo
	case "list-updates", "lu":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	case "packages", "pa":
		if flagUnneeded {
			cmd.Op = ir.OpAutoRemove
		} else if flagInstalled {
			cmd.Op = ir.OpListInstalled
		} else {
			cmd.Op = ir.OpListInstalled
		}
		cmd.Packages = nil
	case "what-provides", "wp":
		cmd.Op = ir.OpOwnsFile
	case "clean", "cc":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "repos", "lr":
		cmd.Op = ir.OpRepoList
		cmd.Packages = nil
	case "addlock", "al":
		cmd.Op = ir.OpHold
	case "removelock", "rl":
		cmd.Op = ir.OpUnhold
	case "verify", "ve":
		cmd.Op = ir.OpVerify
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseAPK(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagUpgrade, flagInstalled, flagUpgradable, flagListFiles, flagWhoOwns, flagDepends, flagRDepends bool

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "--") {
			flag, _, hasEq := splitLongFlag(arg)
			switch flag {
			case "--no-cache":
				cmd.Flags.Refresh = true
			case "--update-cache":
				cmd.Flags.Refresh = true
			case "--upgrade":
				flagUpgrade = true
			case "--available":
				cmd.Flags.Force = true
			case "--simulate":
				cmd.Flags.DryRun = true
			case "--purge":
				cmd.Flags.Purge = true
			case "--installed":
				flagInstalled = true
				cmd.Flags.InstalledOnly = true
			case "--upgradable":
				flagUpgradable = true
			case "--contents":
				flagListFiles = true
			case "--who-owns":
				flagWhoOwns = true
			case "--depends":
				flagDepends = true
			case "--rdepends":
				flagRDepends = true
			case "--quiet":
				cmd.Flags.Quiet = true
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--force", "--force-overwrite":
				cmd.Flags.Force = true
			case "--virtual", "-t":
				if !hasEq && i+1 < len(args) {
					cmd.Notes = append(cmd.Notes, "ignored Alpine virtual package name "+args[i+1])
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
				case 'u':
					flagUpgrade = true
				case 'U':
					cmd.Flags.Refresh = true
				case 'a':
					cmd.Flags.Force = true
				case 's':
					cmd.Flags.DryRun = true
				case 'r':
					flagRDepends = true
					cmd.Flags.Recursive = true
				case 'R':
					flagDepends = true
				case 'I':
					flagInstalled = true
					cmd.Flags.InstalledOnly = true
				case 'L':
					flagListFiles = true
				case 'W':
					flagWhoOwns = true
				case 'q':
					cmd.Flags.Quiet = true
				case 'v':
					cmd.Flags.Verbose = true
				case 't':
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
	case "add":
		if allLocalFiles(rest) {
			cmd.Op = ir.OpInstallLocal
		} else if flagUpgrade {
			cmd.Op = ir.OpUpgradePkg
		} else {
			cmd.Op = ir.OpInstall
		}
	case "del", "delete":
		if cmd.Flags.Purge {
			cmd.Op = ir.OpPurge
		} else {
			cmd.Op = ir.OpRemove
		}
	case "update":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "info":
		switch {
		case flagListFiles:
			cmd.Op = ir.OpListFiles
		case flagWhoOwns:
			cmd.Op = ir.OpOwnsFile
		case flagDepends:
			cmd.Op = ir.OpDeps
		case flagRDepends:
			cmd.Op = ir.OpRDeps
		default:
			cmd.Op = ir.OpInfo
		}
	case "list":
		if flagUpgradable {
			cmd.Op = ir.OpListUpgradable
			cmd.Packages = nil
		} else if flagInstalled || len(rest) == 0 {
			cmd.Op = ir.OpListInstalled
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpSearch
		}
	case "fetch":
		cmd.Op = ir.OpDownload
	case "cache":
		if len(rest) > 0 && rest[0] == "clean" {
			cmd.Op = ir.OpCleanCache
			cmd.Packages = nil
		} else if len(rest) > 0 && rest[0] == "sync" {
			cmd.Op = ir.OpUpdateIndex
			cmd.Packages = nil
		} else {
			cmd.Op = ir.OpCleanCache
			cmd.Packages = nil
		}
	case "fix":
		cmd.Op = ir.OpReinstall
	case "audit", "verify":
		cmd.Op = ir.OpVerify
		cmd.Packages = nil
	case "version":
		cmd.Op = ir.OpListUpgradable
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

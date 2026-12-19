package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func parseAPT(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var positionals []string
	var flagDryRun, flagPurge, flagOnlyUpgrade, flagAutoRemove bool
	valueFlags := map[string]bool{
		"-t": true, "--target-release": true, "-o": true, "--option": true,
		"-c": true, "--config-file": true, "-a": true, "--host-architecture": true,
		"--default-release": true,
	}

	afterDashDash := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if afterDashDash {
			positionals = append(positionals, arg)
			continue
		}
		if arg == "--" {
			afterDashDash = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			flag, _, hasEq := splitLongFlag(arg)
			switch flag {
			case "--yes", "--assume-yes":
				cmd.Flags.Yes = true
			case "--simulate", "--dry-run", "--just-print", "--no-act", "--recon":
				flagDryRun = true
				cmd.Flags.DryRun = true
			case "--purge":
				flagPurge = true
				cmd.Flags.Purge = true
			case "--reinstall":
				cmd.Flags.Reinstall = true
			case "--download-only":
				cmd.Flags.DownloadOnly = true
			case "--only-upgrade":
				flagOnlyUpgrade = true
			case "--auto-remove", "--autoremove":
				flagAutoRemove = true
			case "--no-install-recommends":
				cmd.Flags.NoRecommends = true
			case "--verbose":
				cmd.Flags.Verbose = true
			case "--quiet", "--qq":
				cmd.Flags.Quiet = true
			case "--fix-broken", "--fix-missing", "--force-yes", "--allow-downgrades", "--allow-unauthenticated":
				cmd.Flags.Force = true
			case "--installed":
				cmd.Flags.InstalledOnly = true
			case "--upgradable":
				cmd.Op = ir.OpListUpgradable
			case "--manual-installed":
				cmd.Op = ir.OpListExplicit
			case "--help", "-h":
				return nil, &ir.ParseError{SourcePM: pm, Msg: "help requested"}
			default:
				if valueFlags[flag] && !hasEq && i+1 < len(args) {
					cmd.Notes = append(cmd.Notes, "ignored APT option "+flag+" "+args[i+1])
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
				case 's':
					flagDryRun = true
					cmd.Flags.DryRun = true
				case 'd':
					cmd.Flags.DownloadOnly = true
				case 'q':
					cmd.Flags.Quiet = true
				case 'V', 'v':
					cmd.Flags.Verbose = true
				case 'f':
					cmd.Flags.Force = true
				case 'P':
					flagPurge = true
					cmd.Flags.Purge = true
				case 't', 'o', 'c', 'a':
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
		positionals = append(positionals, arg)
	}

	_ = flagDryRun
	if len(positionals) == 0 {
		if cmd.Op != ir.OpUnknown {
			return cmd, nil
		}
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing subcommand"}
	}

	sub := positionals[0]
	rest := positionals[1:]
	cmd.Packages = rest

	switch sub {
	case "install", "add":
		if cmd.Flags.DownloadOnly {
			cmd.Op = ir.OpDownload
		} else if cmd.Flags.Reinstall {
			cmd.Op = ir.OpReinstall
		} else if flagOnlyUpgrade {
			if len(rest) == 0 {
				cmd.Op = ir.OpUpgradeAll
			} else {
				cmd.Op = ir.OpUpgradePkg
			}
		} else if allLocalFiles(rest) {
			cmd.Op = ir.OpInstallLocal
		} else {
			cmd.Op = ir.OpInstall
		}
	case "reinstall":
		cmd.Op = ir.OpReinstall
		cmd.Flags.Reinstall = true
	case "remove", "rm", "uninstall":
		if flagPurge {
			cmd.Op = ir.OpPurge
		} else {
			cmd.Op = ir.OpRemove
		}
		if flagAutoRemove {
			cmd.Flags.Recursive = true
		}
	case "purge":
		cmd.Op = ir.OpPurge
		cmd.Flags.Purge = true
		if flagAutoRemove {
			cmd.Flags.Recursive = true
		}
	case "update", "sync":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "upgrade", "safe-upgrade":
		if len(rest) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "full-upgrade", "dist-upgrade":
		cmd.Op = ir.OpDistUpgrade
	case "search":
		cmd.Op = ir.OpSearch
	case "show", "info":
		cmd.Op = ir.OpInfo
	case "list":
		if cmd.Op == ir.OpListUpgradable || cmd.Op == ir.OpListExplicit {
			break
		}
		if cmd.Flags.InstalledOnly || (len(rest) > 0 && rest[0] == "--installed") {
			cmd.Op = ir.OpListInstalled
			cmd.Packages = nil
		} else if len(rest) > 0 {
			cmd.Op = ir.OpSearch
		} else {
			cmd.Op = ir.OpListInstalled
		}
	case "autoremove":
		if len(rest) > 0 {
			if flagPurge {
				cmd.Op = ir.OpPurge
			} else {
				cmd.Op = ir.OpRemove
			}
			cmd.Flags.Recursive = true
		} else {
			cmd.Op = ir.OpAutoRemove
		}
	case "clean":
		cmd.Op = ir.OpCleanCache
		cmd.Flags.CleanAll = true
		cmd.Packages = nil
	case "autoclean":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	case "download", "fetch":
		cmd.Op = ir.OpDownload
	case "depends", "deps":
		cmd.Op = ir.OpDeps
	case "rdepends", "why":
		cmd.Op = ir.OpRDeps
	case "hold":
		cmd.Op = ir.OpHold
	case "unhold":
		cmd.Op = ir.OpUnhold
	case "history":
		cmd.Op = ir.OpHistory
	case "satisfy", "build-dep":
		cmd.Op = ir.OpInstall
		cmd.Notes = append(cmd.Notes, "APT "+sub+" approximated as regular package install")
	case "edit-sources":
		return nil, &ir.ParseError{SourcePM: pm, Msg: "repository source editing has no direct cross-distro translation"}
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseAPTCache(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--installed":
			cmd.Flags.InstalledOnly = true
		case "--names-only", "-n":
			cmd.Flags.ExactMatch = true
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
	case "search":
		cmd.Op = ir.OpSearch
	case "show", "showpkg", "policy":
		cmd.Op = ir.OpInfo
	case "depends":
		cmd.Op = ir.OpDeps
	case "rdepends":
		cmd.Op = ir.OpRDeps
	case "pkgnames":
		cmd.Op = ir.OpListInstalled
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseAPTMark(pm string, args []string) (*ir.CommandIR, error) {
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
	case "manual":
		cmd.Op = ir.OpMarkManual
	case "auto":
		cmd.Op = ir.OpMarkAuto
	case "hold":
		cmd.Op = ir.OpHold
	case "unhold":
		cmd.Op = ir.OpUnhold
	case "showmanual":
		cmd.Op = ir.OpListExplicit
		cmd.Packages = nil
	case "showauto":
		cmd.Op = ir.OpListInstalled
		cmd.Notes = append(cmd.Notes, "showauto approximated as installed list on non-APT targets")
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseAPTFile(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			if arg == "-x" || arg == "--regexp" {
				continue
			}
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
	case "search", "find":
		cmd.Op = ir.OpOwnsFile
	case "list":
		cmd.Op = ir.OpListFiles
	case "update":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

func parseDPKG(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			flag, _, _ := splitLongFlag(arg)
			switch flag {
			case "--install":
				cmd.Op = ir.OpInstallLocal
			case "--remove":
				cmd.Op = ir.OpRemove
			case "--purge":
				cmd.Op = ir.OpPurge
				cmd.Flags.Purge = true
			case "--list":
				cmd.Op = ir.OpListInstalled
			case "--listfiles":
				cmd.Op = ir.OpListFiles
			case "--search":
				cmd.Op = ir.OpOwnsFile
			case "--status":
				cmd.Op = ir.OpInfo
			case "--verify":
				cmd.Op = ir.OpVerify
			case "--get-selections":
				cmd.Op = ir.OpListInstalled
			case "--dry-run", "--simulate", "--no-act":
				cmd.Flags.DryRun = true
			case "--force-all", "--force-depends", "--force-overwrite":
				cmd.Flags.Force = true
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'i':
					cmd.Op = ir.OpInstallLocal
				case 'r':
					cmd.Op = ir.OpRemove
				case 'P':
					cmd.Op = ir.OpPurge
					cmd.Flags.Purge = true
				case 'l':
					cmd.Op = ir.OpListInstalled
				case 'L':
					cmd.Op = ir.OpListFiles
				case 'S':
					cmd.Op = ir.OpOwnsFile
				case 's':
					cmd.Op = ir.OpInfo
				case 'V':
					cmd.Op = ir.OpVerify
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, arg)
	}
	if cmd.Op == ir.OpUnknown {
		return nil, &ir.ParseError{SourcePM: pm, Msg: "could not determine dpkg operation"}
	}
	cmd.Packages = pos
	if cmd.Op == ir.OpListInstalled && len(pos) > 0 {
		cmd.Op = ir.OpSearchLocal
	}
	return cmd, nil
}

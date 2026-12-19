package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitXBPS(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "-n")
	}

	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		f := flags
		if cmd.Flags.Refresh {
			f = append([]string{"-S"}, f...)
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"xbps-install"}, f...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"xbps-install", "-f"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		f := flags
		if cmd.Flags.Recursive {
			f = append([]string{"-R"}, f...)
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"xbps-remove"}, f...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("xbps-install", "-S"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"xbps-install", "-Su"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"xbps-install", "-u"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-Rs"}, cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-s"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-RS"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("xbps-query", "-l"), nil
	case ir.OpListExplicit:
		return one("xbps-query", "-m"), nil
	case ir.OpListUpgradable:
		return one("xbps-install", "-nu"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-f"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-o"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"xbps-remove", "-o"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return one("xbps-remove", "-O"), nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-install", "-D"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-x"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-query", "-X"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-pkgdb", "-m", "hold"}, cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-pkgdb", "-m", "unhold"}, cmd.Packages)}}}, nil
	case ir.OpMarkManual:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-pkgdb", "-m", "manual"}, cmd.Packages)}}}, nil
	case ir.OpMarkAuto:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"xbps-pkgdb", "-m", "auto"}, cmd.Packages)}}}, nil
	case ir.OpVerify:
		return one("xbps-pkgdb", "-a"), nil
	case ir.OpRepoList:
		return one("xbps-query", "-L"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitEmerge(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.DryRun {
		flags = append(flags, "--pretend")
	}
	if cmd.Flags.AsDeps {
		flags = append(flags, "--oneshot")
	}
	if cmd.Flags.Verbose {
		flags = append(flags, "--verbose")
	}

	switch cmd.Op {
	case ir.OpInstall, ir.OpReinstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"emerge"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"emerge", "--depclean"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("emerge", "--sync"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"emerge", "--update", "--deep", "--newuse"}, append(flags, "@world")...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"emerge", "--update"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"emerge", "--search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"emerge", "--info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("qlist", "-ICv"), nil
	case ir.OpListExplicit:
		return one("cat", "/var/lib/portage/world"), nil
	case ir.OpListUpgradable:
		return one("emerge", "-uDNp", "@world"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"equery", "files"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"equery", "belongs"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"emerge", "--depclean"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return one("eclean", "distfiles"), nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"emerge", "--fetchonly"}, cmd.Packages)}}}, nil
	case ir.OpMarkManual:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"emerge", "--select"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"equery", "depends"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

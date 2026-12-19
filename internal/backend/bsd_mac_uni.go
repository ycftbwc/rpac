package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitBrew(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Cask {
		flags = append(flags, "--cask")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--dry-run")
	}
	switch cmd.Op {
	case ir.OpInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"brew", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"brew", "reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"brew", "uninstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("brew", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"brew", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"brew", "upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("brew", "list"), nil
	case ir.OpListExplicit:
		return one("brew", "leaves"), nil
	case ir.OpListUpgradable:
		return one("brew", "outdated"), nil
	case ir.OpAutoRemove:
		return one("brew", "autoremove"), nil
	case ir.OpCleanCache:
		return one("brew", "cleanup"), nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "fetch"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "deps"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "uses", "--installed"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "pin"}, cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"brew", "unpin"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitPort(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "uninstall"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("port", "selfupdate"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("port", "upgrade", "outdated"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "upgrade"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("port", "installed"), nil
	case ir.OpListUpgradable:
		return one("port", "outdated"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "contents"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "provides"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "deps"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"port", "rdeps"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return one("port", "reclaim"), nil
	case ir.OpCleanCache:
		return one("port", "clean", "--all", "installed"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitFreeBSDPkg(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "-n")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "delete"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("pkg", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkg", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pkg", "info", "-a"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "info", "-l"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "which"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkg", "autoremove"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkg", "clean"}, flags...)}}}, nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "fetch"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "info", "-d"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "info", "-r"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "lock"}, cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "unlock"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitTermuxPkg(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "uninstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("pkg", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkg", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkg", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg", "show"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pkg", "list-installed"), nil
	case ir.OpCleanCache:
		return one("pkg", "clean"), nil
	case ir.OpAutoRemove:
		return one("apt", "autoremove"), nil
	default:
		return emitAPT("apt", cmd)
	}
}

func emitPkgin(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkgin", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pkgin", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("pkgin", "update"), nil
	case ir.OpUpgradeAll:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkgin", "upgrade"}, flags...)}}}, nil
	case ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkgin", "full-upgrade"}, flags...)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkgin", "search"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pkgin", "list"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pkgin", "autoremove"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return one("pkgin", "clean"), nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkgin", "show-deps"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkgin", "show-rev-deps"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitPkgAdd(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_add"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_delete"}, cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("pkg_add", "-u"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_add", "-u"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_info", "-Q"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pkg_info"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pkg_info", "-L"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return one("pkg_delete", "-a"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitFlatpak(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"flatpak", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"flatpak", "uninstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"flatpak", "update"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"flatpak", "update"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"flatpak", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"flatpak", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("flatpak", "list"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"flatpak", "uninstall", "--unused"}, flags...)}}}, nil
	case ir.OpRepoList:
		return one("flatpak", "remotes"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitSnap(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"snap", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"snap", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("snap", "refresh"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"snap", "refresh"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"snap", "find"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"snap", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("snap", "list"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

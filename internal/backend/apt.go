package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitAPT(target string, cmd *ir.CommandIR) (*Result, error) {
	bin := target // "apt" or "apt-get"
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--simulate")
	}
	if cmd.Flags.NoRecommends {
		flags = append(flags, "--no-install-recommends")
	}
	if cmd.Flags.Quiet {
		flags = append(flags, "-q")
	}

	switch cmd.Op {
	case ir.OpInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		installArgs := appendPkgs(append([]string{bin, "install"}, flags...), cmd.Packages)
		if cmd.Flags.Refresh {
			return &Result{Commands: []ir.PlannedCmd{
				{Args: []string{bin, "update"}},
				{Args: installArgs},
			}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: installArgs}}}, nil
	case ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "install", "--reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		sub := "remove"
		if cmd.Flags.Recursive {
			sub = "autoremove"
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, sub}, flags...), cmd.Packages)}}}, nil
	case ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		if cmd.Flags.Recursive {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "autoremove", "--purge"}, flags...), cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "purge"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one(bin, "update"), nil
	case ir.OpUpgradeAll:
		return &Result{Commands: []ir.PlannedCmd{
			{Args: []string{bin, "update"}},
			{Args: append([]string{bin, "upgrade"}, flags...)},
		}}, nil
	case ir.OpDistUpgrade:
		sub := "full-upgrade"
		if bin == "apt-get" {
			sub = "dist-upgrade"
		}
		return &Result{Commands: []ir.PlannedCmd{
			{Args: []string{bin, "update"}},
			{Args: append([]string{bin, sub}, flags...)},
		}}, nil
	case ir.OpUpgradePkg:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "install", "--only-upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		if bin == "apt-get" {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-cache", "search"}, cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt", "search"}, cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"dpkg", "-l"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		if bin == "apt-get" {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-cache", "show"}, cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt", "show"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("dpkg", "-l"), nil
	case ir.OpListExplicit:
		return one("apt-mark", "showmanual"), nil
	case ir.OpListUpgradable:
		return one("apt", "list", "--upgradable"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"dpkg", "-L"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"dpkg", "-S"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "autoremove"}, flags...)}}}, nil
	case ir.OpCleanCache:
		if cmd.Flags.CleanAll {
			return one(bin, "clean"), nil
		}
		return one(bin, "autoclean"), nil
	case ir.OpDownload:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		if bin == "apt-get" {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-get", "install", "--download-only"}, cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt", "download"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-cache", "depends"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-cache", "rdepends"}, cmd.Packages)}}}, nil
	case ir.OpMarkManual:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-mark", "manual"}, cmd.Packages)}}}, nil
	case ir.OpMarkAuto:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-mark", "auto"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-mark", "hold"}, cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apt-mark", "unhold"}, cmd.Packages)}}}, nil
	case ir.OpHistory:
		return one("cat", "/var/log/apt/history.log"), nil
	case ir.OpVerify:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"dpkg", "-V"}, cmd.Packages)}}}, nil
	case ir.OpRepoList:
		return one("grep", "-rn", "^deb", "/etc/apt/sources.list", "/etc/apt/sources.list.d/"), nil
	case ir.OpGroupInstall:
		return unsupported(target, cmd.Op, "APT uses metapackages (e.g. build-essential) or tasksel instead of package groups")
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitNala(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--simulate")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		installArgs := appendPkgs(append([]string{"nala", "install"}, flags...), cmd.Packages)
		if cmd.Flags.Refresh {
			return &Result{Commands: []ir.PlannedCmd{
				{Args: []string{"nala", "update"}},
				{Args: installArgs},
			}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: installArgs}}}, nil
	case ir.OpRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"nala", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"nala", "purge"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("nala", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{
			{Args: []string{"nala", "update"}},
			{Args: append([]string{"nala", "upgrade"}, flags...)},
		}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"nala", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nala", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nala", "show"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("nala", "list", "--installed"), nil
	case ir.OpListUpgradable:
		return one("nala", "list", "--upgradable"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"nala", "autoremove"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return one("nala", "clean"), nil
	case ir.OpHistory:
		return one("nala", "history"), nil
	default:
		return emitAPT("apt", cmd)
	}
}

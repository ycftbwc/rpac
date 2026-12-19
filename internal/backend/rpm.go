package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitDNF(target string, cmd *ir.CommandIR) (*Result, error) {
	bin := target // "dnf5", "dnf", or "yum"
	isDNF5 := target == "dnf5"
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--setopt=tsflags=test")
	}
	if cmd.Flags.Refresh {
		flags = append(flags, "--refresh")
	}
	if cmd.Flags.Quiet {
		flags = append(flags, "-q")
	}

	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpGroupInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "group", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		res := &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "remove"}, flags...), cmd.Packages)}}}
		if cmd.Op == ir.OpPurge {
			res.Notes = append(res.Notes, "RPM/DNF does not have a dedicated purge mode like APT")
		}
		return res, nil
	case ir.OpUpdateIndex:
		return one(bin, "makecache"), nil
	case ir.OpUpgradeAll:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "upgrade"}, flags...)}}}, nil
	case ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "distro-sync"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "search"}, cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-qa"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		if isDNF5 {
			return one(bin, "list", "--installed"), nil
		}
		return one(bin, "list", "installed"), nil
	case ir.OpListExplicit:
		return one(bin, "repoquery", "--userinstalled"), nil
	case ir.OpListUpgradable:
		if isDNF5 {
			return one(bin, "list", "--upgrades"), nil
		}
		return one(bin, "list", "updates"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-ql"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "provides"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "autoremove"}, flags...)}}}, nil
	case ir.OpCleanCache:
		if cmd.Flags.CleanAll {
			return one(bin, "clean", "all"), nil
		}
		return one(bin, "clean", "packages"), nil
	case ir.OpDownload:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "download"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "repoquery", "--requires"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "repoquery", "--whatrequires"}, cmd.Packages)}}}, nil
	case ir.OpMarkManual:
		if isDNF5 {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "mark", "user"}, cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "mark", "install"}, cmd.Packages)}}}, nil
	case ir.OpMarkAuto:
		if isDNF5 {
			return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "mark", "dependency"}, cmd.Packages)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "mark", "remove"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "versionlock", "add"}, cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "versionlock", "delete"}, cmd.Packages)}}}, nil
	case ir.OpHistory:
		return one(bin, "history"), nil
	case ir.OpVerify:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-V"}, cmd.Packages)}}}, nil
	case ir.OpRepoList:
		return one(bin, "repolist"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitMicroDNF(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"microdnf", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"microdnf", "reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"microdnf", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("microdnf", "makecache"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"microdnf", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"microdnf", "upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpCleanCache:
		return one("microdnf", "clean", "all"), nil
	case ir.OpRepoList:
		return one("microdnf", "repolist"), nil
	default:
		return unsupported(target, cmd.Op, "microdnf is a minimal container tool; consider installing dnf or using rpm")
	}
}

func emitRPMOstree(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		res := &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"rpm-ostree", "install"}, flags...), cmd.Packages)}}}
		res.Notes = append(res.Notes, "rpm-ostree layers packages onto the next boot image; reboot to apply")
		return res, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"rpm-ostree", "uninstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("rpm-ostree", "upgrade"), nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm-ostree", "search"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("rpm", "-qa"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-ql"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-qi"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "use flatpak/toolbox/distrobox on immutable OSTree systems for app installs")
	}
}

func emitURPMI(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "--auto")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"urpmi"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"urpme"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("urpmi.update", "-a"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"urpmi", "--auto-update"}, flags...)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"urpmq", "-y"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"urpmq", "-i"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"urpmf"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("rpm", "-qa"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"urpme", "--auto-orphans"}, flags...)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

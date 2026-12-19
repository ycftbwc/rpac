package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitZypper(target string, cmd *ir.CommandIR) (*Result, error) {
	// Zypper places global flags before the subcommand.
	var global []string
	if cmd.Flags.Yes {
		global = append(global, "--non-interactive")
	}
	if cmd.Flags.Quiet {
		global = append(global, "--quiet")
	}
	if cmd.Flags.Verbose {
		global = append(global, "--verbose")
	}
	base := func(sub string, subFlags ...string) []string {
		args := append([]string{"zypper"}, global...)
		args = append(args, sub)
		args = append(args, subFlags...)
		return args
	}

	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		var subFlags []string
		if cmd.Flags.DryRun {
			subFlags = append(subFlags, "--dry-run")
		}
		if cmd.Flags.NoRecommends {
			subFlags = append(subFlags, "--no-recommends")
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("install", subFlags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("install", "--force"), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		var subFlags []string
		if cmd.Flags.DryRun {
			subFlags = append(subFlags, "--dry-run")
		}
		if cmd.Flags.Recursive {
			subFlags = append(subFlags, "--clean-deps")
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("remove", subFlags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("refresh")}}}, nil
	case ir.OpUpgradeAll:
		var subFlags []string
		if cmd.Flags.DryRun {
			subFlags = append(subFlags, "--dry-run")
		}
		res := &Result{Commands: []ir.PlannedCmd{{Args: base("update", subFlags...)}}}
		res.Notes = append(res.Notes, "on openSUSE Tumbleweed, 'zypper dup' is recommended for full upgrades")
		return res, nil
	case ir.OpDistUpgrade:
		var subFlags []string
		if cmd.Flags.DryRun {
			subFlags = append(subFlags, "--dry-run")
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: base("dup", subFlags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("update"), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("search"), cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("search", "--installed-only"), cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("info"), cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("search", "--installed-only")}}}, nil
	case ir.OpListExplicit:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("packages", "--userinstalled")}}}, nil
	case ir.OpListUpgradable:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("list-updates")}}}, nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"rpm", "-ql"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("what-provides"), cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		return &Result{
			Commands: []ir.PlannedCmd{{Args: base("packages", "--unneeded")}},
			Notes:    []string{"listing unneeded packages; pass -u to 'zypper rm' when removing a package"},
		}, nil
	case ir.OpCleanCache:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("clean")}}}, nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("install", "--download-only"), cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("info", "--requires"), cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("search", "--requires"), cmd.Packages)}}}, nil
	case ir.OpHold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("addlock"), cmd.Packages)}}}, nil
	case ir.OpUnhold:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(base("removelock"), cmd.Packages)}}}, nil
	case ir.OpVerify:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("verify")}}}, nil
	case ir.OpRepoList:
		return &Result{Commands: []ir.PlannedCmd{{Args: base("repos")}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitAPK(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.DryRun {
		flags = append(flags, "--simulate")
	}
	if cmd.Flags.Refresh {
		flags = append(flags, "--no-cache")
	}
	if cmd.Flags.Quiet {
		flags = append(flags, "-q")
	}
	if cmd.Flags.Verbose {
		flags = append(flags, "-v")
	}

	switch cmd.Op {
	case ir.OpInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "add"}, flags...), cmd.Packages)}}}, nil
	case ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "add", "--allow-untrusted"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "fix"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "del"}, flags...), cmd.Packages)}}}, nil
	case ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "del", "--purge"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("apk", "update"), nil
	case ir.OpUpgradeAll:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"apk", "upgrade"}, flags...)}}}, nil
	case ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"apk", "upgrade", "-U", "-a"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"apk", "add", "-u"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "search", "-v"}, cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "list", "--installed"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("apk", "list", "--installed"), nil
	case ir.OpListExplicit:
		return one("cat", "/etc/apk/world"), nil
	case ir.OpListUpgradable:
		return one("apk", "version", "-l", "<"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "info", "-L"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "info", "--who-owns"}, cmd.Packages)}}}, nil
	case ir.OpCleanCache:
		return one("apk", "cache", "clean"), nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "fetch"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "info", "-R"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"apk", "info", "-r"}, cmd.Packages)}}}, nil
	case ir.OpVerify:
		return one("apk", "audit"), nil
	case ir.OpRepoList:
		return one("cat", "/etc/apk/repositories"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitEopkg(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--dry-run")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"eopkg", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"eopkg", "install", "--reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"eopkg", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("eopkg", "update-repo"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"eopkg", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"eopkg", "upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"eopkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"eopkg", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("eopkg", "list-installed"), nil
	case ir.OpListUpgradable:
		return one("eopkg", "list-upgrades"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"eopkg", "remove-orphans"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return one("eopkg", "delete-cache"), nil
	case ir.OpRepoList:
		return one("eopkg", "list-repo"), nil
	case ir.OpHistory:
		return one("eopkg", "history"), nil
	case ir.OpVerify:
		return one("eopkg", "check"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitSwupd(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"swupd", "bundle-add"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"swupd", "bundle-remove"}, cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("swupd", "update"), nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"swupd", "search"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("swupd", "bundle-list"), nil
	case ir.OpListUpgradable:
		return one("swupd", "check-update"), nil
	case ir.OpCleanCache:
		return one("swupd", "clean"), nil
	case ir.OpVerify:
		return one("swupd", "verify"), nil
	default:
		return unsupported(target, cmd.Op, "Clear Linux manages software as bundles via swupd")
	}
}

func emitSlackpkg(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "install"}, cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "reinstall"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("slackpkg", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("slackpkg", "upgrade-all"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "upgrade"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "info"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"slackpkg", "file-search"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("ls", "-1", "/var/log/packages"), nil
	case ir.OpAutoRemove:
		return one("slackpkg", "clean-system"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitOpkg(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("opkg", "update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("opkg", "upgrade"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "upgrade"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "find"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("opkg", "list-installed"), nil
	case ir.OpListUpgradable:
		return one("opkg", "list-upgradable"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "files"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "depends"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "whatdepends"}, cmd.Packages)}}}, nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"opkg", "download"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitCards(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"cards", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"cards", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("cards", "sync"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("cards", "upgrade"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"cards", "install", "-u"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"cards", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"cards", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("cards", "list"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitKiss(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"kiss", "b"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"kiss", "r"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex, ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("kiss", "u"), nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"kiss", "s"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("kiss", "l"), nil
	case ir.OpDownload:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"kiss", "d"}, cmd.Packages)}}}, nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitPisi(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "-y")
	}
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pisi", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pisi", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("pisi", "update-repo"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pisi", "upgrade"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pisi", "upgrade"}, flags...), cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pisi", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pisi", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pisi", "list-installed"), nil
	case ir.OpCleanCache:
		return one("pisi", "delete-cache"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitTazpkg(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"tazpkg", "get-install"}, cmd.Packages)}}}, nil
	case ir.OpInstallLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"tazpkg", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"tazpkg", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("tazpkg", "recharge"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("tazpkg", "upgrade"), nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"tazpkg", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"tazpkg", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("tazpkg", "list"), nil
	case ir.OpCleanCache:
		return one("tazpkg", "clean-cache"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitPrtGet(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"prt-get", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"prt-get", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("ports", "-u"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("prt-get", "sysup"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"prt-get", "update"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"prt-get", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"prt-get", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("prt-get", "listinst"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

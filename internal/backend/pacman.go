package backend

import (
	"fmt"

	"github.com/ycftbwc/rpac/internal/ir"
)

func emitPacman(target string, cmd *ir.CommandIR) (*Result, error) {
	bin := target // "pacman", "paru", or "yay"
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "--noconfirm")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--print")
	}
	if cmd.Flags.AsDeps {
		flags = append(flags, "--asdeps")
	}
	if cmd.Flags.Quiet {
		flags = append(flags, "-q")
	}

	switch cmd.Op {
	case ir.OpInstall, ir.OpReinstall, ir.OpGroupInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		opFlag := "-S"
		if cmd.Flags.Refresh {
			opFlag = "-Sy"
		}
		res := &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, opFlag}, flags...), cmd.Packages)}}}
		if cmd.Flags.Refresh {
			res.Warnings = append(res.Warnings, "Arch advises against partial upgrades (-Sy <pkg>); prefer -Syu <pkg>")
		}
		return res, nil
	case ir.OpInstallLocal:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "-U"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		opFlag := "-R"
		if cmd.Flags.Recursive {
			opFlag = "-Rs"
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, opFlag}, flags...), cmd.Packages)}}}, nil
	case ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		opFlag := "-Rn"
		if cmd.Flags.Recursive {
			opFlag = "-Rns"
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, opFlag}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return &Result{
			Commands: []ir.PlannedCmd{{Args: append([]string{bin, "-Sy"}, flags...)}},
			Warnings: []string{"Arch advises against partial upgrades (pacman -Sy without -u); prefer 'pacman -Syu'"},
		}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "-Syu"}, flags...)}}}, nil
	case ir.OpUpgradePkg:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{
			Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "-S"}, flags...), cmd.Packages)}},
			Notes:    []string{"on Arch, upgrading a single package without -Syu can cause partial-upgrade issues"},
		}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Ss"}, cmd.Packages)}}}, nil
	case ir.OpSearchLocal:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Qs"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Si"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one(bin, "-Q"), nil
	case ir.OpListExplicit:
		return one(bin, "-Qe"), nil
	case ir.OpListUpgradable:
		return one(bin, "-Qu"), nil
	case ir.OpListFiles:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Ql"}, cmd.Packages)}}}, nil
	case ir.OpOwnsFile:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Qo"}, cmd.Packages)}}}, nil
	case ir.OpAutoRemove:
		noconf := ""
		if cmd.Flags.Yes {
			noconf = " --noconfirm"
		}
		script := fmt.Sprintf(`orphans=$(%s -Qdtq); if [ -n "$orphans" ]; then %s -Rns%s $orphans; else echo "No orphan packages to remove."; fi`, bin, bin, noconf)
		return one("sh", "-c", script), nil
	case ir.OpCleanCache:
		if cmd.Flags.CleanAll {
			return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "-Scc"}, flags...)}}}, nil
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{bin, "-Sc"}, flags...)}}}, nil
	case ir.OpDownload:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{bin, "-Sw"}, flags...), cmd.Packages)}}}, nil
	case ir.OpDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Si"}, cmd.Packages)}}}, nil
	case ir.OpRDeps:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Sii"}, cmd.Packages)}}}, nil
	case ir.OpMarkManual:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-D", "--asexplicit"}, cmd.Packages)}}}, nil
	case ir.OpMarkAuto:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-D", "--asdeps"}, cmd.Packages)}}}, nil
	case ir.OpHold:
		return unsupported(target, cmd.Op, "add package names to IgnorePkg in /etc/pacman.conf")
	case ir.OpUnhold:
		return unsupported(target, cmd.Op, "remove package names from IgnorePkg in /etc/pacman.conf")
	case ir.OpHistory:
		return one("tail", "-n", "100", "/var/log/pacman.log"), nil
	case ir.OpVerify:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{bin, "-Qk"}, cmd.Packages)}}}, nil
	case ir.OpRepoList:
		return one("grep", "-E", `^\[`, "/etc/pacman.conf"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitPamac(target string, cmd *ir.CommandIR) (*Result, error) {
	var flags []string
	if cmd.Flags.Yes {
		flags = append(flags, "--no-confirm")
	}
	if cmd.Flags.DryRun {
		flags = append(flags, "--dry-run")
	}
	switch cmd.Op {
	case ir.OpInstall, ir.OpInstallLocal, ir.OpGroupInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pamac", "install"}, flags...), cmd.Packages)}}}, nil
	case ir.OpReinstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pamac", "reinstall"}, flags...), cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs(append([]string{"pamac", "remove"}, flags...), cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("pamac", "checkupdates", "--force-refresh"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade, ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pamac", "upgrade"}, flags...)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pamac", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"pamac", "info"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("pamac", "list", "--installed"), nil
	case ir.OpListUpgradable:
		return one("pamac", "checkupdates"), nil
	case ir.OpAutoRemove:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pamac", "remove", "--orphans"}, flags...)}}}, nil
	case ir.OpCleanCache:
		return &Result{Commands: []ir.PlannedCmd{{Args: append([]string{"pamac", "clean"}, flags...)}}}, nil
	default:
		return emitPacman("pacman", cmd)
	}
}

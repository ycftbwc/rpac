package backend

import "github.com/ycftbwc/rpac/internal/ir"

func emitNix(target string, cmd *ir.CommandIR) (*Result, error) {
	nixify := func(pkgs []string) []string {
		out := make([]string, len(pkgs))
		for i, p := range pkgs {
			out[i] = "nixpkgs#" + p
		}
		return out
	}
	switch cmd.Op {
	case ir.OpInstall:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix", "profile", "install"}, nixify(cmd.Packages))}}}, nil
	case ir.OpRemove, ir.OpPurge:
		if err := requirePkgs(target, cmd); err != nil {
			return nil, err
		}
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix", "profile", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("nix", "profile", "upgrade", "--all"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix", "profile", "upgrade"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix", "search", "nixpkgs"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("nix", "profile", "list"), nil
	case ir.OpCleanCache:
		return one("nix-collect-garbage", "-d"), nil
	default:
		return unsupported(target, cmd.Op, "consider declarative configuration.nix/home-manager for system-level changes")
	}
}

func emitNixEnv(target string, cmd *ir.CommandIR) (*Result, error) {
	attrify := func(pkgs []string) []string {
		out := make([]string, len(pkgs))
		for i, p := range pkgs {
			out[i] = "nixpkgs." + p
		}
		return out
	}
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix-env", "-iA"}, attrify(cmd.Packages))}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix-env", "-e"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("nix-channel", "--update"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("nix-env", "-u"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix-env", "-u"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix-env", "-qaP"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"nix-env", "-qa", "--description"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("nix-env", "-q"), nil
	case ir.OpCleanCache:
		return one("nix-collect-garbage", "-d"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

func emitGuix(target string, cmd *ir.CommandIR) (*Result, error) {
	switch cmd.Op {
	case ir.OpInstall:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"guix", "install"}, cmd.Packages)}}}, nil
	case ir.OpRemove, ir.OpPurge:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"guix", "remove"}, cmd.Packages)}}}, nil
	case ir.OpUpdateIndex:
		return one("guix", "pull"), nil
	case ir.OpUpgradeAll, ir.OpDistUpgrade:
		return one("guix", "upgrade"), nil
	case ir.OpUpgradePkg:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"guix", "upgrade"}, cmd.Packages)}}}, nil
	case ir.OpSearch:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"guix", "search"}, cmd.Packages)}}}, nil
	case ir.OpInfo:
		return &Result{Commands: []ir.PlannedCmd{{Args: appendPkgs([]string{"guix", "show"}, cmd.Packages)}}}, nil
	case ir.OpListInstalled:
		return one("guix", "package", "--list-installed"), nil
	case ir.OpCleanCache:
		return one("guix", "gc"), nil
	default:
		return unsupported(target, cmd.Op, "")
	}
}

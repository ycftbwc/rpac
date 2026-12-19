package frontend

import (
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

func stripNixPrefix(pkg string) string {
	for _, prefix := range []string{
		"github:NixOS/nixpkgs/nixpkgs-unstable#",
		"github:NixOS/nixpkgs/nixos-unstable#",
		"github:NixOS/nixpkgs#",
		"nixpkgs#",
		"nixpkgs.",
		"nixos.",
	} {
		if strings.HasPrefix(pkg, prefix) {
			return strings.TrimPrefix(pkg, prefix)
		}
	}
	return pkg
}

func parseNix(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--extra-experimental-features", "--experimental-features":
			// ignore next handled loosely below
			continue
		case "nix-command", "flakes":
			continue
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

	if pos[0] == "profile" {
		if len(pos) < 2 {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "missing nix profile subcommand"}
		}
		sub := pos[1]
		var pkgs []string
		for _, p := range pos[2:] {
			pkgs = append(pkgs, stripNixPrefix(p))
		}
		cmd.Packages = pkgs
		switch sub {
		case "install", "add":
			cmd.Op = ir.OpInstall
		case "remove", "rm":
			cmd.Op = ir.OpRemove
		case "upgrade":
			if len(pkgs) == 0 {
				cmd.Op = ir.OpUpgradeAll
			} else {
				cmd.Op = ir.OpUpgradePkg
			}
		case "list":
			cmd.Op = ir.OpListInstalled
			cmd.Packages = nil
		default:
			return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported nix profile subcommand " + sub}
		}
		return cmd, nil
	}

	if pos[0] == "search" {
		cmd.Op = ir.OpSearch
		for _, p := range pos[1:] {
			if p == "nixpkgs" {
				continue
			}
			cmd.Packages = append(cmd.Packages, stripNixPrefix(p))
		}
		return cmd, nil
	}

	return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported nix subcommand " + pos[0]}
}

func parseNixEnv(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var flagInstall, flagUninstall, flagUpgrade, flagQuery, flagAvail, flagDesc, flagDry bool

	for _, arg := range args {
		if strings.HasPrefix(arg, "--") {
			switch arg {
			case "--install":
				flagInstall = true
			case "--uninstall":
				flagUninstall = true
			case "--upgrade":
				flagUpgrade = true
			case "--query":
				flagQuery = true
			case "--available":
				flagAvail = true
			case "--description":
				flagDesc = true
			case "--dry-run":
				flagDry = true
				cmd.Flags.DryRun = true
			case "--attr":
				// attr handled via prefix stripping
			default:
				cmd.UnknownFlags = append(cmd.UnknownFlags, arg)
			}
			continue
		}
		if isShortFlagCluster(arg) {
			for j := 1; j < len(arg); j++ {
				switch arg[j] {
				case 'i':
					flagInstall = true
				case 'e':
					flagUninstall = true
				case 'u':
					flagUpgrade = true
				case 'q':
					flagQuery = true
				case 'a':
					flagAvail = true
				case 'A', 'P':
					// attr path / print attr
				default:
					cmd.UnknownFlags = append(cmd.UnknownFlags, "-"+string(arg[j]))
				}
			}
			continue
		}
		pos = append(pos, stripNixPrefix(arg))
	}
	_ = flagDry
	cmd.Packages = pos

	switch {
	case flagInstall:
		cmd.Op = ir.OpInstall
	case flagUninstall:
		cmd.Op = ir.OpRemove
	case flagUpgrade:
		if len(pos) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case flagQuery && flagAvail && flagDesc:
		cmd.Op = ir.OpInfo
	case flagQuery && flagAvail:
		cmd.Op = ir.OpSearch
	case flagQuery:
		cmd.Op = ir.OpListInstalled
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "missing nix-env operation flag (-i, -e, -u, -q)"}
	}
	return cmd, nil
}

func parseNixChannel(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	for _, arg := range args {
		if arg == "--update" {
			cmd.Op = ir.OpUpdateIndex
			return cmd, nil
		}
		if arg == "--list" {
			cmd.Op = ir.OpRepoList
			return cmd, nil
		}
	}
	return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported nix-channel action"}
}

func parseGuix(pm string, args []string) (*ir.CommandIR, error) {
	cmd := newIR(pm, args)
	var pos []string
	var listInstalled bool
	for _, arg := range args {
		switch arg {
		case "-I", "--list-installed":
			listInstalled = true
		case "--dry-run", "-n":
			cmd.Flags.DryRun = true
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
	case "install":
		cmd.Op = ir.OpInstall
	case "remove":
		cmd.Op = ir.OpRemove
	case "upgrade":
		if len(cmd.Packages) == 0 {
			cmd.Op = ir.OpUpgradeAll
		} else {
			cmd.Op = ir.OpUpgradePkg
		}
	case "search":
		cmd.Op = ir.OpSearch
	case "show":
		cmd.Op = ir.OpInfo
	case "refresh", "pull":
		cmd.Op = ir.OpUpdateIndex
		cmd.Packages = nil
	case "package":
		if listInstalled {
			cmd.Op = ir.OpListInstalled
			cmd.Packages = nil
		} else {
			return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported guix package invocation"}
		}
	case "gc":
		cmd.Op = ir.OpCleanCache
		cmd.Packages = nil
	default:
		return nil, &ir.ParseError{SourcePM: pm, Msg: "unsupported subcommand " + sub}
	}
	return cmd, nil
}

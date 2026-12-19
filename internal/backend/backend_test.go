package backend

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ycftbwc/rpac/internal/ir"
	"github.com/ycftbwc/rpac/internal/registry"
)

func TestAllRegisteredBackendsHaveEmitter(t *testing.T) {
	for _, b := range registry.AllBackends() {
		if !HasEmitter(b.Name) {
			t.Errorf("registered backend %q has no emitter", b.Name)
		}
	}
}

func TestAllBackendsEmitInstall(t *testing.T) {
	cmd := &ir.CommandIR{
		SourcePM: "apt",
		Op:       ir.OpInstall,
		Packages: []string{"ripgrep"},
		Flags:    ir.Flags{Yes: true},
	}
	for _, b := range registry.AllBackends() {
		t.Run(b.Name, func(t *testing.T) {
			res, err := Emit(b.Name, cmd)
			if err != nil {
				t.Fatalf("Emit(%q, install) failed: %v", b.Name, err)
			}
			if len(res.Commands) == 0 || len(res.Commands[0].Args) < 2 {
				t.Fatalf("Emit(%q, install) returned empty/short command: %+v", b.Name, res)
			}
		})
	}
}

func TestDNF4VsDNF5Differences(t *testing.T) {
	cases := []struct {
		target string
		op     ir.Op
		pkgs   []string
		want   []string
	}{
		{"dnf", ir.OpListInstalled, nil, []string{"dnf", "list", "installed"}},
		{"dnf5", ir.OpListInstalled, nil, []string{"dnf5", "list", "--installed"}},
		{"dnf", ir.OpListUpgradable, nil, []string{"dnf", "list", "updates"}},
		{"dnf5", ir.OpListUpgradable, nil, []string{"dnf5", "list", "--upgrades"}},
		{"dnf", ir.OpMarkManual, []string{"git"}, []string{"dnf", "mark", "install", "git"}},
		{"dnf5", ir.OpMarkManual, []string{"git"}, []string{"dnf5", "mark", "user", "git"}},
		{"dnf", ir.OpMarkAuto, []string{"git"}, []string{"dnf", "mark", "remove", "git"}},
		{"dnf5", ir.OpMarkAuto, []string{"git"}, []string{"dnf5", "mark", "dependency", "git"}},
	}
	for _, tc := range cases {
		res, err := Emit(tc.target, &ir.CommandIR{Op: tc.op, Packages: tc.pkgs})
		if err != nil {
			t.Fatalf("Emit(%s, %s): %v", tc.target, tc.op, err)
		}
		if !reflect.DeepEqual(res.Commands[0].Args, tc.want) {
			t.Errorf("%s %s = %v, want %v", tc.target, tc.op, res.Commands[0].Args, tc.want)
		}
	}
}

func TestPacmanSafeOrphanRemovalAndPartialUpgradeWarning(t *testing.T) {
	res, err := Emit("pacman", &ir.CommandIR{Op: ir.OpAutoRemove, Flags: ir.Flags{Yes: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Commands) != 1 || res.Commands[0].Args[0] != "sh" {
		t.Fatalf("expected safe sh -c wrapper, got %+v", res.Commands)
	}
	script := res.Commands[0].Args[2]
	if !strings.Contains(script, "pacman -Qdtq") || !strings.Contains(script, "pacman -Rns --noconfirm") {
		t.Fatalf("unexpected orphan script: %s", script)
	}

	res, err = Emit("pacman", &ir.CommandIR{Op: ir.OpUpdateIndex})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Commands[0].Args, []string{"pacman", "-Sy"}) {
		t.Fatalf("got %v, want [pacman -Sy]", res.Commands[0].Args)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected partial upgrade warning on pacman -Sy")
	}
}

func TestAPTMultiStepUpgradeAndRefresh(t *testing.T) {
	res, err := Emit("apt", &ir.CommandIR{Op: ir.OpUpgradeAll, Flags: ir.Flags{Yes: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Commands) != 2 {
		t.Fatalf("expected 2 commands, got %+v", res.Commands)
	}
	if !reflect.DeepEqual(res.Commands[0].Args, []string{"apt", "update"}) ||
		!reflect.DeepEqual(res.Commands[1].Args, []string{"apt", "upgrade", "-y"}) {
		t.Fatalf("unexpected commands: %+v", res.Commands)
	}

	res, err = Emit("apt", &ir.CommandIR{Op: ir.OpInstall, Packages: []string{"curl"}, Flags: ir.Flags{Refresh: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Commands) != 2 {
		t.Fatalf("expected 2 commands for refresh+install, got %+v", res.Commands)
	}

	res, err = Emit("apt", &ir.CommandIR{Op: ir.OpListInstalled})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Commands[0].Args, []string{"dpkg", "-l"}) {
		t.Fatalf("got %v, want [dpkg -l]", res.Commands[0].Args)
	}
}

func TestZypperGlobalFlagOrdering(t *testing.T) {
	res, err := Emit("zypper", &ir.CommandIR{Op: ir.OpInstall, Packages: []string{"libopenssl-devel"}, Flags: ir.Flags{Yes: true, DryRun: true}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"zypper", "--non-interactive", "install", "--dry-run", "libopenssl-devel"}
	if !reflect.DeepEqual(res.Commands[0].Args, want) {
		t.Fatalf("got %v, want %v", res.Commands[0].Args, want)
	}
}

func TestUnsupportedError(t *testing.T) {
	_, err := Emit("pacman", &ir.CommandIR{Op: ir.OpHold, Packages: []string{"linux"}})
	if err == nil {
		t.Fatal("expected UnsupportedError for pacman hold")
	}
	if _, ok := err.(*ir.UnsupportedError); !ok {
		t.Fatalf("expected *ir.UnsupportedError, got %T", err)
	}
}

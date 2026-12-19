# rpac

Cross-distro package manager syntax translator and shim for Linux, BSD, and macOS.

Copied `sudo apt install -y build-essential libssl-dev` onto Arch, Fedora, or Alpine?  
`rpac` translates foreign package manager commands and package names into your system's native package manager automatically—without polluting `PATH` or breaking distro-detection scripts.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/ycftbwc/rpac/main/install.sh | sh
```

Open a new terminal (or source your shell rc) and run commands from the distro you already know:

```sh
$ sudo apt install -y build-essential libssl-dev
[rpac] apt install -y build-essential libssl-dev
    -> sudo pacman -S --noconfirm base-devel openssl
    mapped: build-essential -> base-devel, libssl-dev -> openssl
```

```sh
$ pacman -Syu
[rpac] pacman -Syu
    -> sudo apt update
    -> sudo apt upgrade
```

```sh
$ dnf install -y gcc openssl-devel
[rpac] dnf install -y gcc openssl-devel
    -> apk add gcc openssl-dev
    mapped: openssl-devel -> openssl-dev
```

## Two Integration Modes

### 1. Safe Interactive Shell Hooks (Default)
`rpac setup` installs lightweight hooks for **Bash**, **Zsh**, and **Fish** (plus prints a **Nushell** snippet):
- **Zero `PATH` pollution**: `command -v apt-get` remains `false` on Arch, so `fastfetch`, `ansible`, `configure`, and third-party installers keep working properly.
- **Preserves existing handlers**: chains any existing `command_not_found_handle` / `command_not_found_handler` / `fish_command_not_found` (`pkgfile`, Ubuntu `command-not-found`, Fedora `pk-command-not-found`).
- **Smart `sudo` / `doas` wrapper**: passes native commands through untouched, only invokes `rpac exec --elevated` when the command is not installed and matches a known foreign package manager.
- **Zero overhead for typos**: fast `case`/`switch` check skips spawning `rpac` for regular commands.

### 2. Optional Multicall Shims
Want non-interactive symlinks (BusyBox-style `argv[0]` dispatch)?

```sh
rpac shims enable --user      # creates symlinks in ~/.local/share/rpac/shims
rpac shims disable --user     # removes only symlinks pointing to rpac
```

Native package managers are never shimmed, and if a real binary appears later on `PATH`, `rpac` transparently `exec`s it.

## Package Name Translation

`rpac` resolves package names through a 4-tier engine:

1. **Tier 0 — User overrides** (`~/.config/rpac/config.toml` `[package_map]`)
2. **Tier 1 — Curated embedded database** (`259` common build tools, `-dev`/`-devel` libraries, runtimes, networking tools, servers, and desktop apps across `debian`, `arch`, `fedora`, `suse`, `alpine`, `void`, `gentoo`, `brew`, and `freebsd`, including `+` multi-package expansions and `@skip:<reason>` omissions like `python3-venv` on Arch)
3. **Tier 2 — Safe heuristics** (`*-dev` ↔ `*-devel`, `python3-*` ↔ `python-*`, header suffix stripping on Arch), labeled `[heuristic]`
4. **Tier 3 — Opt-in Repology lookup** (`--online` or `online_resolve = true`), cached locally in `~/.cache/rpac/repology.json` (7-day TTL, 1 req/sec rate limit, compliant `User-Agent`)

## Supported Package Managers

- **Frontends (60 commands)**:
  - **Debian/Ubuntu**: `apt`, `apt-get`, `apt-cache`, `apt-mark`, `apt-file`, `dpkg`, `nala`, `aptitude`
  - **Arch/AUR/Manjaro**: `pacman`, `yay`, `paru`, `pamac`, `trizen`, `pikaur`, `aura`
  - **Fedora/RHEL/RPM/Mageia**: `dnf`, `dnf5`, `yum`, `rpm`, `microdnf`, `rpm-ostree`, `urpmi`, `urpme`, `urpmq`, `urpmf`
  - **openSUSE & Alpine**: `zypper`, `apk`
  - **Void & Gentoo**: `xbps-install`, `xbps-remove`, `xbps-query`, `emerge`, `equery`, `eix`
  - **Nix & Guix**: `nix`, `nix-env`, `nix-channel`, `guix`
  - **Other Linux**: `eopkg`, `swupd`, `slackpkg`, `opkg`, `cards`, `kiss`, `pisi`, `tazpkg`, `prt-get`, `scratch`, `pkcon`
  - **BSD / macOS / Universal / Windows**: `brew`, `port`, `pkg`, `pkg_add`, `pkg_delete`, `pkg_info`, `pkgin`, `flatpak`, `snap`, `winget`, `choco`, `scoop`
- **Backends (37 native emitters)**:
  `pacman`, `paru`, `yay`, `pamac`, `apt`, `apt-get`, `nala`, `dnf5`, `dnf`, `yum`, `microdnf`, `rpm-ostree`, `zypper`, `apk`, `xbps`, `emerge`, `eopkg`, `nix`, `nix-env`, `guix`, `swupd`, `slackpkg`, `opkg`, `urpmi`, `cards`, `kiss`, `pisi`, `tazpkg`, `prt-get`, `brew`, `port`, `pkg`, `pkg-termux`, `pkgin`, `pkg_add`, `flatpak`, `snap`

Run `rpac list` to inspect every frontend and backend.

## CLI Reference

```sh
rpac translate [--to <target>] [--json] [--online] -- <pm> <args...>
rpac exec      [--to <target>] [--dry-run] [--online] [--quiet] [--confirm] -- <pm> <args...>
rpac map       [--from <family>] [--to <family>] [--online] <pkg...>
rpac detect    [--json]
rpac list      [frontends|backends|all]
rpac setup     [--shell bash|zsh|fish|nu|all] [--shims]
rpac shims     <enable|disable|status> [--user|--system|--dir <dir>]
rpac config    <show|path|get|set>
rpac doctor
rpac uninstall
```

## Configuration

`~/.config/rpac/config.toml`:

```toml
target = "pacman"          # override auto-detection (e.g. "paru", "yay", "dnf5")
confirm = false            # prompt before running mutating commands
online_resolve = false     # opt-in Repology lookup for unknown packages
auto_sudo = "auto"         # auto | always | never
color = "auto"             # auto | always | never
quiet = false

[package_map]
"my-custom-dev" = "my-custom"
```

## Uninstall

```sh
rpac uninstall
rm -f ~/.local/bin/rpac
```

Or run the installer with `--uninstall`:

```sh
curl -fsSL https://raw.githubusercontent.com/ycftbwc/rpac/main/install.sh | sh -s -- --uninstall
```

## License

MIT — see [LICENSE](LICENSE).

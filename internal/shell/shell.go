package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ycftbwc/rpac/internal/registry"
)

const (
	markerStart = "# >>> rpac initialize >>>"
	markerEnd   = "# <<< rpac initialize <<<"
)

// RenderBash returns the idempotent Bash hook block (CNF chaining + smart sudo/doas wrappers).
func RenderBash() string {
	names := strings.Join(registry.AllFrontendNames(), "|")
	namesSpace := strings.Join(registry.AllFrontendNames(), " ")
	_ = namesSpace
	var b strings.Builder
	b.WriteString(markerStart + "\n")
	b.WriteString("# Safe interactive shell hooks for rpac (no PATH pollution).\n")
	b.WriteString(`if [ -z "${__rpac_cnf_init:-}" ]; then
  __rpac_cnf_init=1
  if declare -f command_not_found_handle >/dev/null 2>&1 && ! declare -f __rpac_prev_cnf_handle >/dev/null 2>&1; then
    eval "$(declare -f command_not_found_handle | sed '1s/command_not_found_handle/__rpac_prev_cnf_handle/')"
  fi
fi

command_not_found_handle() {
  if [ -z "${RPAC_ACTIVE:-}" ] && command -v rpac >/dev/null 2>&1; then
    case "$1" in
      ` + names + `)
        rpac exec -- "$@"
        return $?
        ;;
    esac
  fi
  if declare -f __rpac_prev_cnf_handle >/dev/null 2>&1; then
    __rpac_prev_cnf_handle "$@"
    return $?
  fi
  printf 'bash: %s: command not found\n' "$1" >&2
  return 127
}

__rpac_is_pm() {
  case "$1" in
    ` + names + `) return 0 ;;
    *) return 1 ;;
  esac
}

sudo() {
  if [ -n "${RPAC_ACTIVE:-}" ] || ! command -v rpac >/dev/null 2>&1; then
    command sudo "$@"
    return $?
  fi
  local __rpac_i=1 __rpac_skip=0 __rpac_cmd="" __rpac_idx=0 __rpac_arg
  for __rpac_arg in "$@"; do
    __rpac_idx=$((__rpac_idx + 1))
    if [ "$__rpac_skip" -eq 1 ]; then
      __rpac_skip=0
      continue
    fi
    case "$__rpac_arg" in
      --)
        __rpac_i=$((__rpac_idx + 1))
        break
        ;;
      -u|-g|-p|-C|-D|-h|-T|-R|-U|-t|-r)
        __rpac_skip=1
        ;;
      -*)
        ;;
      *)
        __rpac_cmd="$__rpac_arg"
        __rpac_i=$__rpac_idx
        break
        ;;
    esac
  done
  if [ -z "$__rpac_cmd" ] && [ "$__rpac_i" -le "$#" ]; then
    eval "__rpac_cmd=\"\${$__rpac_i}\""
  fi
  if [ -n "$__rpac_cmd" ] && ! type -P "$__rpac_cmd" >/dev/null 2>&1 && __rpac_is_pm "$__rpac_cmd"; then
    shift $((__rpac_i - 1))
    rpac exec --elevated -- "$@"
    return $?
  fi
  command sudo "$@"
}

doas() {
  if [ -n "${RPAC_ACTIVE:-}" ] || ! command -v rpac >/dev/null 2>&1; then
    command doas "$@"
    return $?
  fi
  local __rpac_i=1 __rpac_skip=0 __rpac_cmd="" __rpac_idx=0 __rpac_arg
  for __rpac_arg in "$@"; do
    __rpac_idx=$((__rpac_idx + 1))
    if [ "$__rpac_skip" -eq 1 ]; then
      __rpac_skip=0
      continue
    fi
    case "$__rpac_arg" in
      --)
        __rpac_i=$((__rpac_idx + 1))
        break
        ;;
      -u|-C)
        __rpac_skip=1
        ;;
      -*)
        ;;
      *)
        __rpac_cmd="$__rpac_arg"
        __rpac_i=$__rpac_idx
        break
        ;;
    esac
  done
  if [ -z "$__rpac_cmd" ] && [ "$__rpac_i" -le "$#" ]; then
    eval "__rpac_cmd=\"\${$__rpac_i}\""
  fi
  if [ -n "$__rpac_cmd" ] && ! type -P "$__rpac_cmd" >/dev/null 2>&1 && __rpac_is_pm "$__rpac_cmd"; then
    shift $((__rpac_i - 1))
    rpac exec --elevated -- "$@"
    return $?
  fi
  command doas "$@"
}
`)
	b.WriteString(markerEnd + "\n")
	return b.String()
}

// RenderZsh returns the idempotent Zsh hook block.
func RenderZsh() string {
	names := strings.Join(registry.AllFrontendNames(), "|")
	var b strings.Builder
	b.WriteString(markerStart + "\n")
	b.WriteString("# Safe interactive shell hooks for rpac (no PATH pollution).\n")
	b.WriteString(`if [[ -z "${__rpac_cnf_init:-}" ]]; then
  __rpac_cnf_init=1
  if (( $+functions[command_not_found_handler] )) && ! (( $+functions[__rpac_prev_cnf_handler] )); then
    functions[__rpac_prev_cnf_handler]="${functions[command_not_found_handler]}"
  fi
fi

command_not_found_handler() {
  if [[ -z "${RPAC_ACTIVE:-}" ]] && (( $+commands[rpac] )); then
    case "$1" in
      ` + names + `)
        rpac exec -- "$@"
        return $?
        ;;
    esac
  fi
  if (( $+functions[__rpac_prev_cnf_handler] )); then
    __rpac_prev_cnf_handler "$@"
    return $?
  fi
  print -u2 -- "zsh: command not found: $1"
  return 127
}

__rpac_is_pm() {
  case "$1" in
    ` + names + `) return 0 ;;
    *) return 1 ;;
  esac
}

sudo() {
  if [[ -n "${RPAC_ACTIVE:-}" ]] || ! (( $+commands[rpac] )); then
    command sudo "$@"
    return $?
  fi
  local -i __rpac_i=1 __rpac_skip=0 __rpac_idx=0
  local __rpac_cmd="" __rpac_arg
  for __rpac_arg in "$@"; do
    (( __rpac_idx++ ))
    if (( __rpac_skip )); then
      __rpac_skip=0
      continue
    fi
    case "$__rpac_arg" in
      --)
        __rpac_i=$(( __rpac_idx + 1 ))
        break
        ;;
      -u|-g|-p|-C|-D|-h|-T|-R|-U|-t|-r)
        __rpac_skip=1
        ;;
      -*)
        ;;
      *)
        __rpac_cmd="$__rpac_arg"
        __rpac_i=$__rpac_idx
        break
        ;;
    esac
  done
  if [[ -z "$__rpac_cmd" ]] && (( __rpac_i <= $# )); then
    __rpac_cmd="${@[$__rpac_i]}"
  fi
  if [[ -n "$__rpac_cmd" ]] && ! (( $+commands[$__rpac_cmd] )) && __rpac_is_pm "$__rpac_cmd"; then
    shift $(( __rpac_i - 1 ))
    rpac exec --elevated -- "$@"
    return $?
  fi
  command sudo "$@"
}

doas() {
  if [[ -n "${RPAC_ACTIVE:-}" ]] || ! (( $+commands[rpac] )); then
    command doas "$@"
    return $?
  fi
  local -i __rpac_i=1 __rpac_skip=0 __rpac_idx=0
  local __rpac_cmd="" __rpac_arg
  for __rpac_arg in "$@"; do
    (( __rpac_idx++ ))
    if (( __rpac_skip )); then
      __rpac_skip=0
      continue
    fi
    case "$__rpac_arg" in
      --)
        __rpac_i=$(( __rpac_idx + 1 ))
        break
        ;;
      -u|-C)
        __rpac_skip=1
        ;;
      -*)
        ;;
      *)
        __rpac_cmd="$__rpac_arg"
        __rpac_i=$__rpac_idx
        break
        ;;
    esac
  done
  if [[ -z "$__rpac_cmd" ]] && (( __rpac_i <= $# )); then
    __rpac_cmd="${@[$__rpac_i]}"
  fi
  if [[ -n "$__rpac_cmd" ]] && ! (( $+commands[$__rpac_cmd] )) && __rpac_is_pm "$__rpac_cmd"; then
    shift $(( __rpac_i - 1 ))
    rpac exec --elevated -- "$@"
    return $?
  fi
  command doas "$@"
}
`)
	b.WriteString(markerEnd + "\n")
	return b.String()
}

// RenderFish returns the standalone Fish conf.d/rpac.fish script.
func RenderFish() string {
	names := strings.Join(registry.AllFrontendNames(), " ")
	return fmt.Sprintf(`# Safe interactive Fish hooks for rpac (no PATH pollution).
status is-interactive; or exit

set -g __rpac_pms %s

if functions -q fish_command_not_found; and not functions -q __rpac_prev_cnf
    functions -c fish_command_not_found __rpac_prev_cnf
end

function fish_command_not_found
    if test -z "$RPAC_ACTIVE"; and type -q rpac; and contains -- $argv[1] $__rpac_pms
        rpac exec -- $argv
        return $status
    end
    if functions -q __rpac_prev_cnf
        __rpac_prev_cnf $argv
        return $status
    end
    __fish_default_command_not_found_handler $argv
end

function sudo --wraps=sudo --description 'sudo with rpac foreign package manager translation'
    if test -n "$RPAC_ACTIVE"; or not type -q rpac
        command sudo $argv
        return $status
    end
    set -l skip 0
    set -l cmd ""
    set -l idx 0
    set -l start 1
    for arg in $argv
        set idx (math $idx + 1)
        if test $skip -eq 1
            set skip 0
            continue
        end
        switch $arg
            case --
                set start (math $idx + 1)
                break
            case -u -g -p -C -D -h -T -R -U -t -r
                set skip 1
            case '-*'
                continue
            case '*'
                set cmd $arg
                set start $idx
                break
        end
    end
    if test -z "$cmd"; and test $start -le (count $argv)
        set cmd $argv[$start]
    end
    if test -n "$cmd"; and not command -q $cmd; and contains -- $cmd $__rpac_pms
        rpac exec --elevated -- $argv[$start..-1]
        return $status
    end
    command sudo $argv
end

function doas --wraps=doas --description 'doas with rpac foreign package manager translation'
    if test -n "$RPAC_ACTIVE"; or not type -q rpac
        command doas $argv
        return $status
    end
    set -l skip 0
    set -l cmd ""
    set -l idx 0
    set -l start 1
    for arg in $argv
        set idx (math $idx + 1)
        if test $skip -eq 1
            set skip 0
            continue
        end
        switch $arg
            case --
                set start (math $idx + 1)
                break
            case -u -C
                set skip 1
            case '-*'
                continue
            case '*'
                set cmd $arg
                set start $idx
                break
        end
    end
    if test -z "$cmd"; and test $start -le (count $argv)
        set cmd $argv[$start]
    end
    if test -n "$cmd"; and not command -q $cmd; and contains -- $cmd $__rpac_pms
        rpac exec --elevated -- $argv[$start..-1]
        return $status
    end
    command doas $argv
end
`, names)
}

// RenderNushell returns a pasteable command_not_found hook snippet for Nushell config.nu.
func RenderNushell() string {
	quoted := make([]string, 0, len(registry.AllFrontendNames()))
	for _, n := range registry.AllFrontendNames() {
		quoted = append(quoted, fmt.Sprintf("%q", n))
	}
	return fmt.Sprintf(`# Add to ~/.config/nushell/config.nu inside $env.config.hooks
command_not_found: {|cmd_name|
  let pms = [%s]
  if ($cmd_name in $pms) and (not (which rpac | is-empty)) {
    $"Hint: run 'rpac exec -- ($cmd_name) ...' to translate to your system package manager"
  }
}
`, strings.Join(quoted, " "))
}

// InstallResult reports what files were changed during setup or uninstall.
type InstallResult struct {
	Shell   string
	Path    string
	Changed bool
}

// InstallBlock idempotently installs or replaces the marker block in rcPath.
func InstallBlock(rcPath, block string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(rcPath), 0o755); err != nil {
		return false, err
	}
	existingBytes, err := os.ReadFile(rcPath)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	existing := string(existingBytes)
	updated := replaceOrAppendBlock(existing, block)
	if updated == existing {
		return false, nil
	}
	if err := os.WriteFile(rcPath, []byte(updated), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// RemoveBlock removes the marker block from rcPath if present.
func RemoveBlock(rcPath string) (bool, error) {
	existingBytes, err := os.ReadFile(rcPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	existing := string(existingBytes)
	updated := stripBlock(existing)
	if updated == existing {
		return false, nil
	}
	if err := os.WriteFile(rcPath, []byte(updated), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// InstallFish writes the standalone Fish hook file.
func InstallFish(configDir string) (string, bool, error) {
	path := filepath.Join(configDir, "fish", "conf.d", "rpac.fish")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, false, err
	}
	want := RenderFish()
	if cur, err := os.ReadFile(path); err == nil && string(cur) == want {
		return path, false, nil
	}
	if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
		return path, false, err
	}
	return path, true, nil
}

// UninstallFish removes the standalone Fish hook file if present.
func UninstallFish(configDir string) (string, bool, error) {
	path := filepath.Join(configDir, "fish", "conf.d", "rpac.fish")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return path, false, nil
		}
		return path, false, err
	}
	return path, true, nil
}

// InstallAll installs hooks for detected/standard shells in home (and XDG config dir if provided).
func InstallAll(home, xdgConfig string, shells []string) ([]InstallResult, error) {
	if xdgConfig == "" {
		xdgConfig = filepath.Join(home, ".config")
	}
	if len(shells) == 0 {
		shells = []string{"bash", "zsh", "fish"}
	}
	var results []InstallResult
	for _, sh := range shells {
		switch sh {
		case "bash":
			p := filepath.Join(home, ".bashrc")
			changed, err := InstallBlock(p, RenderBash())
			if err != nil {
				return results, err
			}
			results = append(results, InstallResult{Shell: "bash", Path: p, Changed: changed})
		case "zsh":
			p := filepath.Join(home, ".zshrc")
			changed, err := InstallBlock(p, RenderZsh())
			if err != nil {
				return results, err
			}
			results = append(results, InstallResult{Shell: "zsh", Path: p, Changed: changed})
		case "fish":
			p, changed, err := InstallFish(xdgConfig)
			if err != nil {
				return results, err
			}
			results = append(results, InstallResult{Shell: "fish", Path: p, Changed: changed})
		default:
			return results, fmt.Errorf("unsupported shell %q (choose bash, zsh, fish, or nu)", sh)
		}
	}
	return results, nil
}

// UninstallAll removes hooks from bash, zsh, and fish config locations.
func UninstallAll(home, xdgConfig string) ([]InstallResult, error) {
	if xdgConfig == "" {
		xdgConfig = filepath.Join(home, ".config")
	}
	var results []InstallResult
	for _, item := range []struct{ sh, path string }{
		{"bash", filepath.Join(home, ".bashrc")},
		{"zsh", filepath.Join(home, ".zshrc")},
	} {
		changed, err := RemoveBlock(item.path)
		if err != nil {
			return results, err
		}
		if changed {
			results = append(results, InstallResult{Shell: item.sh, Path: item.path, Changed: true})
		}
	}
	fp, changed, err := UninstallFish(xdgConfig)
	if err != nil {
		return results, err
	}
	if changed {
		results = append(results, InstallResult{Shell: "fish", Path: fp, Changed: true})
	}
	return results, nil
}

// IsInstalled reports whether the rpac marker block exists in path (or path exists for fish).
func IsInstalled(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	s := string(data)
	return strings.Contains(s, markerStart) || strings.Contains(s, "fish_command_not_found")
}

func replaceOrAppendBlock(existing, block string) string {
	startIdx := strings.Index(existing, markerStart)
	endIdx := strings.Index(existing, markerEnd)
	if startIdx >= 0 && endIdx > startIdx {
		after := endIdx + len(markerEnd)
		if after < len(existing) && existing[after] == '\n' {
			after++
		}
		return existing[:startIdx] + block + existing[after:]
	}
	if existing == "" {
		return block
	}
	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	return existing + "\n" + block
}

func stripBlock(existing string) string {
	startIdx := strings.Index(existing, markerStart)
	endIdx := strings.Index(existing, markerEnd)
	if startIdx < 0 || endIdx <= startIdx {
		return existing
	}
	after := endIdx + len(markerEnd)
	if after < len(existing) && existing[after] == '\n' {
		after++
	}
	before := existing[:startIdx]
	if strings.HasSuffix(before, "\n\n") && after >= len(existing) {
		before = before[:len(before)-1]
	}
	return before + existing[after:]
}

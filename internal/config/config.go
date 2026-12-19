package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Config holds user preferences loaded from ~/.config/rpac/config.toml.
type Config struct {
	Target        string            // explicit target backend name, empty = auto-detect
	Confirm       bool              // ask confirmation before executing mutating commands
	OnlineResolve bool              // allow opt-in Repology API lookups
	AutoSudo      string            // "auto" (default), "always", "never"
	Color         string            // "auto" (default), "always", "never"
	Quiet         bool              // suppress translation banner
	PackageMap    map[string]string // Tier 0 custom package overrides
}

// Default returns default configuration values.
func Default() *Config {
	return &Config{
		AutoSudo:   "auto",
		Color:      "auto",
		PackageMap: make(map[string]string),
	}
}

// DefaultPath returns the standard XDG config path for rpac.
func DefaultPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "rpac", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "rpac", "config.toml")
	}
	return filepath.Join(home, ".config", "rpac", "config.toml")
}

// Load reads config from path, returning defaults if the file does not exist.
func Load(path string) (*Config, error) {
	cfg := Default()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	defer f.Close()

	section := ""
	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("%s:%d: expected key = value", path, lineNo)
		}
		key := unquote(strings.TrimSpace(line[:eq]))
		val := unquote(strings.TrimSpace(line[eq+1:]))
		if key == "" {
			return nil, fmt.Errorf("%s:%d: empty key", path, lineNo)
		}

		if section == "package_map" {
			cfg.PackageMap[key] = val
			continue
		}
		if section != "" {
			continue
		}

		switch key {
		case "target":
			cfg.Target = val
		case "confirm":
			b, err := strconv.ParseBool(val)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: invalid bool for confirm: %q", path, lineNo, val)
			}
			cfg.Confirm = b
		case "online_resolve":
			b, err := strconv.ParseBool(val)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: invalid bool for online_resolve: %q", path, lineNo, val)
			}
			cfg.OnlineResolve = b
		case "auto_sudo":
			if val != "auto" && val != "always" && val != "never" {
				return nil, fmt.Errorf("%s:%d: invalid auto_sudo value %q (want auto|always|never)", path, lineNo, val)
			}
			cfg.AutoSudo = val
		case "color":
			if val != "auto" && val != "always" && val != "never" {
				return nil, fmt.Errorf("%s:%d: invalid color value %q (want auto|always|never)", path, lineNo, val)
			}
			cfg.Color = val
		case "quiet":
			b, err := strconv.ParseBool(val)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: invalid bool for quiet: %q", path, lineNo, val)
			}
			cfg.Quiet = b
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes cfg as TOML to path, creating parent directories as needed.
func (c *Config) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# rpac configuration\n")
	if c.Target != "" {
		fmt.Fprintf(&b, "target = %q\n", c.Target)
	} else {
		b.WriteString("# target = \"pacman\"\n")
	}
	fmt.Fprintf(&b, "confirm = %t\n", c.Confirm)
	fmt.Fprintf(&b, "online_resolve = %t\n", c.OnlineResolve)
	autoSudo := c.AutoSudo
	if autoSudo == "" {
		autoSudo = "auto"
	}
	fmt.Fprintf(&b, "auto_sudo = %q\n", autoSudo)
	color := c.Color
	if color == "" {
		color = "auto"
	}
	fmt.Fprintf(&b, "color = %q\n", color)
	fmt.Fprintf(&b, "quiet = %t\n", c.Quiet)

	if len(c.PackageMap) > 0 {
		b.WriteString("\n[package_map]\n")
		keys := make([]string, 0, len(c.PackageMap))
		for k := range c.PackageMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "%q = %q\n", k, c.PackageMap[k])
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// Get reads a scalar setting or package_map.<pkg> key.
func (c *Config) Get(key string) (string, bool) {
	if strings.HasPrefix(key, "package_map.") {
		v, ok := c.PackageMap[strings.TrimPrefix(key, "package_map.")]
		return v, ok
	}
	switch key {
	case "target":
		return c.Target, true
	case "confirm":
		return strconv.FormatBool(c.Confirm), true
	case "online_resolve":
		return strconv.FormatBool(c.OnlineResolve), true
	case "auto_sudo":
		return c.AutoSudo, true
	case "color":
		return c.Color, true
	case "quiet":
		return strconv.FormatBool(c.Quiet), true
	default:
		return "", false
	}
}

// Set updates a scalar setting or package_map.<pkg> key.
func (c *Config) Set(key, val string) error {
	if strings.HasPrefix(key, "package_map.") {
		pkg := strings.TrimPrefix(key, "package_map.")
		if pkg == "" {
			return fmt.Errorf("empty package name in %q", key)
		}
		if c.PackageMap == nil {
			c.PackageMap = make(map[string]string)
		}
		if val == "" {
			delete(c.PackageMap, pkg)
		} else {
			c.PackageMap[pkg] = val
		}
		return nil
	}
	switch key {
	case "target":
		c.Target = val
	case "confirm":
		b, err := strconv.ParseBool(val)
		if err != nil {
			return fmt.Errorf("invalid bool %q", val)
		}
		c.Confirm = b
	case "online_resolve":
		b, err := strconv.ParseBool(val)
		if err != nil {
			return fmt.Errorf("invalid bool %q", val)
		}
		c.OnlineResolve = b
	case "auto_sudo":
		if val != "auto" && val != "always" && val != "never" {
			return fmt.Errorf("invalid auto_sudo %q (want auto|always|never)", val)
		}
		c.AutoSudo = val
	case "color":
		if val != "auto" && val != "always" && val != "never" {
			return fmt.Errorf("invalid color %q (want auto|always|never)", val)
		}
		c.Color = val
	case "quiet":
		b, err := strconv.ParseBool(val)
		if err != nil {
			return fmt.Errorf("invalid bool %q", val)
		}
		c.Quiet = b
	default:
		return fmt.Errorf("unknown config key %q", key)
	}
	return nil
}

func stripComment(line string) string {
	inDouble := false
	inSingle := false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && inDouble {
			escaped = true
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '#' && !inDouble && !inSingle {
			return line[:i]
		}
	}
	return line
}

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

// Package config reads the optional ~/.config/habit/config.toml file.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Bledurt/habit/internal/ui"
	"github.com/BurntSushi/toml"
	"github.com/charmbracelet/lipgloss"
)

// DefaultPath returns $HABIT_CONFIG, or $XDG_CONFIG_HOME/habit/config.toml,
// or ~/.config/habit/config.toml.
func DefaultPath() (string, error) {
	if p := os.Getenv("HABIT_CONFIG"); p != "" {
		return p, nil
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "habit", "config.toml"), nil
}

type file struct {
	Theme  string         `toml:"theme"`
	Colors map[string]any `toml:"colors"`
}

// Result is a loaded config.
type Result struct {
	Theme     ui.Theme
	ThemeName string
	Exists    bool     // false when there is no config file
	Warnings  []string // problems that were skipped, e.g. a misspelled key
}

// Load reads the config at path. A missing file gives the default theme.
// Mistakes inside the file (unknown keys, bad colors) become warnings so a
// typo never stops the app from starting; only unreadable or invalid TOML
// returns an error.
func Load(path string) (Result, error) {
	res := Result{Theme: ui.Themes["default"], ThemeName: "default"}

	var f file
	meta, err := toml.DecodeFile(path, &f)
	if errors.Is(err, fs.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		return res, fmt.Errorf("config %s: %w", path, err)
	}
	res.Exists = true

	for _, k := range meta.Undecoded() {
		if len(k) == 1 { // keys under [colors] are checked below
			res.Warnings = append(res.Warnings, fmt.Sprintf("unknown setting %q", k.String()))
		}
	}

	if f.Theme != "" {
		name := strings.ToLower(f.Theme)
		if t, ok := ui.Themes[name]; ok {
			res.Theme, res.ThemeName = t, name
		} else {
			res.Warnings = append(res.Warnings, fmt.Sprintf("unknown theme %q (choose from %s)", f.Theme, strings.Join(ui.ThemeNames(), ", ")))
		}
	}

	keys := make([]string, 0, len(f.Colors))
	for k := range f.Colors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		field := res.Theme.Field(strings.ToLower(k))
		if field == nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("unknown color %q (choose from %s)", k, strings.Join(ui.ColorKeys, ", ")))
			continue
		}
		c, err := parseValue(f.Colors[k])
		if err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("colors.%s: %v", k, err))
			continue
		}
		*field = c
	}
	return res, nil
}

var hexColor = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// parseColor accepts "#RGB", "#RRGGBB" or an ANSI color number 0-255.
func parseColor(s string) (string, error) {
	s = strings.TrimSpace(s)
	if hexColor.MatchString(s) {
		return s, nil
	}
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n <= 255 {
		return s, nil
	}
	return "", fmt.Errorf("%q is not a color (use \"#RRGGBB\", \"#RGB\" or an ANSI number 0-255)", s)
}

// parseValue turns a config value into a color: a string, a number, or a
// { light = "...", dark = "..." } table.
func parseValue(v any) (lipgloss.TerminalColor, error) {
	switch v := v.(type) {
	case string:
		c, err := parseColor(v)
		return lipgloss.Color(c), err
	case int64:
		c, err := parseColor(strconv.FormatInt(v, 10))
		return lipgloss.Color(c), err
	case map[string]any:
		var light, dark string
		for k, raw := range v {
			s, ok := raw.(string)
			if !ok {
				if n, isNum := raw.(int64); isNum {
					s = strconv.FormatInt(n, 10)
				} else {
					return nil, fmt.Errorf("%s must be a color string", k)
				}
			}
			c, err := parseColor(s)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", k, err)
			}
			switch strings.ToLower(k) {
			case "light":
				light = c
			case "dark":
				dark = c
			default:
				return nil, fmt.Errorf("unknown key %q (use light and dark)", k)
			}
		}
		if light == "" && dark == "" {
			return nil, errors.New("give light and/or dark")
		}
		if light == "" {
			light = dark
		}
		if dark == "" {
			dark = light
		}
		return lipgloss.AdaptiveColor{Light: light, Dark: dark}, nil
	}
	return nil, fmt.Errorf("unsupported value %v", v)
}

// Template is written by `habit config init`.
const Template = `# habit config
# Every setting is optional; delete anything you don't need.

# A built-in color theme: default, catppuccin, dracula, mono, nord.
# Preview them all with:  habit config themes
theme = "default"

# Override individual colors on top of the theme.
# A color is "#RRGGBB", "#RGB", an ANSI number 0-255,
# or { light = "...", dark = "..." } to pick per terminal background.
[colors]
# accent = "#A78BFA"                              # titles, borders, keys, cursor
# done   = { light = "#15803D", dark = "#4ADE80" } # checkmarks, filled cells, progress
# streak = "#FB923C"                              # streaks and warnings
# error  = "#F87171"                              # errors, low completion
# text   = "252"                                  # habit names
# muted  = "#9CA3AF"                              # hints, secondary text
# faint  = "#3F3F46"                              # empty cells
`

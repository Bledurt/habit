package ui

import (
	"sort"

	"github.com/charmbracelet/lipgloss"
)

// Theme is the set of colors the whole UI is drawn with. Each color can be
// a lipgloss.Color (hex or ANSI number) or a lipgloss.AdaptiveColor that
// picks a value for light or dark terminals.
type Theme struct {
	Accent lipgloss.TerminalColor // titles, borders, keys, cursor
	Done   lipgloss.TerminalColor // checkmarks, filled cells, progress
	Streak lipgloss.TerminalColor // 🔥 streaks and warnings
	Error  lipgloss.TerminalColor // errors and low completion rates
	Text   lipgloss.TerminalColor // habit names and normal text
	Muted  lipgloss.TerminalColor // secondary text and hints
	Faint  lipgloss.TerminalColor // empty cells and unfilled progress
}

// ColorKeys are the names used for Theme fields in the config file.
var ColorKeys = []string{"accent", "done", "streak", "error", "text", "muted", "faint"}

// Field returns a pointer to the color named key, or nil for an unknown key.
func (t *Theme) Field(key string) *lipgloss.TerminalColor {
	switch key {
	case "accent":
		return &t.Accent
	case "done":
		return &t.Done
	case "streak":
		return &t.Streak
	case "error":
		return &t.Error
	case "text":
		return &t.Text
	case "muted":
		return &t.Muted
	case "faint":
		return &t.Faint
	}
	return nil
}

func adaptive(light, dark string) lipgloss.AdaptiveColor {
	return lipgloss.AdaptiveColor{Light: light, Dark: dark}
}

// Themes are the built-in presets selectable with `theme = "..."`.
var Themes = map[string]Theme{
	"default": {
		Accent: adaptive("#6D28D9", "#A78BFA"),
		Done:   adaptive("#15803D", "#4ADE80"),
		Streak: adaptive("#C2410C", "#FB923C"),
		Error:  adaptive("#B91C1C", "#F87171"),
		Text:   adaptive("#111827", "#F3F4F6"),
		Muted:  adaptive("#6B7280", "#9CA3AF"),
		Faint:  adaptive("#D1D5DB", "#3F3F46"),
	},
	// Catppuccin Latte (light) / Mocha (dark).
	"catppuccin": {
		Accent: adaptive("#8839EF", "#CBA6F7"),
		Done:   adaptive("#40A02B", "#A6E3A1"),
		Streak: adaptive("#FE640B", "#FAB387"),
		Error:  adaptive("#D20F39", "#F38BA8"),
		Text:   adaptive("#4C4F69", "#CDD6F4"),
		Muted:  adaptive("#8C8FA1", "#7F849C"),
		Faint:  adaptive("#CCD0DA", "#45475A"),
	},
	"nord": {
		Accent: adaptive("#5E81AC", "#88C0D0"),
		Done:   adaptive("#4F7A3A", "#A3BE8C"),
		Streak: adaptive("#B5654A", "#D08770"),
		Error:  adaptive("#A3404A", "#BF616A"),
		Text:   adaptive("#2E3440", "#ECEFF4"),
		Muted:  adaptive("#4C566A", "#7B88A1"),
		Faint:  adaptive("#D8DEE9", "#3B4252"),
	},
	// Dracula is a dark theme; the light values are darker shades of it.
	"dracula": {
		Accent: adaptive("#7C4DDB", "#BD93F9"),
		Done:   adaptive("#1E9E46", "#50FA7B"),
		Streak: adaptive("#C7741C", "#FFB86C"),
		Error:  adaptive("#D43A3A", "#FF5555"),
		Text:   adaptive("#282A36", "#F8F8F2"),
		Muted:  adaptive("#4D5A8C", "#6272A4"),
		Faint:  adaptive("#D6D6E0", "#44475A"),
	},
	// No hues: contrast and bold only.
	"mono": {
		Accent: adaptive("#000000", "#FFFFFF"),
		Done:   adaptive("#000000", "#FFFFFF"),
		Streak: adaptive("#000000", "#FFFFFF"),
		Error:  adaptive("#000000", "#FFFFFF"),
		Text:   adaptive("#1F1F1F", "#E5E5E5"),
		Muted:  adaptive("#6B6B6B", "#8A8A8A"),
		Faint:  adaptive("#D4D4D4", "#3A3A3A"),
	},
}

// ThemeNames returns the preset names, "default" first, the rest sorted.
func ThemeNames() []string {
	names := []string{"default"}
	for n := range Themes {
		if n != "default" {
			names = append(names, n)
		}
	}
	sort.Strings(names[1:])
	return names
}

var current Theme

// Current returns the theme in use.
func Current() Theme { return current }

// Apply rebuilds every style from t. Missing colors fall back to the default theme.
func Apply(t Theme) {
	def := Themes["default"]
	for _, k := range ColorKeys {
		if *t.Field(k) == nil {
			*t.Field(k) = *def.Field(k)
		}
	}
	current = t

	s := lipgloss.NewStyle
	Box = s().Border(lipgloss.RoundedBorder()).BorderForeground(t.Accent).Padding(1, 2)
	Title = s().Foreground(t.Accent).Bold(true)
	Subtitle = s().Foreground(t.Muted)
	Bold = s().Foreground(t.Text).Bold(true)
	Plain = s().Foreground(t.Text)
	Dim = s().Foreground(t.Muted)
	Done = s().Foreground(t.Done).Bold(true)
	Warn = s().Foreground(t.Streak)
	Flame = s().Foreground(t.Streak).Bold(true)
	Err = s().Foreground(t.Error).Bold(true)
	Key = s().Foreground(t.Accent).Bold(true)
	Cursor = s().Foreground(t.Accent).Bold(true)
	cellOn = s().Foreground(t.Done)
	cellOff = s().Foreground(t.Faint)
}

func init() { Apply(Themes["default"]) }

// Swatches renders one colored block per theme color, for previews.
func Swatches(t Theme) string {
	out := ""
	for _, k := range ColorKeys {
		out += lipgloss.NewStyle().Foreground(*t.Field(k)).Render("██") + " "
	}
	return out
}

// Preview renders a sample habit row drawn with t, without changing the
// theme in use.
func Preview(t Theme) string {
	saved := current
	defer Apply(saved)
	Apply(t)
	strip := cellOn.Render("■■■■■") + cellOff.Render("■■")
	return Done.Render("✓") + "  " + Plain.Render("Read 20 min") + "  " + strip + "  " +
		Flame.Render("🔥 5") + "  " + Dim.Render("muted") + "  " + Err.Render("error") + "  " + Key.Render("accent")
}

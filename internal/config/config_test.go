package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bledurt/habit/internal/ui"
	"github.com/charmbracelet/lipgloss"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMissingFileUsesDefault(t *testing.T) {
	res, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || res.Exists || res.ThemeName != "default" || len(res.Warnings) > 0 {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestTemplateIsValidAndQuiet(t *testing.T) {
	res, err := Load(write(t, Template))
	if err != nil || !res.Exists || len(res.Warnings) > 0 {
		t.Fatalf("template should load cleanly: %+v, %v", res.Warnings, err)
	}
}

func TestThemeAndOverrides(t *testing.T) {
	res, err := Load(write(t, `
theme = "Nord"
[colors]
accent = "#ff00aa"
text = 212
done = { light = "#111", dark = "#eee" }
streak = { dark = "208" }
`))
	if err != nil || len(res.Warnings) > 0 {
		t.Fatalf("%v %v", err, res.Warnings)
	}
	if res.ThemeName != "nord" {
		t.Errorf("theme = %s", res.ThemeName)
	}
	if res.Theme.Accent != lipgloss.Color("#ff00aa") {
		t.Errorf("accent = %#v", res.Theme.Accent)
	}
	if res.Theme.Text != lipgloss.Color("212") {
		t.Errorf("text = %#v", res.Theme.Text)
	}
	if res.Theme.Done != (lipgloss.AdaptiveColor{Light: "#111", Dark: "#eee"}) {
		t.Errorf("done = %#v", res.Theme.Done)
	}
	if res.Theme.Streak != (lipgloss.AdaptiveColor{Light: "208", Dark: "208"}) {
		t.Errorf("one-sided adaptive should fill both: %#v", res.Theme.Streak)
	}
	if res.Theme.Muted != ui.Themes["nord"].Muted {
		t.Error("colors not overridden should come from the theme")
	}
}

func TestMistakesAreWarningsNotErrors(t *testing.T) {
	res, err := Load(write(t, `
theme = "solarized"
colour = "red"
[colors]
acent = "#fff"
done = "green"
error = 300
faint = { light = "#fff", dim = "#000" }
`))
	if err != nil {
		t.Fatalf("mistakes should not be fatal: %v", err)
	}
	all := strings.Join(res.Warnings, "\n")
	for _, want := range []string{`unknown theme "solarized"`, `unknown setting "colour"`, `unknown color "acent"`, `colors.done`, `colors.error`, `colors.faint`} {
		if !strings.Contains(all, want) {
			t.Errorf("missing warning %q in:\n%s", want, all)
		}
	}
	if res.ThemeName != "default" || res.Theme.Done != ui.Themes["default"].Done {
		t.Error("bad values should fall back to the default theme")
	}
}

func TestBrokenTOMLIsAnError(t *testing.T) {
	if _, err := Load(write(t, `theme = "nord`)); err == nil {
		t.Error("invalid TOML should return an error")
	}
}

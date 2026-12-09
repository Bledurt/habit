package paths

import (
	"path/filepath"
	"testing"
)

func fake(goos string, env map[string]string, existing ...string) Env {
	return Env{
		GOOS:   goos,
		Getenv: func(k string) string { return env[k] },
		Home:   func() (string, error) { return filepath.Join("home", "me"), nil },
		Exists: func(p string) bool {
			for _, e := range existing {
				if e == p {
					return true
				}
			}
			return false
		},
	}
}

func j(parts ...string) string { return filepath.Join(parts...) }

func TestPaths(t *testing.T) {
	appData := j("C:", "Users", "me", "AppData", "Roaming")
	cases := []struct {
		name         string
		env          Env
		data, config string
	}{
		{"macOS default", fake("darwin", nil),
			j("home", "me", ".local", "share", "habits", "habits.json"), j("home", "me", ".config", "habit", "config.toml")},
		{"linux XDG", fake("linux", map[string]string{"XDG_DATA_HOME": "xd", "XDG_CONFIG_HOME": "xc"}),
			j("xd", "habits", "habits.json"), j("xc", "habit", "config.toml")},
		{"overrides win everywhere", fake("windows", map[string]string{"HABIT_FILE": "h.json", "HABIT_CONFIG": "c.toml", "APPDATA": appData}),
			"h.json", "c.toml"},
		{"windows APPDATA", fake("windows", map[string]string{"APPDATA": appData}),
			j(appData, "habit", "habits.json"), j(appData, "habit", "config.toml")},
		{"windows without APPDATA", fake("windows", nil),
			j("home", "me", "AppData", "Roaming", "habit", "habits.json"), j("home", "me", "AppData", "Roaming", "habit", "config.toml")},
		{"windows keeps an existing old-style file", fake("windows", map[string]string{"APPDATA": appData},
			j("home", "me", ".local", "share", "habits", "habits.json")),
			j("home", "me", ".local", "share", "habits", "habits.json"), j(appData, "habit", "config.toml")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := c.env.DataFile(); got != c.data {
				t.Errorf("data = %s, want %s", got, c.data)
			}
			if got, _ := c.env.ConfigFile(); got != c.config {
				t.Errorf("config = %s, want %s", got, c.config)
			}
		})
	}
}

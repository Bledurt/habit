// Package paths decides where habit keeps its data and config files on
// each operating system.
//
//	          data file                             config file
//	macOS     ~/.local/share/habits/habits.json     ~/.config/habit/config.toml
//	Linux     same, or under $XDG_DATA_HOME         same, or under $XDG_CONFIG_HOME
//	Windows   %APPDATA%\habit\habits.json           %APPDATA%\habit\config.toml
//
// $HABIT_FILE and $HABIT_CONFIG override these everywhere, and the XDG
// variables are honored on every OS when set.
package paths

import (
	"os"
	"path/filepath"
	"runtime"
)

// Env is the slice of the environment the paths depend on, so tests can
// fake any operating system.
type Env struct {
	GOOS   string
	Getenv func(string) string
	Home   func() (string, error)
	Exists func(string) bool
}

// System is the real environment.
func System() Env {
	return Env{
		GOOS:   runtime.GOOS,
		Getenv: os.Getenv,
		Home:   os.UserHomeDir,
		Exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
	}
}

// windowsDir is %APPDATA%\habit, falling back to the usual location under
// the home folder if APPDATA is not set.
func (e Env) windowsDir() (string, error) {
	if appData := e.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "habit"), nil
	}
	home, err := e.Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "AppData", "Roaming", "habit"), nil
}

// DataFile is where habits are stored.
func (e Env) DataFile() (string, error) {
	if p := e.Getenv("HABIT_FILE"); p != "" {
		return p, nil
	}
	if base := e.Getenv("XDG_DATA_HOME"); base != "" {
		return filepath.Join(base, "habits", "habits.json"), nil
	}
	home, err := e.Home()
	if err != nil {
		return "", err
	}
	unix := filepath.Join(home, ".local", "share", "habits", "habits.json")
	if e.GOOS != "windows" {
		return unix, nil
	}
	// Versions before this one used the Unix path on Windows too; keep
	// using an existing file there so nobody loses their history.
	if e.Exists(unix) {
		return unix, nil
	}
	dir, err := e.windowsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "habits.json"), nil
}

// ConfigFile is where the optional config is read from.
func (e Env) ConfigFile() (string, error) {
	if p := e.Getenv("HABIT_CONFIG"); p != "" {
		return p, nil
	}
	if base := e.Getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, "habit", "config.toml"), nil
	}
	home, err := e.Home()
	if err != nil {
		return "", err
	}
	unix := filepath.Join(home, ".config", "habit", "config.toml")
	if e.GOOS != "windows" {
		return unix, nil
	}
	if e.Exists(unix) {
		return unix, nil
	}
	dir, err := e.windowsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

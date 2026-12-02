package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Bledurt/habit/internal/config"
	"github.com/Bledurt/habit/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	configPath string
	loaded     config.Result // the config in use, for `habit config`
)

func resolveConfigPath() (string, error) {
	if configPath != "" {
		return configPath, nil
	}
	return config.DefaultPath()
}

// applyConfig loads the config file and applies its colors. Problems are
// printed as warnings on stderr; they never stop the command from running.
func applyConfig() {
	warn := func(msg string) {
		fmt.Fprintln(os.Stderr, ui.Warn.Render("! ")+ui.Dim.Render("config: ")+ui.Plain.Render(msg))
	}
	path, err := resolveConfigPath()
	if err != nil {
		warn(err.Error())
		return
	}
	res, err := config.Load(path)
	if err != nil {
		warn(err.Error() + " — using the default colors")
	}
	loaded = res
	ui.Apply(res.Theme)
	for _, w := range res.Warnings {
		warn(w)
	}
}

func configCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or create the color config",
		Long: "Colors are read from a TOML file, " + ui.Key.Render("~/.config/habit/config.toml") + " by default.\n" +
			"Run " + ui.Key.Render("habit config init") + " to create one with every option explained.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolveConfigPath()
			if err != nil {
				return err
			}
			state := ui.Done.Render("found")
			if !loaded.Exists {
				state = ui.Dim.Render("not created yet — run ") + ui.Key.Render("habit config init")
			}
			fmt.Println(ui.Dim.Render("file   ") + ui.Plain.Render(path) + "  " + state)
			fmt.Println(ui.Dim.Render("theme  ") + ui.Bold.Render(loaded.ThemeName))
			fmt.Println()
			t := ui.Current()
			for _, k := range ui.ColorKeys {
				fmt.Printf("  %s %s\n", swatch(*t.Field(k)), ui.Plain.Render(k))
			}
			fmt.Println()
			fmt.Println("  " + ui.Preview(t))
			return nil
		},
	}
	cmd.AddCommand(configInitCmd(), configThemesCmd(), configPathCmd())
	return cmd
}

func configInitCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a config file with every option explained",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolveConfigPath()
			if err != nil {
				return err
			}
			if _, err := os.Stat(path); err == nil && !force {
				return fmt.Errorf("%s already exists (use --force to replace it)", path)
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(config.Template), 0o644); err != nil {
				return err
			}
			fmt.Println(ui.Success("Created " + ui.Bold.Render(path)))
			fmt.Println(ui.Dim.Render("  Preview themes with ") + ui.Key.Render("habit config themes"))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "replace an existing config file")
	return cmd
}

func configThemesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "themes",
		Short: "Preview the built-in themes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			width := 0
			for _, n := range ui.ThemeNames() {
				width = max(width, len(n))
			}
			for _, name := range ui.ThemeNames() {
				marker := "  "
				label := ui.Plain.Render(fmt.Sprintf("%-*s", width, name))
				if name == loaded.ThemeName {
					marker = ui.Cursor.Render("❯ ")
					label = ui.Bold.Render(fmt.Sprintf("%-*s", width, name))
				}
				fmt.Printf("%s%s   %s  %s\n", marker, label, ui.Swatches(ui.Themes[name]), ui.Preview(ui.Themes[name]))
			}
			fmt.Println()
			fmt.Println(ui.Dim.Render("Set one in your config:  ") + ui.Key.Render(`theme = "nord"`))
			return nil
		},
	}
}

func configPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print where the config file is read from",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolveConfigPath()
			if err != nil {
				return err
			}
			fmt.Println(path)
			return nil
		},
	}
}

func swatch(c lipgloss.TerminalColor) string {
	return lipgloss.NewStyle().Foreground(c).Render("██")
}

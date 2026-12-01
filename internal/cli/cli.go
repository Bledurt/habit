// Package cli wires up the `habit` command and its subcommands.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Bledurt/habit/internal/store"
	"github.com/Bledurt/habit/internal/tui"
	"github.com/Bledurt/habit/internal/ui"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var (
	filePath string
	now      = time.Now // swapped out in tests
)

func interactive() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) && isatty.IsTerminal(os.Stdin.Fd())
}

func load() (*store.Data, error) {
	path := filePath
	if path == "" {
		p, err := store.DefaultPath()
		if err != nil {
			return nil, err
		}
		path = p
	}
	return store.Load(path)
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	if err := newRoot().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, ui.Failure(err.Error()))
		return 1
	}
	return 0
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "habit",
		Short: "A pretty little habit tracker for your terminal",
		Long: ui.Title.Render("habit") + ui.Dim.Render(" — track daily habits from your terminal.") + "\n\n" +
			"Run " + ui.Key.Render("habit") + " with no arguments to open the interactive dashboard.",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			if interactive() {
				return tui.Run(d, now)
			}
			fmt.Println(ui.TodayView(d, ui.TodayOpts{Day: now(), Today: now(), Cursor: -1}))
			return nil
		},
	}
	root.PersistentFlags().StringVar(&filePath, "file", "", "data file (default $HABIT_FILE or ~/.local/share/habits/habits.json)")
	root.AddCommand(addCmd(), doneCmd(), undoCmd(), listCmd(), statsCmd(), rmCmd(), pathCmd())
	return root
}

func addCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "add <name>",
		Short:   "Start tracking a new habit",
		Example: `  habit add "Read 20 min"` + "\n" + `  habit add Meditate`,
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.Add(strings.Join(args, " "), now())
			if err != nil {
				return err
			}
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success("Added " + ui.Bold.Render(h.Name)))
			fmt.Println(ui.Dim.Render("  Mark it done with ") + ui.Key.Render("habit done "+quoteIfNeeded(h.Name)))
			return nil
		},
	}
}

// dayFlags adds --date and --yesterday and returns a resolver for them.
func dayFlags(cmd *cobra.Command) func() (time.Time, error) {
	var date string
	var yesterday bool
	cmd.Flags().StringVarP(&date, "date", "d", "", "day to change: YYYY-MM-DD, today or yesterday")
	cmd.Flags().BoolVarP(&yesterday, "yesterday", "y", false, "shortcut for --date yesterday")
	cmd.MarkFlagsMutuallyExclusive("date", "yesterday")
	return func() (time.Time, error) {
		if yesterday {
			date = "yesterday"
		}
		return store.ParseDay(date, now())
	}
}

func dayLabel(day time.Time) string {
	if rel := ui.RelativeDay(day, now()); rel != "today" {
		return " " + ui.Warn.Render("("+rel+")")
	}
	return ""
}

func doneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "done <name>",
		Short:   "Mark a habit as done (today by default)",
		Example: "  habit done read\n  habit done meditate --yesterday\n  habit done run -d 2026-11-28",
		Args:    cobra.MinimumNArgs(1),
	}
	resolve := dayFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		day, err := resolve()
		if err != nil {
			return err
		}
		d, err := load()
		if err != nil {
			return err
		}
		h, err := d.Find(strings.Join(args, " "))
		if err != nil {
			return err
		}
		if !h.Mark(day) {
			fmt.Println(ui.Info(ui.Bold.Render(h.Name) + " was already done" + dayLabel(day)))
			return nil
		}
		if err := d.Save(); err != nil {
			return err
		}
		fmt.Println(ui.Success(ui.Bold.Render(h.Name)+dayLabel(day)) + "   " + ui.WeekStrip(h, store.Day(now())) + "   " + ui.Streak(h.CurrentStreak(now())))
		return nil
	}
	return cmd
}

func undoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "undo <name>",
		Short: "Unmark a habit (today by default)",
		Args:  cobra.MinimumNArgs(1),
	}
	resolve := dayFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		day, err := resolve()
		if err != nil {
			return err
		}
		d, err := load()
		if err != nil {
			return err
		}
		h, err := d.Find(strings.Join(args, " "))
		if err != nil {
			return err
		}
		if !h.Unmark(day) {
			fmt.Println(ui.Info(ui.Bold.Render(h.Name) + " wasn't marked done" + dayLabel(day)))
			return nil
		}
		if err := d.Save(); err != nil {
			return err
		}
		fmt.Println(ui.Info("Unmarked " + ui.Bold.Render(h.Name) + dayLabel(day)))
		return nil
	}
	return cmd
}

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Show today's checklist without the interactive view",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			fmt.Println(ui.TodayView(d, ui.TodayOpts{Day: now(), Today: now(), Cursor: -1}))
			return nil
		},
	}
}

func statsCmd() *cobra.Command {
	var weeks int
	cmd := &cobra.Command{
		Use:   "stats [name]",
		Short: "Show a calendar heatmap and streaks",
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			habits := d.Habits
			if len(args) > 0 {
				h, err := d.Find(strings.Join(args, " "))
				if err != nil {
					return err
				}
				habits = []*store.Habit{h}
			}
			if len(habits) == 0 {
				fmt.Println(ui.Info("No habits yet. Add one with " + ui.Key.Render(`habit add "Read 20 min"`)))
				return nil
			}
			for i, h := range habits {
				if i > 0 {
					fmt.Println()
				}
				fmt.Println(ui.StatsView(h, now(), weeks))
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&weeks, "weeks", "w", 20, "number of weeks to show")
	return cmd
}

func rmCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:     "rm <name>",
		Aliases: []string{"remove", "delete"},
		Short:   "Stop tracking a habit and delete its history",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.Find(strings.Join(args, " "))
			if err != nil {
				return err
			}
			if !force {
				if !interactive() {
					return errors.New("refusing to delete without confirmation; pass --force")
				}
				fmt.Print(ui.Warn.Render("? ") + ui.Plain.Render(fmt.Sprintf("Delete %s and its %d logged days? ", ui.Bold.Render(h.Name), len(h.Log))) + ui.Dim.Render("[y/N] "))
				answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
					fmt.Println(ui.Info("Kept " + h.Name))
					return nil
				}
			}
			d.Remove(h)
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success("Removed " + ui.Bold.Render(h.Name)))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "delete without asking")
	return cmd
}

func pathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print where your habit data is stored",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			fmt.Println(d.Path())
			return nil
		},
	}
}

func quoteIfNeeded(s string) string {
	if strings.ContainsAny(s, " \t'\"") {
		return fmt.Sprintf("%q", s)
	}
	return s
}

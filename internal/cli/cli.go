// Package cli wires up the `habit` command and its subcommands.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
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
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			applyConfig()
		},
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
	root.PersistentFlags().StringVar(&filePath, "file", "", "data file (default: run 'habit path' to see it)")
	root.PersistentFlags().StringVar(&configPath, "config", "", "config file (default: run 'habit config path' to see it)")
	root.AddCommand(addCmd(), doneCmd(), undoCmd(), listCmd(), statsCmd(), statusCmd(),
		renameCmd(), moveCmd(), archiveCmd(), unarchiveCmd(), rmCmd(), pathCmd(), configCmd())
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
	var archived bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Show today's checklist without the interactive view",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			if !archived {
				fmt.Println(ui.TodayView(d, ui.TodayOpts{Day: now(), Today: now(), Cursor: -1}))
				return nil
			}
			list := d.Archived()
			if len(list) == 0 {
				fmt.Println(ui.Info("No archived habits"))
				return nil
			}
			for _, h := range list {
				fmt.Printf("  %s  %s\n", ui.Plain.Render(h.Name), ui.Dim.Render(fmt.Sprintf("%d days logged · best streak %d", len(h.Log), h.BestStreak())))
			}
			fmt.Println()
			fmt.Println(ui.Dim.Render("  Restore one with ") + ui.Key.Render("habit unarchive <name>"))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&archived, "archived", "a", false, "list archived habits instead")
	return cmd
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
			habits := d.Active()
			if len(args) > 0 {
				h, err := d.FindAny(strings.Join(args, " "))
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
			h, err := d.FindAny(strings.Join(args, " "))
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
					if !h.Archived {
						fmt.Println(ui.Dim.Render("  To hide it but keep its history: ") + ui.Key.Render("habit archive "+quoteIfNeeded(h.Name)))
					}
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

func renameCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "rename <name> <new name>",
		Short:   "Rename a habit, keeping its history",
		Example: `  habit rename reed "Read 20 min"`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.FindAny(args[0])
			if err != nil {
				return err
			}
			old := h.Name
			if err := d.Rename(h, args[1]); err != nil {
				return err
			}
			if h.Name == old {
				fmt.Println(ui.Info(ui.Bold.Render(old) + " already has that name"))
				return nil
			}
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success(ui.Dim.Render(old) + ui.Dim.Render(" → ") + ui.Bold.Render(h.Name)))
			return nil
		},
	}
}

func moveCmd() *cobra.Command {
	var up, down, top, bottom bool
	cmd := &cobra.Command{
		Use:   "move <name> [position]",
		Short: "Change where a habit appears in the list",
		Example: "  habit move run 1        # make it first\n" +
			"  habit move run --up\n" +
			"  habit move run --bottom",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := 0
			for _, f := range []bool{up, down, top, bottom} {
				if f {
					flags++
				}
			}
			if flags+len(args)-1 != 1 {
				return errors.New("give a position (1 = top) or one of --up, --down, --top, --bottom")
			}

			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.Find(args[0])
			if err != nil {
				return err
			}
			from := d.Index(h)
			var to int
			switch {
			case up:
				to = from - 1
			case down:
				to = from + 1
			case top:
				to = 0
			case bottom:
				to = len(d.Active()) - 1
			default:
				pos, err := strconv.Atoi(args[1])
				if err != nil || pos < 1 {
					return fmt.Errorf("position must be a number from 1 to %d", len(d.Active()))
				}
				to = pos - 1
			}
			to = d.Move(h, to)
			if to == from {
				fmt.Println(ui.Info(fmt.Sprintf("%s is already at position %d", ui.Bold.Render(h.Name), to+1)))
				return nil
			}
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success(fmt.Sprintf("Moved %s to position %d of %d", ui.Bold.Render(h.Name), to+1, len(d.Active()))))
			return nil
		},
	}
	cmd.Flags().BoolVar(&up, "up", false, "move one place up")
	cmd.Flags().BoolVar(&down, "down", false, "move one place down")
	cmd.Flags().BoolVar(&top, "top", false, "move to the top")
	cmd.Flags().BoolVar(&bottom, "bottom", false, "move to the bottom")
	return cmd
}

func archiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "archive <name>",
		Short: "Stop tracking a habit but keep its history",
		Long: "Archived habits disappear from the dashboard, checklist and status line.\n" +
			"Their history is kept: see them with " + ui.Key.Render("habit list --archived") +
			" and bring one back with " + ui.Key.Render("habit unarchive") + ".",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.FindAny(strings.Join(args, " "))
			if err != nil {
				return err
			}
			if !d.Archive(h) {
				fmt.Println(ui.Info(ui.Bold.Render(h.Name) + " is already archived"))
				return nil
			}
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success("Archived " + ui.Bold.Render(h.Name) + ui.Dim.Render(fmt.Sprintf(" (%d days of history kept)", len(h.Log)))))
			fmt.Println(ui.Dim.Render("  Bring it back with ") + ui.Key.Render("habit unarchive "+quoteIfNeeded(h.Name)))
			return nil
		},
	}
}

func unarchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "unarchive <name>",
		Aliases: []string{"restore"},
		Short:   "Start tracking an archived habit again",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			h, err := d.FindAny(strings.Join(args, " "))
			if err != nil {
				return err
			}
			if !d.Unarchive(h) {
				fmt.Println(ui.Info(ui.Bold.Render(h.Name) + " isn't archived"))
				return nil
			}
			if err := d.Save(); err != nil {
				return err
			}
			fmt.Println(ui.Success("Restored " + ui.Bold.Render(h.Name) + "   " + ui.Streak(h.CurrentStreak(now()))))
			return nil
		},
	}
}

func statusCmd() *cobra.Command {
	var format string
	var hideWhenDone bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "One-line progress for shell prompts and tmux",
		Long: "Print today's progress on one line, e.g. for a shell prompt or tmux status bar.\n\n" +
			"Formats:\n" +
			"  text   ◑ 2/4 done · left: Run, No sugar   (default)\n" +
			"  icon   ◑ 2/4\n" +
			"  short  2/4\n" +
			"  tmux   #[fg=yellow]◑ 2/4#[default]\n" +
			"  json   {\"date\":\"…\",\"done\":2,\"total\":4,\"remaining\":[…]}\n\n" +
			"Prints nothing when you have no habits. Colors are only used in a terminal.",
		Example: "  habit status --format icon\n  habit status --format tmux --hide-when-done",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := load()
			if err != nil {
				return err
			}
			line, err := ui.Status(d, now(), format, hideWhenDone)
			if err != nil {
				return err
			}
			if line != "" {
				fmt.Println(line)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "text", "output format: "+strings.Join(ui.StatusFormats, ", "))
	cmd.Flags().BoolVar(&hideWhenDone, "hide-when-done", false, "print nothing once every habit is done today")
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

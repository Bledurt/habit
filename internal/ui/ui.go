// Package ui holds the colors, styles and renderers shared by the one-shot
// commands and the interactive dashboard.
package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Bledurt/habit/internal/store"
	"github.com/charmbracelet/lipgloss"
)

// Adaptive colors read well on both light and dark terminals.
var (
	Accent = lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#A78BFA"}
	Green  = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}
	Orange = lipgloss.AdaptiveColor{Light: "#C2410C", Dark: "#FB923C"}
	Red    = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	Text   = lipgloss.AdaptiveColor{Light: "#111827", Dark: "#F3F4F6"}
	Muted  = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	Faint  = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#3F3F46"}
)

var (
	Box = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Accent).
		Padding(1, 2)

	Title    = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	Subtitle = lipgloss.NewStyle().Foreground(Muted)
	Bold     = lipgloss.NewStyle().Foreground(Text).Bold(true)
	Plain    = lipgloss.NewStyle().Foreground(Text)
	Dim      = lipgloss.NewStyle().Foreground(Muted)
	Done     = lipgloss.NewStyle().Foreground(Green).Bold(true)
	Warn     = lipgloss.NewStyle().Foreground(Orange)
	Flame    = lipgloss.NewStyle().Foreground(Orange).Bold(true)
	Err      = lipgloss.NewStyle().Foreground(Red).Bold(true)
	Key      = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	Cursor   = lipgloss.NewStyle().Foreground(Accent).Bold(true)

	cellOn  = lipgloss.NewStyle().Foreground(Green)
	cellOff = lipgloss.NewStyle().Foreground(Faint)
)

const (
	block   = "■"
	barFull = "━"
)

// Success, Failure and Info print short one-line status messages.
func Success(msg string) string { return Done.Render("✓ ") + Plain.Render(msg) }
func Failure(msg string) string { return Err.Render("✗ ") + Plain.Render(msg) }
func Info(msg string) string    { return Dim.Render("• ") + Plain.Render(msg) }

// Streak renders "🔥 12 days", or a dim placeholder for zero.
func Streak(n int) string {
	if n == 0 {
		return Dim.Render("   –")
	}
	unit := "days"
	if n == 1 {
		unit = "day"
	}
	return Flame.Render(fmt.Sprintf("🔥 %d", n)) + Dim.Render(" "+unit)
}

// Help renders "key action · key action" hints.
func Help(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, Key.Render(pairs[i])+" "+Dim.Render(pairs[i+1]))
	}
	return strings.Join(parts, Dim.Render("  ·  "))
}

// RelativeDay names a day relative to today: "today", "yesterday", "3 days ago".
func RelativeDay(day, today time.Time) string {
	n := int(store.Day(today).Sub(store.Day(day)).Hours()/24 + 0.5)
	switch n {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	default:
		return fmt.Sprintf("%d days ago", n)
	}
}

// TodayOpts controls the dashboard rendering.
type TodayOpts struct {
	Day    time.Time // the day being viewed/edited
	Today  time.Time // the real today
	Cursor int       // selected row, or -1 for no cursor
}

// TodayView renders the main habit box: a checklist for opts.Day with a
// 7-day strip, current streak and a progress bar.
func TodayView(d *store.Data, opts TodayOpts) string {
	day := store.Day(opts.Day)
	header := Title.Render("Habits") + Subtitle.Render("  ·  "+day.Format("Mon Jan 2"))
	if rel := RelativeDay(day, opts.Today); rel != "today" {
		header += "  " + Warn.Render("("+rel+")")
	}

	if len(d.Habits) == 0 {
		body := Dim.Render("No habits yet.") + "\n\n" +
			Plain.Render("Add your first one:") + "\n" +
			Key.Render(`  habit add "Read 20 min"`)
		if opts.Cursor >= 0 {
			body = Dim.Render("No habits yet.") + "\n\n" + Plain.Render("Press ") + Key.Render("a") + Plain.Render(" to add your first one.")
		}
		return Box.Render(header + "\n\n" + body)
	}

	nameW := 0
	for _, h := range d.Habits {
		nameW = max(nameW, lipgloss.Width(h.Name))
	}
	nameW = min(nameW, 32)

	var rows []string
	done := 0
	for i, h := range d.Habits {
		isDone := h.Done(day)
		if isDone {
			done++
		}

		cursor := "  "
		if i == opts.Cursor {
			cursor = Cursor.Render("❯ ")
		}

		check, name := Dim.Render("○"), Plain.Render(pad(truncate(h.Name, nameW), nameW))
		if isDone {
			check, name = Done.Render("✓"), Dim.Render(pad(truncate(h.Name, nameW), nameW))
		}
		if i == opts.Cursor {
			name = Bold.Render(pad(truncate(h.Name, nameW), nameW))
		}

		rows = append(rows, fmt.Sprintf("%s%s  %s   %s   %s",
			cursor, check, name, WeekStrip(h, day), Streak(h.CurrentStreak(opts.Today))))
	}

	return Box.Render(header + "\n\n" + strings.Join(rows, "\n") + "\n\n" + "  " + ProgressBar(done, len(d.Habits), 28))
}

// WeekStrip shows the 7 days ending at day as colored blocks.
func WeekStrip(h *store.Habit, day time.Time) string {
	var b strings.Builder
	for i := 6; i >= 0; i-- {
		if h.Done(day.AddDate(0, 0, -i)) {
			b.WriteString(cellOn.Render(block))
		} else {
			b.WriteString(cellOff.Render(block))
		}
	}
	return b.String()
}

// ProgressBar renders "━━━━━━━━━━━━  2/4 done".
func ProgressBar(done, total, width int) string {
	filled := 0
	if total > 0 {
		filled = done * width / total
	}
	bar := cellOn.Render(strings.Repeat(barFull, filled)) + cellOff.Render(strings.Repeat(barFull, width-filled))
	label := Dim.Render(fmt.Sprintf("  %d/%d done", done, total))
	if total > 0 && done == total {
		label = Done.Render(fmt.Sprintf("  %d/%d done ✨", done, total))
	}
	return bar + label
}

// StatsView renders a GitHub-style contribution grid for one habit plus
// streak and completion numbers.
func StatsView(h *store.Habit, today time.Time, weeks int) string {
	today = store.Day(today)
	created := h.CreatedDay(today.Location())
	weeks = max(weeks, 4)

	// Columns are weeks (Mon..Sun), the last column holds today.
	offset := (int(today.Weekday()) + 6) % 7
	start := today.AddDate(0, 0, -offset-7*(weeks-1))

	// Month labels: each column is 2 cells wide; print a label where a new
	// month starts if it does not collide with the previous one.
	labels := []rune(strings.Repeat(" ", weeks*2+1))
	lastEnd, lastMonth := -1, time.Month(0)
	for c := 0; c < weeks; c++ {
		first := start.AddDate(0, 0, 7*c)
		if m := first.Month(); m != lastMonth {
			lastMonth = m
			pos := c * 2
			name := first.Format("Jan")
			if pos > lastEnd && pos+len(name) <= len(labels) {
				copy(labels[pos:], []rune(name))
				lastEnd = pos + len(name)
			}
		}
	}

	dayNames := []string{"Mon", "", "Wed", "", "Fri", "", "Sun"}
	var grid strings.Builder
	grid.WriteString("     " + Dim.Render(strings.TrimRight(string(labels), " ")) + "\n")
	for r := 0; r < 7; r++ {
		grid.WriteString(Dim.Render(fmt.Sprintf("%-4s ", dayNames[r])))
		for c := 0; c < weeks; c++ {
			d := start.AddDate(0, 0, 7*c+r)
			switch {
			case d.After(today):
				grid.WriteString("  ")
			case h.Done(d):
				grid.WriteString(cellOn.Render(block) + " ")
			case d.Before(created):
				grid.WriteString(cellOff.Render("·") + " ")
			default:
				grid.WriteString(cellOff.Render(block) + " ")
			}
		}
		if r < 6 {
			grid.WriteString("\n")
		}
	}

	// Completion over the last 30 days (or since the habit was created).
	from := today.AddDate(0, 0, -29)
	if created.After(from) {
		from = created
	}
	span := int(today.Sub(from).Hours()/24+0.5) + 1
	rate := 0
	if span > 0 {
		rate = h.CountBetween(from, today) * 100 / span
	}

	stat := func(value, label string) string { return value + Dim.Render(" "+label) }
	summary := strings.Join([]string{
		stat(Flame.Render(fmt.Sprintf("🔥 %d", h.CurrentStreak(today))), "now"),
		stat(Bold.Render(fmt.Sprint(h.BestStreak())), "best"),
		stat(rateStyle(rate).Render(fmt.Sprintf("%d%%", rate)), "30d"),
		stat(Bold.Render(fmt.Sprint(len(h.Log))), "total"),
	}, Dim.Render("  ·  "))

	header := Title.Render(h.Name) + Subtitle.Render("  ·  since "+created.Format("Jan 2, 2006"))
	return Box.Render(header + "\n\n" + grid.String() + "\n\n" + summary)
}

func rateStyle(pct int) lipgloss.Style {
	switch {
	case pct >= 80:
		return Done
	case pct >= 50:
		return Flame
	default:
		return Err
	}
}

func pad(s string, w int) string {
	if gap := w - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}

func truncate(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

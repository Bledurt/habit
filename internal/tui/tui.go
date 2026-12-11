// Package tui is the interactive Bubble Tea dashboard shown by `habit`.
package tui

import (
	"fmt"
	"time"

	"github.com/Bledurt/habit/internal/store"
	"github.com/Bledurt/habit/internal/ui"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type mode int

const (
	modeList mode = iota
	modeAdd
	modeRename
	modeConfirmDelete
	modeStats
)

type model struct {
	data   *store.Data
	now    func() time.Time
	day    time.Time // day being viewed/edited
	cursor int
	mode   mode
	input  textinput.Model
	status string // one-line feedback under the box
	width  int
	quit   bool
	help   bool // show every key binding instead of the short hint line
}

// Run opens the dashboard until the user quits.
func Run(d *store.Data, now func() time.Time) error {
	ti := textinput.New()
	ti.Placeholder = "e.g. Read 20 min"
	ti.Prompt = ui.Key.Render("› ")
	ti.CharLimit = 64
	ti.Width = 32

	m := model{data: d, now: now, day: store.Day(now()), input: ti, width: 80}
	_, err := tea.NewProgram(m).Run()
	return err
}

func (m model) Init() tea.Cmd { return nil }

func (m model) today() time.Time { return store.Day(m.now()) }

func (m model) selected() *store.Habit {
	if m.cursor < 0 || m.cursor >= len(m.data.Active()) {
		return nil
	}
	return m.data.Active()[m.cursor]
}

func (m *model) save() bool {
	if err := m.data.Save(); err != nil {
		m.status = ui.Failure("Could not save: " + err.Error())
		return false
	}
	return true
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quit = true
			return m, tea.Quit
		}
		switch m.mode {
		case modeAdd, modeRename:
			return m.updateInput(msg)
		case modeConfirmDelete:
			return m.updateConfirm(msg)
		case modeStats:
			switch msg.String() {
			case "q":
				m.quit = true
				return m, tea.Quit
			case "esc", "s", "enter", "backspace":
				m.mode = modeList
			case "up", "k":
				m.cursor = max(m.cursor-1, 0)
			case "down", "j":
				m.cursor = min(m.cursor+1, len(m.data.Active())-1)
			}
			return m, nil
		default:
			return m.updateList(msg)
		}
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	switch msg.String() {
	case "q", "esc":
		m.quit = true
		return m, tea.Quit
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j":
		m.cursor = min(m.cursor+1, max(len(m.data.Active())-1, 0))
	case " ", "enter", "x":
		if h := m.selected(); h != nil {
			nowDone := h.Toggle(m.day)
			if m.save() {
				if nowDone {
					m.status = ui.Success(h.Name+" done") + "   " + ui.Streak(h.CurrentStreak(m.today()))
				} else {
					m.status = ui.Info("Unmarked " + h.Name)
				}
			}
		}
	case "left", "h":
		m.day = m.day.AddDate(0, 0, -1)
	case "right", "l":
		if m.day.Before(m.today()) {
			m.day = m.day.AddDate(0, 0, 1)
		}
	case "t":
		m.day = m.today()
	case "a":
		m.mode = modeAdd
		m.input.SetValue("")
		return m, m.input.Focus()
	case "r":
		if h := m.selected(); h != nil {
			m.mode = modeRename
			m.input.SetValue(h.Name)
			m.input.CursorEnd()
			return m, m.input.Focus()
		}
	case "K", "shift+up":
		m.move(-1)
	case "J", "shift+down":
		m.move(+1)
	case "?":
		m.help = !m.help
	case "A":
		if h := m.selected(); h != nil {
			m.data.Archive(h)
			if m.save() {
				m.status = ui.Info("Archived "+h.Name) + ui.Dim.Render("  ·  restore with ") + ui.Key.Render("habit unarchive")
			}
			m.cursor = min(m.cursor, max(len(m.data.Active())-1, 0))
		}
	case "d", "delete":
		if m.selected() != nil {
			m.mode = modeConfirmDelete
		}
	case "s":
		if m.selected() != nil {
			m.mode = modeStats
		}
	}
	return m, nil
}

// move shifts the selected habit by delta places and keeps it selected.
func (m *model) move(delta int) {
	h := m.selected()
	if h == nil {
		return
	}
	to := m.data.Move(h, m.cursor+delta)
	if to == m.cursor {
		return
	}
	m.cursor = to
	m.save()
}

// updateInput handles the text box used by both add and rename.
func (m model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.status = ""
		m.input.Blur()
		return m, nil
	case "enter":
		var status string
		if m.mode == modeRename {
			h := m.selected()
			old := h.Name
			if err := m.data.Rename(h, m.input.Value()); err != nil {
				m.status = ui.Failure(err.Error())
				return m, nil
			}
			status = ui.Success(old + " → " + h.Name)
		} else {
			h, err := m.data.Add(m.input.Value(), m.now())
			if err != nil {
				m.status = ui.Failure(err.Error())
				return m, nil
			}
			m.cursor = len(m.data.Active()) - 1
			status = ui.Success("Added " + h.Name)
		}
		m.mode = modeList
		m.input.Blur()
		if m.save() {
			m.status = status
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	h := m.selected()
	switch msg.String() {
	case "y", "Y":
		m.data.Remove(h)
		if m.save() {
			m.status = ui.Info("Removed " + h.Name)
		}
		m.cursor = min(m.cursor, max(len(m.data.Active())-1, 0))
	default:
		m.status = ui.Info("Kept " + h.Name)
	}
	m.mode = modeList
	return m, nil
}

func (m model) View() string {
	if m.quit {
		// Leave a clean summary in the scrollback, without the cursor or help.
		return ui.TodayView(m.data, ui.TodayOpts{Day: m.today(), Today: m.today(), Cursor: -1}) + "\n"
	}

	if m.mode == modeStats {
		if h := m.selected(); h != nil {
			weeks := min(max((m.width-12)/2, 4), 26)
			return ui.StatsView(h, m.today(), weeks) + "\n" +
				"  " + ui.Help("↑/↓", "habit", "esc", "back", "q", "quit") + "\n"
		}
	}

	view := ui.TodayView(m.data, ui.TodayOpts{Day: m.day, Today: m.today(), Cursor: m.cursor}) + "\n"

	switch m.mode {
	case modeAdd, modeRename:
		title := "New habit"
		if m.mode == modeRename {
			title = "Rename " + m.selected().Name
		}
		view += "  " + ui.Bold.Render(title) + "\n  " + m.input.View() + "\n"
		if m.status != "" {
			view += "  " + m.status + "\n"
		}
		view += "  " + ui.Help("enter", "save", "esc", "cancel") + "\n"
		return view
	case modeConfirmDelete:
		h := m.selected()
		view += "  " + ui.Warn.Render("? ") + ui.Plain.Render(fmt.Sprintf("Delete %s and its %d logged days? ", ui.Bold.Render(h.Name), len(h.Log))) +
			ui.Key.Render("y") + ui.Dim.Render("/") + ui.Key.Render("N") + "\n"
		return view
	}

	if m.status != "" {
		view += "  " + m.status + "\n"
	}
	var lines [][]string
	if m.help {
		lines = [][]string{
			{"↑/↓", "select", "space", "toggle", "←/→", "change day", "t", "today"},
			{"a", "add", "r", "rename", "J/K", "move down/up"},
			{"A", "archive", "d", "delete"},
			{"s", "stats", "?", "less", "q", "quit"},
		}
	} else {
		short := []string{"space", "toggle", "←/→", "day", "a", "add", "?", "more", "q", "quit"}
		if !m.day.Equal(m.today()) {
			short = append([]string{"t", "today"}, short...)
		}
		lines = [][]string{short}
	}
	for _, l := range lines {
		view += "  " + ui.Help(l...) + "\n"
	}
	return view
}

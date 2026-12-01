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
	if m.cursor < 0 || m.cursor >= len(m.data.Habits) {
		return nil
	}
	return m.data.Habits[m.cursor]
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
		case modeAdd:
			return m.updateAdd(msg)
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
				m.cursor = min(m.cursor+1, len(m.data.Habits)-1)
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
		m.cursor = min(m.cursor+1, max(len(m.data.Habits)-1, 0))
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

func (m model) updateAdd(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.input.Blur()
		return m, nil
	case "enter":
		h, err := m.data.Add(m.input.Value(), m.now())
		if err != nil {
			m.status = ui.Failure(err.Error())
			return m, nil
		}
		m.mode = modeList
		m.input.Blur()
		if m.save() {
			m.cursor = len(m.data.Habits) - 1
			m.status = ui.Success("Added " + h.Name)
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
		m.cursor = min(m.cursor, max(len(m.data.Habits)-1, 0))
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
	case modeAdd:
		view += "  " + ui.Bold.Render("New habit") + "\n  " + m.input.View() + "\n"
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
	help := []string{"space", "toggle", "←/→", "day", "a", "add", "s", "stats", "d", "delete", "q", "quit"}
	if !m.day.Equal(m.today()) {
		help = append([]string{"t", "today"}, help...)
	}
	view += "  " + ui.Help(help...) + "\n"
	return view
}

package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Bledurt/habit/internal/store"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

var fixedNow = func() time.Time { return time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local) }

func newTestModel(t *testing.T) model {
	t.Helper()
	d, err := store.Load(filepath.Join(t.TempDir(), "habits.json"))
	if err != nil {
		t.Fatal(err)
	}
	return model{data: d, now: fixedNow, day: store.Day(fixedNow()), input: textinput.New(), width: 80}
}

func press(m model, keys ...string) model {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "left":
			msg = tea.KeyMsg{Type: tea.KeyLeft}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "space":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

func typeText(m model, s string) model {
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return next.(model)
}

func TestAddToggleBackfillDelete(t *testing.T) {
	m := newTestModel(t)
	if !strings.Contains(m.View(), "Press a to add") {
		t.Fatalf("empty state missing:\n%s", m.View())
	}

	m = press(m, "a")
	m = typeText(m, "Read")
	m = press(m, "enter", "a")
	m = typeText(m, "Run")
	m = press(m, "enter")
	if len(m.data.Habits) != 2 || m.cursor != 1 {
		t.Fatalf("add failed: %d habits, cursor %d", len(m.data.Habits), m.cursor)
	}

	// Toggle "Run" today, then backfill "Read" for yesterday.
	m = press(m, "space")
	if !m.data.Habits[1].Done(m.today()) {
		t.Fatal("space should mark Run done today")
	}
	m = press(m, "k", "left", "space")
	yesterday := m.today().AddDate(0, 0, -1)
	if !m.data.Habits[0].Done(yesterday) || m.data.Habits[0].Done(m.today()) {
		t.Fatal("left + space should mark Read done yesterday only")
	}
	if !strings.Contains(m.View(), "(yesterday)") {
		t.Error("view should flag that it is showing yesterday")
	}
	m = press(m, "l", "l") // can't go past today
	if !m.day.Equal(m.today()) {
		t.Errorf("day = %s, want today", store.Key(m.day))
	}

	// Changes are persisted.
	saved, _ := store.Load(m.data.Path())
	if len(saved.Habits) != 2 || !saved.Habits[1].Done(m.today()) {
		t.Fatal("changes were not saved to disk")
	}

	// Stats view opens and closes.
	m = press(m, "s")
	if !strings.Contains(m.View(), "since") {
		t.Error("stats view should render")
	}
	m = press(m, "esc")

	// Delete needs confirmation.
	m = press(m, "d", "n")
	if len(m.data.Habits) != 2 {
		t.Fatal("n should keep the habit")
	}
	m = press(m, "d", "y")
	if len(m.data.Habits) != 1 || m.data.Habits[0].Name != "Run" {
		t.Fatalf("y should delete Read, got %+v", m.data.Habits)
	}
}

func TestDuplicateAddShowsError(t *testing.T) {
	m := newTestModel(t)
	m = press(m, "a")
	m = typeText(m, "Read")
	m = press(m, "enter", "a")
	m = typeText(m, "read")
	m = press(m, "enter")
	if m.mode != modeAdd || !strings.Contains(m.View(), "already exists") {
		t.Fatalf("duplicate should keep the input open with an error:\n%s", m.View())
	}
}

func order(m model) string {
	var s []string
	for _, h := range m.data.Habits {
		s = append(s, h.Name)
	}
	return strings.Join(s, ",")
}

func TestRenameAndReorder(t *testing.T) {
	m := newTestModel(t)
	for _, n := range []string{"Reed", "Run", "Gym"} {
		m = press(m, "a")
		m = typeText(m, n)
		m = press(m, "enter")
	}
	m = press(m, "k", "k", "space") // select Reed, mark it done

	// Rename keeps history; the box is prefilled with the old name.
	m = press(m, "r")
	if m.input.Value() != "Reed" {
		t.Fatalf("rename box should start with the old name, got %q", m.input.Value())
	}
	m.input.SetValue("")
	m = typeText(m, "Read")
	m = press(m, "enter")
	if h := m.data.Habits[0]; h.Name != "Read" || !h.Done(m.today()) {
		t.Fatalf("rename failed or lost history: %+v", h)
	}

	// Renaming onto an existing name keeps the box open with an error.
	m = press(m, "r")
	m.input.SetValue("gym")
	m = press(m, "enter")
	if m.mode != modeRename || !strings.Contains(m.View(), "already exists") {
		t.Fatalf("duplicate rename should show an error:\n%s", m.View())
	}
	m = press(m, "esc")

	// J/K move the selection and the cursor follows.
	m = press(m, "J", "J", "J")
	if order(m) != "Run,Gym,Read" || m.cursor != 2 {
		t.Fatalf("J: order %s cursor %d", order(m), m.cursor)
	}
	m = press(m, "K")
	if order(m) != "Run,Read,Gym" || m.cursor != 1 {
		t.Fatalf("K: order %s cursor %d", order(m), m.cursor)
	}

	saved, _ := store.Load(m.data.Path())
	if got := strings.Join([]string{saved.Habits[0].Name, saved.Habits[1].Name, saved.Habits[2].Name}, ","); got != "Run,Read,Gym" {
		t.Fatalf("order not saved: %s", got)
	}

	// ? toggles the full key list.
	if strings.Contains(m.View(), "rename") {
		t.Error("short help should not list rename")
	}
	if m = press(m, "?"); !strings.Contains(m.View(), "rename") {
		t.Error("? should show the full key list")
	}
}

func TestArchiveKey(t *testing.T) {
	m := newTestModel(t)
	for _, n := range []string{"Read", "Run"} {
		m = press(m, "a")
		m = typeText(m, n)
		m = press(m, "enter")
	}
	m = press(m, "A") // cursor is on Run, the last one added
	if order(m) != "Read,Run" || !m.data.Habits[1].Archived || m.cursor != 0 {
		t.Fatalf("A should archive Run: order %s archived %v cursor %d", order(m), m.data.Habits[1].Archived, m.cursor)
	}
	if strings.Contains(m.View(), "○  Run") || !strings.Contains(m.View(), "unarchive") {
		t.Errorf("archived habit should leave the list with a restore hint:\n%s", m.View())
	}
	m = press(m, "A")
	if !strings.Contains(m.View(), "No active habits (2 archived)") {
		t.Errorf("empty state should mention archived habits:\n%s", m.View())
	}
	saved, _ := store.Load(m.data.Path())
	if len(saved.Archived()) != 2 {
		t.Error("archiving should be saved")
	}
}

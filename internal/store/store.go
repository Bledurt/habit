// Package store loads and saves habits in a single human-readable JSON file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DateLayout is how days are written in the data file.
const DateLayout = "2006-01-02"

var (
	ErrNotFound = errors.New("habit not found")
	ErrExists   = errors.New("habit already exists")
	ErrEmpty    = errors.New("habit name cannot be empty")
)

// Habit is one tracked habit and the days it was completed.
type Habit struct {
	Name    string   `json:"name"`
	Created string   `json:"created"`
	Log     []string `json:"log"` // sorted, unique YYYY-MM-DD dates
}

// Data is the whole contents of the data file.
type Data struct {
	Version int      `json:"version"`
	Habits  []*Habit `json:"habits"`

	path string
}

// Day normalizes t to noon local time on the same calendar date, which keeps
// AddDate arithmetic safe across DST changes.
func Day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 12, 0, 0, 0, t.Location())
}

// Key formats a day the way it is stored in the log.
func Key(t time.Time) string { return t.Format(DateLayout) }

// ParseDay parses YYYY-MM-DD, "today" or "yesterday" relative to today.
func ParseDay(s string, today time.Time) (time.Time, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "today":
		return Day(today), nil
	case "yesterday":
		return Day(today).AddDate(0, 0, -1), nil
	}
	t, err := time.ParseInLocation(DateLayout, s, today.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (use YYYY-MM-DD, today or yesterday)", s)
	}
	t = Day(t)
	if t.After(Day(today)) {
		return time.Time{}, fmt.Errorf("date %s is in the future", s)
	}
	return t, nil
}

// DefaultPath returns $HABIT_FILE, or $XDG_DATA_HOME/habits/habits.json,
// or ~/.local/share/habits/habits.json.
func DefaultPath() (string, error) {
	if p := os.Getenv("HABIT_FILE"); p != "" {
		return p, nil
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "habits", "habits.json"), nil
}

// Load reads the data file. A missing file is an empty habit list.
func Load(path string) (*Data, error) {
	d := &Data{Version: 1, path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("could not parse %s: %w", path, err)
	}
	d.path = path
	if d.Version == 0 {
		d.Version = 1
	}
	for _, h := range d.Habits {
		h.normalize()
	}
	return d, nil
}

// Path is the file this data was loaded from.
func (d *Data) Path() string { return d.path }

// Save writes the data file atomically (temp file + rename).
func (d *Data) Save() error {
	dir := filepath.Dir(d.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(dir, ".habits-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), d.path)
}

// checkName cleans up whitespace in name and makes sure no habit other than
// self already uses it (case-insensitively).
func (d *Data) checkName(name string, self *Habit) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "", ErrEmpty
	}
	for _, h := range d.Habits {
		if h != self && strings.EqualFold(h.Name, name) {
			return "", fmt.Errorf("%w: %s", ErrExists, h.Name)
		}
	}
	return name, nil
}

// Add creates a new habit at the end of the list.
func (d *Data) Add(name string, today time.Time) (*Habit, error) {
	name, err := d.checkName(name, nil)
	if err != nil {
		return nil, err
	}
	h := &Habit{Name: name, Created: Key(Day(today)), Log: []string{}}
	d.Habits = append(d.Habits, h)
	return h, nil
}

// Rename changes a habit's name, keeping its history.
func (d *Data) Rename(h *Habit, name string) error {
	name, err := d.checkName(name, h)
	if err != nil {
		return err
	}
	h.Name = name
	return nil
}

// Index returns the habit's position in the list, or -1.
func (d *Data) Index(h *Habit) int {
	for i, x := range d.Habits {
		if x == h {
			return i
		}
	}
	return -1
}

// Move puts a habit at position to (0-based, clamped to the list) and
// returns its new position.
func (d *Data) Move(h *Habit, to int) int {
	from := d.Index(h)
	if from < 0 {
		return -1
	}
	to = max(0, min(to, len(d.Habits)-1))
	if from == to {
		return to
	}
	d.Habits = append(d.Habits[:from], d.Habits[from+1:]...)
	d.Habits = append(d.Habits[:to], append([]*Habit{h}, d.Habits[to:]...)...)
	return to
}

// Find looks a habit up by case-insensitive name, falling back to a unique
// prefix or substring match, so `habit done med` finds "Meditate".
func (d *Data) Find(query string) (*Habit, error) {
	q := strings.ToLower(strings.Join(strings.Fields(query), " "))
	if q == "" {
		return nil, ErrEmpty
	}
	for _, h := range d.Habits {
		if strings.ToLower(h.Name) == q {
			return h, nil
		}
	}
	for _, match := range []func(name string) bool{
		func(n string) bool { return strings.HasPrefix(n, q) },
		func(n string) bool { return strings.Contains(n, q) },
	} {
		var found []*Habit
		for _, h := range d.Habits {
			if match(strings.ToLower(h.Name)) {
				found = append(found, h)
			}
		}
		switch len(found) {
		case 0:
			continue
		case 1:
			return found[0], nil
		default:
			names := make([]string, len(found))
			for i, h := range found {
				names[i] = fmt.Sprintf("%q", h.Name)
			}
			return nil, fmt.Errorf("%q matches several habits: %s", query, strings.Join(names, ", "))
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNotFound, query)
}

// Remove deletes a habit and its history.
func (d *Data) Remove(target *Habit) {
	for i, h := range d.Habits {
		if h == target {
			d.Habits = append(d.Habits[:i], d.Habits[i+1:]...)
			return
		}
	}
}

func (h *Habit) normalize() {
	sort.Strings(h.Log)
	out := h.Log[:0]
	for i, k := range h.Log {
		if i == 0 || k != h.Log[i-1] {
			out = append(out, k)
		}
	}
	h.Log = out
	if h.Log == nil {
		h.Log = []string{}
	}
}

func (h *Habit) index(day time.Time) (int, bool) {
	k := Key(day)
	i := sort.SearchStrings(h.Log, k)
	return i, i < len(h.Log) && h.Log[i] == k
}

// Done reports whether the habit was completed on day.
func (h *Habit) Done(day time.Time) bool {
	_, ok := h.index(day)
	return ok
}

// Mark records day as completed. It returns false if it already was.
func (h *Habit) Mark(day time.Time) bool {
	i, ok := h.index(day)
	if ok {
		return false
	}
	h.Log = append(h.Log, "")
	copy(h.Log[i+1:], h.Log[i:])
	h.Log[i] = Key(day)
	return true
}

// Unmark removes day from the log. It returns false if it was not there.
func (h *Habit) Unmark(day time.Time) bool {
	i, ok := h.index(day)
	if !ok {
		return false
	}
	h.Log = append(h.Log[:i], h.Log[i+1:]...)
	return true
}

// Toggle flips day and returns the new state.
func (h *Habit) Toggle(day time.Time) bool {
	if h.Unmark(day) {
		return false
	}
	h.Mark(day)
	return true
}

// CreatedDay is the day the habit was added (falls back to its first log entry).
func (h *Habit) CreatedDay(loc *time.Location) time.Time {
	s := h.Created
	if len(h.Log) > 0 && (s == "" || h.Log[0] < s) {
		s = h.Log[0]
	}
	t, err := time.ParseInLocation(DateLayout, s, loc)
	if err != nil {
		return Day(time.Now().In(loc))
	}
	return Day(t)
}

// CurrentStreak counts consecutive completed days ending today. If today is
// not done yet, the streak ending yesterday still counts as alive.
func (h *Habit) CurrentStreak(today time.Time) int {
	day := Day(today)
	if !h.Done(day) {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for h.Done(day) {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

// BestStreak is the longest run of consecutive completed days ever.
func (h *Habit) BestStreak() int {
	best, run := 0, 0
	var prev time.Time
	for i, k := range h.Log {
		t, err := time.ParseInLocation(DateLayout, k, time.Local)
		if err != nil {
			continue
		}
		t = Day(t)
		if i > 0 && Key(prev.AddDate(0, 0, 1)) == k {
			run++
		} else {
			run = 1
		}
		best = max(best, run)
		prev = t
	}
	return best
}

// CountBetween counts completed days in [from, to], inclusive.
func (h *Habit) CountBetween(from, to time.Time) int {
	lo := sort.SearchStrings(h.Log, Key(from))
	hi := sort.SearchStrings(h.Log, Key(to.AddDate(0, 0, 1)))
	return hi - lo
}

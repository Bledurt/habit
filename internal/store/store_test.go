package store

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.ParseInLocation(DateLayout, s, time.Local)
	if err != nil {
		panic(err)
	}
	return Day(t)
}

func TestStreaks(t *testing.T) {
	h := &Habit{Name: "Read", Created: "2026-11-01"}
	for _, d := range []string{"2026-11-01", "2026-11-02", "2026-11-03", "2026-11-10", "2026-11-28", "2026-11-29", "2026-11-30"} {
		h.Mark(day(d))
	}

	if got := h.CurrentStreak(day("2026-11-30")); got != 3 {
		t.Errorf("streak on a done day = %d, want 3", got)
	}
	if got := h.CurrentStreak(day("2026-12-01")); got != 3 {
		t.Errorf("streak when today not done yet = %d, want 3 (still alive)", got)
	}
	if got := h.CurrentStreak(day("2026-12-02")); got != 0 {
		t.Errorf("streak after a missed day = %d, want 0", got)
	}
	if got := h.BestStreak(); got != 3 {
		t.Errorf("best = %d, want 3", got)
	}
	if got := h.CountBetween(day("2026-11-02"), day("2026-11-28")); got != 4 {
		t.Errorf("count = %d, want 4", got)
	}
}

func TestStreakAcrossMonthAndDST(t *testing.T) {
	h := &Habit{}
	// Spans the end of DST in Europe/US and a month boundary.
	for d := day("2026-10-20"); !d.After(day("2026-11-05")); d = d.AddDate(0, 0, 1) {
		h.Mark(d)
	}
	if got := h.BestStreak(); got != 17 {
		t.Errorf("best = %d, want 17", got)
	}
}

func TestToggleKeepsLogSorted(t *testing.T) {
	h := &Habit{}
	h.Mark(day("2026-11-03"))
	h.Mark(day("2026-11-01"))
	h.Mark(day("2026-11-02"))
	if h.Mark(day("2026-11-02")) {
		t.Error("marking twice should report no change")
	}
	want := []string{"2026-11-01", "2026-11-02", "2026-11-03"}
	for i := range want {
		if h.Log[i] != want[i] {
			t.Fatalf("log = %v, want %v", h.Log, want)
		}
	}
	if h.Toggle(day("2026-11-02")) || h.Done(day("2026-11-02")) {
		t.Error("toggle should unmark a done day")
	}
}

func TestFind(t *testing.T) {
	d := &Data{}
	today := day("2026-12-01")
	for _, n := range []string{"Meditate", "Read 20 min", "Run", "No sugar"} {
		if _, err := d.Add(n, today); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Add("  meditate ", today); err == nil {
		t.Error("duplicate (case-insensitive) should fail")
	}
	cases := map[string]string{"med": "Meditate", "RUN": "Run", "sugar": "No sugar", "read 20 min": "Read 20 min"}
	for q, want := range cases {
		h, err := d.Find(q)
		if err != nil || h.Name != want {
			t.Errorf("Find(%q) = %v, %v; want %s", q, h, err, want)
		}
	}
	if _, err := d.Find("r"); err == nil {
		t.Error(`"r" is ambiguous (Read, Run) and should fail`)
	}
	if _, err := d.Find("swim"); err == nil {
		t.Error("unknown habit should fail")
	}
}

func names(d *Data) []string {
	out := make([]string, len(d.Habits))
	for i, h := range d.Habits {
		out[i] = h.Name
	}
	return out
}

func TestRename(t *testing.T) {
	d := &Data{}
	today := day("2026-12-01")
	a, _ := d.Add("Reed", today)
	d.Add("Run", today)
	a.Mark(today)

	if err := d.Rename(a, "  Read   20 min "); err != nil || a.Name != "Read 20 min" || !a.Done(today) {
		t.Fatalf("rename = %v, name %q, history kept %v", err, a.Name, a.Done(today))
	}
	if err := d.Rename(a, "read 20 MIN"); err != nil {
		t.Errorf("changing only the case of its own name should work: %v", err)
	}
	if err := d.Rename(a, "run"); err == nil {
		t.Error("renaming onto another habit's name should fail")
	}
	if err := d.Rename(a, "   "); err == nil {
		t.Error("empty name should fail")
	}
}

func TestMove(t *testing.T) {
	d := &Data{}
	for _, n := range []string{"A", "B", "C", "D"} {
		d.Add(n, day("2026-12-01"))
	}
	c := d.Habits[2]
	if got := d.Move(c, 0); got != 0 || strings.Join(names(d), "") != "CABD" {
		t.Fatalf("move to top: pos %d, order %v", got, names(d))
	}
	if got := d.Move(c, 99); got != 3 || strings.Join(names(d), "") != "ABDC" {
		t.Fatalf("move past end should clamp: pos %d, order %v", got, names(d))
	}
	if got := d.Move(c, 2); got != 2 || strings.Join(names(d), "") != "ABCD" {
		t.Fatalf("move up one: pos %d, order %v", got, names(d))
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "habits.json")
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := d.Add("Read", day("2026-12-01"))
	h.Mark(day("2026-12-01"))
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	d2, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(d2.Habits) != 1 || !d2.Habits[0].Done(day("2026-12-01")) {
		t.Fatalf("round trip lost data: %+v", d2.Habits)
	}
}

func TestParseDay(t *testing.T) {
	today := day("2026-12-01")
	if got, _ := ParseDay("yesterday", today); Key(got) != "2026-11-30" {
		t.Errorf("yesterday = %s", Key(got))
	}
	if _, err := ParseDay("2026-12-02", today); err == nil {
		t.Error("future date should fail")
	}
	if _, err := ParseDay("12/01", today); err == nil {
		t.Error("bad format should fail")
	}
}

func TestArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "habits.json")
	d, _ := Load(path)
	today := day("2026-12-11")
	for _, n := range []string{"A", "B", "C", "D"} {
		d.Add(n, today)
	}
	b := d.Habits[1]
	b.Mark(today)

	if !d.Archive(b) || d.Archive(b) {
		t.Fatal("archive should report a change only the first time")
	}
	if got := strings.Join(names(d), ""); got != "ACDB" {
		t.Fatalf("archived habit should move behind active ones: %s", got)
	}
	if len(d.Active()) != 3 || len(d.Archived()) != 1 || !b.Done(today) {
		t.Fatal("archive should hide the habit but keep its history")
	}

	// New habits and moves stay ahead of archived ones.
	d.Add("E", today)
	d.Move(d.Habits[0], 99)
	if got := strings.Join(names(d), ""); got != "CDEAB" {
		t.Fatalf("add/move should stay in the active section: %s", got)
	}

	// Find skips archived habits and says where they went; FindAny sees them.
	if _, err := d.Find("b"); !errors.Is(err, ErrArchived) || !strings.Contains(err.Error(), "unarchive") {
		t.Errorf("Find on archived = %v", err)
	}
	if h, err := d.FindAny("b"); err != nil || h != b {
		t.Errorf("FindAny = %v, %v", h, err)
	}

	// Unarchive returns it to the end of the active list.
	if !d.Unarchive(b) || d.Unarchive(b) {
		t.Fatal("unarchive should report a change only the first time")
	}
	if got := strings.Join(names(d), ""); got != "CDEAB" || b.Archived {
		t.Fatalf("unarchive order: %s", got)
	}

	// The flag survives a save, and a hand-edited file is re-ordered.
	d.Archive(d.Habits[0])
	d.Habits = append([]*Habit{d.Habits[len(d.Habits)-1]}, d.Habits[:len(d.Habits)-1]...)
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	d2, _ := Load(path)
	if got := strings.Join(names(d2), ""); got != "DEABC" || !d2.Habits[4].Archived {
		t.Fatalf("reload should put archived last: %s", got)
	}
}

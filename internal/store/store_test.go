package store

import (
	"path/filepath"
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

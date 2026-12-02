package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/Bledurt/habit/internal/store"
)

func TestStatus(t *testing.T) {
	today := store.Day(time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local))
	d := &store.Data{}

	for _, f := range []string{"text", "icon", "short", "tmux"} {
		if got, _ := Status(d, today, f, false); got != "" {
			t.Errorf("%s with no habits = %q, want empty", f, got)
		}
	}

	for _, n := range []string{"Read", "Run", "Gym", "No sugar"} {
		d.Add(n, today)
	}
	d.Habits[0].Mark(today)
	d.Habits[2].Mark(today)

	cases := map[string]string{
		"short": "2/4",
		"icon":  "◑ 2/4",
		"tmux":  "#[fg=yellow]◑ 2/4#[default]",
		"json":  `{"date":"2026-12-02","done":2,"total":4,"remaining":["Run","No sugar"]}`,
	}
	for f, want := range cases {
		if got, err := Status(d, today, f, false); err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", f, got, err, want)
		}
	}
	if got, _ := Status(d, today, "text", false); !strings.Contains(got, "2/4") || !strings.Contains(got, "left: Run, No sugar") {
		t.Errorf("text = %q", got)
	}
	if _, err := Status(d, today, "xml", false); err == nil {
		t.Error("unknown format should fail")
	}

	d.Habits[1].Mark(today)
	d.Habits[3].Mark(today)
	if got, _ := Status(d, today, "tmux", false); got != "#[fg=green]● 4/4#[default]" {
		t.Errorf("all done tmux = %q", got)
	}
	if got, _ := Status(d, today, "icon", true); got != "" {
		t.Errorf("--hide-when-done should print nothing, got %q", got)
	}
}

func TestPie(t *testing.T) {
	want := map[[2]int]string{{0, 4}: "○", {1, 4}: "◔", {2, 4}: "◑", {3, 4}: "◕", {4, 4}: "●", {1, 10}: "◔", {9, 10}: "◕", {0, 0}: "○"}
	for in, w := range want {
		if got := pie(in[0], in[1]); got != w {
			t.Errorf("pie(%d,%d) = %s, want %s", in[0], in[1], got, w)
		}
	}
}

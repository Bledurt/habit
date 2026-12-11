package ui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Bledurt/habit/internal/store"
	"github.com/charmbracelet/lipgloss"
)

// StatusFormats lists the formats accepted by Status.
var StatusFormats = []string{"text", "icon", "short", "tmux", "json"}

// pie picks a progress glyph: ○ ◔ ◑ ◕ ●
func pie(done, total int) string {
	glyphs := []string{"○", "◔", "◑", "◕", "●"}
	switch {
	case total == 0 || done == 0:
		return glyphs[0]
	case done >= total:
		return glyphs[4]
	default:
		return glyphs[max(1, min(3, done*4/total))]
	}
}

// Status renders a one-line summary of today's progress, meant for shell
// prompts and status bars. It returns "" when there is nothing to show
// (no habits, or everything is done and hideWhenDone is set).
func Status(d *store.Data, today time.Time, format string, hideWhenDone bool) (string, error) {
	day := store.Day(today)
	habits := d.Active()
	total := len(habits)
	var left []string
	for _, h := range habits {
		if !h.Done(day) {
			left = append(left, h.Name)
		}
	}
	done := total - len(left)

	if format == "json" {
		if left == nil {
			left = []string{}
		}
		b, err := json.Marshal(struct {
			Date      string   `json:"date"`
			Done      int      `json:"done"`
			Total     int      `json:"total"`
			Remaining []string `json:"remaining"`
		}{store.Key(day), done, total, left})
		return string(b), err
	}

	if total == 0 || (hideWhenDone && done == total) {
		return "", nil
	}

	count := fmt.Sprintf("%d/%d", done, total)
	switch format {
	case "short":
		return count, nil
	case "icon":
		return progressStyle(done, total).Render(pie(done, total) + " " + count), nil
	case "tmux":
		color := "yellow"
		switch {
		case done == total:
			color = "green"
		case done == 0:
			color = "red"
		}
		return fmt.Sprintf("#[fg=%s]%s %s#[default]", color, pie(done, total), count), nil
	case "text", "":
		line := progressStyle(done, total).Render(pie(done, total)+" "+count) + Dim.Render(" done")
		if len(left) > 0 {
			line += Dim.Render(" · left: ") + Plain.Render(strings.Join(left, ", "))
		}
		return line, nil
	}
	return "", fmt.Errorf("unknown format %q (use %s)", format, strings.Join(StatusFormats, ", "))
}

func progressStyle(done, total int) lipgloss.Style {
	switch {
	case done == total:
		return Done
	case done == 0:
		return Err
	default:
		return Flame
	}
}

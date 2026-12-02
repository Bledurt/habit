# habit

A pretty little habit tracker for your terminal. Built with Go,
[Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

```
╭────────────────────────────────────────────╮
│                                            │
│  Habits  ·  Tue Dec 1                      │
│                                            │
│  ❯ ✓  Read 20 min   ■■■■■■■   🔥 3 days    │
│    ✓  Meditate      ■■■■■■■   🔥 41 days   │
│    ○  Run           ■■■■■■■      –         │
│    ○  No sugar      ■■■■■■■      –         │
│                                            │
│    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━  2/4 done  │
│                                            │
╰────────────────────────────────────────────╯
  space toggle  ·  ←/→ day  ·  a add  ·  ? more  ·  q quit
```

## Install

```bash
go install github.com/Bledurt/habit@latest
```

Or build from source:

```bash
go build -o habit . && mv habit /usr/local/bin/
```

## Usage

Run `habit` on its own to open the interactive dashboard:

| Key           | Action                                   |
| ------------- | ---------------------------------------- |
| `↑`/`↓` `j`/`k` | Move between habits                    |
| `space` `enter` | Toggle done for the shown day          |
| `←`/`→` `h`/`l` | Go back to earlier days to fill them in |
| `t`           | Jump back to today                       |
| `a`           | Add a habit                              |
| `r`           | Rename the selected habit                |
| `J`/`K` `shift+↓`/`shift+↑` | Move the selected habit down/up |
| `s`           | Calendar heatmap and streaks             |
| `d`           | Delete a habit (asks first)              |
| `?`           | Show all keys                            |
| `q` `esc`     | Quit                                     |

Or use one-shot commands, which are handy in scripts and shell aliases:

```bash
habit add "Read 20 min"
habit done read            # names match by prefix or substring
habit done meditate -y     # yesterday
habit done run -d 2026-11-28
habit undo read
habit list                 # today's checklist, no interaction
habit stats                # heatmap for every habit
habit stats med -w 26      # one habit, last 26 weeks
habit status               # one line: ◑ 2/4 done · left: Run, No sugar
habit rename reed "Read 20 min"   # history is kept
habit move run 1           # or --up, --down, --top, --bottom
habit rm run               # asks first; -f to skip
habit path                 # where the data lives
```

## In your prompt or tmux

`habit status` prints today's progress on one line. Choose a format with `-f`:

| Format  | Output                               |
| ------- | ------------------------------------ |
| `text`  | `◑ 2/4 done · left: Run, No sugar`   |
| `icon`  | `◑ 2/4`                              |
| `short` | `2/4`                                |
| `tmux`  | `#[fg=yellow]◑ 2/4#[default]`        |
| `json`  | `{"date":"2026-12-02","done":2,"total":4,"remaining":["Run","No sugar"]}` |

It prints nothing if you have no habits. Add `--hide-when-done` to also print
nothing once everything is done, so it only shows up while you still have
work left.

**zsh** (`~/.zshrc`):

```zsh
setopt PROMPT_SUBST
RPROMPT='$(habit status -f icon --hide-when-done)'
```

**bash** (`~/.bashrc`):

```bash
PS1='$(habit status -f icon --hide-when-done) '"$PS1"
```

**tmux** (`~/.tmux.conf`). The status bar refreshes every `status-interval` seconds:

```tmux
set -g status-right '#(habit status -f tmux --hide-when-done) %H:%M'
set -g status-interval 30
```

**Starship** (`~/.config/starship.toml`):

```toml
[custom.habits]
command = "habit status -f icon --hide-when-done"
when = "true"
format = "[$output]($style) "
```

A streak counts consecutive days. If you haven't done a habit yet today,
the streak through yesterday still counts, so it doesn't reset until a full day is missed.

## Data

Everything is stored in one readable JSON file:

- `$HABIT_FILE` if set, otherwise
- `$XDG_DATA_HOME/habits/habits.json`, otherwise
- `~/.local/share/habits/habits.json`

Override per command with `--file path/to/habits.json`. Writes are atomic,
so a crash can't leave a half-written file.

```json
{
  "version": 1,
  "habits": [
    { "name": "Meditate", "created": "2026-10-22", "log": ["2026-10-22", "2026-10-23"] }
  ]
}
```

Colors adapt to light and dark terminals and are disabled when `NO_COLOR`
is set or output is piped.

## Development

```bash
go test ./...
go vet ./...
```

```
main.go              entry point
internal/cli         cobra commands
internal/tui         interactive Bubble Tea dashboard
internal/ui          colors, styles and shared renderers
internal/store       JSON storage, streak math
```

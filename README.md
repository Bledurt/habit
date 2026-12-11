# habit

[![CI](https://github.com/Bledurt/habit/actions/workflows/ci.yml/badge.svg)](https://github.com/Bledurt/habit/actions/workflows/ci.yml)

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
| `A`           | Archive a habit (hide it, keep history)  |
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
habit archive run          # hide it but keep its history
habit list --archived      # see archived habits
habit unarchive run        # bring it back, streak intact
habit rm run               # delete for good; asks first, -f to skip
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

## Colors

Pick a built-in theme or set your own colors in `~/.config/habit/config.toml`
(`%APPDATA%\habit\config.toml` on Windows; `$XDG_CONFIG_HOME`, `$HABIT_CONFIG`
or `--config` also work).

```bash
habit config init      # create the file with every option explained
habit config themes    # preview the built-in themes
habit config           # show the active file, theme and colors
```

```toml
theme = "catppuccin"   # default, catppuccin, dracula, mono, nord

[colors]               # override any color on top of the theme
accent = "#ff79c6"
done   = { light = "#15803D", dark = "#4ADE80" }  # per terminal background
faint  = "238"                                     # ANSI 256-color number
```

| Key      | Used for                               |
| -------- | -------------------------------------- |
| `accent` | titles, borders, keys, cursor          |
| `done`   | checkmarks, filled cells, progress bar |
| `streak` | 🔥 streaks and warnings                |
| `error`  | errors, low completion rates           |
| `text`   | habit names                            |
| `muted`  | hints and secondary text               |
| `faint`  | empty cells, unfilled progress         |

Every setting is optional. If the file has a typo, like an unknown key or a bad
color, habit prints a warning and uses the default for that setting, so it
still starts. `NO_COLOR` still turns colors off.

## Data

Everything is stored in one readable JSON file:

- `$HABIT_FILE` if set, otherwise
- `$XDG_DATA_HOME/habits/habits.json`, otherwise
- `~/.local/share/habits/habits.json` on macOS and Linux,
  `%APPDATA%\habit\habits.json` on Windows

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
internal/ui          themes, styles and shared renderers
internal/config      TOML config loading
internal/paths       where files live on each OS
internal/store       JSON storage, streak math
```

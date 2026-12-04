# Advent of code

Puzzle inputs stay out of git, as the AoC rules ask.

## New day

```bash
./new          # today
./new 2026 5   # day 5 of 2026
```

This creates `YYYY/DD/` with the input and a `main.go` copied from `main.go.tmpl`. It never overwrites existing files.

## Session cookie

`./new` reads your AoC session cookie from `~/.config/aoc/session`. The cookie expires after about a month, so you'll probably have to do this every December.

1. Log in at <https://adventofcode.com>.
2. Open DevTools (`F12`), go to Application → Cookies in Chrome or Storage → Cookies in Firefox, and pick `https://adventofcode.com`.
3. Copy the value of the `session` cookie.
4. Run this and paste the value at the prompt:

```bash
mkdir -p ~/.config/aoc
read -rs AOC && printf %s "$AOC" > ~/.config/aoc/session && chmod 600 ~/.config/aoc/session
```

If `./new` fails with a 400 or 500 error, the cookie has expired and you need a fresh one.

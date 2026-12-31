# edl

A fast, composable Go CLI for working with **DaVinci Resolve marker EDLs**, built to convert timeline markers into clean **YouTube chapters** with optional interactive editing, validation warnings, and clipboard integration.

## Features

- **DaVinci Resolve Marker EDL Support** — Auto-detects `FCM:` headers and multi-line `|C:` / `|M:` / `|D:` marker comments (handles CRLF line endings and colons inside marker titles).
- **Clean `stdout` / `stderr` Separation** — Outputs plain YouTube timestamps to `stdout` so piping always works, while rendering color-coded diagnostics to `stderr` (respects `NO_COLOR` and non-TTY streams):
  - Green: clipboard copy success
  - Dark orange: FPS / YouTube chapter warnings with concrete fix suggestions
  - Red: parse, format, or clipboard errors
- **YouTube Chapter Validation** — Checks for `0:00` start, minimum 3 chapters, `>= 10s` spacing, duplicate titles, and `<= 100` character recommendations.
- **Interactive Picker (`--pick` / `-i`)** — Optional Bubble Tea TUI to toggle markers on/off and rename chapter titles before output.
- **Clipboard Support (`--copy`)** — Copies formatted chapters to the clipboard while still printing them to `stdout` (with fallback hints if no clipboard utility is available).
- **Drop-Frame & Custom FPS** — Defaults to `60` fps with `--fps` override and `--rebase` support to shift the first marker to `0:00`.

## Installation

### From Source (via `go install`)

```bash
git clone [https://github.com/NitinRamesh25/edl.git](https://github.com/NitinRamesh25/edl.git)
cd edl
make install

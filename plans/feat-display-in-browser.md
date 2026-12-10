# Plan: Display a Selected Note in a Browser

## Goal

Add a way to open the selected note(s) (rendered as HTML) in the user's
default web browser, e.g. `infols -f foo -browser` or
`infols -f foo 1:3 -browser`.

## UX Decisions

- New flag: `-browser` (bool). Renders the selected note(s) to a single
  temporary HTML file and opens it in the default browser via
  `exec.Command`.
- Scope: works with any selector — a single index, a slice, or no selector
  at all. All selected notes are rendered onto one page (no single-index
  requirement, unlike `-pin`/`-unpin`).
- Conflicts: `-browser` cannot be combined with `-yaml`, `-show-config-path`,
  `-pin`, or `-unpin` (extend `validateMutationFlags`).
- Browser opening: prefer platform commands — `open` on macOS, `xdg-open` on
  Linux, `rundll32 url.dll,FileProtocolHandler` on Windows. Fail with a clear
  error if no opener is found, but keep the temp file path printed so the user
  can open it manually.
- Temp file cleanup: keep the file so the browser can load it (print the
  path), and rely on a startup sweep for cleanup rather than deleting it
  immediately.
- Startup sweep: on program startup, scan `os.TempDir()` for files matching
  `infols-*.html` whose `ModTime()` (via `os.ReadDir`/`os.Stat`) is older
  than a threshold (e.g. 1 hour) and `os.Remove` them, so only stale files
  from earlier runs are deleted — never a file created moments ago. Sweep
  errors are non-fatal (log/ignore); the CLI continues normally.
- No `INFOLS_BROWSER` env var override for now; YAGNI, add later if needed.

## Changes

### 1. `internal/output` — HTML rendering (`internal/output/html.go`)

- Add `FormatHTML(w io.Writer, notes []notes.Note) error` that writes a
  small, self-contained HTML page for one or more notes:
  - `<title>` set to a summary (first note's `Name`, or `infols notes (N)`
    for multiple); minimal inline CSS (no external assets).
  - One section per note: header with `Name`, tags as pill/badge elements,
    `Description` as a subtitle/intro, and the `Note` body rendered inside
    `<pre>` (or markdown-lite: at least preserve newlines; HTML-escape all
    content to avoid injection issues).
- HTML-escape via `html/template` or `text/template` + `html.EscapeString`;
  prefer `html/template` from the standard library.

### 2. `cmd/infols` — flag, validation, and open logic (`cmd/infols/main.go`)

- Add `browser bool` to `config`; register `-browser` flag in `parseFlags`
  with a help string.
- Extend `validateMutationFlags` (or add a sibling validator) for mutual
  exclusion of `-browser` with `-yaml`, `-show-config-path`, `-pin`,
  `-unpin`.
- In `run`:
  - No selector requirement: render the selected slice (or all matches when
    no selector is given) onto one page.
  - Create temp HTML file (`infols-*.html` in `os.TempDir()`), call
    `output.FormatHTML`, close it, then open it.
- Add a helper `openBrowser(path string) error` (new small file
  `cmd/infols/browser.go` or keep in `main.go` per the single-file
  convention): pick command by `runtime.GOOS`, run with `exec.Command`,
  return wrapped error on failure; print the file path to `out` before/after
  opening.
- Add `sweepStaleHTMLFiles(dir string, olderThan time.Duration) error`:
  read `dir`, skip non-matching names, stat each, `os.Remove` files whose
  `ModTime()` is older than the threshold. Call it from `main` on startup
  (best-effort; failures ignored). Make `dir` a parameter so tests can use
  `t.TempDir()`.
- Testability: make the opener injectable (package-level var like
  `var openFunc = exec.Command`, or pass through `run` via a test seam) so
  tests can verify invocation without launching a real browser.

### 3. Usage text

- Update `printUsage` with a `-browser` example, e.g.
  `infols -f foo -browser   # open all matches on one page in your browser`.
- Update `docs/cli-design.md`: flag table row, description, and constraint
  rules (any selector allowed; mutually exclusive flags).

## Testing

- `internal/output`: table-driven tests for `FormatHTML` — escaping of
  `<`, `&`, tags list, empty description, multiline note body; golden-file or
  substring assertions.
- `cmd/infols`:
  - flag-combination validation errors (each conflict case),
  - happy path with a stubbed opener using `testdata/` fixtures and
    `t.TempDir()`: verify an HTML file is created and contains expected
    content, both for a single index and a slice selector,
  - table-driven tests for `sweepStaleHTMLFiles` in `t.TempDir()`: old
    `infols-*.html` files removed, fresh files kept, non-matching names
    untouched, missing dir tolerated.
- Run `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Resolved Decisions

1. Render a slice/all matches onto one page — `-browser` works with any
   selector (single index, slice, or none).
2. Clean up stale temp files with a startup sweep: scan `os.TempDir()` for
   `infols-*.html` older than a threshold (e.g. 1 hour) via `ModTime()` and
   `os.Remove` them; never touch files created moments ago.
3. No `INFOLS_BROWSER` env var override; add later if needed.
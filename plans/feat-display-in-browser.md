# Plan: Display a Selected Note in a Browser

## Goal

Add a way to open the selected note (rendered as HTML) in the user's default
web browser, e.g. `infols -f foo 0 -browser`.

## UX Decisions

- New flag: `-browser` (bool). Renders the selected note to a temporary HTML
  file and opens it in the default browser via `exec.Command`.
- Scope: single note only. `-browser` requires a single-index selector
  (like `-pin`/`-unpin`); slices and no selector are errors, or as an
  alternative, render all matched notes on one page (see Open Questions).
- Conflicts: `-browser` cannot be combined with `-yaml`, `-show-config-path`,
  `-pin`, or `-unpin` (extend `validateMutationFlags`).
- Browser opening: prefer platform commands — `open` on macOS, `xdg-open` on
  Linux, `rundll32 url.dll,FileProtocolHandler` on Windows. Fail with a clear
  error if no opener is found, but keep the temp file path printed so the user
  can open it manually.
- Temp file: `Th`; do not delete it
  automatically so the browser can load it (print the path; rely on OS temp
  cleanup, or optionally keep it simple and warn).

## Changes

### 1. `internal/output` — HTML rendering (`internal/output/html.go`)

- Add `FormatHTML(w io.Writer, n notes.Note) error` that writes a small,
  self-contained HTML page:
  - `<title>` set to note `Name`; minimal inline CSS (no external assets).
  - Header with `Name`, tags as pill/badge elements.
  - `Description` as a subtitle/intro.
  - `Note` body rendered inside `<pre>` (or markdown-lite: at least preserve
    newlines; HTML-escape all content to avoid injection issues).
- HTML-escape via `html/template` or `text/template` + `html.EscapeString`;
  prefer `html/template` from the standard library.

### 2. `cmd/infols` — flag, validation, and open logic (`cmd/infols/main.go`)

- Add `browser bool` to `config`; register `-browser` flag in `parseFlags`
  with a help string.
- Extend `validateMutationFlags` (or add a sibling validator) for mutual
  exclusion of `-browser` with `-yaml`, `-show-config-path`, `-pin`,
  `-unpin`.
- In `run`:
  - Error if `-browser` is set without a single-item selector
    (reuse the `-pin/-unpin requires...` pattern).
  - Create temp HTML file, call `output.FormatHTML`, close it, then open it.
- Add a helper `openBrowser(path string) error` (new small file
  `cmd/infols/browser.go` or keep in `main.go` per the single-file
  convention): pick command by `runtime.GOOS`, run with `exec.Command`,
  return wrapped error on failure; print the file path to `out` before/after
  opening.
- Testability: make the opener injectable (package-level var like
  `var openFunc = exec.Command`, or pass through `run` via a test seam) so
  tests can verify invocation without launching a real browser.

### 3. Usage text

- Update `printUsage` with a `-browser` example, e.g.
  `infols -f foo 0 -browser   # open the first match in your browser`.
- Update `docs/cli-design.md`: flag table row, description, and constraint
  rules (single index required; mutually exclusive flags).

## Testing

- `internal/output`: table-driven tests for `FormatHTML` — escaping of
  `<`, `&`, tags list, empty description, multiline note body; golden-file or
  substring assertions.
- `cmd/infols`:
  - flag-combination validation errors (each conflict case),
  - `-browser` without a selector errors,
  - happy path with a stubbed opener using `testdata/` fixtures and
    `t.TempDir()`: verify an HTML file is created and contains expected
    content.
- Run `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Open Questions (decide before implementing)

1. Single note only vs. render a slice/all matches onto one page? (Plan
   assumes single note, matching `-pin` semantics.)
2. Delete the temp file after opening, or leave it for the OS to clean up?
3. Add `INFOLS_BROWSER` env var to override the browser command (like
   `$BROWSER` convention), or YAGNI for now?
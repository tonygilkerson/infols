# Plan: Display a Selected Note in VS Code

## Goal

Add a way to open the selected note(s) (as markdown) in the user's VS Code
app, e.g. `infols -f foo -md` or `infols -f foo 1:3 -md`.

## UX Decisions

- New flag: `-md` (bool). Writes the selected note(s) verbatim (they are
  already markdown — no rendering or modification) to a temporary file and
  opens it in VS Code via `exec.Command("code", path)`.
- Scope: works with any selector — a single index, a slice, or no selector
  at all. All selected notes are written into one temp file (no
  single-index requirement, unlike `-pin`/`-unpin`).
- Conflicts: `-md` cannot be combined with `-yaml`, `-show-config-path`,
  `-pin`, or `-unpin` (extend `validateMutationFlags`).
- Temp file naming: predictable pattern `infols-<unique-id>.md` in
  `os.TempDir()` (unique id from `os.CreateTemp` prefix/suffix, e.g.
  prefix `infols-`, suffix `.md`). The predictable pattern lets the user
  associate `infols-*.md` with the markdown preview editor in VS Code.
- VS Code opening: run `code <path>` via `exec.Command`. Fail with a clear
  error if `code` is not on PATH, but keep the temp file path printed so the
  user can open it manually.
- Temp file cleanup: keep the file so VS Code can load it (print the path),
  and rely on a startup sweep for cleanup rather than deleting it
  immediately.
- Startup sweep: on program startup, scan `os.TempDir()` for files matching
  `infols-*.md` whose `ModTime()` (via `os.ReadDir`/`os.Stat`) is older
  than a threshold (e.g. 1 hour) and `os.Remove` them, so only stale files
  from earlier runs are deleted — never a file created moments ago. Sweep
  errors are non-fatal (log/ignore); the CLI continues normally.
- No `INFOLS_EDITOR` env var override for now; YAGNI, add later if needed.

## Changes

### 1. `cmd/infols` — flag, validation, and open logic (`cmd/infols/main.go`)

- Add `md bool` to `config`; register `-md` flag in `parseFlags` with a help
  string.
- Extend `validateMutationFlags` (or add a sibling validator) for mutual
  exclusion of `-md` with `-yaml`, `-show-config-path`, `-pin`, `-unpin`.
- In `run`:
  - No selector requirement: write the selected slice (or all matches when
    no selector is given) into one temp markdown file, one section per note
    (simple separator + name/tags headers written around the verbatim note
    text — the note body itself is unmodified).
  - Create the temp file via `os.CreateTemp(os.TempDir(), "infols-*.md")`
    so the name follows the predictable `infols-<unique-id>.md` pattern,
    write contents, close it, then open it in VS Code.
- Add a helper `openInVSCode(path string) error` (new small file
  `cmd/infols/vscode.go` or keep in `main.go` per the single-file
  convention): run `exec.Command("code", path)`, return wrapped error on
  failure; print the file path to `out` before/after opening.
- Add `sweepStaleMarkdownFiles(dir string, olderThan time.Duration) error`:
  read `dir`, skip non-matching names (`infols-*.md`), stat each,
  `os.Remove` files whose `ModTime()` is older than the threshold. Call it
  from `main` on startup (best-effort; failures ignored). Make `dir` a
  parameter so tests can use `t.TempDir()`.
- Testability: make the opener injectable (package-level var like
  `var execCommand = exec.Command`, or pass through `run` via a test seam)
  so tests can verify invocation without launching VS Code.

### 2. `-md` flag help text

- Make the `-md` flag's help text (surfaced via `infols -h`) include concise
  setup instructions so users know how to get the markdown preview by
  default. Suggested text:

  ```
  -md
      Open selected note(s) in VS Code. One-time setup: in VS Code open the
      Command Palette (Cmd+Shift+P), run "Preferences: Open User Settings
      (JSON)", and add:
        "workbench.editorAssociations": { "infols-*.md": "vscode.markdown.preview.editor" }
  ```

- Keep it brief in the usage output; the JSON snippet should be copy-paste
  friendly.

### 3. Usage text and docs

- Update `printUsage` with an `-md` example, e.g.
  `infols -f foo -md   # open all matches in VS Code (markdown preview)`.
- Update `docs/cli-design.md`: flag table row, description, and constraint
  rules (any selector allowed; mutually exclusive flags).

## Testing

- `cmd/infols`:
  - flag-combination validation errors (each conflict case),
  - happy path with a stubbed opener using `testdata/` fixtures and
    `t.TempDir()`: verify a markdown file named `infols-*.md` is created and
    contains the expected verbatim note content, both for a single index and
    a slice selector,
  - table-driven tests for `sweepStaleMarkdownFiles` in `t.TempDir()`: old
    `infols-*.md` files removed, fresh files kept, non-matching names
    untouched, missing dir tolerated.
- Run `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Resolved Decisions

1. Render a slice/all matches into one temp markdown file — `-md` works with
   any selector (single index, slice, or none).
2. Notes are already markdown: no HTML rendering, no content transformation;
   temp files use the predictable `infols-<unique-id>.md` pattern so users
   can bind `infols-*.md` to `vscode.markdown.preview.editor` in their VS
   Code workbench associations.
3. Clean up stale temp files with a startup sweep: scan `os.TempDir()` for
   `infols-*.md` older than a threshold (e.g. 1 hour) via `ModTime()` and
   `os.Remove` them; never touch files created moments ago.
4. No `INFOLS_EDITOR` env var override; add later if needed.
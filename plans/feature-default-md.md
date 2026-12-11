# Plan: Make VS Code Markdown the Default View (for Selected Notes)

## Goal

Flip the display default **only for selected notes**: when an index or slice
selector is given, the note detail(s) should open as markdown in VS Code by
default, and print to stdout only when `-stdout` is passed. Table listings
always go to stdout. `-md` is removed outright (no deprecation).

## Decisions (locked)

- **Flag name**: `-stdout`.
- **Table listings always display to stdout** — they never go to VS Code.
- **Bare `infols` with no filters**:
  - No index/slice → table list of all notes to stdout.
  - Index/slice specified → note detail(s) rendered as markdown and opened in
    VS Code by default (or to stdout if `-stdout` is present).
- **Sweep/clean logic**: unchanged, no work needed.
- **`-md`**: removed entirely — no deprecation shim, no stderr notice.

## UX Changes

### Before (current)

| Invocation | Behavior |
| :--- | :--- |
| `infols` / `infols -f foo` | Compact table to stdout |
| `infols -f foo 0` | Full note detail to stdout |
| `infols -f foo -md` | All matches to one temp `.md` file, opened in VS Code |
| `infols -f foo 1:3 -md` | Slice to temp `.md` file, opened in VS Code |

### After (proposed)

| Invocation | Behavior |
| :--- | :--- |
| `infols` | Compact table of all notes to stdout |
| `infols -f foo` | Compact table of matches to stdout |
| `infols -f foo 0` | Note detail to temp `.md` file, opened in VS Code |
| `infols -f foo 1:3` | Slice to temp `.md` file, opened in VS Code |
| `infols -f foo 0 -stdout` | Note detail to stdout (old default) |
| `infols -f foo 1:3 -stdout` | Slice details to stdout (old default) |

Key UX points:

- **VS Code becomes the primary surface for reading a specific note.** The
  common "show me note N" flow requires no flag; notes render in the markdown
  preview (given the one-time `workbench.editorAssociations` setup previously
  documented for `-md`).
- **Listings stay in the terminal.** With no selector, output is always the
  compact table to stdout — no VS Code round-trip for browsing.
- **`-stdout` restores terminal output for selected notes**: full detail for a
  single index, detail for each note in a slice. `-stdout` remains mutually
  exclusive with `-yaml`, `-show-config-path`, `-pin`, and `-unpin` (same
  constraints `-md` has today).
- **`code` missing from PATH**: unchanged behavior — clear error, but the temp
  file path is still printed so it can be opened manually. This now matters
  more since the failure path is the default for selector invocations.
- **Temp-file lifecycle unchanged**: `infols-<unique-id>.md` via
  `os.CreateTemp`, path printed to stdout, hourly startup sweep of stale
  `infols-*.md` files. Sweep logic requires no changes.

## CLI Changes

### 1. Flag surface (`cmd/infols/main.go`)

- Add `-stdout` bool flag to `config` (`stdout bool` or rename to `toStdout`).
- **Remove `-md`** entirely: flag definition, help text, and all references.
- Update `parseFlags` help text: the VS Code one-time setup instructions
  (`workbench.editorAssociations`) move from the `-md` flag to the top-level
  usage/`-h` output, since VS Code is now the default for note detail.
- Update validation: swap `-md` conflict checks for `-stdout` conflict checks
  (`-stdout` vs `-yaml`, `-show-config-path`, `-pin`, `-unpin`).

### 2. `run` dispatch logic

- Dispatch on the selector, not the flag:
  - **No selector** (including bare `infols`): always render the compact
    table to stdout, regardless of `-stdout` (which becomes a no-op for
    listings, or is simply accepted and ignored in that path).
  - **Selector present** (single index or slice), no `-stdout`, no
    mutation/config flags, no `-yaml`: render markdown to a temp file and
    `openInVSCode`.
  - **Selector present with `-stdout`**: use the existing table/detail code
    paths.
- Markdown rendering already handles single index and slice — reuse as-is, so
  the dispatch change is small. The "all matches to one temp file" mode that
  `-md` provided goes away with `-md`.

### 3. Usage text and docs

- `printUsage`: new examples, e.g.
  `infols -f foo 0` (open note detail in VS Code) and
  `infols -f foo 0 -stdout` (print note detail to terminal); move the one-time
  VS Code settings snippet here.
- `docs/cli-design.md`: update the flag table (add `-stdout`, remove `-md`),
  rename the "Markdown Display (`-md`)" section to reflect the new default,
  and update the "Invocation & Arguments" bullets describing default output.
- `README.md`: update any examples showing the table/detail default.

### 4. Tests (`cmd/infols/main_test.go`)

- Update existing `-md` tests: remove them, replace with default-behavior
  tests (selector present → VS Code path) plus `-stdout` tests asserting
  detail output is unchanged.
- Add/keep tests asserting listing behavior (bare `infols` and `-f foo` with
  no selector → table to stdout).
- Validation tests: `-stdout` conflict cases replace `-md` conflict cases.
- Test `run` with a stubbed `execCommand` (already supported) for default
  selector invocations; sweep tests are untouched.
- Run `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Implementation Change Plan (against current code)

Survey of `cmd/infols/main.go`, `internal/notes/`, and `internal/output/`:
all behavior changes are confined to `cmd/infols/`. `internal/notes/`
(`Select`, `Filter`, `LoadFile`, etc.) and `internal/output/`
(`FormatTable`, `FormatDetail`, `FormatYAML`) need **no changes** — the new
dispatch simply chooses among existing formatters and the existing
`openMarkdownInVSCode`/`markdownContents` helpers.

### `cmd/infols/main.go`

1. **`config` struct**: remove `md bool`; add `stdout bool` (with a comment
   matching the style of the other fields).

2. **`parseFlags`**:
   - Delete the `-md` `BoolVar` registration (including its multi-line
     description with the VS Code setup snippet).
   - Add `fs.BoolVar(&cfg.stdout, "stdout", false, "print note details to stdout instead of opening VS Code")`.
   - The one-time VS Code `workbench.editorAssociations` setup text moves from
     the removed flag description into `printUsage`.

3. **`validateMutationFlags`**: replace the four `cfg.md && ...` conflict
   checks (`-yaml`, `-show-config-path`, `-pin`, `-unpin`) with the same four
   checks on `cfg.stdout`. `-pin`/`-unpin` checks stay as-is. No selector
   validation is added for `-stdout` — it's a harmless no-op for listings.

4. **`run` dispatch** (the core change). Current order after filtering and
   `notes.Select`:
   ```
   if cfg.md                → openMarkdownInVSCode
   if pin/unpin             → pinNotes
   single → FormatDetail | asYAML → FormatYAML | default → FormatTable
   ```
   New order:
   ```
   if pin/unpin              → pinNotes        (mutations win, unchanged)
   if asYAML                 → FormatYAML      (moved ahead of VS Code path)
   if selector != "" && !cfg.stdout → openMarkdownInVSCode(selected)
   single → FormatDetail | default → FormatTable
   ```
   Key points:
   - `-yaml` must be checked **before** the VS Code branch so `-yaml` with a
     selector still prints YAML to stdout (today `-md` would already have
     intercepted it, but `-md` is removed).
   - The VS Code branch is gated on `selector != ""`, so bare `infols` and
     filter-only invocations always fall through to `FormatTable` on stdout
     — even when `-stdout` is passed (it's simply ignored there; `Select`
     already returns all matches with `single=false` for an empty selector).
   - Single-index vs. slice within the VS Code branch needs no split:
     `openMarkdownInVSCode` + `markdownContents` already handle one note and
     slices via the same `selected` slice. `markdownContents`,
     `openMarkdownInVSCode`, `openInVSCode`, and `execCommand` are all reused
     verbatim.
   - The existing `(pin||unpin) && selector == ""` guard stays where it is.

5. **`printUsage`**: remove the "Open selected note(s) as markdown in VS Code
   (`-md`)" example block; add examples like `infols -f foo 0` (opens in VS
   Code) and `infols -f foo 0 -stdout` (prints detail); add the one-time VS
   Code settings JSON snippet near those examples.

6. **Unchanged**: `sweepStaleMarkdownFiles`, `mdFileMaxAge`, the startup sweep
   call in `main`, `parseSelector`, `noMatchesError`, `pinNotes`.

### `cmd/infols/main_test.go`

1. **`TestRunMarkdown`** (lines ~620–704): rename to reflect default behavior
   and drop `md: true` from configs —
   - *Delete* the "`-md` with no selector writes all matches" subtest (that
     case is now the table, covered elsewhere).
   - Keep the single-index and slice subtests, now exercising the default
     (no flags) VS Code path via the existing `execCommand` stub seam
     (already set up in that test).
   - Add a "`-stdout` with selector prints detail to stdout, no VS Code" test
     and a "no selector goes to the table even with default flags" assertion.

2. **`TestRunIntegration`**: the "index selector prints full details of
   selected match" subtest (~line 93) must set `stdout: true` (or stub
   `execCommand`) since a bare index selector now opens VS Code.

3. **`TestParseFlags`**: flip every `-md` case to `-stdout` (accepted flag,
   sets `stdout`), and add a case asserting `-md` is no longer a known flag
   (parse error) if the existing table-driven style makes that easy.

4. **`TestRunErrors`**: replace the `-md` conflict validation cases with
   `-stdout` vs `-yaml` / `-show-config-path` / `-pin` / `-unpin` cases.

5. **`TestMarkdownContents`**: untouched — helper behavior is unchanged.

6. Sweep tests untouched.

### Docs

- `docs/cli-design.md` and `README.md`: update per the "Usage text and docs"
  section above (flag table, remove `-md` section/mentions, add `-stdout`,
  move the VS Code setup snippet).

### Verification

- `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Out of Scope

- No changes to the temp-file sweep/clean logic (explicitly confirmed as fine).
- No editor abstraction / `INFOLS_EDITOR` override (still deferred, as in
  `feat-display-in-vscode.md`).
- No changes to matching, selection, mutation (`-pin`/`-unpin`), `-yaml`, or
  `-show-config-path` behavior.
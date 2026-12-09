# Adding Note "Pinning" to the infols CLI

## Feature Summary

Pinning a note means adding the `pin` tag to it (and unpinning means removing that tag). Since pinning is just a tag, **listing** pinned notes already works today with `infols -tag pin` and needs no new UI. The only new capability is the **mutation** (add/remove the tag). I recommend adding a `-pin` / `-unpin` flag that operates on a single-item selector, with a couple of guardrails described below.

## Approach

Add two flags:

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `-pin` | bool | `false` | Add the `pin` tag to the selected note(s) and exit without displaying the table |
| `-unpin` | bool | `false` | Remove the `pin` tag from the selected note(s) and exit without displaying the table |

Usage follows the existing selector rules exactly:

- `infols -f foo 1 -pin` — pin the 1st matching note.
- `infols -f foo 1:3 -unpin` — unpin notes at indices 1–3 of the filtered set.
- Pinning an already-pinned note (or unpinning an unpinned note) is a no-op that reports success (idempotent).
- After the mutation, print the `Name` (and resolved file path in verbose contexts) of each note that was changed, so the user gets confirmation.

## Rationale

### Why keep a flag rather than introduce subcommands (`infols pin <name>`)

- The current design is a single-command, flag-based CLI with no subcommand structure. Introducing `pin`/`unpin` subcommands would require deciding how subcommands interact with the existing flag/positional grammar (e.g., `infols pin -f foo 1` — does `-f` filter the pin target or something else?). That's a much larger UX change than the feature warrants.
- Reusing the existing selector semantics (single 1-based index, Go-style slices) means pinning composes naturally with all the filtering the tool already has: filter to find the note, append the index, append `-pin`. No new mental model.
- `-path` already acts as a "mode switch" that changes what the command does; `-pin`/`-unpin` fits that pattern.

### Concerns with the index-based proposal, and how the design addresses them

1. **Filters make the index transient.** `infols -f foo 1 -pin` pins whatever happens to be first among matches at that moment; if the note set changes, the same command pins a different note. This is the same tradeoff the detail view already has (`infols -f foo 1`), so users accept it for display; it's acceptable for mutation provided confirmation output shows exactly what was pinned.
2. **Filtering is optional but should be encouraged, not required.** Requiring `-f`/`-tag` etc. with `-pin` would be inconsistent (why not with `3` alone?). Instead, the mitigation is the confirmation message plus idempotency, not a hard constraint.
3. **Accidental mutation** `-pin` never combines with read-output flags:
   - `-pin`/`-unpin` is mutually exclusive with `-yaml` and with each other (error if combined).
   - `-pin` combined with `-path` is an error.
   - The command writes the file in place; on YAML parse/write failure, error to `stderr` and exit non-zero with the file path (consistent with existing error rules). Write atomically (temp file + rename) to avoid corrupting the notes file.

### Listing pinned notes

No new flag is needed: `infols -tag pin` (or `infols -tag pin -yaml`) already lists pinned notes. If pinned notes deserve prominence, a small optional follow-up would be to sort pinned notes first in default table output — but that is a display preference, not part of the pinning feature, and is deliberately left out of this change.

## What is explicitly *not* recommended

- **Pinning by name** (`infols -pin foo`): names are not guaranteed unique, and it would introduce a second selection grammar alongside the existing index/slice selectors.
- **A dedicated `-pinned` listing flag**: redundant with `-tag pin`, and "pin" being just a tag is a core property of this design.
- **Interactive selection (picker UI)**: heavy UX addition inconsistent with the current scriptable, flag-driven CLI.

## Net UX change

The invocation grammar is unchanged (`infols [flags] [slice|index]`). The user-facing addition is exactly two boolean flags, their mutual-exclusion rules, and a short confirmation line printed after a successful mutation.

## Implementation Plan

### Overview

Add `-pin` / `-unpin` boolean flags that mutate the notes file by adding or removing the `pin` tag on the selected note(s), then write the file back atomically. Read-path behavior is unchanged.

### 1. `internal/notes/notes.go` — persistence

- Add `SaveFile(path string, notes []Note) error`:
  - Marshal with `yaml.Marshal` (wrap errors with `fmt.Errorf("writing %q: %w", ...)`).
  - Write atomically: create a temp file in the same directory as `path` (`os.CreateTemp(dir, ".infols-*.tmp")`), write, `Close`, preserve original file mode via `os.Chmod`, then `os.rename`/`os.Rename` over `path`; clean up the temp file on any error.

### 2. `internal/notes/tag.go` (new small file, or append to `filter.go`/`notes.go`) — tag mutation

- Add `AddTag(note *Note, tag string) bool` and `RemoveTag(note *Note, tag string) bool` (case-insensitive match on existing tags, exact-tag removal for `pin`):
  - `AddTag` appends the tag if not already present; returns whether the note changed.
  - `RemoveTag` removes the tag; returns whether the note changed.
- This supports idempotency: no-op when the tag is already in the desired state.

### 3. `cmd/infols/main.go` — flags and mutation flow

- Extend `config` with `pin bool` and `unpin bool`; register `-pin` and `-unpin` with `fs.BoolVar`.
- In `parseFlags` (or a new validation step in `run`), enforce mutual exclusions with clear errors:
  - `-pin` with `-unpin` → error.
  - `-pin` or `-unpin` with `-yaml` → error.
  - `-pin` or `-unpin` with `-path` → error.
- In `run`, after loading and filtering but branching before the output formatters, add a mutation branch when `cfg.pin || cfg.unpin`:
  - Require a selector: if `selector == ""`, error ("pin/unpin requires an index or slice argument") — mutation must always target explicit note(s), never the whole filtered set implicitly.
  - Apply `notes.Select` as usual (reuses all index/slice validation and range errors).
  - For each selected note: call `AddTag`/`RemoveTag`, collect the names of notes that actually changed.
  - If any note changed, call `notes.SaveFile(path, all)`. **Important:** mutate the full `all` slice (not copies) so the save persists; `Select` currently returns note values, so either mutate through indices into `all` or re-locate each selected note in `all` by identity/position.
  - Print confirmation lines to `out`: one `Pinned <Name>` / `Unpinned <Name>` per changed note; for no-op selections, a line like `No change: <Name> already pinned` (or already unpinned).
  - Return early — never fall through to the table/detail/YAML formatters.
- Update `printUsage`: document `-pin`/`-unpin` in the flag list (automatic via `PrintDefaults`) plus an Examples section:
  - `infols -f foo 1 -pin`
  - `infols -f foo 1:3 -unpin`
  - `infols -tag pin` to list pinned notes.

### 4. Tests

- `internal/notes/notes_test.go` (or new `save_test.go`): `SaveFile` round-trip (save then load equals original), atomic-write behavior (original file untouched on marshal failure is hard to trigger; at minimum verify file contents and that no temp files remain), error wrapping.
- Tag mutation tests: add existing tag → no change; add new tag → changed; remove existing → changed; remove absent → no change; table-driven.
- `cmd/infols/main_test.go`:
  - Flag-combination errors (`-pin -unpin`, `-pin -yaml`, `-pin -path`) exit non-zero with a clear message.
  - `-pin` with no selector errors.
  - Happy paths using `t.TempDir()` fixture files: pin by index, unpin by slice, idempotent re-pin (no file change), verify saved YAML content and confirmation output.
  - Never touch real `infols.yaml`; use `testdata/` fixtures for load-only cases and temp files for write cases.

### 5. Docs

- Update `docs/cli-design.md`: add `-pin`/`-unpin` to the flag table, document mutual exclusions, the selector requirement, idempotency, atomic write behavior, and confirmation output.

### 6. Verification

- Run `gofmt -l .`, `go vet ./...`, and `go test ./...`; fix any issues before finishing.

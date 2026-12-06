# Milestone 2 Prompts

Give Pi each prompt one at a time. Run `/new` before each prompt to start a fresh session.

## Prompt 1 (Step 1)

Read the following:

- `plans/milestone2.md`
- `docs/overview.md`
- `docs/models/note.md`
- `docs/cli-design.md`

Implement only **Step 1** from `plans/milestone2.md`  in `internal/notes`.

## Prompt 2 (Step 2)

Read the following:

- `internal/notes/notes_test.go`

Add a small test helper function `makeNote(name, desc, body string, tags ...string) Note` in `internal/notes/notes_test.go` and update the filter tests to use it instead of repeating inline `Note{...}` struct literals. Keep all existing test behavior and assertions intact, and run `go test ./internal/notes` to verify everything passes.

## Prompt 3 (Step 3)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement Step 3 in `internal/notes/notes.go` (do not create new files):

- Add `Select(notes []Note, selector string) ([]Note, bool, error)` returning the selected slice of notes, a `bool` indicating whether a single note was selected (`true` for an index selector, `false` otherwise), and an `error`.
- Do not introduce wrapper structs like `SelectResult`; return basic Go types only.
- When `selector == ""`, return `notes, false, nil`.
- Support 0-based single-item integer index selection (`"0"`, `"3"`), returning `[]Note{notes[index]}, true, nil`, or an error if negative, non-numeric, or `>= len(notes)`.
- Support 0-based Go slice expressions (`start:end`, `:end`, `start:`), returning `notes[start:end], false, nil`.
- Return clear errors for malformed slice syntax (such as `"1:2:3"`, non-integer bounds, negative bounds, or `start > end`) and out-of-range bounds (`start > len(notes)` or `end > len(notes)`). Do not clamp out-of-range slice indices.

**STOP** when you are done with **Step 3**.

## Prompt 4 (Step 4)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement **Step 4** in `internal/notes/notes_test.go`.

**STOP** when you are done with **Step 4**.

## Prompt 5 (Step 5)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement **Step 5** in `internal/output/output.go`.

**STOP** when you are done with **Step 5**.

## Prompt 6 (Step 6)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement **Step 6** in `internal/output/output.go`.

**STOP** when you are done with **Step 6**.

## Prompt 7 (Step 7)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement **Step 7** in `internal/output/output.go`.

**STOP** when you are done with **Step 7**.

## Prompt 8 (Step 8)

Read the following:

- `docs/cli-design.md`
- `plans/milestone2.md`
- `internal/notes/notes.go`

Implement **Step 8** in `internal/output/output.go`.

**STOP** when you are done with **Step 8**.


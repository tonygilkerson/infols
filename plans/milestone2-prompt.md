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

- `plans/milestone2.md`
- `docs/overview.md`
- `docs/models/note.md`
- `docs/cli-design.md`

Implement only **Step 3** from `plans/milestone2.md`. **STOP** when you are done with **Step 3**.

# Plan: 0-Based Indexing Everywhere

## Goal

Make index selection and display uniformly 0-based:

- Single-item selector `n` selects `matches[n]` (0-based), instead of the current 1-based "nth match".
- Slice selectors are unchanged (already 0-based Go semantics).
- The table `IDX` column displays `0..N-1` instead of `1..N`.

Result: `infols 1` selects the row shown as IDX 1 (the second note), and the displayed IDX always equals the number you type.

## 1. `internal/notes/select.go` — selector parsing

- In `Select`, for the single-item (non-slice) branch:
  - Change the validation from `idx < 1` to `idx < 0` and the error message from "index must be a positive integer or slice like start:end" to "index must be a non-negative integer or slice like start:end".
  - Change the range check from `idx > len(notes)` to `idx >= len(notes)`; update the message to e.g. `index %d out of range: %d note(s) matched (0-based)`.
  - Return `notes[idx]` instead of `notes[idx-1]`.
- Slice parsing (`parseSliceBounds`, `parseIndex`) is untouched.
- Update the `Select` doc comment to state that both single-item and slice selectors are 0-based.

## 2. `internal/output/output.go` — IDX column

- In `FormatTable`, print `i` instead of `i+1`.
- Update the `FormatTable` doc comment: the IDX column is 0-based and selection uses 0-based indices everywhere (remove the stale claim that it is a "purely visual" 1..N number).

## 3. `cmd/infols/main.go` — usage text

- Update `printUsage` examples to be unambiguous about 0-based indexing, e.g.:
  - `infols -f foo 0` — full details of the first matched note.
  - Keep existing `-pin`/`-unpin`/`-path` examples, adjusting any that referenced indices (e.g. `infols -f foo 0 -pin`).
- Add a short line documenting that both single-index and slice selectors are 0-based.

## 4. `docs/cli-design.md` — documentation

- Update the invocation-grammar and selector sections: single-item selector is 0-based (`0` = first note); note that slice syntax semantics are unchanged.
- Update any examples that assume 1-based indexing.
- Document that the table `IDX` column is 0-based and matches selector indices exactly.

## 5. Tests

- `internal/notes/select_test.go`:
  - Rewrite single-item cases for 0-based semantics: `"0"` selects the first note (was an error), `"1"` selects the second, out-of-range case moves to `len(notes)` (e.g. `"3"` with 3 notes errors, `"2"` is valid).
  - Keep `"abc"`, `"1.5"`, `"-1"` as invalid.
  - Slice tests unchanged.
- `internal/output/output_test.go`:
  - Expect IDX header rows starting at `0` and verify row numbers (`0..N-1`).
- `cmd/infols/main_test.go`:
  - Update integration tests whose index expectations shift by one (e.g. the "index selector prints full details" test that used `"3"` for Delta becomes `"2"` with `-f foo` — Alpha 0, Bravo 1, Delta 2).
  - Update `TestParseSelector` cases (`"0"` now valid; add coverage for the new out-of-range boundary).
  - Update `TestRunPinning` selectors as needed (e.g. pin-first-note becomes `"0"`; keep slice cases unchanged).
  - Verify `-pin` output confirmation still names the expected notes.

## 6. Verification

- Run `gofmt -l .`, `go vet ./...`, and `go test ./...`; fix any issues before finishing.

## Out of scope

- No changes to filtering, YAML output, `-path`, flag grammar, or persistence.
- No migration concern: there are no stored/persisted indices anywhere; indices are transient per-invocation.
# Plan: `infols pinned` subcommand

Add a `pinned` subcommand that lists notes carrying the `pin` tag, as a faster
alternative to `infols -tag pin`. The existing `-pin`/`-unpin` mutation flags
are unchanged.

## Behavior

- `pinned` is recognized only as the first argument (`os.Args[1] == "pinned"`).
- It is pure syntactic sugar for `infols -tag pin`: the implementation strips
  `pinned` from the argument list and prepends `-tag pin` to the remaining
  args, then parses everything as usual. This means `pinned` composes with all
  existing flags and selectors exactly like `-tag pin` does:
  - `infols pinned` — table of pinned notes (same as `infols -tag pin`).
  - `infols pinned 0` / `infols pinned 1:3` — open selected pinned note(s) in
    VS Code; `-stdout` prints details instead.
  - `infols pinned -f dns` — pinned notes also matching "dns" (AND semantics).
  - `infols pinned -yaml` — pinned notes as YAML.
  - `infols pinned -file other.yaml` — file flag still applies.
  - `infols pinned -unpin 0` — unpin the first pinned note (allowed, matching
    what `infols -tag pin -unpin 0` already does; existing mutual-exclusion
    validation applies unchanged).
- The user may also pass their own `-tag` flags; filter values AND together
  with `pin`, same as any repeated `-tag` value.
- Empty result: reuse the existing `noMatchesError` path so behavior matches
  `infols -tag pin` exactly.

## Implementation (`cmd/infols/main.go`)

1. In `main()`, before parsing: if `len(os.Args) > 1 && os.Args[1] == "pinned"`,
   rebuild the args as `[]string{"-tag", "pin"}` followed by `os.Args[2:]`
   (dropping the literal `pinned`) and pass the result to `parseFlags`.
   Everything downstream (`run`, selector parsing, validation, mutation
   handling) is untouched.
2. Extract this into a tiny helper (e.g. `expandPinnedSubcommand(args []string) []string`)
   so it can be unit-tested directly; keep `main()` thin.
3. Update `printUsage`:
   - Add a short note/section that `infols pinned` is equivalent to
     `infols -tag pin` and composes with all flags and selectors.
   - Update the "List pinned notes" example from `infols -tag pin` to
     `infols pinned` (mentioning the `-tag pin` equivalent).
4. No changes to `internal/notes` or `internal/output`.

## Tests (`cmd/infols/main_test.go`)

- Unit tests for `expandPinnedSubcommand` (table-driven):
  - `["pinned"]` → `["-tag", "pin"]`.
  - `["pinned", "0"]` → `["-tag", "pin", "0"]`.
  - `["pinned", "-f", "dns"]` → `["-tag", "pin", "-f", "dns"]`.
  - `["pinned", "-tag", "dns"]` → `["-tag", "pin", "-tag", "dns"]`.
  - `["pin"]`, `["pins"]`, `["-tag", "pin"]`, `["-f", "foo", "pinned"]` →
    unchanged (subcommand only recognized as the exact first arg).
- End-to-end tests via `parseFlags(expand(...))` + `run` with `t.TempDir()`
  fixtures (mirroring existing test style):
  - `pinned` lists exactly the notes tagged `pin` (assert table output equals
    `infols -tag pin` output).
  - `pinned 0 -stdout` prints full details of the first pinned note.
  - `pinned -f nomatch` produces the "no notes match" error.
- Existing tests must keep passing unchanged.

## Docs (`docs/cli-design.md`)

- Invocation section: document `infols pinned` — sugar for `infols -tag pin`,
  recognized only as the first argument, composing with all existing flags and
  selectors (`pinned 0`, `pinned -stdout 0`, `pinned -f dns`, `pinned -yaml`).
- Mutation Flags section: update the "Listing pinned notes" line to mention
  `infols pinned` (keeping `infols -tag pin` as the equivalent).

## Verification

- `gofmt -l .`, `go vet ./...`, `go test ./...` all clean.
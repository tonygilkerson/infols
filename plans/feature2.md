# Plan: Repeatable, AND-combined filter flags (`-f`, `-name`, `-note`, `-tag`)

## Goal

Allow filter flags to be specified more than once, with all values ANDed
together. Today the standard-library `flag` package overwrites the value on
repeat, so `infols -name foo -name bar` is equivalent to `infols -name bar`.
The desired behavior:

- `infols -f foo -f bar` → notes whose matched fields contain **both** "foo"
  and "bar".
- `infols -f foo -name bar -tag x -note y` → note must satisfy all four
  filter kinds, and within each kind every value must match (AND).

Existing documented behavior ("when multiple filter flags are given, a note
must satisfy all active filters") already matches the cross-flag AND
semantics, so only the within-flag repeatability changes.

## Current State

- `cmd/infols/main.go`
  - `config` holds single `string` fields: `query`, `name`, `tag`, `note`.
  - `parseFlags` registers each with `fs.StringVar`, so repeats overwrite.
  - `run` builds `notes.FilterOptions` from those single strings.
  - `noMatchesError` checks the four strings for emptiness.
- `internal/notes/filter.go`
  - `FilterOptions` has four `string` fields.
  - `matchesFilters` does one case-insensitive `strings.Contains` check per
    active field (OR across fields within `-f`, AND across filter kinds).

## Design

### 1. Repeatable flag values in `cmd/infols/main.go`

Introduce a small `repeatableFlag` type implementing `flag.Value`:

```go
// repeatableFlag accumulates repeated string flag occurrences.
type repeatableFlag []string

func (r *repeatableFlag) String() string { return strings.Join(*r, ",") }
func (r *repeatableFlag) Set(v string) error { *r = append(*r, v); return nil }
```

- Change `config` fields `query`, `name`, `tag`, `note` from `string` to
  `repeatableFlag` (or `[]string`).
- In `parseFlags`, register with `fs.Var(&cfg.query, "f", ...)` etc. instead
  of `fs.StringVar`. `fs.Var` is still standard-library `flag` parsing, per
  project conventions.
- Update `noMatchesError` to use a length check, e.g.
  `len(cfg.query) == 0 && len(cfg.name) == 0 && len(cfg.tag) == 0 && len(cfg.note) == 0`.
- Update `printUsage` examples to mention repeatability, e.g.:
  `infols -f foo -f bar  # notes containing both foo and bar`.

### 2. Slice-based filter options in `internal/notes/filter.go`

- Change `FilterOptions` fields to slices:

```go
type FilterOptions struct {
	Query []string // -f: search across all fields
	Name  []string // -name: filter by name
	Tag   []string // -tag: filter by tag
	Note  []string // -note: filter by note content
}
```

- Update `matchesFilters` semantics (per note):
  - For each field kind with a non-empty slice, **every** entry in that slice
    must match (AND within the flag). Empty entries should be skipped or the
    whole empty entry treated as a non-match — decide: skip empty strings so
    `-name "" -name foo` behaves like `-name foo` (document this).
  - `-f` (Query): each query value still matches if it appears in any of
    Name/Description/Note/Tags (OR across fields within one value), but every
    query value must match (AND across `-f` occurrences).
  - `-name`, `-tag`, `-note`: every value must match against its respective
    field (case-insensitive substring; tags via `tagsContain`).
  - Keep all filtering ANDed across kinds, as today.
- No changes to `tagsContain` or `Filter` signature beyond the struct.

### 3. Wire-up in `cmd/infols/main.go` (`run`)

- Pass the slices straight through:

```go
matches := notes.Filter(all, notes.FilterOptions{
	Query: cfg.query,
	Name:  cfg.name,
	Tag:   cfg.tag,
	Note:  cfg.note,
})
```

(`repeatableFlag` is a `[]string` underneath; convert explicitly if needed,
e.g. `[]string(cfg.query)`.)

### 4. Tests

`cmd/infols/main_test.go`:
- Update any existing tests that construct `config` with string literals to
  use the new types (compile fixes).
- Add cases:
  - `parseFlags` with `-name foo -name bar` yields both values on `cfg.name`.
  - Repeated `-f`, `-tag`, `-note` accumulate in order.
  - End-to-end `run`/`Filter` test: a note matching only one of two repeated
    `-f` values is excluded; a note matching both is included.

`internal/notes/filter_test.go`:
- Update `FilterOptions` literals to slice form.
- Add table-driven cases:
  - Repeated `Query` values ANDed (`Query: []string{"foo", "bar"}`).
  - Repeated `Name`/`Tag`/`Note` values ANDed.
  - Mixed: one `-f` plus repeated `-name` values.
  - Empty string among repeated values is ignored.
  - Repeated `-f` values where each matches a different field of the same
    note (e.g. one in Name, one in Tags) → note matches.

### 5. Docs

- `docs/cli-design.md`: update the flags table description for `-f`, `-name`,
  `-tag`, `-note` to note they may be repeated and values AND together; update
  the "Matching & Selection Rules" bullet accordingly (e.g. "A flag may be
  repeated; a note must match every occurrence of every given flag.").
- Skim `docs/overview.md` and other docs for filter examples and update if
  any describe last-one-wins behavior (none expected).

### 6. Verification

- `gofmt -l .`
- `go vet ./...`
- `go test ./...`

## Out of Scope

- No OR semantics, negation, or regex support.
- No changes to selector (`start:end` / index) behavior or output formatting.
- `-file` and `-yaml` remain single-value flags.

## Estimated Touched Files

- `cmd/infols/main.go`
- `cmd/infols/main_test.go`
- `internal/notes/filter.go`
- `internal/notes/filter_test.go`
- `docs/cli-design.md`
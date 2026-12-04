## Milestone Plan for `infols`

Each task below is scoped to a single package, file, or behavior so `Qwen3.5-35B-A3B-MTP-GGUF:UD-Q3_K_XL` can implement and verify it cleanly on a 24GB Mac without blowing context limits.

### Milestone 1: Core Model, YAML Loading & Path Resolution

Get `infols` reading and validating `infols.yaml` through a clean package boundary with unit tests.

1. Initialize the Go module (`infols`), add `go.yaml.in/yaml/v4`, and set up `cmd/infols`, `internal/notes`, `internal/output`, and `testdata/`.
2. Define the `Note` struct in `internal/notes` with `Name`, `Tags` (`[]string`), `Description`, and `Note`, matching `yaml` and `json` tags from `docs/models/note.md`.
3. Create sample valid and malformed YAML fixtures in `testdata/` (including optional/empty `Tags` and `Description`, multi-line `Note` blocks, and invalid YAML).
4. Implement `LoadFile(path string) ([]Note, error)` in `internal/notes` using `go.yaml.in/yaml/v4`, wrapping read and parse errors with file context.
5. Implement file path resolution in `internal/notes` following `-file` flag -> `INFOLS_FILE` env var -> `./infols.yaml` (with `~/.config/infols/infols.yaml` fallback if `./infols.yaml` is absent).
6. Add table-driven unit tests in `internal/notes` covering valid fixtures, missing/empty fields, invalid YAML, and file path resolution precedence using `t.TempDir()`.

### Milestone 2: Filtering, Selection & Output Formatting

Add case-insensitive substring filtering, 1-based result selection, and terminal/YAML output rendering.

1. Implement filtering functions in `internal/notes` for `-f` (across `Name`, `Tags`, `Description`, and `Note`), `-name`, `-tag`, and `-note` using case-insensitive substring matching and AND semantics when multiple filters are active.
2. Add table-driven unit tests in `internal/notes` for single filters, combined filters, case insensitivity, and zero-match cases.
3. Implement 1-based result selection in `internal/notes` (`SelectByIndex(notes []Note, index int) (Note, error)`) returning clear errors when out of range.
4. Implement a table formatter in `internal/output` that renders a compact one-line-per-note view with a `1..N` index column, `Name`, `Tags`, and `Description`.
5. Implement a detail formatter in `internal/output` that prints full note fields (`Name`, `Tags`, `Description`, and full `Note` text) for a selected or full-detail note.
6. Implement a YAML formatter in `internal/output` using `go.yaml.in/yaml/v4` to marshal matched or selected notes when `-yaml` is set.
7. Add unit tests in `internal/output` verifying table rows, full detail output, and `-yaml` serialization.

### Milestone 3: CLI Entry Point, Error Handling & Polish

Wire standard-library `flag` parsing, positional index handling, and exit codes in `cmd/infols`.

1. Implement standard-library `flag` parsing in `cmd/infols` for `-f`, `-name`, `-tag`, `-note`, `-yaml`, and `-file`.
2. Handle optional trailing positional `index` parsing in `cmd/infols`, failing cleanly with a non-zero exit code on non-integer or out-of-range values.
3. Wire file resolution, `LoadFile`, filtering, selection, and `internal/output` formatters together in `cmd/infols` for default list mode, filtered list mode, index detail mode, and `-yaml` mode.
4. Handle empty match sets and missing/unreadable YAML files consistently with clear `stderr` messages and non-zero exit codes.
5. Add CLI/integration tests covering default listing, `-f` filtering, `infols -f foo 3` index lookup, `-yaml` output, and invalid argument/file errors.
6. Run a final pass with `gofmt -l .`, `go vet ./...`, and `go test ./...`, and verify `AGENT.md` and `docs/` match the finished CLI.
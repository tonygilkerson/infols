# Milestone 1: Core Model, YAML Loading & Path Resolution

Get `infols` reading and validating `infols.yaml` through a clean package boundary with unit tests.

- [ ] 1. Initialize the Go module (`infols`), add `go.yaml.in/yaml/v4`, and set up `cmd/infols`, `internal/notes`, `internal/output`, and `testdata/`.
- [ ] 2. Define the `Note` struct in `internal/notes` with `Name`, `Tags` (`[]string`), `Description`, and `Note`, matching `yaml` and `json` tags from `docs/models/note.md`.
- [ ] 3. Create sample valid and malformed YAML fixtures in `testdata/` (including optional/empty `Tags` and `Description`, multi-line `Note` blocks, and invalid YAML).
- [ ] 4. Implement `LoadFile(path string) ([]Note, error)` in `internal/notes` using `go.yaml.in/yaml/v4`, wrapping read and parse errors with file context.
- [ ] 5. Implement file path resolution in `internal/notes` following `-file` flag -> `INFOLS_FILE` env var -> `./infols.yaml` (with `~/.config/infols/infols.yaml` fallback if `./infols.yaml` is absent).
- [ ] 6. Add table-driven unit tests in `internal/notes` covering valid fixtures, missing/empty fields, invalid YAML, and file path resolution precedence using `t.TempDir()`.


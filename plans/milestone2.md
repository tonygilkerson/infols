# Milestone 2: Filtering, Selection & Output Formatting

Add case-insensitive substring filtering, 1-based result selection, and terminal/YAML output rendering.

- [X] 1. Implement filtering functions in `internal/notes` for `-f` (across `Name`, `Tags`, `Description`, and `Note`), `-name`, `-tag`, and `-note` using case-insensitive substring matching and AND semantics when multiple filters are active.
- [X] 2. Add table-driven unit tests in `internal/notes` for single filters, combined filters, case insensitivity, and zero-match cases.
- [ ] 3. Implement 0-based Go slice and single-item selection in `internal/notes` (e.g., `Select(notes []Note, selector string) ([]Note, bool, error)` or separate helpers returning selected notes, whether a single item was chosen for full detail view, and clear errors on invalid syntax or out-of-range bounds).
- [ ] 4. Implement a table formatter in `internal/output` that renders a compact one-line-per-note view with a `1..N` index column, `Name`, `Tags`, and `Description`.
- [ ] 5. Implement a detail formatter in `internal/output` that prints full note fields (`Name`, `Tags`, `Description`, and full `Note` text) for a selected or full-detail note.
- [ ] 6. Implement a YAML formatter in `internal/output` using `go.yaml.in/yaml/v4` to marshal matched or selected notes when `-yaml` is set.
- [ ] 7. Add unit tests in `internal/output` verifying table rows, full detail output, and `-yaml` serialization.

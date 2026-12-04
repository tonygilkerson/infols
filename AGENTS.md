# Infols CLI

Go CLI for searching, filtering, and viewing short reference notes stored in `infols.yaml`.

## Commands

- Build: `go build ./cmd/infols`
- Test: `go test ./...`
- Check: `go vet ./... && gofmt -l .`

## Project Layout

- `docs/`: Schema notes, CLI usage examples, and milestone notes
- `testdata/`: Small sample `infols.yaml` fixtures for unit tests
- `cmd/infols/`: CLI entry point, subcommands, and standard-library flag parsing
- `internal/notes/`: Note data models, `infols.yaml` loading/validation, and search/filter logic
- `internal/output/`: Human-readable terminal and JSON output formatters

## Go & CLI Conventions

- Prefer the Go standard library; use `go.yaml.in/yaml/v4` (or the chosen YAML module in `go.mod`) for parsing `infols.yaml`.
- Use standard-library `flag` parsing rather than manual argument-parsing loops.
- Use typed structs with `yaml` and `json` tags; avoid untyped maps (`map[string]any`) except where explicitly needed for flexible metadata.
- Wrap errors with file path or operation context (`fmt.Errorf("...: %w", err)`) and fail clearly on missing or malformed YAML.
- Default to concise human-readable terminal output, with `--yaml` support where structured output makes sense.
- Keep packages consolidated into a single primary file (such as `internal/notes/notes.go`) while the codebase is small; only split into multiple files when a file grows large or has distinct responsibilities.

## Workflow & Testing

- Keep edits tightly scoped to the files and behavior requested in the active task; avoid unrelated refactors.
- Do not modify or overwrite real user `infols.yaml` files in tests; use `testdata/` fixtures or temporary files in `t.TempDir()`.
- Add or update table-driven unit tests for new or changed logic.
- Run `gofmt -l .`, `go vet ./...`, and `go test ./...` and fix any issues before finishing.

## Chat Style

- Keep chat replies to 1–2 sentences (or just "Done.") with no code walkthroughs, step narration, or summaries unless asked.

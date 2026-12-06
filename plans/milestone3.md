# Milestone 3: CLI Entry Point, Error Handling & Polish

Wire standard-library `flag` parsing, positional index handling, and exit codes in `cmd/infols`.

- [x] 1. Implement standard-library `flag` parsing in `cmd/infols` for `-f`, `-name`, `-tag`, `-note`, `-yaml`, and `-file`.
- [x] 2. Handle optional trailing positional `index` parsing in `cmd/infols`, failing cleanly with a non-zero exit code on non-integer or out-of-range values.
  - Be sure to update help in the command usage examples.
- [x] 3. Wire file resolution, `LoadFile`, filtering, selection, and `internal/output` formatters together in `cmd/infols` for default list mode, filtered list mode, index detail mode, and `-yaml` mode.
- [x] 4. Handle empty match sets and missing/unreadable YAML files consistently with clear `stderr` messages and non-zero exit codes.
- [ ] 5. Add CLI/integration tests covering default listing, `-f` filtering, `infols -f foo 3` index lookup, `-yaml` output, and invalid argument/file errors.
- [ ] 6. Run a final pass with `gofmt -l .`, `go vet ./...`, and `go test ./...`, and verify `AGENT.md` and `docs/` match the finished CLI.
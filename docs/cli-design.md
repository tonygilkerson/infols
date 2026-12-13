# infols CLI Design

## Invocation & Arguments

`infols [flags] [slice|index]` or `infols pinned [flags] [slice|index]`

- The `pinned` subcommand is syntactic sugar for the `-tag pin` filter: when the first argument is exactly `pinned`, it is dropped and `-tag pin` is prepended to the remaining arguments. It composes with all existing flags and selectors (`infols pinned 0`, `infols pinned -stdout 0`, `infols pinned -f dns`, `infols pinned -yaml`, `infols pinned -file other.yaml`, `infols pinned -unpin 0`), exactly as `infols -tag pin` does. It is only recognized as the first argument; elsewhere `pinned` is parsed normally.

- Running `infols` with no flags or positional argument lists matching notes in a compact table (always to stdout).
- Providing an optional trailing argument after filtering selects a subset or a single note from the filtered slice; selected notes open in VS Code as markdown by default, or print to stdout with `-stdout`.

## Flags

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `-f` | repeatable string | `""` | Case-insensitive substring search across `Name`, `Tags`, `Description`, and `Note`; may be repeated, values combine with AND |
| `-name` | repeatable string | `""` | Case-insensitive substring filter on `Name`; may be repeated, values combine with AND |
| `-tag` | repeatable string | `""` | Case-insensitive substring filter on `Tags`; may be repeated, values combine with AND |
| `-note` | repeatable string | `""` | Case-insensitive substring filter on `Note`; may be repeated, values combine with AND |
| `-yaml` | bool | `false` | Output matched notes as YAML instead of a table |
| `-file` | string | `""` | Path to the YAML notes file |
| `-show-config-path` | bool | `false` | Print the resolved config file path and exit without loading or formatting notes |
| `-pin` | bool | `false` | Add the `pin` tag to the selected note(s) and exit without displaying the table |
| `-unpin` | bool | `false` | Remove the `pin` tag from the selected note(s) and exit without displaying the table |
| `-stdout` | bool | `false` | Print selected note details to stdout instead of opening VS Code (ignored for table listings, which always go to stdout) |

### Mutation Flags

`-pin` and `-unpin` mutate the notes file by adding or removing the `pin` tag on the selected note(s):

- A selector argument is required: `infols -f foo -pin 0`, `infols -f foo -unpin 1:3`. Omitting the selector is an error.
- Flags must come before the positional selector, since Go flag parsing stops at the first non-flag argument: `infols -f foo -stdout 0`, not `infols -f foo 0 -stdout`.
- `-pin` and `-unpin` are mutually exclusive, and neither may be combined with `-yaml` or `-show-config-path`.
- Mutations are idempotent: pinning an already-pinned note (or unpinning an unpinned one) is a no-op.
- A confirmation line is printed for each selected note (`Pinned <Name>`, `Unpinned <Name>`, or `No change: <Name> already pinned|unpinned`), and the file is written atomically (temp file + rename) only when something changed.
- Listing pinned notes: `infols pinned` (sugar for `infols -tag pin`).

### Markdown Display (Default for Selectors)

When a single-index or slice selector is given, the selected note(s) open in VS Code by default:

- Applies to a single index (`infols -f foo 0`) and slices (`infols -f foo 1:3`). Invocations without a selector always list to stdout in table form.
- Notes are already markdown: no rendering or transformation. Each note becomes one section (name and tags headers around the verbatim note body), separated by horizontal rules.
- The selected note(s) are written into one temporary markdown file, and its path is printed to stdout. Users can associate `infols-*.md` with the markdown preview via `"workbench.editorAssociations": { "infols-*.md": "vscode.markdown.preview.editor" }` in their VS Code user settings.
- `-stdout` opts out and prints the selected note details to stdout instead. It is mutually exclusive with `-yaml`, `-show-config-path`, `-pin`, and `-unpin` (and is simply ignored for listings without a selector).
- If the `code` command is not on `PATH`, the CLI fails with a clear error but the temp file path is still printed so it can be opened manually.
- Stale temp files from earlier runs are cleaned up by a best-effort startup sweep that removes `infols-*.md` files older than one hour; sweep failures are ignored.

## Matching & Selection Rules

- All text filters use case-insensitive substring matching by default.
- A filter flag may be repeated; a note must match every occurrence of every given flag (all values AND together, both within a flag and across flags).
- When multiple notes match and no positional argument is given, all matching notes are displayed.
- The table `IDX` column is 0-based (`0..N-1`) and matches selector indices exactly.

### Go Slice & Single-Item Rules

- **Slice syntax (`start:end`, `:end`, `start:`):** Follows 0-based Go slice semantics (`[start:end)`): `start` is inclusive, `end` is exclusive, omitting `start` defaults to `0`, and omitting `end` defaults to `len(matches)`.
  - `infols -f foo :3` — first 3 matching items (`matches[:3]`)
  - `infols -f foo 3:` — items from index `3` through the end (`matches[3:]`)
  - `infols -f foo 1:4` — items at indices `1`, `2`, and `3` (`matches[1:4]`)
- **Single-item selector (`n`):** A non-negative (0-based) integer argument (such as `infols -f foo 0`) selects the matching item at index `n` (`matches[n]`) and opens it in VS Code as markdown (or prints full note details to stdout with `-stdout`). `0` selects the first matching item. Slice semantics are unchanged and remain 0-based.
- **Out-of-range or malformed syntax:** Return a clear error message to `stderr` and exit non-zero if a slice expression is malformed (for example, `4:1` or negative bounds), if the single-item index is negative, or if the selector is out of range for `matches`.

## File Resolution Order

Resolve the notes file path using the first non-empty source in order:

1. `-file` flag
2. `INFOLS_FILE` environment variable
3. `./infols.yaml` in the current working directory (with fallback to `~/.config/infols/infols.yaml` if `./infols.yaml` does not exist)

Return a clear error to `stderr` and exit non-zero if the resolved file cannot be read or contains invalid YAML.
# infols CLI Design

## Invocation & Arguments

`infols [flags] [index]`

- Running `infols` with no flags or arguments lists notes in a compact one-line-per-note table.
- Providing an optional 1-based `index` argument (for example, `infols -f foo 3`) selects the `n`-th note from the matched results and prints its full details.

## Flags

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `-f` | string | `""` | Case-insensitive substring search across `Name`, `Tags`, `Description`, and `Note` |
| `-name` | string | `""` | Case-insensitive substring filter on `Name` |
| `-tag` | string | `""` | Case-insensitive substring filter on `Tags` |
| `-note` | string | `""` | Case-insensitive substring filter on `Note` |
| `-yaml` | bool | `false` | Output matched notes as YAML instead of a table |
| `-file` | string | `""` | Path to the YAML notes file |

## Matching & Selection Rules

- All text filters use case-insensitive substring matching by default.
- When multiple filter flags are supplied, a note must satisfy all active filters.
- When multiple notes match and no `index` is given, all matching notes are displayed.
- When `index` is given, it refers to the 1-based position within the filtered results. If `index` is not a valid integer or is out of range (less than 1 or greater than the result count), print an error and exit non-zero.

## File Resolution Order

Resolve the notes file path using the first non-empty source in order:

1. `-file` flag
2. `INFOLS_FILE` environment variable
3. `./infols.yaml` in the current working directory (with optional fallback to `~/.config/infols/infols.yaml` if `./infols.yaml` is not present)

Return a clear error and exit non-zero if the resolved file cannot be read or contains invalid YAML.
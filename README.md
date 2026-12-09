# Infols CLI

**Infols CLI** command-line tool written in Go for searching, filtering, and viewing short reference notes stored in a YAML file (`infols.yaml`). Designed for terminal workflows, it helps users retrieve commands, URLs, flags, and quick operational snippets without opening a browser or note app.

See [docs](docs/overview.md) for more info.

## Usage

```text
infols [flags] [slice|index]
```

Running `infols` with no flags lists matching notes in a compact table. A trailing positional argument selects a Go-style slice (`start:end`, `:end`, `start:`) or a single note by 0-based index; both selector forms are 0-based, matching the table's `IDX` column.

### Flags

| Flag | Description |
| :--- | :--- |
| `-f` | Case-insensitive substring search across name, tags, description, and note |
| `-name` | Case-insensitive substring filter on name |
| `-tag` | Case-insensitive substring filter on tags |
| `-note` | Case-insensitive substring filter on note content |
| `-yaml` | Output matched notes as YAML instead of a table |
| `-file` | Path to the YAML notes file |

### Examples

List all notes:

```console
$ infols
```

Search across all fields:

```console
$ infols -f kube
```

Filter by name, tag, or note content (filters combine with AND):

```console
$ infols -name docker
$ infols -tag networking
$ infols -note "token expired"
```

Print matched notes as YAML:

```console
$ infols -f aws -yaml
```

Select a slice of results (0-based Go slice semantics, `start:end` with exclusive end):

```console
$ infols -f foo :3     # first 3 matches
$ infols -f foo 3:     # from index 3 to the end
$ infols -f foo 1:4    # matches at indices 1, 2, and 3
```

Show full details for a single note by index (0-based; applies to matched results):

```console
$ infols -f foo 0     # full details of the first matched note
$ infols 0            # first note
```

Use a specific notes file (resolution order: `-file` flag, `INFOLS_FILE` env var, `./infols.yaml`, then `~/.config/infols/infols.yaml`):

```console
$ infols -file ~/notes/infra.yaml -f dns
```

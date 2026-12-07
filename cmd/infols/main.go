package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/tonygilkerson/infols/internal/notes"
	"github.com/tonygilkerson/infols/internal/output"
)

// repeatableFlag accumulates repeated string flag occurrences.
type repeatableFlag []string

func (r *repeatableFlag) String() string { return strings.Join(*r, ",") }
func (r *repeatableFlag) Set(v string) error {
	*r = append(*r, v)
	return nil
}

// config holds the CLI flags parsed from the command line.
type config struct {
	file   string         // -file: path to the YAML notes file
	query  repeatableFlag // -f: search across all fields
	name   repeatableFlag // -name: filter by name
	tag    repeatableFlag // -tag: filter by tag
	note   repeatableFlag // -note: filter by note content
	asYAML bool           // -yaml: output matched notes as YAML
	path   bool           // -path: print resolved config file path and exit
	args   []string
}

func main() {
	cfg, err := parseFlags(os.Args[1:], os.Stderr)
	if err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintf(os.Stderr, "infols: %v\n", err)
		os.Exit(2)
	}

	selector, err := parseSelector(cfg.args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "infols: %v\n", err)
		os.Exit(2)
	}

	if err := run(cfg, selector, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "infols: %v\n", err)
		os.Exit(1)
	}
}

// run resolves the notes file, loads and filters the notes, applies the
// selector, and writes the result to out using the appropriate formatter.
func run(cfg config, selector string, out io.Writer) error {
	path, err := notes.ResolvePath(cfg.file)
	if err != nil {
		return err
	}

	if cfg.path {
		_, err := fmt.Fprintln(out, path)
		return err
	}

	all, err := notes.LoadFile(path)
	if err != nil {
		return err
	}

	matches := notes.Filter(all, notes.FilterOptions{
		Query: []string(cfg.query),
		Name:  []string(cfg.name),
		Tag:   []string(cfg.tag),
		Note:  []string(cfg.note),
	})
	if len(matches) == 0 {
		return noMatchesError(cfg, path)
	}

	selected, single, err := notes.Select(matches, selector)
	if err != nil {
		return err
	}

	switch {
	case single:
		return output.FormatDetail(out, selected[0])
	case cfg.asYAML:
		return output.FormatYAML(out, selected)
	default:
		return output.FormatTable(out, selected)
	}
}

// noMatchesError reports a clear, actionable error for an empty match set,
// distinguishing an empty or filterless result from a filter miss.
func noMatchesError(cfg config, path string) error {
	if len(cfg.query) == 0 && len(cfg.name) == 0 && len(cfg.tag) == 0 && len(cfg.note) == 0 {
		return fmt.Errorf("no notes found in %q", path)
	}
	return fmt.Errorf("no notes match the given filters in %q", path)
}

// printUsage writes the usage message, including usage examples, to out.
func printUsage(fs *flag.FlagSet, out io.Writer) {
	fmt.Fprint(out, `Usage: infols [flags] [slice|index]

`)
	fs.PrintDefaults()
	fmt.Fprint(out, `
Examples:
  List all notes:
    infols

  Search across all fields (flags may be repeated; values combine with AND):
    infols -f kube
    infols -f foo -f bar  # notes containing both foo and bar

  Filter by name, tag, or note content (filters combine with AND):
    infols -name docker
    infols -tag networking
    infols -note "token expired"

  Print matched notes as YAML:
    infols -f aws -yaml

  Select a slice of results (0-based Go slice semantics, start:end with exclusive end):
    infols -f foo :3     # first 3 matches
    infols -f foo 3:     # from index 3 to the end
    infols -f foo 1:4    # matches at indices 1, 2, and 3

  Show full details for a single note by index (1-based; applies to matched
  results and must be within range):
    infols -f foo 3     # third matched note
    infols 1            # first note

  Use a specific notes file (resolution order: -file flag, INFOLS_FILE env var,
  ./infols.yaml, then ~/.config/infols/infols.yaml):
    infols -file ~/notes/infra.yaml -f dns
`)
}

// parseSelector validates the optional trailing positional argument, which
// selects a single note by 1-based index ("n") or a subset using 0-based Go
// slice semantics ("start:end", ":end", "start:"). It returns the selector
// string (empty when no positional argument was given) or an error for
// malformed values such as non-integer, non-positive, or negative values.
func parseSelector(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}
	if len(args) > 1 {
		return "", fmt.Errorf("expected at most one index or slice argument, got %d", len(args))
	}

	sel := args[0]
	if !strings.Contains(sel, ":") {
		idx, err := strconv.Atoi(sel)
		if err != nil || idx < 1 {
			return "", fmt.Errorf("invalid selector %q: index must be a positive integer or slice like start:end", sel)
		}
		return sel, nil
	}

	startStr, endStr, _ := strings.Cut(sel, ":")
	if strings.Contains(endStr, ":") {
		return "", fmt.Errorf("invalid selector %q: expected slice like start:end", sel)
	}
	for _, bound := range []string{startStr, endStr} {
		if bound == "" {
			continue
		}
		v, err := strconv.Atoi(bound)
		if err != nil || v < 0 {
			return "", fmt.Errorf("invalid selector %q: slice bounds must be non-negative integers", sel)
		}
	}
	return sel, nil
}

// parseFlags parses the command-line arguments using the standard-library
// flag package, returning the parsed configuration and any trailing
// positional arguments. Flag usage and error messages are written to out.
func parseFlags(argv []string, out io.Writer) (config, error) {
	var cfg config

	fs := flag.NewFlagSet("infols", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() { printUsage(fs, out) }
	fs.StringVar(&cfg.file, "file", "", "path to the YAML notes file")
	fs.Var(&cfg.query, "f", "case-insensitive substring search across all fields (repeatable)")
	fs.Var(&cfg.name, "name", "case-insensitive substring filter on Name (repeatable)")
	fs.Var(&cfg.tag, "tag", "case-insensitive substring filter on Tags (repeatable)")
	fs.Var(&cfg.note, "note", "case-insensitive substring filter on Note (repeatable)")
	fs.BoolVar(&cfg.asYAML, "yaml", false, "output matched notes as YAML")
	fs.BoolVar(&cfg.path, "path", false, "print resolved config file path and exit")

	if err := fs.Parse(argv); err != nil {
		return config{}, err
	}

	if args := fs.Args(); len(args) > 0 {
		cfg.args = args
	}
	return cfg, nil
}

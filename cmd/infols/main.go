package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// config holds the CLI flags parsed from the command line.
type config struct {
	file   string // -file: path to the YAML notes file
	query  string // -f: search across all fields
	name   string // -name: filter by name
	tag    string // -tag: filter by tag
	note   string // -note: filter by note content
	asYAML bool   // -yaml: output matched notes as YAML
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

	// TODO(milestone3 step 3): wire file resolution, loading, filtering,
	// selection, and output formatters.
	_ = cfg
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

  Search across all fields:
    infols -f kube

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

  Show full details for a single note by index:
    infols -f foo 3

  Use a specific notes file (resolution order: -file flag, INFOLS_FILE env var,
  ./infols.yaml, then ~/.config/infols/infols.yaml):
    infols -file ~/notes/infra.yaml -f dns
`)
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
	fs.StringVar(&cfg.query, "f", "", "case-insensitive substring search across all fields")
	fs.StringVar(&cfg.name, "name", "", "case-insensitive substring filter on Name")
	fs.StringVar(&cfg.tag, "tag", "", "case-insensitive substring filter on Tags")
	fs.StringVar(&cfg.note, "note", "", "case-insensitive substring filter on Note")
	fs.BoolVar(&cfg.asYAML, "yaml", false, "output matched notes as YAML")

	if err := fs.Parse(argv); err != nil {
		return config{}, err
	}

	if args := fs.Args(); len(args) > 0 {
		cfg.args = args
	}
	return cfg, nil
}

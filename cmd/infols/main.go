package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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
	path   bool           // -show-config-path: print resolved config file path and exit
	pin    bool           // -pin: add the pin tag to the selected note(s)
	unpin  bool           // -unpin: remove the pin tag from the selected note(s)
	stdout bool           // -stdout: print selected note details to stdout instead of opening VS Code
	args   []string
}

// mdFileMaxAge is how long an infols-*.md temp file may go untouched before
// the startup sweep removes it.
const mdFileMaxAge = time.Hour

func main() {
	// Best-effort cleanup of stale temp markdown files from earlier runs;
	// failures are ignored and the CLI continues normally.
	_ = sweepStaleMarkdownFiles(os.TempDir(), mdFileMaxAge)

	cfg, err := parseFlags(expandPinnedSubcommand(os.Args[1:]), os.Stderr)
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

	if (cfg.pin || cfg.unpin) && selector == "" {
		return fmt.Errorf("-pin/-unpin requires an index or slice argument")
	}

	selected, single, err := notes.Select(matches, selector)
	if err != nil {
		return err
	}

	switch {
	case cfg.pin || cfg.unpin:
		return pinNotes(path, all, selected, cfg.pin, out)
	case cfg.asYAML:
		return output.FormatYAML(out, selected)
	case selector != "" && !cfg.stdout:
		// A selector was given and terminal output was not requested: render
		// the selected notes as markdown and open them in VS Code.
		return openMarkdownInVSCode(selected, out)
	case single:
		return output.FormatDetail(out, selected[0])
	default:
		return output.FormatTable(out, selected)
	}
}

// pinTag is the tag added or removed by the -pin and -unpin flags.
const pinTag = "pin"

// pinNotes applies the -pin (add) or -unpin (remove) mutation to the
// selected notes, persists the updated notes back to path when anything
// changed, and prints a confirmation line for each selected note.
func pinNotes(path string, all []notes.Note, selected []notes.Note, pin bool, out io.Writer) error {
	verb, noChangeMsg := "Unpinned", "already unpinned"
	if pin {
		verb, noChangeMsg = "Pinned", "already pinned"
	}

	changedAny := false
	for i := range selected {
		changed := false
		if pin {
			changed = notes.AddTag(&selected[i], pinTag)
		} else {
			changed = notes.RemoveTag(&selected[i], pinTag)
		}
		if changed {
			changedAny = true
			// Write the mutated note back into the full note list (by name)
			// so the save persists the change.
			for j := range all {
				if all[j].Name == selected[i].Name {
					all[j] = selected[i]
					break
				}
			}
		}
		if changed {
			fmt.Fprintf(out, "%s %s\n", verb, selected[i].Name)
		} else {
			fmt.Fprintf(out, "No change: %s %s\n", selected[i].Name, noChangeMsg)
		}
	}

	if changedAny {
		if err := notes.SaveFile(path, all); err != nil {
			return err
		}
	}
	return nil
}

// openMarkdownInVSCode writes the selected notes verbatim into one temp file
// named with the predictable infols-<unique-id>.md pattern, prints the file
// path to out, and opens it in VS Code via the "code" command.
func openMarkdownInVSCode(selected []notes.Note, out io.Writer) error {
	f, err := os.CreateTemp(os.TempDir(), "infols-*.md")
	if err != nil {
		return fmt.Errorf("creating temp markdown file: %w", err)
	}
	path := f.Name()
	if _, err := f.WriteString(markdownContents(selected)); err != nil {
		f.Close()
		return fmt.Errorf("writing temp markdown file %q: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing temp markdown file %q: %w", path, err)
	}

	fmt.Fprintf(out, "%s\n", path)
	if err := openInVSCode(path); err != nil {
		return fmt.Errorf("%v (open %q manually in your markdown editor)", err, path)
	}
	return nil
}

// markdownContents renders the selected notes as one markdown document: a
// name and tags header per note separated by horizontal rules, with the note
// body itself written verbatim.
func markdownContents(selected []notes.Note) string {
	var b strings.Builder
	for i, n := range selected {
		if i > 0 {
			b.WriteString("\n---\n\n")
		}
		fmt.Fprintf(&b, "# %s\n\n", n.Name)
		if len(n.Tags) > 0 {
			fmt.Fprintf(&b, "**Tags:** %s\n\n", strings.Join(n.Tags, ", "))
		}
		b.WriteString(n.Note)
		if !strings.HasSuffix(n.Note, "\n") {
			b.WriteString("\n")
		}
	}
	return b.String()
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
       infols pinned [flags] [slice|index]   # sugar for -tag pin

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

  Select a single note by index (0-based; applies to matched results and
  must be within range):
    infols -f foo 0     # first matched note
    infols 0            # first note

  Both single-index and slice selectors are 0-based.

  When a single-index or slice selector is given, the selected note(s) open
  in VS Code as markdown by default; use -stdout to print them to the
  terminal instead:
    infols -f foo 0            # open the first match in VS Code (markdown preview)
    infols -f foo 1:3          # open matches at indices 1 and 2 in VS Code
    infols -f foo -stdout 0    # print full details of the first match
    infols -f foo -stdout 1:3  # print full details of matches 1 and 2

  Note: flags must come before the positional index/slice argument
  (Go flag parsing stops at the first positional argument):
    infols -f foo -stdout 0    # correct
    infols -f foo 0 -stdout    # wrong: -stdout counts as a second selector

  One-time VS Code setup so infols temp files open in the markdown preview:
  open the Command Palette (Cmd+Shift+P), run "Preferences: Open User
  Settings (JSON)", and add:
    "workbench.editorAssociations": { "infols-*.md": "vscode.markdown.preview.editor" }

  Use a specific notes file (resolution order: -file flag, INFOLS_FILE env var,
  ./infols.yaml, then ~/.config/infols/infols.yaml):
    infols -file ~/notes/infra.yaml -f dns

  Pin or unpin a note (adds or removes the "pin" tag; requires an index or
  slice argument, and cannot be combined with -yaml or -show-config-path):
    infols -f foo -pin 0      # pin the first match
    infols -f foo -unpin 1:3  # unpin matches at indices 1 and 2

  List pinned notes:
    infols pinned         (equivalent to: infols -tag pin)

  The "pinned" subcommand is sugar for the -tag pin filter and composes with
  all flags and selectors:
    infols pinned 0            # open the first pinned note in VS Code
    infols pinned -stdout 0    # print details of the first pinned note
    infols pinned -f dns       # pinned notes also matching "dns"
    infols pinned -yaml        # pinned notes as YAML
`)
}

// expandPinnedSubcommand rewrites the pinned subcommand invocation into its
// -tag pin equivalent: if the first argument is exactly "pinned", it is
// dropped and "-tag", "pin" is prepended to the remaining arguments so the
// subcommand composes with all existing flags and selectors. Arguments are
// returned unchanged when the first argument is not "pinned".
func expandPinnedSubcommand(args []string) []string {
	if len(args) == 0 || args[0] != "pinned" {
		return args
	}
	expanded := make([]string, 0, len(args)+1)
	expanded = append(expanded, "-tag", pinTag)
	return append(expanded, args[1:]...)
}

// parseSelector validates the optional trailing positional argument, which
// selects a single note by 0-based index ("n") or a subset using 0-based Go
// slice semantics ("start:end", ":end", "start:"). It returns the selector
// string (empty when no positional argument was given) or an error for
// malformed values such as non-integer or negative values.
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
		if err != nil || idx < 0 {
			return "", fmt.Errorf("invalid selector %q: index must be a non-negative integer or slice like start:end", sel)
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
	fs.BoolVar(&cfg.path, "show-config-path", false, "print resolved config file path and exit")
	fs.BoolVar(&cfg.pin, "pin", false, "add the pin tag to the selected note(s) and exit")
	fs.BoolVar(&cfg.unpin, "unpin", false, "remove the pin tag from the selected note(s) and exit")
	fs.BoolVar(&cfg.stdout, "stdout", false, "print selected note details to stdout instead of opening VS Code")

	if err := fs.Parse(argv); err != nil {
		return config{}, err
	}

	if err := validateMutationFlags(cfg); err != nil {
		return config{}, err
	}

	if args := fs.Args(); len(args) > 0 {
		cfg.args = args
	}
	return cfg, nil
}

// validateMutationFlags enforces the mutual-exclusion rules for the -pin and
// -unpin mutation flags against read-output flags.
func validateMutationFlags(cfg config) error {
	if cfg.pin && cfg.unpin {
		return fmt.Errorf("-pin cannot be combined with -unpin")
	}
	if cfg.pin && cfg.asYAML {
		return fmt.Errorf("-pin cannot be combined with -yaml")
	}
	if cfg.pin && cfg.path {
		return fmt.Errorf("-pin cannot be combined with -show-config-path")
	}
	if cfg.unpin && cfg.asYAML {
		return fmt.Errorf("-unpin cannot be combined with -yaml")
	}
	if cfg.unpin && cfg.path {
		return fmt.Errorf("-unpin cannot be combined with -show-config-path")
	}
	if cfg.stdout && cfg.asYAML {
		return fmt.Errorf("-stdout cannot be combined with -yaml")
	}
	if cfg.stdout && cfg.path {
		return fmt.Errorf("-stdout cannot be combined with -show-config-path")
	}
	if cfg.stdout && cfg.pin {
		return fmt.Errorf("-stdout cannot be combined with -pin")
	}
	if cfg.stdout && cfg.unpin {
		return fmt.Errorf("-stdout cannot be combined with -unpin")
	}
	return nil
}

// execCommand is a test seam for exec.Command so tests can verify VS Code
// invocation without launching it.
var execCommand = exec.Command

// openInVSCode opens path in VS Code via the "code" command.
func openInVSCode(path string) error {
	cmd := execCommand("code", path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening %q in VS Code via 'code' command: %w", path, err)
	}
	return nil
}

// sweepStaleMarkdownFiles removes files in dir matching infols-*.md whose
// modification time is older than olderThan, so stale files from earlier runs
// are cleaned up without touching files created moments ago. A missing dir is
// tolerated.
func sweepStaleMarkdownFiles(dir string, olderThan time.Duration) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("sweeping %q for stale markdown files: %w", dir, err)
	}

	cutoff := time.Now().Add(-olderThan)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "infols-") || !strings.HasSuffix(name, ".md") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
	return nil
}

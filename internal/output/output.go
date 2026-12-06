// Package output provides human-readable terminal formatters for notes.
package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"go.yaml.in/yaml/v4"

	"github.com/tonygilkerson/infols/internal/notes"
)

// maxDescriptionLen is the maximum number of characters of a note
// Description shown in the table before truncation with an ellipsis.
const maxDescriptionLen = 80

// truncateDescription shortens s to at most maxDescriptionLen characters,
// appending "..." to indicate truncation. Strings no longer than
// maxDescriptionLen are returned unchanged.
func truncateDescription(s string) string {
	runes := []rune(s)
	if len(runes) <= maxDescriptionLen {
		return s
	}
	return string(runes[:maxDescriptionLen]) + "..."
}

// FormatTable writes a compact one-line-per-note table of notes with a
// display index column (1..N), followed by Name, Tags, and Description.
// Descriptions longer than 80 characters are truncated and suffixed with
// "...". The 1..N column is purely a visual row number; selection flags
// still use 0-based indices.
func FormatTable(w io.Writer, notes []notes.Note) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	if _, err := fmt.Fprintln(tw, "IDX\tNAME\tTAGS\tDESCRIPTION"); err != nil {
		return fmt.Errorf("writing table header: %w", err)
	}

	for i, n := range notes {
		if _, err := fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n",
			i+1,
			n.Name,
			strings.Join(n.Tags, ", "),
			truncateDescription(n.Description),
		); err != nil {
			return fmt.Errorf("writing table row %d: %w", i, err)
		}
	}

	if err := tw.Flush(); err != nil {
		return fmt.Errorf("flushing table: %w", err)
	}
	return nil
}

// FormatDetail writes the full fields of a single note: Name, Tags,
// Description, and the full Note text.
func FormatDetail(w io.Writer, n notes.Note) error {
	if _, err := fmt.Fprintf(w, "Name: %s\n", n.Name); err != nil {
		return fmt.Errorf("writing note name: %w", err)
	}

	if _, err := fmt.Fprintf(w, "Tags: %s\n", strings.Join(n.Tags, ", ")); err != nil {
		return fmt.Errorf("writing note tags: %w", err)
	}

	if _, err := fmt.Fprintf(w, "Description: %s\n", n.Description); err != nil {
		return fmt.Errorf("writing note description: %w", err)
	}

	if _, err := fmt.Fprintf(w, "Note:\n%s\n", n.Note); err != nil {
		return fmt.Errorf("writing note body: %w", err)
	}
	return nil
}

// FormatYAML writes the matched or selected notes as YAML, suitable for the
// -yaml flag.
func FormatYAML(w io.Writer, notes []notes.Note) error {
	data, err := yaml.Marshal(notes)
	if err != nil {
		return fmt.Errorf("marshaling notes to YAML: %w", err)
	}

	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("writing YAML output: %w", err)
	}
	return nil
}

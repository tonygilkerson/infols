// Package output provides human-readable terminal formatters for notes.
package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/tonygilkerson/infols/internal/notes"
)

// FormatTable writes a compact one-line-per-note table of notes with a
// display index column (1..N), followed by Name, Tags, and Description.
// The 1..N column is purely a visual row number; selection flags still use
// 0-based indices.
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
			n.Description,
		); err != nil {
			return fmt.Errorf("writing table row %d: %w", i, err)
		}
	}

	if err := tw.Flush(); err != nil {
		return fmt.Errorf("flushing table: %w", err)
	}
	return nil
}

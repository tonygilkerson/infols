package output

import (
	"bytes"
	"testing"

	"github.com/tonygilkerson/infols/internal/notes"
)

// makeNote is a test helper to create notes.Note structs concisely,
// mirroring the helper in internal/notes.
func makeNote(name, desc, body string, tags ...string) notes.Note {
	return notes.Note{
		Name:        name,
		Tags:        tags,
		Description: desc,
		Note:        body,
	}
}

func TestFormatTable(t *testing.T) {
	tests := []struct {
		name  string
		notes []notes.Note
		want  string
	}{
		{
			name:  "empty slice prints header only",
			notes: nil,
			want:  "IDX  NAME  TAGS  DESCRIPTION\n",
		},
		{
			name: "single note",
			notes: []notes.Note{
				makeNote("alpha", "first note", "", "go", "cli"),
			},
			want: "IDX  NAME   TAGS     DESCRIPTION\n" +
				"1    alpha  go, cli  first note\n",
		},
		{
			name: "multiple notes with 1-based numbering and aligned columns",
			notes: []notes.Note{
				makeNote("alpha", "first", "", "go"),
				makeNote("beta", "second", "", "yaml", "config"),
				makeNote("gamma", "no tags", ""),
			},
			want: "IDX  NAME   TAGS          DESCRIPTION\n" +
				"1    alpha  go            first\n" +
				"2    beta   yaml, config  second\n" +
				"3    gamma                no tags\n",
		},
		{
			name: "empty name tags and description",
			notes: []notes.Note{
				{},
			},
			want: "IDX  NAME  TAGS  DESCRIPTION\n" +
				"1                \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := FormatTable(&buf, tt.notes); err != nil {
				t.Fatalf("FormatTable returned error: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("FormatTable output mismatch:\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestFormatTableWriteError(t *testing.T) {
	var buf = failingWriter{}
	err := FormatTable(&buf, []notes.Note{makeNote("alpha", "", "")})
	if err == nil {
		t.Fatal("FormatTable returned nil error for failing writer")
	}
}

type failingWriter struct{}

func (f failingWriter) Write([]byte) (int, error) {
	return 0, errWriter{}
}

type errWriter struct{}

func (errWriter) Error() string { return "write failed" }

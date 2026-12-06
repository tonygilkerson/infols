package output

import (
	"bytes"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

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
			name: "long description truncated with ellipsis",
			notes: []notes.Note{
				makeNote("alpha", strings.Repeat("a", 78)+"bcd", ""),
			},
			want: "IDX  NAME   TAGS  DESCRIPTION\n" +
				"1    alpha        " + strings.Repeat("a", 78) + "bc...\n",
		},
		{
			name: "description of exactly 80 characters is not truncated",
			notes: []notes.Note{
				makeNote("beta", strings.Repeat("b", 80), ""),
			},
			want: "IDX  NAME  TAGS  DESCRIPTION\n" +
				"1    beta        " + strings.Repeat("b", 80) + "\n",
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

func TestFormatDetail(t *testing.T) {
	tests := []struct {
		name string
		note notes.Note
		want string
	}{
		{
			name: "full note with tags and description",
			note: makeNote("alpha", "first note", "This is the body.", "go", "cli"),
			want: "Name: alpha\n" +
				"Tags: go, cli\n" +
				"Description: first note\n" +
				"Note:\nThis is the body.\n",
		},
		{
			name: "note without tags or description",
			note: makeNote("solo", "", "body only"),
			want: "Name: solo\n" +
				"Tags: \n" +
				"Description: \n" +
				"Note:\nbody only\n",
		},
		{
			name: "multline note body preserves newlines",
			note: makeNote("multi", "desc", "line1\nline2\nline3"),
			want: "Name: multi\n" +
				"Tags: \n" +
				"Description: desc\n" +
				"Note:\nline1\nline2\nline3\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := FormatDetail(&buf, tt.note); err != nil {
				t.Fatalf("FormatDetail returned error: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("FormatDetail output mismatch:\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestFormatDetailWriteError(t *testing.T) {
	err := FormatDetail(&failingWriter{}, makeNote("alpha", "", ""))
	if err == nil {
		t.Fatal("FormatDetail returned nil error for failing writer")
	}
}

func TestFormatYAML(t *testing.T) {
	tests := []struct {
		name  string
		notes []notes.Note
		want  string
	}{
		{
			name:  "nil slice marshals empty sequence",
			notes: nil,
			want:  "[]\n",
		},
		{
			name: "single note round-trips through YAML",
			notes: []notes.Note{
				makeNote("alpha", "first note", "This is the body.", "go", "cli"),
			},
			want: "- Name: alpha\n" +
				"  Tags:\n" +
				"    - go\n" +
				"    - cli\n" +
				"  Description: first note\n" +
				"  Note: This is the body.\n",
		},
		{
			name: "multiple notes marshal as a sequence",
			notes: []notes.Note{
				makeNote("alpha", "first", "body a"),
				makeNote("beta", "second", "body b", "x"),
			},
			want: "- Name: alpha\n" +
				"  Tags: []\n" +
				"  Description: first\n" +
				"  Note: body a\n" +
				"- Name: beta\n" +
				"  Tags:\n" +
				"    - x\n" +
				"  Description: second\n" +
				"  Note: body b\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := FormatYAML(&buf, tt.notes); err != nil {
				t.Fatalf("FormatYAML returned error: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("FormatYAML output mismatch:\n got: %q\nwant: %q", got, tt.want)
			}

			// Verify the output is valid YAML that unmarshals back to the
			// original notes.
			var decoded []notes.Note
			if err := yaml.Unmarshal(buf.Bytes(), &decoded); err != nil {
				t.Fatalf("unmarshaling YAML output: %v", err)
			}
			if len(decoded) != len(tt.notes) {
				t.Fatalf("decoded %d notes, want %d", len(decoded), len(tt.notes))
			}
			for i, n := range decoded {
				want := tt.notes[i]
				if n.Name != want.Name || n.Description != want.Description || n.Note != want.Note {
					t.Errorf("decoded note %d = %+v, want %+v", i, n, want)
				}
				if strings.Join(n.Tags, ",") != strings.Join(want.Tags, ",") {
					t.Errorf("decoded note %d tags = %v, want %v", i, n.Tags, want.Tags)
				}
			}
		})
	}
}

func TestFormatYAMLWriteError(t *testing.T) {
	err := FormatYAML(&failingWriter{}, []notes.Note{makeNote("alpha", "", "")})
	if err == nil {
		t.Fatal("FormatYAML returned nil error for failing writer")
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

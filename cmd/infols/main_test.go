package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/tonygilkerson/infols/internal/notes"
)

// integrationFixture is the notes fixture used by the end-to-end run tests.
const integrationFixture = `- Name: Alpha
  Tags: [ "foo" ]
  Description: apple note
  Note: first foo body
- Name: Bravo
  Tags: [ "foo", "bar" ]
  Description: banana note
  Note: second foo body
- Name: Charlie
  Tags: [ "baz" ]
  Description: cherry note
  Note: third body
- Name: Delta
  Tags: [ "foo" ]
  Description: date note
  Note: fourth foo body
`

func writeFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "infols.yaml")
	if err := os.WriteFile(path, []byte(integrationFixture), 0o600); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}
	return path
}

func TestRunIntegration(t *testing.T) {
	t.Run("default listing prints table of all notes", func(t *testing.T) {
		var out strings.Builder
		if err := run(config{file: writeFixture(t)}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		got := out.String()
		for _, want := range []string{"IDX", "NAME", "TAGS", "DESCRIPTION", "Alpha", "Bravo", "Charlie", "Delta"} {
			if !strings.Contains(got, want) {
				t.Errorf("default listing missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("-f filter shows only matching notes", func(t *testing.T) {
		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		got := out.String()
		for _, name := range []string{"Alpha", "Bravo", "Delta"} {
			if !strings.Contains(got, name) {
				t.Errorf("filtered listing missing %q in:\n%s", name, got)
			}
		}
		if strings.Contains(got, "Charlie") {
			t.Errorf("filtered listing should not contain Charlie:\n%s", got)
		}
	})

	t.Run("repeated -f values AND together", func(t *testing.T) {
		// "foo" matches Alpha, Bravo, Delta; adding "apple" keeps only Alpha.
		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo", "apple"}}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		got := out.String()
		if !strings.Contains(got, "Alpha") {
			t.Errorf("filtered listing missing Alpha:\n%s", got)
		}
		for _, name := range []string{"Bravo", "Charlie", "Delta"} {
			if strings.Contains(got, name) {
				t.Errorf("filtered listing should not contain %s:\n%s", name, got)
			}
		}
	})

	t.Run("-stdout with index selector prints full details of selected match", func(t *testing.T) {
		// "foo" matches Alpha, Bravo, and Delta; 0-based index 2 is Delta.
		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}, stdout: true}, "2", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		want := "Name: Delta\nTags: foo\nDescription: date note\nNote:\nfourth foo body\n"
		if got := out.String(); got != want {
			t.Errorf("run() output =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("no selector prints the table even with -stdout", func(t *testing.T) {
		var calls []string
		stubVSCodeOpener(t, &calls)
		var out strings.Builder
		if err := run(config{file: writeFixture(t), stdout: true}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		got := out.String()
		if !strings.Contains(got, "IDX") || !strings.Contains(got, "Alpha") {
			t.Errorf("listing missing table output:\n%s", got)
		}
		if len(calls) != 0 {
			t.Errorf("execCommand calls = %v, want none", calls)
		}
	})

	t.Run("-yaml outputs matched notes as YAML", func(t *testing.T) {
		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}, asYAML: true}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		var got []notes.Note
		if err := yaml.Unmarshal([]byte(out.String()), &got); err != nil {
			t.Fatalf("unmarshaling YAML output: %v (output: %q)", err, out.String())
		}
		wantNames := []string{"Alpha", "Bravo", "Delta"}
		if len(got) != len(wantNames) {
			t.Fatalf("got %d notes, want %d (output: %q)", len(got), len(wantNames), out.String())
		}
		for i, name := range wantNames {
			if got[i].Name != name {
				t.Errorf("note %d name = %q, want %q", i, got[i].Name, name)
			}
		}
	})

	t.Run("index out of range fails cleanly", func(t *testing.T) {
		var out strings.Builder
		err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}}, "9", &out)
		if err == nil {
			t.Fatalf("run() error = nil, want out-of-range error")
		}
		if out.Len() != 0 {
			t.Errorf("run() wrote %q to stdout, want nothing", out.String())
		}
	})

	t.Run("malformed selector and unreadable file fail cleanly", func(t *testing.T) {
		selector, err := parseSelector([]string{"abc"})
		if err == nil {
			t.Fatalf("parseSelector() error = nil, want error")
		}
		var out strings.Builder
		if err := run(config{file: filepath.Join(t.TempDir(), "missing.yaml")}, selector, &out); err == nil {
			t.Errorf("run() error = nil, want missing-file error")
		}
	})
}

func TestExpandPinnedSubcommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "bare pinned", args: []string{"pinned"}, want: []string{"-tag", "pin"}},
		{name: "pinned with index selector", args: []string{"pinned", "0"}, want: []string{"-tag", "pin", "0"}},
		{name: "pinned with query flag", args: []string{"pinned", "-f", "dns"}, want: []string{"-tag", "pin", "-f", "dns"}},
		{name: "pinned with user tag composes", args: []string{"pinned", "-tag", "dns"}, want: []string{"-tag", "pin", "-tag", "dns"}},
		{name: "pin flag is not the subcommand", args: []string{"pin"}, want: []string{"pin"}},
		{name: "pins is not the subcommand", args: []string{"pins"}, want: []string{"pins"}},
		{name: "Pinned is case-sensitive", args: []string{"Pinned"}, want: []string{"Pinned"}},
		{name: "explicit -tag pin unchanged", args: []string{"-tag", "pin"}, want: []string{"-tag", "pin"}},
		{name: "pinned not first is unchanged", args: []string{"-f", "foo", "pinned"}, want: []string{"-f", "foo", "pinned"}},
		{name: "no args unchanged", args: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandPinnedSubcommand(tt.args)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("expandPinnedSubcommand(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestPinnedSubcommandIntegration(t *testing.T) {
	pinnedFixture := `- Name: Alpha
  Tags: [ "foo", "pin" ]
  Description: apple note
  Note: first foo body
- Name: Bravo
  Tags: [ "foo" ]
  Description: banana note
  Note: second foo body
`
	writePinnedFixture := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "infols.yaml")
		if err := os.WriteFile(path, []byte(pinnedFixture), 0o600); err != nil {
			t.Fatalf("writing fixture: %v", err)
		}
		return path
	}

	runExpanded := func(t *testing.T, argv []string) (config, string, error) {
		t.Helper()
		cfg, err := parseFlags(expandPinnedSubcommand(argv), io.Discard)
		if err != nil {
			return config{}, "", err
		}
		selector, err := parseSelector(cfg.args)
		if err != nil {
			return config{}, "", err
		}
		cfg.file = writePinnedFixture(t)
		var out strings.Builder
		err = run(cfg, selector, &out)
		return cfg, out.String(), err
	}

	t.Run("pinned lists the same notes as -tag pin", func(t *testing.T) {
		_, viaPinned, err := runExpanded(t, []string{"pinned"})
		if err != nil {
			t.Fatalf("run() error = %v", err)
		}
		var viaTag strings.Builder
		if err := run(config{file: writePinnedFixture(t), tag: repeatableFlag{"pin"}}, "", &viaTag); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if viaPinned != viaTag.String() {
			t.Errorf("pinned output =\n%s\nwant (-tag pin)\n%s", viaPinned, viaTag.String())
		}
		if !strings.Contains(viaPinned, "Alpha") || strings.Contains(viaPinned, "Bravo") {
			t.Errorf("pinned listing wrong notes:\n%s", viaPinned)
		}
	})

	t.Run("pinned with selector and -stdout prints details of first pinned note", func(t *testing.T) {
		_, got, err := runExpanded(t, []string{"pinned", "-stdout", "0"})
		if err != nil {
			t.Fatalf("run() error = %v", err)
		}
		want := "Name: Alpha\nTags: foo, pin\nDescription: apple note\nNote:\nfirst foo body\n"
		if got != want {
			t.Errorf("run() output =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("pinned with non-matching filter fails with no-matches error", func(t *testing.T) {
		_, _, err := runExpanded(t, []string{"pinned", "-f", "nomatch"})
		if err == nil || !strings.Contains(err.Error(), "no notes match the given filters in") {
			t.Errorf("run() error = %v, want no-notes-match error", err)
		}
	})
}

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		want    config
		wantErr bool
	}{
		{
			name: "no arguments",
			argv: nil,
			want: config{},
		},
		{
			name: "query flag",
			argv: []string{"-f", "foo"},
			want: config{query: repeatableFlag{"foo"}},
		},
		{
			name: "all filters",
			argv: []string{"-f", "q", "-name", "n", "-tag", "t", "-note", "b"},
			want: config{query: repeatableFlag{"q"}, name: repeatableFlag{"n"}, tag: repeatableFlag{"t"}, note: repeatableFlag{"b"}},
		},
		{
			name: "yaml and file flags",
			argv: []string{"-yaml", "-file", "custom.yaml"},
			want: config{asYAML: true, file: "custom.yaml"},
		},
		{
			name: "flags with positional args",
			argv: []string{"-f", "foo", "3"},
			want: config{query: repeatableFlag{"foo"}, args: []string{"3"}},
		},
		{
			name: "double dash stops parsing",
			argv: []string{"-f", "foo", "--", "-yaml"},
			want: config{query: repeatableFlag{"foo"}, args: []string{"-yaml"}},
		},
		{
			name: "repeated -name flag accumulates in order",
			argv: []string{"-name", "foo", "-name", "bar"},
			want: config{name: repeatableFlag{"foo", "bar"}},
		},
		{
			name: "repeated flags accumulate in order",
			argv: []string{"-f", "a", "-f", "b", "-tag", "x", "-tag", "y", "-note", "m", "-note", "n"},
			want: config{
				query: repeatableFlag{"a", "b"},
				tag:   repeatableFlag{"x", "y"},
				note:  repeatableFlag{"m", "n"},
			},
		},
		{
			name: "pin flag",
			argv: []string{"-pin"},
			want: config{pin: true},
		},
		{
			name: "unpin flag",
			argv: []string{"-unpin"},
			want: config{unpin: true},
		},
		{
			name:    "pin with unpin",
			argv:    []string{"-pin", "-unpin"},
			wantErr: true,
		},
		{
			name:    "pin with yaml",
			argv:    []string{"-pin", "-yaml"},
			wantErr: true,
		},
		{
			name:    "pin with show-config-path",
			argv:    []string{"-pin", "-show-config-path"},
			wantErr: true,
		},
		{
			name:    "unpin with yaml",
			argv:    []string{"-unpin", "-yaml"},
			wantErr: true,
		},
		{
			name:    "unpin with show-config-path",
			argv:    []string{"-unpin", "-show-config-path"},
			wantErr: true,
		},
		{
			name: "stdout flag",
			argv: []string{"-stdout"},
			want: config{stdout: true},
		},
		{
			name:    "stdout with yaml",
			argv:    []string{"-stdout", "-yaml"},
			wantErr: true,
		},
		{
			name:    "stdout with show-config-path",
			argv:    []string{"-stdout", "-show-config-path"},
			wantErr: true,
		},
		{
			name:    "stdout with pin",
			argv:    []string{"-stdout", "-pin"},
			wantErr: true,
		},
		{
			name:    "stdout with unpin",
			argv:    []string{"-stdout", "-unpin"},
			wantErr: true,
		},
		{
			name:    "removed -md flag",
			argv:    []string{"-md"},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			argv:    []string{"-bogus"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := parseFlags(tt.argv, io.Discard)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseFlags() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(cfg, tt.want) {
				t.Errorf("parseFlags() = %+v, want %+v", cfg, tt.want)
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	writeFile := func(t *testing.T, name, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
		return path
	}

	sample := `- Name: Alpha
  Tags: [ "foo" ]
  Description: First note
  Note: alpha body
`

	tests := []struct {
		name    string
		file    string // "missing" skips file creation
		content string
		cfg     config
		wantErr string
	}{
		{
			name:    "missing file",
			file:    "missing",
			cfg:     config{},
			wantErr: `reading file`,
		},
		{
			name:    "invalid YAML",
			content: "\tthis: is: not: valid: yaml: [\n",
			cfg:     config{},
			wantErr: `parsing YAML`,
		},
		{
			name:    "empty file without filters",
			content: "",
			cfg:     config{},
			wantErr: `no notes found in`,
		},
		{
			name:    "no match with query",
			content: sample,
			cfg:     config{query: repeatableFlag{"zzz"}},
			wantErr: `no notes match the given filters in`,
		},
		{
			name:    "no match with index selector",
			content: sample,
			cfg:     config{name: repeatableFlag{"zzz"}},
			wantErr: `no notes match the given filters in`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			if tt.file != "missing" {
				cfg.file = writeFile(t, "infols.yaml", tt.content)
			} else {
				cfg.file = filepath.Join(t.TempDir(), "missing.yaml")
			}
			var out strings.Builder
			err := run(cfg, "", &out)
			if err == nil {
				t.Fatalf("run() error = nil, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("run() error = %q, want substring %q", err, tt.wantErr)
			}
			if out.Len() != 0 {
				t.Errorf("run() wrote %q to stdout, want nothing", out.String())
			}
		})
	}
}

func TestRunEmptyMatchsWithIndex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "infols.yaml")
	if err := os.WriteFile(path, []byte("- Name: Alpha\n  Note: body\n"), 0o600); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}
	err := run(config{file: path, name: repeatableFlag{"zzz"}}, "1", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "no notes match") {
		t.Errorf("run() error = %v, want no-notes-match error", err)
	}
}

func TestParseSelector(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "no positional args", args: nil, want: ""},
		{name: "single index", args: []string{"3"}, want: "3"},
		{name: "zero index is valid (0-based first note)", args: []string{"0"}, want: "0"},
		{name: "large index passes validation", args: []string{"100"}, want: "100"},
		{name: "slice start:end", args: []string{"1:4"}, want: "1:4"},
		{name: "slice :end", args: []string{":3"}, want: ":3"},
		{name: "slice start:", args: []string{"3:"}, want: "3:"},
		{name: "slice all omitted", args: []string{":"}, want: ":"},
		{name: "non-integer index", args: []string{"1.5"}, wantErr: true},
		{name: "non-numeric index", args: []string{"abc"}, wantErr: true},
		{name: "negative index", args: []string{"-1"}, wantErr: true},
		{name: "non-numeric slice bound", args: []string{"a:b"}, wantErr: true},
		{name: "negative slice bound", args: []string{"-1:2"}, wantErr: true},
		{name: "multiple colons", args: []string{"1:2:3"}, wantErr: true},
		{name: "multiple positional args", args: []string{"1", "2"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSelector(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSelector(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("parseSelector(%v) = %q, want %q", tt.args, got, tt.want)
			}
		})
	}
}

func TestRunPathFlag(t *testing.T) {
	t.Run("-show-config-path exits before loading, so a nonexistent file does not error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.yaml")
		var out bytes.Buffer
		// A nonexistent -file path would fail LoadFile; -show-config-path should not load it.
		if err := run(config{file: missing, path: true}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), missing+"\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
	})

	t.Run("-show-config-path prints explicit -file path", func(t *testing.T) {
		file := writeFixture(t)
		var out bytes.Buffer
		if err := run(config{file: file, path: true}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), file+"\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
	})

	t.Run("-show-config-path prints INFOLS_FILE path", func(t *testing.T) {
		envPath := filepath.Join(t.TempDir(), "other.yaml")
		t.Setenv("INFOLS_FILE", envPath)
		var out bytes.Buffer
		if err := run(config{path: true}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), envPath+"\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
	})

	t.Run("-show-config-path returns error when no config file resolves", func(t *testing.T) {
		t.Setenv("INFOLS_FILE", "")
		t.Setenv("HOME", t.TempDir())
		t.Chdir(t.TempDir())
		var out bytes.Buffer
		err := run(config{path: true}, "", &out)
		if err == nil {
			t.Fatal("run() error = nil, want resolution error")
		}
		if out.Len() != 0 {
			t.Errorf("run() wrote %q, want no output", out.String())
		}
	})
}

func TestRunPinning(t *testing.T) {
	// loadNotes reads and parses the notes file at path.
	loadNotes := func(t *testing.T, path string) []notes.Note {
		t.Helper()
		got, err := notes.LoadFile(path)
		if err != nil {
			t.Fatalf("LoadFile() error = %v", err)
		}
		return got
	}

	hasPin := func(note notes.Note) bool {
		for _, tag := range note.Tags {
			if strings.EqualFold(tag, "pin") {
				return true
			}
		}
		return false
	}

	t.Run("-pin adds the pin tag to the indexed note and confirms", func(t *testing.T) {
		path := writeFixture(t)
		var out strings.Builder
		if err := run(config{file: path, pin: true}, "0", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), "Pinned Alpha\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
		saved := loadNotes(t, path)
		if !hasPin(saved[0]) {
			t.Errorf("first note %q missing pin tag in saved file: %+v", saved[0].Name, saved)
		}
		for _, i := range []int{1, 2, 3} {
			if hasPin(saved[i]) {
				t.Errorf("note %q should not be pinned: %+v", saved[i].Name, saved[i])
			}
		}
	})

	t.Run("-pin with slice selector pins every selected note", func(t *testing.T) {
		path := writeFixture(t)
		var out strings.Builder
		// Slices use 0-based Go semantics: 1:2 selects matches[1:2] = Bravo.
		if err := run(config{file: path, pin: true}, "1:2", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), "Pinned Bravo\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
		saved := loadNotes(t, path)
		if !hasPin(saved[1]) {
			t.Errorf("Bravo should be pinned: %+v", saved)
		}
		if hasPin(saved[0]) || hasPin(saved[2]) || hasPin(saved[3]) {
			t.Errorf("only Bravo should be pinned: %+v", saved)
		}
	})

	t.Run("-pin is idempotent", func(t *testing.T) {
		path := writeFixture(t)
		if err := run(config{file: path, pin: true}, "0", io.Discard); err != nil {
			t.Fatalf("first run() error = %v", err)
		}
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		var out strings.Builder
		if err := run(config{file: path, pin: true}, "0", &out); err != nil {
			t.Fatalf("second run() error = %v", err)
		}
		if got, want := out.String(), "No change: Alpha already pinned\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Errorf("file changed on idempotent re-pin:\nbefore: %s\nafter: %s", before, after)
		}
	})

	t.Run("-unpin removes the pin tag", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "infols.yaml")
		pinned := `- Name: Alpha
  Tags: [ "foo", "pin" ]
  Description: apple note
  Note: first foo body
`
		if err := os.WriteFile(path, []byte(pinned), 0o600); err != nil {
			t.Fatalf("writing fixture: %v", err)
		}
		var out strings.Builder
		if err := run(config{file: path, unpin: true}, "0", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), "Unpinned Alpha\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
		saved := loadNotes(t, path)
		if hasPin(saved[0]) {
			t.Errorf("note should not be pinned after -unpin: %+v", saved[0])
		}
		if !strings.Contains(saved[0].Tags[0], "foo") {
			t.Errorf("other tags should be preserved: %+v", saved[0])
		}
	})

	t.Run("-unpin on an unpinned note is a no-op", func(t *testing.T) {
		path := writeFixture(t)
		var out strings.Builder
		if err := run(config{file: path, unpin: true}, "0", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if got, want := out.String(), "No change: Alpha already unpinned\n"; got != want {
			t.Errorf("run() output = %q, want %q", got, want)
		}
	})

	t.Run("-pin without a selector fails", func(t *testing.T) {
		path := writeFixture(t)
		var out strings.Builder
		err := run(config{file: path, pin: true}, "", &out)
		if err == nil || !strings.Contains(err.Error(), "requires an index or slice argument") {
			t.Errorf("run() error = %v, want selector-required error", err)
		}
		if out.Len() != 0 {
			t.Errorf("run() wrote %q, want no output", out.String())
		}
	})

	t.Run("-pin with out-of-range selector fails without writing", func(t *testing.T) {
		path := writeFixture(t)
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if err := run(config{file: path, pin: true}, "9", io.Discard); err == nil {
			t.Fatal("run() error = nil, want out-of-range error")
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Errorf("file changed on failed -pin:\nbefore: %s\nafter: %s", before, after)
		}
	})

	t.Run("pinned notes are listable with -tag pin", func(t *testing.T) {
		path := writeFixture(t)
		if err := run(config{file: path, pin: true}, "0", io.Discard); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		var out strings.Builder
		if err := run(config{file: path, tag: repeatableFlag{"pin"}}, "", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		got := out.String()
		if !strings.Contains(got, "Alpha") {
			t.Errorf("pinned listing missing Alpha:\n%s", got)
		}
		if strings.Contains(got, "Bravo") {
			t.Errorf("pinned listing should not contain Bravo:\n%s", got)
		}
	})
}

// stubVSCodeOpener replaces execCommand for the duration of the test, records
// each invocation, and returns a no-op command so VS Code is never launched.
func stubVSCodeOpener(t *testing.T, calls *[]string) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		*calls = append(*calls, append([]string{name}, args...)...)
		return exec.Command("/usr/bin/true")
	}
}

func TestRunDefaultMarkdown(t *testing.T) {
	t.Run("single index opens just that note in VS Code by default", func(t *testing.T) {
		var calls []string
		stubVSCodeOpener(t, &calls)

		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}}, "1", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}

		path := strings.TrimSpace(out.String())
		base := filepath.Base(path)
		if !strings.HasPrefix(base, "infols-") || !strings.HasSuffix(base, ".md") {
			t.Fatalf("temp file name %q does not match infols-*.md pattern", base)
		}
		t.Cleanup(func() { _ = os.Remove(path) })
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		want := "# Bravo\n\n**Tags:** foo, bar\n\nsecond foo body\n"
		if got := string(data); got != want {
			t.Errorf("markdown file =\n%q\nwant\n%q", got, want)
		}

		if len(calls) != 2 || calls[0] != "code" || calls[1] != path {
			t.Errorf("execCommand calls = %v, want [code %s]", calls, path)
		}
	})

	t.Run("slice selector opens each selected note as a section in VS Code", func(t *testing.T) {
		var calls []string
		stubVSCodeOpener(t, &calls)

		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}}, "1:2", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}

		path := strings.TrimSpace(out.String())
		t.Cleanup(func() { _ = os.Remove(path) })
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		got := string(data)
		if !strings.Contains(got, "second foo body") {
			t.Errorf("markdown file missing selected note body:\n%s", got)
		}
		if strings.Contains(got, "first foo body") || strings.Contains(got, "fourth foo body") {
			t.Errorf("markdown file should contain only the sliced note:\n%s", got)
		}
	})

	t.Run("-stdout with a selector prints details without opening VS Code", func(t *testing.T) {
		var calls []string
		stubVSCodeOpener(t, &calls)

		var out strings.Builder
		if err := run(config{file: writeFixture(t), query: repeatableFlag{"foo"}, stdout: true}, "1", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		want := "Name: Bravo\nTags: foo, bar\nDescription: banana note\nNote:\nsecond foo body\n"
		if got := out.String(); got != want {
			t.Errorf("run() output =\n%q\nwant\n%q", got, want)
		}
		if len(calls) != 0 {
			t.Errorf("execCommand calls = %v, want none", calls)
		}
	})
}

func TestMarkdownContents(t *testing.T) {
	t.Run("multiple notes are separated by horizontal rules", func(t *testing.T) {
		selected := []notes.Note{
			{Name: "One", Tags: []string{"a"}, Note: "first body"},
			{Name: "Two", Note: "second body"},
		}
		got := markdownContents(selected)
		want := "# One\n\n**Tags:** a\n\nfirst body\n\n---\n\n# Two\n\nsecond body\n"
		if got != want {
			t.Errorf("markdownContents() =\n%q\nwant\n%q", got, want)
		}
	})
}

package main

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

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
			want: config{query: "foo"},
		},
		{
			name: "all filters",
			argv: []string{"-f", "q", "-name", "n", "-tag", "t", "-note", "b"},
			want: config{query: "q", name: "n", tag: "t", note: "b"},
		},
		{
			name: "yaml and file flags",
			argv: []string{"-yaml", "-file", "custom.yaml"},
			want: config{asYAML: true, file: "custom.yaml"},
		},
		{
			name: "flags with positional args",
			argv: []string{"-f", "foo", "3"},
			want: config{query: "foo", args: []string{"3"}},
		},
		{
			name: "double dash stops parsing",
			argv: []string{"-f", "foo", "--", "-yaml"},
			want: config{query: "foo", args: []string{"-yaml"}},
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
			cfg:     config{query: "zzz"},
			wantErr: `no notes match the given filters in`,
		},
		{
			name:    "no match with index selector",
			content: sample,
			cfg:     config{name: "zzz"},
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
	err := run(config{file: path, name: "zzz"}, "1", io.Discard)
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
		{name: "first index", args: []string{"1"}, want: "1"},
		{name: "zero index", args: []string{"0"}, wantErr: true},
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

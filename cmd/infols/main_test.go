package main

import (
	"io"
	"reflect"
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

func TestParseSelector(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "no positional args", args: nil, want: ""},
		{name: "single index", args: []string{"3"}, want: "3"},
		{name: "zero index", args: []string{"0"}, want: "0"},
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

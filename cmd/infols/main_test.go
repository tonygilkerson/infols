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

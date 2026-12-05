package notes

import (
	"strings"
	"testing"
)



func TestSelect(t *testing.T) {
	notes := []Note{
		makeNote("Note 0", "First note", "content 0", "tag1"),
		makeNote("Note 1", "Second note", "content 1", "tag2"),
		makeNote("Note 2", "Third note", "content 2", "tag3"),
		makeNote("Note 3", "Fourth note", "content 3", "tag4"),
		makeNote("Note 4", "Fifth note", "content 4", "tag5"),
	}

	tests := []struct {
		name       string
		selector   string
		wantLen    int
		wantSingle bool
		wantErr    bool
		errorMsg   string
	}{
		{
			name:       "empty selector returns all",
			selector:   "",
			wantLen:    5,
			wantSingle: false,
		},
		{
			name:       "single index 0",
			selector:   "0",
			wantLen:    1,
			wantSingle: true,
		},
		{
			name:       "single index middle",
			selector:   "2",
			wantLen:    1,
			wantSingle: true,
		},
		{
			name:       "single index last",
			selector:   "4",
			wantLen:    1,
			wantSingle: true,
		},
		{
			name:    "slice :3 first three",
			selector: ":3",
			wantLen: 3,
		},
		{
			name:    "slice 3: end from index 3",
			selector: "3:",
			wantLen: 2,
		},
		{
			name:    "slice 1:4 middle range",
			selector: "1:4",
			wantLen: 3,
		},
		{
			name:    "slice 0:5 full slice",
			selector: "0:5",
			wantLen: 5,
		},
		{
			name:    "slice : end defaults to len",
			selector: ":",
			wantLen: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, single, err := Select(notes, tt.selector)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Select() expected error, got nil")
				}
				if tt.errorMsg != "" && !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Select() error = %v, want error containing %q", err, tt.errorMsg)
				}
				return
			}

			if err != nil {
				t.Fatalf("Select() unexpected error = %v", err)
			}

			if len(result) != tt.wantLen {
				t.Errorf("Select() got %d results, want %d", len(result), tt.wantLen)
			}

			if single != tt.wantSingle {
				t.Errorf("Select() single = %v, want %v", single, tt.wantSingle)
			}
		})
	}
}

func TestSelect_Errors(t *testing.T) {
	notes := []Note{
		makeNote("Note 0", "First note", "content 0", "tag1"),
		makeNote("Note 1", "Second note", "content 1", "tag2"),
	}

	tests := []struct {
		name     string
		selector string
		wantErr  bool
		errorMsg string
	}{
		{
			name:     "negative index",
			selector: "-1",
			wantErr:  true,
		},
		{
			name:     "out of range index",
			selector: "5",
			wantErr:  true,
		},
		{
			name:     "invalid slice start greater than end",
			selector: "4:1",
			wantErr:  true,
		},
		{
			name:     "negative slice start",
			selector: "-1:3",
			wantErr:  true,
		},
		{
			name:     "negative slice end",
			selector: "1:-2",
			wantErr:  true,
		},
		{
			name:     "out of range slice start",
			selector: "5:",
			wantErr:  true,
		},
		{
			name:     "out of range slice end",
			selector: "1:10",
			wantErr:  true,
		},
		{
			name:     "invalid non-numeric selector",
			selector: "abc",
			wantErr:  true,
		},
		{
			name:     "malformed slice with three parts",
			selector: "1:2:3",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Select(notes, tt.selector)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Select() expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.errorMsg) && tt.errorMsg != "" {
					t.Logf("Note: error message does not contain %q (got: %v)", tt.errorMsg, err)
				}
			} else {
				if err != nil {
					t.Fatalf("Select() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestSelect_EmptyNotes(t *testing.T) {
	notes := []Note{}

	tests := []struct {
		name     string
		selector string
		wantLen  int
		wantErr  bool
	}{
		{
			name:    "empty selector on empty notes",
			selector: "",
			wantLen: 0,
		},
		{
			name:    "single index on empty notes",
			selector: "0",
			wantErr: true,
		},
		{
			name:    "slice :0 on empty notes",
			selector: ":0",
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, _, err := Select(notes, tt.selector)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Select() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("Select() unexpected error = %v", err)
				}
				if len(result) != tt.wantLen {
					t.Errorf("Select() got %d results, want %d", len(result), tt.wantLen)
				}
			}
		})
	}
}

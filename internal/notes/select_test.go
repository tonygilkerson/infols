package notes

import "testing"

func TestSelect(t *testing.T) {
	notes := []Note{
		makeNote("One", "first", "body one", "a"),
		makeNote("Two", "second", "body two", "b"),
		makeNote("Three", "third", "body three", "c"),
	}

	tests := []struct {
		name      string
		selector  string
		wantLen   int
		wantNames []string
		wantOne   bool
		wantErr   bool
	}{
		{name: "empty selector returns all", selector: "", wantLen: 3, wantNames: []string{"One", "Two", "Three"}},
		{name: "single first item", selector: "1", wantLen: 1, wantNames: []string{"One"}, wantOne: true},
		{name: "single middle item", selector: "2", wantLen: 1, wantNames: []string{"Two"}, wantOne: true},
		{name: "single last item", selector: "3", wantLen: 1, wantNames: []string{"Three"}, wantOne: true},
		{name: "slice start:end", selector: "1:3", wantLen: 2, wantNames: []string{"Two", "Three"}},
		{name: "slice :end", selector: ":2", wantLen: 2, wantNames: []string{"One", "Two"}},
		{name: "slice start:", selector: "1:", wantLen: 2, wantNames: []string{"Two", "Three"}},
		{name: "slice all omitted", selector: ":", wantLen: 3, wantNames: []string{"One", "Two", "Three"}},
		{name: "empty slice", selector: "2:2", wantLen: 0},
		{name: "index out of range", selector: "4", wantErr: true},
		{name: "zero index", selector: "0", wantErr: true},
		{name: "negative index", selector: "-1", wantErr: true},
		{name: "slice end out of range", selector: ":4", wantErr: true},
		{name: "slice start out of range", selector: "4:", wantErr: true},
		{name: "start after end", selector: "2:1", wantErr: true},
		{name: "negative bound", selector: "-1:2", wantErr: true},
		{name: "non-numeric bound", selector: "a:b", wantErr: true},
		{name: "multiple colons", selector: "1:2:3", wantErr: true},
		{name: "non-integer index", selector: "1.5", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, single, err := Select(notes, tt.selector)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Select(%q) error = %v, wantErr %v", tt.selector, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if single != tt.wantOne {
				t.Errorf("Select(%q) single = %v, want %v", tt.selector, single, tt.wantOne)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("Select(%q) returned %d notes, want %d", tt.selector, len(got), tt.wantLen)
			}
			for i, want := range tt.wantNames {
				if got[i].Name != want {
					t.Errorf("Select(%q)[%d] = %q, want %q", tt.selector, i, got[i].Name, want)
				}
			}
		})
	}
}

func TestSelectEmptySlice(t *testing.T) {
	got, single, err := Select(nil, "1")
	if err == nil {
		t.Fatalf("Select on empty slice should return error, got %v", got)
	}
	if single {
		t.Error("single should be false on error")
	}
}

package notes

import "testing"

func TestFilter(t *testing.T) {
	notes := []Note{
		makeNote("Go Command", "A go command", "go run main.go", "go", "cli"),
		makeNote("Python Script", "A python script", "python3 app.py", "python", "script"),
		makeNote("Docker Run", "Run a container", "docker run -it image", "docker", "container"),
	}

	tests := []struct {
		name    string
		opts    FilterOptions
		wantLen int
	}{
		{
			name:    "empty filters returns all",
			opts:    FilterOptions{},
			wantLen: 3,
		},
		{
			name:    "single name filter",
			opts:    FilterOptions{Name: []string{"go"}},
			wantLen: 1,
		},
		{
			name:    "single tag filter",
			opts:    FilterOptions{Tag: []string{"docker"}},
			wantLen: 1,
		},
		{
			name:    "single note filter",
			opts:    FilterOptions{Note: []string{"run"}},
			wantLen: 2,
		},
		{
			name:    "single query filter",
			opts:    FilterOptions{Query: []string{"script"}},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(notes, tt.opts)
			if len(result) != tt.wantLen {
				t.Errorf("Filter() got %d results, want %d", len(result), tt.wantLen)
			}
		})
	}
}

func TestFilter_CaseInsensitivity(t *testing.T) {
	notes := []Note{
		makeNote("Go Command", "A Go command", "go run main.go", "GO", "CLI"),
	}

	tests := []struct {
		name    string
		opts    FilterOptions
		wantLen int
	}{
		{
			name:    "lowercase query matches uppercase",
			opts:    FilterOptions{Query: []string{"go"}},
			wantLen: 1,
		},
		{
			name:    "uppercase query matches lowercase",
			opts:    FilterOptions{Name: []string{"GO"}},
			wantLen: 1,
		},
		{
			name:    "mixed case tag filter",
			opts:    FilterOptions{Tag: []string{"clI"}},
			wantLen: 1,
		},
		{
			name:    "mixed case note filter",
			opts:    FilterOptions{Note: []string{"RUN"}},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(notes, tt.opts)
			if len(result) != tt.wantLen {
				t.Errorf("Filter() got %d results, want %d", len(result), tt.wantLen)
			}
		})
	}
}

func TestFilter_AndSemantics(t *testing.T) {
	notes := []Note{
		makeNote("Go Docker", "A go docker command", "go run main.go", "go", "docker"),
		makeNote("Python Go", "A python go script", "python3 app.py", "python", "go"),
		makeNote("Docker Only", "Just docker", "docker run image", "docker"),
	}

	tests := []struct {
		name    string
		opts    FilterOptions
		wantLen int
	}{
		{
			name:    "combined name and tag filter",
			opts:    FilterOptions{Name: []string{"go"}, Tag: []string{"docker"}},
			wantLen: 1,
		},
		{
			name:    "combined query and note filter",
			opts:    FilterOptions{Query: []string{"python"}, Note: []string{"app"}},
			wantLen: 1,
		},
		{
			name:    "all three filters - no match",
			opts:    FilterOptions{Name: []string{"go"}, Tag: []string{"docker"}, Note: []string{"python"}},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(notes, tt.opts)
			if len(result) != tt.wantLen {
				t.Errorf("Filter() got %d results, want %d", len(result), tt.wantLen)
			}
		})
	}
}

func TestFilter_ZeroMatch(t *testing.T) {
	notes := []Note{
		makeNote("Test Note", "A test note", "test content", "test"),
	}

	result := Filter(notes, FilterOptions{Query: []string{"nonexistent123"}})
	if len(result) != 0 {
		t.Errorf("Filter() got %d results for non-matching query, want 0", len(result))
	}

	result = Filter(notes, FilterOptions{Name: []string{"doesnotexist"}, Tag: []string{"nope"}, Note: []string{"nothing"}})
	if len(result) != 0 {
		t.Errorf("Filter() got %d results for multiple non-matching filters, want 0", len(result))
	}
}

func TestFilter_SpecialCharacters(t *testing.T) {
	notes := []Note{
		makeNote("Special!@# Command", "Has $pecial chars", "echo \"hello world\"", "test-tag", "another.tag"),
	}

	tests := []struct {
		name    string
		opts    FilterOptions
		wantLen int
	}{
		{
			name:    "filter with hyphen in tag",
			opts:    FilterOptions{Tag: []string{"test"}},
			wantLen: 1,
		},
		{
			name:    "filter with period in tag",
			opts:    FilterOptions{Tag: []string{"tag"}},
			wantLen: 1,
		},
		{
			name:    "filter with special chars in description",
			opts:    FilterOptions{Query: []string{"$pecial"}},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(notes, tt.opts)
			if len(result) != tt.wantLen {
				t.Errorf("Filter() got %d results, want %d", len(result), tt.wantLen)
			}
		})
	}
}

func TestFilter_RepeatedValues(t *testing.T) {
	notes := []Note{
		makeNote("Alpha", "apple note", "first body", "foo", "bar"),
		makeNote("Bravo", "banana note", "second body", "foo"),
		makeNote("Charlie", "cherry body apple", "third body", "baz"),
	}

	tests := []struct {
		name    string
		opts    FilterOptions
		wantLen int
	}{
		{
			name:    "repeated query values ANDed",
			opts:    FilterOptions{Query: []string{"foo", "apple"}},
			wantLen: 1, // only Alpha has both
		},
		{
			name:    "repeated query values with no common note",
			opts:    FilterOptions{Query: []string{"foo", "cherry"}},
			wantLen: 0,
		},
		{
			name:    "repeated name values ANDed",
			opts:    FilterOptions{Name: []string{"a", "p"}},
			wantLen: 1, // "Alpha" contains both "a" and "p"
		},
		{
			name:    "repeated tag values ANDed",
			opts:    FilterOptions{Tag: []string{"foo", "bar"}},
			wantLen: 1,
		},
		{
			name:    "repeated note values ANDed",
			opts:    FilterOptions{Note: []string{"first", "body"}},
			wantLen: 1,
		},
		{
			name:    "mixed query and repeated name values",
			opts:    FilterOptions{Query: []string{"banana"}, Name: []string{"b", "v"}},
			wantLen: 1, // Bravo
		},
		{
			name:    "empty strings among repeated values are ignored",
			opts:    FilterOptions{Query: []string{"", "foo"}, Name: []string{"", ""}},
			wantLen: 2, // Alpha and Bravo match "foo"
		},
		{
			name:    "repeated query values matching different fields of the same note",
			opts:    FilterOptions{Query: []string{"Alpha", "bar"}},
			wantLen: 1, // "Alpha" in Name and "bar" in Tags of the same note
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(notes, tt.opts)
			if len(result) != tt.wantLen {
				t.Errorf("Filter() got %d results, want %d", len(result), tt.wantLen)
			}
		})
	}
}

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
			opts:    FilterOptions{Name: "go"},
			wantLen: 1,
		},
		{
			name:    "single tag filter",
			opts:    FilterOptions{Tag: "docker"},
			wantLen: 1,
		},
		{
			name:    "single note filter",
			opts:    FilterOptions{Note: "run"},
			wantLen: 2,
		},
		{
			name:    "single query filter",
			opts:    FilterOptions{Query: "script"},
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
			opts:    FilterOptions{Query: "go"},
			wantLen: 1,
		},
		{
			name:    "uppercase query matches lowercase",
			opts:    FilterOptions{Name: "GO"},
			wantLen: 1,
		},
		{
			name:    "mixed case tag filter",
			opts:    FilterOptions{Tag: "clI"},
			wantLen: 1,
		},
		{
			name:    "mixed case note filter",
			opts:    FilterOptions{Note: "RUN"},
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
			opts:    FilterOptions{Name: "go", Tag: "docker"},
			wantLen: 1,
		},
		{
			name:    "combined query and note filter",
			opts:    FilterOptions{Query: "python", Note: "app"},
			wantLen: 1,
		},
		{
			name:    "all three filters - no match",
			opts:    FilterOptions{Name: "go", Tag: "docker", Note: "python"},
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

	result := Filter(notes, FilterOptions{Query: "nonexistent123"})
	if len(result) != 0 {
		t.Errorf("Filter() got %d results for non-matching query, want 0", len(result))
	}

	result = Filter(notes, FilterOptions{Name: "doesnotexist", Tag: "nope", Note: "nothing"})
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
			opts:    FilterOptions{Tag: "test"},
			wantLen: 1,
		},
		{
			name:    "filter with period in tag",
			opts:    FilterOptions{Tag: "tag"},
			wantLen: 1,
		},
		{
			name:    "filter with special chars in description",
			opts:    FilterOptions{Query: "$pecial"},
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

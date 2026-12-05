package notes

import (
	"os"
	"path/filepath"
	"testing"
)

// makeNote is a test helper to create Note structs concisely.
func makeNote(name, desc, body string, tags ...string) Note {
	return Note{
		Name:        name,
		Tags:        tags,
		Description: desc,
		Note:        body,
	}
}

func TestLoadFile_Valid(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantLen int
	}{
		{
			name:    "sample.yaml",
			file:    filepath.Join("testdata", "sample.yaml"),
			wantLen: 2,
		},
		{
			name:    "infols.yaml",
			file:    filepath.Join("testdata", "infols.yaml"),
			wantLen: 8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notes, err := LoadFile(tt.file)
			if err != nil {
				t.Fatalf("LoadFile() error = %v", err)
			}
			if len(notes) != tt.wantLen {
				t.Errorf("LoadFile() got %d notes, want %d", len(notes), tt.wantLen)
			}
		})
	}
}

func TestLoadFile_MissingField(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.yaml")

	content := `- Name: NoTags
  Description: Has no tags field
  Note: Simple note

- Name: EmptyDescription
  Tags: [ "tag1" ]
  Note: Another note with empty description`

	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	notes, err := LoadFile(testFile)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if len(notes) != 2 {
		t.Errorf("LoadFile() got %d notes, want 2", len(notes))
		return
	}

	if notes[0].Name != "NoTags" {
		t.Errorf("Note[0].Name = %q, want %q", notes[0].Name, "NoTags")
	}
	if len(notes[0].Tags) != 0 {
		t.Errorf("Note[0].Tags length = %d, want 0", len(notes[0].Tags))
	}

	if notes[1].Name != "EmptyDescription" {
		t.Errorf("Note[1].Name = %q, want %q", notes[1].Name, "EmptyDescription")
	}
	if notes[1].Description != "" {
		t.Errorf("Note[1].Description = %q, want empty string", notes[1].Description)
	}
}

func TestLoadFile_InvalidYAML(t *testing.T) {
	t.Parallel()

	_, err := LoadFile(filepath.Join("testdata", "invalid.yaml"))
	if err == nil {
		t.Fatal("LoadFile() expected error for invalid YAML, got nil")
	}
}

func TestLoadFile_FileNotFound(t *testing.T) {
	t.Parallel()

	_, err := LoadFile("/nonexistent/path/to/file.yaml")
	if err == nil {
		t.Fatal("LoadFile() expected error for missing file, got nil")
	}
}

func TestLoadFile_EmptyFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "empty.yaml")

	if err := os.WriteFile(testFile, []byte(""), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	notes, err := LoadFile(testFile)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if len(notes) != 0 {
		t.Errorf("LoadFile() got %d notes for empty file, want 0", len(notes))
	}
}

func TestResolvePath_FlagPrecedence(t *testing.T) {

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "flag-file.yaml")

	if err := os.WriteFile(testFile, []byte("- Name: Test\n  Tags: []\n  Description: test\n  Note: content"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	path, err := ResolvePath(testFile)
	if err != nil {
		t.Fatalf("ResolvePath() error = %v", err)
	}
	if path != testFile {
		t.Errorf("ResolvePath() got %q, want %q", path, testFile)
	}
}

func TestResolvePath_EnvVarPrecedence(t *testing.T) {

	tmpDir := t.TempDir()
	flagFile := filepath.Join(tmpDir, "flag.yaml")
	envFile := filepath.Join(tmpDir, "env.yaml")

	os.WriteFile(flagFile, []byte("flag"), 0644)
	os.WriteFile(envFile, []byte("env"), 0644)

	origEnv := os.Getenv("INFOLS_FILE")
	defer os.Setenv("INFOLS_FILE", origEnv)
	os.Setenv("INFOLS_FILE", envFile)

	path, err := ResolvePath("")
	if err != nil {
		t.Fatalf("ResolvePath() error = %v", err)
	}
	if path != envFile {
		t.Errorf("ResolvePath() got %q, want %q (env var should override CWD)", path, envFile)
	}
}

func TestResolvePath_CwdFallback(t *testing.T) {
	tmpDir := t.TempDir()
	cwdFile := filepath.Join(tmpDir, "infols.yaml")

	content := []byte("- Name: CWD\n  Tags: []\n  Description: cwd test\n  Note: content\n")
	if err := os.WriteFile(cwdFile, content, 0644); err != nil {
		t.Fatalf("write cwd fixture: %v", err)
	}

	t.Chdir(tmpDir)
	t.Setenv("INFOLS_FILE", "")

	got, err := ResolvePath("")
	if err != nil {
		t.Fatalf("ResolvePath(\"\") unexpected error: %v", err)
	}

	resolvedGot, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", got, err)
	}
	resolvedWant, err := filepath.EvalSymlinks(cwdFile)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", cwdFile, err)
	}

	if resolvedGot != resolvedWant {
		t.Errorf("ResolvePath(\"\") = %q (resolved %q), want %q (resolved %q)", got, resolvedGot, cwdFile, resolvedWant)
	}
}

func TestResolvePath_UserConfigFallback(t *testing.T) {
	tmpDir := t.TempDir()
	userConfigFile := filepath.Join(tmpDir, ".config", "infols", "infols.yaml")

	if err := os.MkdirAll(filepath.Dir(userConfigFile), 0755); err != nil {
		t.Fatalf("create user config dir: %v", err)
	}

	content := []byte("- Name: UserConfig\n  Tags: []\n  Description: user config test\n  Note: content\n")
	if err := os.WriteFile(userConfigFile, content, 0644); err != nil {
		t.Fatalf("write user config fixture: %v", err)
	}

	t.Setenv("INFOLS_FILE", "")
	t.Setenv("HOME", tmpDir)
	t.Chdir(tmpDir)

	got, err := ResolvePath("")
	if err != nil {
		t.Fatalf("ResolvePath(\"\") unexpected error: %v", err)
	}

	resolvedGot, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", got, err)
	}
	resolvedWant, err := filepath.EvalSymlinks(userConfigFile)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", userConfigFile, err)
	}

	if resolvedGot != resolvedWant {
		t.Errorf("ResolvePath(\"\") = %q (resolved %q), want %q (resolved %q)", got, resolvedGot, userConfigFile, resolvedWant)
	}
}

func TestResolvePath_NoFileFound(t *testing.T) {
	tmpDir := t.TempDir()

	t.Setenv("INFOLS_FILE", "")
	t.Setenv("HOME", tmpDir)
	t.Chdir(tmpDir)

	if _, err := ResolvePath(""); err == nil {
		t.Fatal("ResolvePath(\"\") expected error when no file found, got nil")
	}
}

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

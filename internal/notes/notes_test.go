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


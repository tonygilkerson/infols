package notes

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

func TestAddTag(t *testing.T) {
	tests := []struct {
		name        string
		note        Note
		tag         string
		wantChanged bool
		wantTags    []string
	}{
		{
			name:        "add tag to nil tags",
			note:        Note{Name: "a"},
			tag:         "pin",
			wantChanged: true,
			wantTags:    []string{"pin"},
		},
		{
			name:        "add tag to existing tags",
			note:        makeNote("a", "", "", "foo"),
			tag:         "pin",
			wantChanged: true,
			wantTags:    []string{"foo", "pin"},
		},
		{
			name:        "add duplicate tag is a no-op",
			note:        makeNote("a", "", "", "pin"),
			tag:         "pin",
			wantChanged: false,
			wantTags:    []string{"pin"},
		},
		{
			name:        "add case-insensitive duplicate tag is a no-op",
			note:        makeNote("a", "", "", "PIN"),
			tag:         "pin",
			wantChanged: false,
			wantTags:    []string{"PIN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := tt.note
			changed := AddTag(&note, tt.tag)
			if changed != tt.wantChanged {
				t.Errorf("AddTag() changed = %v, want %v", changed, tt.wantChanged)
			}
			if !reflect.DeepEqual(note.Tags, tt.wantTags) {
				t.Errorf("AddTag() tags = %v, want %v", note.Tags, tt.wantTags)
			}
		})
	}
}

func TestRemoveTag(t *testing.T) {
	tests := []struct {
		name        string
		note        Note
		tag         string
		wantChanged bool
		wantTags    []string
	}{
		{
			name:        "remove existing tag",
			note:        makeNote("a", "", "", "foo", "pin"),
			tag:         "pin",
			wantChanged: true,
			wantTags:    []string{"foo"},
		},
		{
			name:        "remove only tag leaves empty list",
			note:        makeNote("a", "", "", "pin"),
			tag:         "pin",
			wantChanged: true,
			wantTags:    []string{},
		},
		{
			name:        "remove case-insensitive match",
			note:        makeNote("a", "", "", "PIN"),
			tag:         "pin",
			wantChanged: true,
			wantTags:    []string{},
		},
		{
			name:        "remove absent tag is a no-op",
			note:        makeNote("a", "", "", "foo"),
			tag:         "pin",
			wantChanged: false,
			wantTags:    []string{"foo"},
		},
		{
			name:        "remove tag from nil tags is a no-op",
			note:        Note{Name: "a"},
			tag:         "pin",
			wantChanged: false,
			wantTags:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := tt.note
			changed := RemoveTag(&note, tt.tag)
			if changed != tt.wantChanged {
				t.Errorf("RemoveTag() changed = %v, want %v", changed, tt.wantChanged)
			}
			if len(note.Tags) != len(tt.wantTags) {
				t.Errorf("RemoveTag() tags = %v, want %v", note.Tags, tt.wantTags)
				return
			}
			for i := range note.Tags {
				if note.Tags[i] != tt.wantTags[i] {
					t.Errorf("RemoveTag() tags = %v, want %v", note.Tags, tt.wantTags)
					return
				}
			}
		})
	}
}

func TestSaveFile(t *testing.T) {
	t.Run("round trip preserves notes", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "infols.yaml")
		if err := os.WriteFile(path, []byte("- Name: placeholder\n  Note: x\n"), 0o600); err != nil {
			t.Fatalf("writing placeholder: %v", err)
		}
		want := []Note{
			makeNote("Alpha", "apple", "body one", "foo"),
			makeNote("Bravo", "banana", "body two", "bar"),
		}
		if err := SaveFile(path, want); err != nil {
			t.Fatalf("SaveFile() error = %v", err)
		}
		got, err := LoadFile(path)
		if err != nil {
			t.Fatalf("LoadFile() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("round trip = %+v, want %+v", got, want)
		}
	})

	t.Run("preserves original file permissions", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "infols.yaml")
		if err := os.WriteFile(path, []byte("- Name: placeholder\n  Note: x\n"), 0o600); err != nil {
			t.Fatalf("writing placeholder: %v", err)
		}
		if err := SaveFile(path, []Note{makeNote("Alpha", "", "body")}); err != nil {
			t.Fatalf("SaveFile() error = %v", err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("file mode = %v, want 0600", info.Mode().Perm())
		}
	})

	t.Run("leaves no temp files behind", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "infols.yaml")
		if err := os.WriteFile(path, []byte("- Name: placeholder\n  Note: x\n"), 0o600); err != nil {
			t.Fatalf("writing placeholder: %v", err)
		}
		if err := SaveFile(path, []Note{makeNote("Alpha", "", "body")}); err != nil {
			t.Fatalf("SaveFile() error = %v", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir() error = %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "infols.yaml" {
			t.Errorf("directory contains %v, want only infols.yaml", entries)
		}
	})

	t.Run("missing file errors with path context", func(t *testing.T) {
		err := SaveFile(filepath.Join(t.TempDir(), "missing.yaml"), []Note{{Name: "Alpha"}})
		if err == nil || !strings.Contains(err.Error(), "missing.yaml") {
			t.Errorf("SaveFile() error = %v, want error mentioning the path", err)
		}
	})
}

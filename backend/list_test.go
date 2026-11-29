package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListDir(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.md", "a.png", "Folder"} {
		path := filepath.Join(dir, name)
		if name == "Folder" {
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result, apiErr := listDir(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != dir {
		t.Errorf("path = %q", result.Path)
	}
	if len(result.Entries) != 3 {
		t.Fatalf("entries = %d", len(result.Entries))
	}
	// os.ReadDir returns names in sorted order.
	if result.Entries[0].Name != "Folder" || result.Entries[1].Name != "a.png" || result.Entries[2].Name != "b.md" {
		t.Fatalf("order = %+v", result.Entries)
	}
	if result.Entries[0].Kind != KindDir || result.Entries[1].Kind != KindImage || result.Entries[2].Kind != KindText {
		t.Fatalf("kinds = %+v", result.Entries)
	}
	if result.Entries[1].Path != filepath.Join(dir, "a.png") {
		t.Fatalf("entry path = %q", result.Entries[1].Path)
	}
}

func TestListDirMissingPath(t *testing.T) {
	if _, err := listDir(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

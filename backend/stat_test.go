package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatPaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, apiErr := statPaths([]string{file, filepath.Join(dir, "missing")})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Stats) != 2 {
		t.Fatalf("stats = %d", len(result.Stats))
	}
	if result.Stats[0].Size != 5 || result.Stats[0].Error != "" {
		t.Fatalf("file stat = %+v", result.Stats[0])
	}
	if result.Stats[0].Modified <= 0 {
		t.Fatalf("missing mtime: %+v", result.Stats[0])
	}
	if result.Stats[1].Error == "" {
		t.Fatal("missing path did not report an error")
	}
}

func TestStatPathsIncludesProperties(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, apiErr := statPaths([]string{file, dir})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Stats) != 2 {
		t.Fatalf("stats = %d", len(result.Stats))
	}

	one := result.Stats[0]
	if one.Kind != "file" || one.Files != 0 || one.Folders != 0 {
		t.Fatalf("file stat = %+v", one)
	}
	if one.Owner == "" || one.Group == "" || one.Permissions == "" {
		t.Fatalf("missing identity fields: %+v", one)
	}

	folder := result.Stats[1]
	if folder.Kind != "dir" || folder.Files != 1 || folder.Folders != 1 {
		t.Fatalf("folder stat = %+v", folder)
	}
}

func TestStatPathsRequiresAtLeastOnePath(t *testing.T) {
	if _, err := statPaths(nil); err == nil {
		t.Fatal("expected bad_request")
	}
}

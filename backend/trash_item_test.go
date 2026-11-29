package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func trashTestHome(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".local", "share", "Trash", "files")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return home, root
}

func TestDeleteTrashItemRemovesOneItem(t *testing.T) {
	_, root := trashTestHome(t)
	file := filepath.Join(root, "notes.txt")
	folder := filepath.Join(root, "old folder")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := deleteTrashItem(context.Background(), file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("file still present: %v", err)
	}

	if err := deleteTrashItem(context.Background(), folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatalf("folder still present: %v", err)
	}
}

func TestDeleteTrashItemRefusesOutsidePath(t *testing.T) {
	home, root := trashTestHome(t)
	outside := filepath.Join(home, "keep.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := deleteTrashItem(context.Background(), outside)
	if err == nil || err.Code != errBadTarget {
		t.Fatalf("expected bad_target, got %+v", err)
	}
	if _, statErr := os.Stat(outside); statErr != nil {
		t.Fatalf("outside file was touched: %v", statErr)
	}
	_ = root
}

func TestDeleteTrashItemRefusesSymlinkToOutside(t *testing.T) {
	home, root := trashTestHome(t)
	outside := filepath.Join(home, "outside")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(outside, "keep.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}

	err := deleteTrashItem(context.Background(), filepath.Join(link, "keep.txt"))
	if err == nil {
		t.Fatal("expected symlink escape to be refused")
	}
	if _, statErr := os.Stat(victim); statErr != nil {
		t.Fatalf("outside file was deleted through symlink: %v", statErr)
	}
}

func TestTrashPathResult(t *testing.T) {
	home, _ := trashTestHome(t)
	result, apiErr := Handle(Request{Cmd: "trashPath"})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	pathResult, ok := result.(TrashPathResult)
	if !ok {
		t.Fatalf("result = %T", result)
	}
	want := filepath.Join(home, ".local", "share", "Trash", "files")
	if pathResult.Path != want {
		t.Fatalf("path = %q, want %q", pathResult.Path, want)
	}
}

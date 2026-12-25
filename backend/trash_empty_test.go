// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestEmptyTrashUsesListedProfile(t *testing.T) {
	home, fallback := trashTestHome(t)
	inactive := makeTrashedItem(t, fallback, "same", "/inactive")
	data := filepath.Join(home, "Personal data")
	t.Setenv("XDG_DATA_HOME", data)
	files := filepath.Join(data, "Trash", "files")
	makeTrashedItem(t, files, "same", "/active")
	if err := os.Symlink(inactive, filepath.Join(files, "shortcut")); err != nil {
		t.Fatal(err)
	}
	writeTrashInfo(t, files, "shortcut", "[Trash Info]\nPath=/shortcut\n")
	folder := filepath.Join(files, "folder")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(folder, "a"), "nested")
	useFakeGio(t, func(context.Context, ...string) error {
		t.Fatal("the desktop service may use another profile")
		return nil
	})
	if err := emptyTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	checkBody(t, inactive, "payload")
	for _, dir := range []string{files, trashInfoDir(files)} {
		if items, err := os.ReadDir(dir); err != nil || len(items) != 0 {
			t.Fatalf("remaining in %q: %v, %v", dir, items, err)
		}
	}
}

func TestEmptyTrashRefusesChanges(t *testing.T) {
	for _, change := range []string{"added", "replaced", "moved root"} {
		t.Run(change, func(t *testing.T) {
			home, files := trashTestHome(t)
			first := makeTrashedItem(t, files, "one", "/original")
			batch, err := prepareTrashBatch(files, nil)
			if err != nil || batch == nil {
				t.Fatalf("snapshot: %v", err)
			}
			defer batch.close()
			if change == "moved root" {
				moved := filepath.Join(home, "saved")
				if err := os.Rename(files, moved); err != nil {
					t.Fatal(err)
				}
				if err := batch.remove(context.Background()); err == nil || err.Message != msgTrashChanged {
					t.Fatalf("moved root not reported: %v", err)
				}
				checkBody(t, filepath.Join(moved, "one"), "payload")
				return
			}
			newItem := filepath.Join(files, "new")
			if change == "replaced" {
				if err := os.Rename(first, filepath.Join(home, "saved")); err != nil {
					t.Fatal(err)
				}
				newItem = first
			}
			writeTestFile(t, newItem, "untouched")
			if err := batch.remove(context.Background()); err == nil || err.Message != msgTrashChanged {
				t.Fatalf("change not reported: %v", err)
			}
			checkBody(t, newItem, "untouched")
		})
	}
}

func TestEmptyTrashPreflightsAllRoots(t *testing.T) {
	home, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "keep", "/original")
	mount := t.TempDir()
	second := makeMountTrash(t, mount)
	writeMountinfo(t, home, mount)
	bad := filepath.Join(second, "bad\xff")
	writeTestFile(t, bad, "unsupported")
	if err := emptyTrash(context.Background()); err == nil || err.Message != msgTrashUnsupportedNames {
		t.Fatalf("unsupported name: %v", err)
	}
	checkBody(t, first, "payload")
	checkBody(t, bad, "unsupported")
	writeMountinfo(t, home, first)
	if err := emptyTrash(context.Background()); err == nil || err.Message != msgTrashFolder {
		t.Fatalf("nested mount: %v", err)
	}
	checkBody(t, first, "payload")
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestTrashDataHome(t *testing.T) {
	home, fallback := trashTestHome(t)
	data := filepath.Join(t.TempDir(), "Personal data Ω")
	custom := filepath.Join(data, "Trash", "files")
	for _, tc := range []struct{ setting, want string }{
		{"", fallback}, {"relative/data", fallback}, {"~/data", fallback},
		{data, custom}, {data + "//./", custom},
	} {
		t.Setenv("XDG_DATA_HOME", tc.setting)
		if got, err := trashFilesRoot(); err != nil || got != tc.want {
			t.Fatalf("setting %q: got %q, %v, want %q", tc.setting, got, err, tc.want)
		}
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatalf("resolving an unused Trash created a directory: %v", err)
	}
	t.Setenv("HOME", "")
	if got, err := trashFilesRoot(); err != nil || got != custom {
		t.Fatalf("absolute data directory requires HOME: %q, %v", got, err)
	}
	t.Setenv("XDG_DATA_HOME", "relative")
	for _, invalid := range []string{"", filepath.Base(home)} {
		t.Setenv("HOME", invalid)
		if got, err := trashFilesRoot(); err == nil || err.Code != errNoHome || got != "" {
			t.Fatalf("accepted invalid HOME %q: %q, %v", invalid, got, err)
		}
	}
}

func TestTrashDataHomeScopesListingRestoreAndDelete(t *testing.T) {
	home, fallback := trashTestHome(t)
	data := filepath.Join(home, "Personal data")
	t.Setenv("XDG_DATA_HOME", data)
	root := filepath.Join(data, "Trash", "files")
	original := filepath.Join(home, "note.txt")
	other := makeTrashedItem(t, fallback, "note.txt", original)
	item := makeTrashedItem(t, root, "note.txt", original)
	before := trashEntryPaths(trashRoots())
	second := makeTrashedItem(t, root, "note.2.txt", original)
	if got := findNewTrashEntry(original, before); got != second {
		t.Fatalf("identified %q, want %q", got, second)
	}
	list, err := listTrash()
	if err != nil || len(list.Entries) != 2 {
		t.Fatalf("listing = %+v, %v", list, err)
	}
	for _, entry := range list.Entries {
		if filepath.Dir(entry.Path) != root {
			t.Fatalf("wrong Trash: %+v", entry)
		}
		stats, statsErr := statPaths(context.Background(), []string{entry.Path})
		if statsErr != nil || len(stats.Stats) != 1 || stats.Stats[0].OriginalPath != original {
			t.Fatalf("wrong original for %s: %+v, %v", entry.Path, stats, statsErr)
		}
	}
	ctx := context.Background()
	if _, err := restoreTrashItem(ctx, other); err == nil || err.Code != errBadTarget {
		t.Fatalf("inactive Trash restore: %v", err)
	}
	if err := deleteTrashItem(ctx, other); err == nil || err.Code != errBadTarget {
		t.Fatalf("inactive Trash delete: %v", err)
	}
	if got, err := restoreTrashItem(ctx, second); err != nil || got != original {
		t.Fatalf("restore: %q, %v", got, err)
	}
	if err := deleteTrashItem(ctx, item); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{original, other} {
		if body, err := os.ReadFile(p); err != nil || string(body) != "payload" {
			t.Fatalf("expected preserved item %q: %q, %v", p, body, err)
		}
	}
	for _, dir := range []string{root, trashInfoDir(root)} {
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Fatalf("remaining in %q: %v, %v", dir, entries, err)
		}
	}
}

func TestTrashDataHomeRejectsRedirectedTrash(t *testing.T) {
	home, _ := trashTestHome(t)
	data := filepath.Join(home, "Personal data")
	t.Setenv("XDG_DATA_HOME", data)
	outside := t.TempDir()
	item := makeTrashedItem(t, filepath.Join(outside, "files"), "keep", filepath.Join(home, "keep"))
	if err := os.Mkdir(data, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(data, "Trash")); err != nil {
		t.Fatal(err)
	}
	if roots := trashRoots(); len(roots) != 0 {
		t.Fatalf("redirected Trash accepted: %q", roots)
	}
	if err := deleteTrashItem(context.Background(), filepath.Join(data, "Trash", "files", "keep")); err == nil {
		t.Fatal("accepted deletion through redirected Trash")
	}
	if _, err := os.Stat(item); err != nil {
		t.Fatal(err)
	}
}

func TestTrashDataHomePassedOnlyToGioTrash(t *testing.T) {
	home, fallback := trashTestHome(t)
	original := gioBin
	t.Cleanup(func() { gioBin = original })
	gioBin = filepath.Join(home, "gio")
	const probe = "#!/bin/sh\nprintf '%s' \"$XDG_DATA_HOME\" > \"$MARKER\"\n"
	if err := os.WriteFile(gioBin, []byte(probe), 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "received")
	t.Setenv("MARKER", marker)
	t.Setenv("XDG_DATA_HOME", "relative")
	for _, tc := range []struct{ command, arg, want string }{
		{"trash", "--empty", trashBaseDir(fallback)},
		{"trash", "--", trashBaseDir(fallback)},
		{"open", "--", "relative"},
	} {
		if err := runGio(context.Background(), tc.command, tc.arg); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(marker); err != nil || string(got) != tc.want {
			t.Fatalf("%s %s received %q, %v, want %q", tc.command, tc.arg, got, err, tc.want)
		}
	}
}

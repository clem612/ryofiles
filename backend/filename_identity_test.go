// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"
)

func TestFilenameIdentityListingAndSearch(t *testing.T) {
	dir := t.TempDir()
	valid := "日�.txt"
	writeTestFile(t, filepath.Join(dir, valid), "valid")
	writeTestFile(t, filepath.Join(dir, "日\xff.txt"), "unsupported")
	unsupportedDir := filepath.Join(dir, "bad\xfe")
	if err := os.Mkdir(unsupportedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(unsupportedDir, valid), "inside")
	list, err := listDir(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	search, err := searchFiles(context.Background(), Request{Path: dir, FilterType: "file"})
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range []ListResult{list, {Entries: search.Entries, UnsupportedNames: search.UnsupportedNames}} {
		if result.UnsupportedNames != 2 || len(result.Entries) != 1 || result.Entries[0].Path != filepath.Join(dir, valid) || result.Entries[0].Name != valid {
			t.Fatalf("unexpected rows %+v (skipped %d)", result.Entries, result.UnsupportedNames)
		}
	}
}

func TestFilenameIdentityTrash(t *testing.T) {
	home, files := trashTestHome(t)
	writeTestFile(t, filepath.Join(files, "trash\xff"), "unsupported")
	valid := filepath.Join(files, "trash�")
	writeTestFile(t, valid, "valid")
	writeTrashInfo(t, files, filepath.Base(valid), "[Trash Info]\nPath="+escapeTrashPath(home)+"/original%FF\n")
	list, err := listTrash()
	if err != nil || list.UnsupportedNames != 1 || len(list.Entries) != 1 || list.Entries[0].Path != valid {
		t.Fatalf("listing %+v, %v", list, err)
	}
	stats, err := statPaths(context.Background(), []string{valid})
	if err != nil || len(stats.Stats) != 1 || stats.Stats[0].OriginalPath != "" {
		t.Fatalf("stat %+v, %v", stats, err)
	}
	useFakeGio(t, func(context.Context, ...string) error { t.Fatal("unexpected GIO invocation"); return nil })
	if err := emptyTrash(context.Background()); err == nil || err.Message != msgTrashUnsupportedNames {
		t.Fatalf("emptyTrash error %v", err)
	}
	// The fork's path guard rejects U+FFFD before Trash lookup because JSON
	// cannot distinguish a literal U+FFFD name from a substituted bad byte.
	if _, err := restoreTrashItem(context.Background(), valid); err == nil || err.Code != errBadPath || err.Message != msgUnreadableName {
		t.Fatalf("restore error %v", err)
	}
}

func TestFilenameIdentityStatAndClipboard(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if err := os.Symlink("target\xff", link); err != nil {
		t.Fatal(err)
	}
	result, err := statPaths(context.Background(), []string{link})
	if err != nil || len(result.Stats) != 1 || result.Stats[0].Kind != "link" || result.Stats[0].Target != "" {
		t.Fatalf("stat %+v, %v", result, err)
	}
	if _, err := buildClipboardOffer("copy", []string{filepath.Join(dir, "a\xff")}); err == nil || err.Message != msgUnsupportedName {
		t.Fatalf("clipboard error %v", err)
	}
	if paths, msg := parseURIListPayload([]byte("file:///tmp/a%FF\r\n")); msg != msgClipboardInvalid || len(paths) != 0 {
		t.Fatalf("clipboard accepted invalid URI %q %q", paths, msg)
	}
	if paths, msg := parseURIListPayload([]byte("file:///tmp/a%EF%BF%BD\r\n")); msg != "" || len(paths) != 1 || paths[0] != "/tmp/a�" {
		t.Fatalf("clipboard lost valid URI %q %q", paths, msg)
	}
}

func TestFilenameIdentityEnvironmentPaths(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bad\xff")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	if _, err := startPath(); err == nil || err.Message != msgUnsupportedName {
		t.Fatalf("start path %v", err)
	}
	if _, err := expandPath("~/child"); err == nil || err.Message != msgUnsupportedName {
		t.Fatalf("expanded path %v", err)
	}
	if _, err := thumbnailCacheDir(); err == nil || err.Message != msgUnsupportedName {
		t.Fatalf("cache path %v", err)
	}
}

func TestFilenameIdentityWatcherRefreshesListing(t *testing.T) {
	dir := t.TempDir()
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()
	if _, err := watcher.watch(dir); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "bad\xff"), "test")
	ev := waitDirEvent(t, events, func(ev dirEvent) bool { return ev.Listing })
	if len(ev.Names) != 0 || ev.Content {
		t.Fatalf("unexpected named watch event %+v", ev)
	}
}

func FuzzTrashOriginalFilename(f *testing.F) {
	for _, path := range []string{"/tmp/a%FF", "/tmp/a%EF%BF%BD", "folder/日本語"} {
		f.Add(path)
	}
	f.Fuzz(func(t *testing.T, path string) {
		info, ok := parseTrashInfo([]byte("[Trash Info]\nPath="+path), "/tmp")
		if ok && !utf8.ValidString(info.OriginalPath) {
			t.Fatalf("unrepresentable original path %q", info.OriginalPath)
		}
	})
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFolderSizesRecursive(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	deep := filepath.Join(sub, "deep")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(dir, "a.txt"):  "aaaaa",
		filepath.Join(sub, "b.txt"):  "bbbbbbb",
		filepath.Join(deep, "c.txt"): "ccccccccc",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result, apiErr := folderSizes(context.Background(), []string{dir, filepath.Join(dir, "a.txt")})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Sizes) != 2 {
		t.Fatalf("sizes = %d", len(result.Sizes))
	}
	folder := result.Sizes[0]
	if folder.Size != 21 || folder.Files != 3 || folder.Folders != 2 ||
		!folder.Valid || folder.Error != "" {
		t.Fatalf("folder = %+v", folder)
	}
	if result.Sizes[1].Size != 5 || !result.Sizes[1].Valid {
		t.Fatalf("file = %+v", result.Sizes[1])
	}
}

func TestFolderSizesCancelled(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, apiErr := folderSizes(ctx, []string{dir})
	if apiErr == nil || apiErr.Code != errCancelled {
		t.Fatalf("expected cancelled, got %+v", apiErr)
	}
}

func TestFolderSizesStates(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode 000 folders")
	}
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	partial := filepath.Join(dir, "partial")
	blocked := filepath.Join(partial, "blocked")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	// The blocked folder holds more bytes than the readable file; they must
	// not leak into the partial total.
	if err := os.WriteFile(filepath.Join(blocked, "hidden.txt"), []byte("hidden-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(partial, "visible.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o755) })

	onlyBlocked := filepath.Join(dir, "only-blocked")
	if err := os.MkdirAll(filepath.Join(onlyBlocked, "blocked"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(onlyBlocked, "blocked", "hidden.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(onlyBlocked, "blocked"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(onlyBlocked, "blocked"), 0o755) })

	unreadable := filepath.Join(dir, "unreadable")
	if err := os.Mkdir(unreadable, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unreadable, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o755) })

	missing := filepath.Join(dir, "missing")
	result, apiErr := folderSizes(context.Background(), []string{empty, partial, onlyBlocked, unreadable, missing})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Sizes) != 5 {
		t.Fatalf("sizes = %d", len(result.Sizes))
	}

	blank := result.Sizes[0]
	if !blank.Valid || blank.Error != "" || blank.Size != 0 || blank.Files != 0 || blank.Folders != 0 {
		t.Fatalf("empty folder = %+v", blank)
	}
	part := result.Sizes[1]
	if part.Valid || part.Error != msgPartialFolder ||
		part.Size != 3 || part.Files != 1 || part.Folders != 0 {
		t.Fatalf("partial folder = %+v", part)
	}
	blockedOnly := result.Sizes[2]
	if blockedOnly.Valid || blockedOnly.Error != msgPartialFolder ||
		blockedOnly.Size != 0 || blockedOnly.Files != 0 || blockedOnly.Folders != 0 {
		t.Fatalf("folder with only unreadable contents = %+v", blockedOnly)
	}
	denied := result.Sizes[3]
	if denied.Valid || denied.Error != msgCouldNotOpenFolder ||
		denied.Size != 0 || denied.Files != 0 || denied.Folders != 0 {
		t.Fatalf("unreadable folder = %+v", denied)
	}
	if absent := result.Sizes[4]; absent.Valid || absent.Error != msgCouldNotRead ||
		absent.Path != missing || absent.Size != 0 || absent.Files != 0 || absent.Folders != 0 {
		t.Fatalf("missing folder = %+v", absent)
	}
}

func TestStatUnreadableFolderKeepsIdentity(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read mode 000 folders")
	}
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o755) })

	result, apiErr := statPaths(context.Background(), []string{blocked})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Stats) != 1 {
		t.Fatalf("stats = %d", len(result.Stats))
	}
	row := result.Stats[0]
	if row.Kind != "dir" || row.Error != msgCouldNotOpenFolder || row.Mode != -1 {
		t.Fatalf("unreadable folder stat = %+v", row)
	}
	if row.Size <= 0 || row.Modified <= 0 || row.Owner == "" || row.Permissions == "" {
		t.Fatalf("lost folder identity: %+v", row)
	}
}

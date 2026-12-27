// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func makeHardLink(t *testing.T, from, to string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(from, to); err != nil {
		t.Fatal(err)
	}
}

func checkHardLink(t *testing.T, a, b string, same bool) {
	t.Helper()
	first, err := os.Lstat(a)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.Lstat(b)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(first, second) != same {
		t.Fatalf("same inode for %s and %s: want %v", a, b, same)
	}
}

func TestTransferHardLinks(t *testing.T) {
	for _, action := range []string{"copy", "move", "restoreTrashItem"} {
		t.Run(action, func(t *testing.T) {
			forceExdev(t)
			home, trash := trashTestHome(t)
			parent, target := t.TempDir(), t.TempDir()
			if action == "restoreTrashItem" {
				parent = trash
				writeTrashInfo(t, trash, "tree", "[Trash Info]\nPath="+escapeTrashPath(filepath.Join(target, "tree"))+"\n")
			}
			src, dst := filepath.Join(parent, "tree"), filepath.Join(target, "tree")
			if err := os.Mkdir(src, 0o700); err != nil {
				t.Fatal(err)
			}
			a, b, c := "one", "two", "nested/deeper/three"
			original := filepath.Join(src, a)
			writeTestFile(t, original, "original")
			makeHardLink(t, original, filepath.Join(src, b))
			makeHardLink(t, original, filepath.Join(src, c))
			outside := filepath.Join(home, "outside")
			makeHardLink(t, original, outside)
			writeTestFile(t, filepath.Join(src, "ordinary"), "original")

			result, err := Handle(Request{Cmd: action, Path: src, Target: target})
			if err != nil {
				t.Fatal(err)
			}
			if action == "move" && !result.(transferResult).crossDevice {
				t.Fatal("expected cross-device move")
			}
			first := filepath.Join(dst, a)
			checkHardLink(t, first, filepath.Join(dst, b), true)
			checkHardLink(t, first, filepath.Join(dst, c), true)
			checkHardLink(t, first, filepath.Join(dst, "ordinary"), false)
			checkHardLink(t, first, outside, false)
			writeTestFile(t, first, "edited")
			checkBody(t, filepath.Join(dst, b), "edited")
			checkBody(t, filepath.Join(dst, c), "edited")
			checkBody(t, outside, "original")
			if action == "copy" {
				checkHardLink(t, original, outside, true)
				checkBody(t, original, "original")
			} else if _, err := os.Lstat(src); !os.IsNotExist(err) {
				t.Fatalf("source remains: %v", err)
			}
			assertNoStage(t, parent)
			assertNoStage(t, target)
		})
	}
}

func TestTransferHardLinkedSymlinks(t *testing.T) {
	for _, target := range []string{"file", "../../outside"} {
		t.Run(target, func(t *testing.T) {
			forceExdev(t)
			parent, dst := t.TempDir(), t.TempDir()
			src := filepath.Join(parent, "tree")
			if err := os.MkdirAll(filepath.Join(src, "deep"), 0o700); err != nil {
				t.Fatal(err)
			}
			a, b := filepath.Join(src, "deep/a"), filepath.Join(src, "b")
			if err := os.Symlink(target, a); err != nil {
				t.Fatal(err)
			}
			makeHardLink(t, a, b)
			out, err := moveEntry(testCtx, src, dst)
			if target != "file" {
				if err == nil || err.Message != msgUnsafeLink {
					t.Fatalf("unsafe alias allowed: %v", err)
				}
				checkHardLink(t, a, b, true)
				assertNoStage(t, dst)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			checkHardLink(t, filepath.Join(out, "deep/a"), filepath.Join(out, "b"), true)
			if got, err := os.Readlink(filepath.Join(out, "b")); err != nil || got != target {
				t.Fatalf("symlink = %q, %v", got, err)
			}
		})
	}
}

func TestHardLinkFailurePreservesBothTrees(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
		want    string
	}{
		{"unsupported", unix.EOPNOTSUPP, msgCopyHardLink},
		{"link limit", unix.EMLINK, msgCopyHardLink},
		{"no space", unix.ENOSPC, msgNoSpace},
		{"cancel after link", nil, msgCancelled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forceExdev(t)
			forbidTrash(t)
			parent, target := t.TempDir(), t.TempDir()
			src, existing := filepath.Join(parent, "tree"), filepath.Join(target, "tree")
			if err := os.Mkdir(src, 0o700); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, existing, "keep")
			a, b := filepath.Join(src, "a"), filepath.Join(src, "nested/b")
			writeTestFile(t, a, "original")
			makeHardLink(t, a, b)
			ctx, cancel := context.WithCancel(testCtx)
			defer cancel()
			link := linkStagedFile
			t.Cleanup(func() { linkStagedFile = link })
			linkStagedFile = func(fd, dir int, name string) error {
				if tc.failure != nil {
					return tc.failure
				}
				err := link(fd, dir, name)
				cancel()
				return err
			}
			_, _, _, err := moveEntryChecked(ctx, src, target, false, conflictReplace, "")
			if err == nil || err.Message != tc.want {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
			checkHardLink(t, a, b, true)
			checkBody(t, b, "original")
			checkBody(t, existing, "keep")
			assertNoStage(t, parent)
			assertNoStage(t, target)
		})
	}
}

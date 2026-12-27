// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestHardLinkRechecksBeforeSourceCleanup(t *testing.T) {
	for _, which := range []string{"source", "destination"} {
		t.Run(which, func(t *testing.T) {
			forceExdev(t)
			parent, target := t.TempDir(), t.TempDir()
			src, dest := filepath.Join(parent, "tree"), filepath.Join(target, "tree")
			if err := os.Mkdir(src, 0o700); err != nil {
				t.Fatal(err)
			}
			a, b := filepath.Join(src, "a"), filepath.Join(src, "b")
			writeTestFile(t, a, "original")
			makeHardLink(t, a, b)
			edited := false
			hookTransferSync(t, func(fd int) error {
				if _, err := os.Stat(dest); err == nil && !edited {
					edited = true
					name := b
					if which == "destination" {
						name = filepath.Join(dest, "b")
					}
					writeTestFile(t, name, "external update")
				}
				return unix.Fsync(fd)
			})
			_, err := moveEntry(testCtx, src, target)
			if !edited || err == nil || err.Message != msgMoveCopyLeftOriginal {
				t.Fatalf("edited = %v, move = %v", edited, err)
			}
			checkHardLink(t, a, b, true)
			checkHardLink(t, filepath.Join(dest, "a"), filepath.Join(dest, "b"), true)
			wantSource, wantDest := "original", "external update"
			if which == "source" {
				wantSource, wantDest = wantDest, wantSource
			}
			checkBody(t, a, wantSource)
			checkBody(t, filepath.Join(dest, "a"), wantDest)
			assertNoStage(t, parent)
			assertNoStage(t, target)
		})
	}
}

// Exercise two removal steps directly so an edit can happen exactly between
// the unlinks. Restoring the size and mtime must not hide the new ctime.
func TestHardLinkRechecksAfterOwnUnlink(t *testing.T) {
	openPair := func() (int, string, fileStamp) {
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
		writeTestFile(t, a, "first")
		makeHardLink(t, a, b)
		fd, err := openDirNoSymlinks(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { unix.Close(fd) })
		st, err := transferStampAt(fd, "a")
		if err != nil {
			t.Fatal(err)
		}
		return fd, b, st
	}
	src, remaining, before := openPair()
	dst, _, copied := openPair()
	first := &copyRecord{name: "a", src: before, dst: copied}
	second := &copyRecord{name: "b", src: before, dst: copied, linkedTo: first}
	published := func() bool { return true }
	if err := first.removeCopied(testCtx, src, "a", dst, "a", published); err != nil {
		t.Fatal(err)
	}
	if first.src.nlink != 1 || !first.src.matchesAt(src, "b") {
		t.Fatal("the next step must use the post-unlink snapshot")
	}
	info, err := os.Stat(remaining)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, remaining, "other")
	if err := os.Chtimes(remaining, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := second.removeCopied(testCtx, src, "b", dst, "b", published); !errors.Is(err, unix.ESTALE) {
		t.Fatalf("external edit went undetected: %v", err)
	}
	checkBody(t, remaining, "other")
}

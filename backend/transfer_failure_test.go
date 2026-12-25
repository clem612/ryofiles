// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func hookTransferSync(t *testing.T, hook func(fd int) error) {
	t.Helper()
	saved := syncTransferFD
	syncTransferFD = hook
	t.Cleanup(func() { syncTransferFD = saved })
}

func checkBody(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s: got %q, %v, want %q", path, got, err, want)
	}
}

func assertNoStage(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".ryofiles-") {
			t.Fatalf("unexpected stage %s", entry.Name())
		}
	}
}

func forbidTrash(t *testing.T) {
	t.Helper()
	trashTestHome(t)
	useFakeGio(t, func(context.Context, ...string) error {
		t.Fatal("the existing item went to Trash before the replacement was ready")
		return nil
	})
}

func TestReplacementStopsBeforeTrash(t *testing.T) {
	for _, tc := range []struct {
		label   string
		failAt  int
		failure error
		want    string
	}{
		{"out of space", 1, unix.ENOSPC, msgNoSpace},
		{"quota", 1, unix.EDQUOT, msgNoSpace},
		{"device error", 1, unix.EIO, msgSyncFailed},
		{"directory sync", 2, unix.EIO, msgSyncFailed},
		{"cancel", 1, nil, msgCancelled},
		{"source changed", 1, nil, msgSourceChanged},
		{"destination changed", 1, nil, msgDestinationChanged},
		{"crossing refused", 0, nil, msgCrossDeviceMove},
	} {
		t.Run(tc.label, func(t *testing.T) {
			forceExdev(t)
			forbidTrash(t)
			src, target := filepath.Join(t.TempDir(), "data"), t.TempDir()
			old := filepath.Join(target, "data")
			writeTestFile(t, src, "new")
			writeTestFile(t, old, "old")
			ctx, cancel := context.WithCancel(testCtx)
			defer cancel()
			syncs := 0
			hookTransferSync(t, func(fd int) error {
				syncs++
				if syncs == tc.failAt {
					switch tc.label {
					case "cancel":
						cancel()
					case "source changed":
						writeTestFile(t, src, "fresh source")
					case "destination changed":
						writeTestFile(t, old, "fresh destination")
					}
					return tc.failure
				}
				return unix.Fsync(fd)
			})
			_, _, _, err := moveEntryChecked(ctx, src, target, tc.failAt == 0, conflictReplace, "")
			if err == nil || err.Message != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			expectSrc, expectOld := "new", "old"
			if tc.label == "source changed" {
				expectSrc = "fresh source"
			}
			if tc.label == "destination changed" {
				expectOld = "fresh destination"
			}
			checkBody(t, src, expectSrc)
			checkBody(t, old, expectOld)
			assertNoStage(t, target)
		})
	}
}

func TestReplaceRefusesIncompleteTreeAndSourceAncestor(t *testing.T) {
	forbidTrash(t)
	src, target := filepath.Join(t.TempDir(), "tree"), t.TempDir()
	if err := os.Mkdir(src, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(filepath.Join(src, "fifo"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(target, "tree")
	writeTestFile(t, old, "old")
	if _, err := copyEntryWithConflict(testCtx, src, target, conflictReplace, ""); err == nil || err.Message != msgCopySpecial {
		t.Fatalf("special file result %v", err)
	}
	checkBody(t, old, "old")
	assertNoStage(t, target)
	nested := filepath.Join(src, "tree")
	writeTestFile(t, nested, "inside")
	if _, _, _, err := moveEntryChecked(testCtx, nested, filepath.Dir(src), false, conflictReplace, ""); err == nil || err.Message != msgReplaceHoldsSource {
		t.Fatalf("source ancestor result %v", err)
	}
	checkBody(t, nested, "inside")
}

func TestCrossDevicePublishSyncFailureRetainsSource(t *testing.T) {
	forceExdev(t)
	src, target := filepath.Join(t.TempDir(), "data"), t.TempDir()
	writeTestFile(t, src, "intact")
	final := filepath.Join(target, "data")
	hookTransferSync(t, func(fd int) error {
		if _, err := os.Stat(final); err == nil {
			return unix.EIO
		}
		return unix.Fsync(fd)
	})
	if _, err := moveEntry(testCtx, src, target); err == nil || err.Message != msgSyncPublished {
		t.Fatalf("result %v", err)
	}
	checkBody(t, src, "intact")
	checkBody(t, final, "intact")
	assertNoStage(t, target)
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestCopyRejectsShortWrite(t *testing.T) {
	if err := copyWithContext(testCtx, shortWriter{}, strings.NewReader("data")); err != io.ErrShortWrite {
		t.Fatalf("short write result %v", err)
	}
}

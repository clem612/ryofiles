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

// An EXDEV move must preserve a shared folder's restrictions and grants,
// including those that would be masked when creating a new file.
func TestMovePreservesSharedPermissions(t *testing.T) {
	t.Run("sticky", func(t *testing.T) {
		checkSharedMove(t, os.ModeSticky|0o770)
	})
	t.Run("setgid", func(t *testing.T) {
		checkSharedMove(t, os.ModeSticky|os.ModeSetgid|0o770)
	})
}

func checkSharedMove(t *testing.T, shared os.FileMode) {
	t.Helper()
	forceExdev(t)
	source := filepath.Join(t.TempDir(), "shared")
	target := t.TempDir()
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(source, "report")
	writeTestFile(t, file, "shared data")
	if err := os.Chmod(source, shared); shared&os.ModeSetgid != 0 && errors.Is(err, unix.EPERM) {
		t.Skip("test environment forbids creating a setgid directory")
	} else if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o664); err != nil {
		t.Fatal(err)
	}

	// Umask is process-wide. Keep this test serial and restore it on exit.
	oldMask := unix.Umask(0o077)
	defer unix.Umask(oldMask)
	got, err := moveEntry(testCtx, source, target)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{got: shared, filepath.Join(got, "report"): 0o664} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode() & (os.ModePerm | os.ModeSticky | os.ModeSetgid | os.ModeSetuid); mode != want {
			t.Fatalf("%s: mode %v, want %v", path, mode, want)
		}
	}
	checkBody(t, filepath.Join(got, "report"), "shared data")
	if _, err := os.Lstat(source); !os.IsNotExist(err) {
		t.Fatalf("source still present or inaccessible: %v", err)
	}
}

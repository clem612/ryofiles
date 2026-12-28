// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func stageRecord(t *testing.T, name string, children ...string) (*copyRecord, string, int) {
	t.Helper()
	parent := t.TempDir()
	path := filepath.Join(parent, name)
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	parentFD, err := openDirNoSymlinks(parent)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { unix.Close(parentFD) })
	stamp, err := transferStampAt(parentFD, name)
	if err != nil {
		t.Fatal(err)
	}
	record := &copyRecord{name: name, dst: stamp}
	stageFD, err := openDirNoSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { unix.Close(stageFD) })
	for _, child := range children {
		if err := os.WriteFile(filepath.Join(path, child), []byte(child), 0o600); err != nil {
			t.Fatal(err)
		}
		childStamp, err := transferStampAt(stageFD, child)
		if err != nil {
			t.Fatal(err)
		}
		record.children = append(record.children, &copyRecord{name: child, dst: childStamp})
	}
	return record, parent, parentFD
}

func TestDiscardCleansRestAfterMissingChild(t *testing.T) {
	record, parent, parentFD := stageRecord(t, ".ryofiles-copy-missing", "a", "b", "c")
	if err := os.Remove(filepath.Join(parent, record.name, "b")); err != nil {
		t.Fatal(err)
	}
	if err := record.discard(parentFD, record.name); err != nil {
		t.Fatalf("cleanup reported an error after a child vanished: %v", err)
	}
	assertNoStage(t, parent)
}

func TestDiscardRetriesTransientUnlink(t *testing.T) {
	record, parent, parentFD := stageRecord(t, ".ryofiles-copy-retry", "only")
	saved := discardUnlinkat
	unlinkCalls := 0
	discardUnlinkat = func(parent int, name string, flags int) error {
		if flags == 0 {
			unlinkCalls++
			if unlinkCalls == 1 {
				return unix.EAGAIN
			}
		}
		return saved(parent, name, flags)
	}
	t.Cleanup(func() { discardUnlinkat = saved })
	if err := record.discard(parentFD, record.name); err != nil {
		t.Fatalf("cleanup did not retry a transient error: %v", err)
	}
	if unlinkCalls != 2 {
		t.Fatalf("unlink calls = %d, want 2", unlinkCalls)
	}
	assertNoStage(t, parent)
}

func TestDiscardRefusesReplacedEntryAndCleansOthers(t *testing.T) {
	record, parent, parentFD := stageRecord(t, ".ryofiles-copy-replaced", "keep", "gone")
	stagePath := filepath.Join(parent, record.name)
	if err := os.Remove(filepath.Join(stagePath, "keep")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(stagePath, "keep"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stagePath, "keep", "foreign"), []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := record.discard(parentFD, record.name)
	if !errors.Is(err, errDiscardChanged) {
		t.Fatalf("replaced entry cleanup error = %v, want %v", err, errDiscardChanged)
	}
	if _, statErr := os.Stat(filepath.Join(stagePath, "keep", "foreign")); statErr != nil {
		t.Fatalf("foreign replacement was deleted: %v", statErr)
	}
	if _, statErr := os.Lstat(filepath.Join(stagePath, "gone")); !os.IsNotExist(statErr) {
		t.Fatalf("tracked sibling was left behind: %v", statErr)
	}
}

func TestPhoneTreeVerifyEmitsSteadyPhaseSpans(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "album")
	for _, name := range []string{"one.txt", "two.txt", "three.txt"} {
		writePhoneTestFile(t, filepath.Join(source, name), "contents of "+name)
	}
	seen := ""
	var transitions []string
	var far *progress
	far = &progress{tell: func(int64, int64) {
		phase := far.currentPhase()
		if phase != seen {
			seen = phase
			transitions = append(transitions, phase)
		}
	}}
	// Keep phase reports flowing even before the background walk measures
	// a total for this tiny tree.
	far.total.Store(1)
	ctx := context.WithValue(testCtx, progressKey{}, far)
	if _, err := HandleContext(ctx, Request{Cmd: "copy", Path: source, Target: phone}); err != nil {
		t.Fatal(err)
	}
	want := []string{progressVerifying, "", progressVerifying, ""}
	if len(transitions) != len(want) {
		t.Fatalf("phase transitions = %q, want %q", transitions, want)
	}
	for i := range want {
		if transitions[i] != want[i] {
			t.Fatalf("phase transitions = %q, want %q", transitions, want)
		}
	}
	assertNoStage(t, phone)
}

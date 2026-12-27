// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"testing"
)

func useFakeGio(t *testing.T, run func(context.Context, ...string) error) {
	t.Helper()
	original := gioRunner
	gioRunner = run
	t.Cleanup(func() { gioRunner = original })
}

func TestEmptyTrashHonoursCancellation(t *testing.T) {
	_, files := trashTestHome(t)
	item := makeTrashedItem(t, files, "keep", "/original")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := emptyTrash(ctx); err == nil || err.Code != errCancelled {
		t.Fatalf("cancel error = %v", err)
	}
	checkBody(t, item, "payload")
}

func TestTrashEntrySucceeds(t *testing.T) {
	trashTestHome(t)
	called := false
	useFakeGio(t, func(ctx context.Context, args ...string) error {
		called = true
		if _, ok := ctx.Deadline(); !ok {
			t.Error("trash has no deadline")
		}
		if len(args) != 3 || args[0] != "trash" || args[1] != "--" {
			t.Errorf("args = %q", args)
		}
		return nil
	})
	if _, err := trashEntry(context.Background(), "~/notes.txt"); err != nil {
		t.Fatalf("unexpected error %+v", err)
	}
	if !called {
		t.Fatal("the command was not run")
	}
}

func TestTrashEntryReportsCancellation(t *testing.T) {
	trashTestHome(t)
	useFakeGio(t, func(ctx context.Context, args ...string) error { return ctx.Err() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := trashEntry(ctx, "~/notes.txt")
	if err == nil || err.Code != errCancelled {
		t.Fatalf("error = %+v, want %s", err, errCancelled)
	}
}

func TestTrashEntryReportsTimeout(t *testing.T) {
	trashTestHome(t)
	useFakeGio(t, func(context.Context, ...string) error { return context.DeadlineExceeded })
	_, err := trashEntry(context.Background(), "~/notes.txt")
	if err == nil || err.Code != errCancelled {
		t.Fatalf("error = %+v, want %s", err, errCancelled)
	}
}

func TestHandleContextDispatchesTrash(t *testing.T) {
	trashTestHome(t)
	useFakeGio(t, func(context.Context, ...string) error { return errors.New("gio failed") })
	result, err := HandleContext(context.Background(), Request{Cmd: "trash", Path: "~/notes.txt"})
	if err == nil {
		t.Fatal("expected the handler to report failure")
	}
	if _, ok := result.(string); !ok {
		t.Fatalf("result = %T, want string", result)
	}
}

func TestHandleContextDispatchesEmptyTrash(t *testing.T) {
	trashTestHome(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := HandleContext(ctx, Request{Cmd: "emptyTrash"})
	if err == nil {
		t.Fatal("expected the handler to report failure")
	}
	if _, ok := result.(EmptyTrashResult); !ok {
		t.Fatalf("result = %T, want EmptyTrashResult", result)
	}
}

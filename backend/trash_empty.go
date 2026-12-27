// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// EmptyTrashResult reports every Trash item path confirmed removed, what
// remains and whether a supported root could not be checked afterwards.
type EmptyTrashResult struct {
	Removed    []string `json:"removed"`
	Remaining  []string `json:"remaining"`
	ScanFailed bool     `json:"scanFailed,omitempty"`
}

// Empty Trash may remove earlier items before a later one fails, so the
// frontend needs the removed paths even in an error reply.
func (EmptyTrashResult) keepResultOnError() {}

// A desktop service may have started with a different XDG_DATA_HOME.
// Never ask it to empty its own selection of roots on our behalf.
func emptyTrash(ctx context.Context) *APIError {
	_, err := emptyTrashItems(ctx)
	return err
}

// var so tests can simulate a change between removal and verification.
var verifyEmptyTrashRoots = verifyTrashRoots

func emptyTrashItems(ctx context.Context) (EmptyTrashResult, *APIError) {
	out := EmptyTrashResult{Removed: make([]string, 0), Remaining: make([]string, 0)}
	home, apiErr := trashFilesRoot()
	if apiErr != nil {
		return out, apiErr
	}
	mounts, err := os.ReadFile(mountinfoPath)
	if err != nil {
		return out, apiError(errOperation, msgTrashFolder)
	}
	points := parseMountPoints(mounts)
	roots := trashRootsFor(home, points)
	var batches []*trashBatch
	for _, path := range roots {
		if ctx.Err() != nil {
			return out, apiError(errCancelled, msgCancelled)
		}
		batch, apiErr := prepareTrashBatch(path, points)
		if apiErr != nil {
			return out, apiErr
		}
		if batch != nil {
			defer batch.close()
			batches = append(batches, batch)
		}
	}
	// Check all roots and names before the first permanent removal.
	var removeErr *APIError
	for _, batch := range batches {
		removed, err := batch.remove(ctx)
		out.Removed = append(out.Removed, removed...)
		if err != nil {
			removeErr = err
			break
		}
	}
	// Reconcile the same supported roots the deletion used. A new mount or
	// changed root is never scanned or deleted through.
	out.Remaining, out.ScanFailed = verifyEmptyTrashRoots(roots, points)
	if removeErr != nil {
		return out, removeErr
	}
	if out.ScanFailed {
		return out, apiError(errOperation, msgTrashScanFailed)
	}
	if len(out.Remaining) > 0 {
		return out, apiError(errOperation, msgTrashRemaining)
	}
	return out, nil
}

func verifyTrashRoots(roots, mounts []string) (remaining []string, scanFailed bool) {
	remaining = make([]string, 0)
	for _, root := range roots {
		items, ok := scanTrashRoot(root, mounts)
		if !ok {
			scanFailed = true
			continue
		}
		remaining = append(remaining, items...)
	}
	return remaining, scanFailed
}

func scanTrashRoot(path string, mounts []string) ([]string, bool) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, true
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, false
	}
	for _, point := range mounts {
		if point == real || strings.HasPrefix(point, real+"/") {
			return nil, false
		}
	}
	root, err := os.OpenRoot(real)
	if err != nil {
		return nil, false
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil, false
	}
	defer dir.Close()
	if pinned, err := dir.Stat(); err != nil || !os.SameFile(pinned, info) {
		return nil, false
	}
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return nil, false
	}
	items := make([]string, 0, len(names))
	for _, name := range names {
		if !utf8.ValidString(name) {
			return nil, false
		}
		items = append(items, filepath.Join(path, name))
	}
	return items, true
}

type trashBatch struct {
	path     string
	expected os.FileInfo
	root     *os.Root
	info     *os.File
	items    []os.FileInfo
}

func (b *trashBatch) close() {
	b.root.Close()
	if b.info != nil {
		b.info.Close()
	}
}

func prepareTrashBatch(path string, mounts []string) (*trashBatch, *APIError) {
	expected, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !expected.IsDir() {
		return nil, apiError(errBadTarget, msgTrashFolder)
	}
	// os.Root confines symlinks but does not prevent mount traversal.
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, apiError(errBadTarget, msgTrashFolder)
	}
	for _, point := range mounts {
		if point == real || strings.HasPrefix(point, real+"/") {
			return nil, apiError(errBadTarget, msgTrashFolder)
		}
	}
	root, err := os.OpenRoot(real)
	if err != nil {
		return nil, apiError(errBadTarget, msgTrashFolder)
	}
	b := &trashBatch{path: path, expected: expected, root: root}
	if apiErr := b.snapshot(); apiErr != nil {
		b.close()
		return nil, apiErr
	}
	return b, nil
}

func (b *trashBatch) snapshot() *APIError {
	dir, err := b.root.Open(".")
	if err != nil {
		return apiError(errOperation, msgTrashFolder)
	}
	defer dir.Close()
	if pinned, err := dir.Stat(); err != nil || !os.SameFile(pinned, b.expected) {
		return apiError(errBadTarget, msgTrashFolder)
	}
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return apiError(errOperation, msgTrashFolder)
	}
	if len(names) > 0 && !utf8.ValidString(b.path) {
		return apiError(errUnsupported, msgTrashUnsupportedNames)
	}
	for _, name := range names {
		if !utf8.ValidString(name) {
			return apiError(errUnsupported, msgTrashUnsupportedNames)
		}
		item, err := b.root.Lstat(name)
		if err != nil {
			return apiError(errOperation, msgTrashChanged)
		}
		b.items = append(b.items, item)
	}
	b.info, err = openTrashInfoDir(b.root.Name())
	if err != nil && !os.IsNotExist(err) {
		return apiError(errBadTarget, msgTrashFolder)
	}
	return nil
}

// A pinned directory can itself be moved out of Trash during a batch.
func (b *trashBatch) stillHere() bool {
	current, err := os.Lstat(b.path)
	return err == nil && os.SameFile(current, b.expected)
}

func (b *trashBatch) remove(ctx context.Context) ([]string, *APIError) {
	removed := make([]string, 0, len(b.items))
	for _, item := range b.items {
		if ctx.Err() != nil {
			return removed, apiError(errCancelled, msgCancelled)
		}
		current, statErr := b.root.Lstat(item.Name())
		if statErr != nil || !os.SameFile(current, item) || !b.stillHere() {
			return removed, apiError(errOperation, msgTrashChanged)
		}
		removedItem, removeErr := removeTrashEntry(b.root, item.Name(), b.info)
		if removedItem {
			removed = append(removed, filepath.Join(b.path, item.Name()))
		}
		if removeErr != nil {
			return removed, removeErr
		}
	}
	dir, err := b.root.Open(".")
	if err != nil {
		return removed, apiError(errOperation, msgTrashFolder)
	}
	defer dir.Close()
	if names, err := dir.Readdirnames(-1); err != nil || len(names) != 0 || !b.stillHere() {
		return removed, apiError(errOperation, msgTrashChanged)
	}
	return removed, nil
}

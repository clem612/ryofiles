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

// A desktop service may have started with a different XDG_DATA_HOME.
// Never ask it to empty its own selection of roots on our behalf.
func emptyTrash(ctx context.Context) *APIError {
	home, apiErr := trashFilesRoot()
	if apiErr != nil {
		return apiErr
	}
	mounts, err := os.ReadFile(mountinfoPath)
	if err != nil {
		return apiError(errOperation, msgTrashFolder)
	}
	points := parseMountPoints(mounts)
	var batches []*trashBatch
	for _, path := range trashRootsFor(home, points) {
		if ctx.Err() != nil {
			return apiError(errCancelled, msgCancelled)
		}
		batch, apiErr := prepareTrashBatch(path, points)
		if apiErr != nil {
			return apiErr
		}
		if batch != nil {
			defer batch.close()
			batches = append(batches, batch)
		}
	}
	// Check all roots and names before the first permanent removal.
	for _, batch := range batches {
		if err := batch.remove(ctx); err != nil {
			return err
		}
	}
	return nil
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

func (b *trashBatch) remove(ctx context.Context) *APIError {
	for _, item := range b.items {
		if ctx.Err() != nil {
			return apiError(errCancelled, msgCancelled)
		}
		current, err := b.root.Lstat(item.Name())
		if err != nil || !os.SameFile(current, item) || !b.stillHere() {
			return apiError(errOperation, msgTrashChanged)
		}
		if err := removeTrashEntry(b.root, item.Name(), b.info); err != nil {
			return err
		}
	}
	dir, err := b.root.Open(".")
	if err != nil {
		return apiError(errOperation, msgTrashFolder)
	}
	defer dir.Close()
	if names, err := dir.Readdirnames(-1); err != nil || len(names) != 0 || !b.stillHere() {
		return apiError(errOperation, msgTrashChanged)
	}
	return nil
}

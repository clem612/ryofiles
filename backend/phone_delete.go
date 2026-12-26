// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sys/unix"
)

// Phone storage speaks one MTP session. Serialize permanent deletes so
// concurrent requests cannot enter removal together.
var phoneDeleteMu sync.Mutex

// phoneRemoveAll is a variable so tests can prove the deletion lock holds
// while an item is removed.
var phoneRemoveAll = func(root *os.Root, relative string) error {
	return root.RemoveAll(relative)
}

// deletePhoneItem permanently removes an item inside verified GVfs phone
// storage. Phone storage has no desktop Trash, so the caller must ask for
// explicit permanent-delete confirmation first. The operation is confined to
// a real storage root with os.Root and never runs a shell.
func deletePhoneItem(ctx context.Context, path string) *APIError {
	if err := ctx.Err(); err != nil {
		return apiError(errCancelled, msgCancelled)
	}
	phoneDeleteMu.Lock()
	defer phoneDeleteMu.Unlock()
	if err := ctx.Err(); err != nil {
		return apiError(errCancelled, msgCancelled)
	}
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return pathErr
	}
	rootPath, relative, info, locErr := gvfsPhoneStoragePath(clean)
	if locErr != nil {
		return locErr
	}
	if rootPath == "" {
		return apiError(errBadTarget, msgNotPhoneStorage)
	}
	if relative == "." {
		return apiError(errBadTarget, msgPhoneRoot)
	}
	fd, err := openDirNoSymlinks(rootPath)
	if err != nil {
		return classifyPhoneDeleteError(err)
	}
	storage := os.NewFile(uintptr(fd), rootPath)
	defer storage.Close()
	pinned, err := storage.Stat()
	if err != nil {
		return classifyPhoneDeleteError(err)
	}
	if !os.SameFile(info, pinned) {
		return apiError(errDeviceChanged, msgDeviceChanged)
	}

	// Resolve only the parent with no symlinks or mount crossings. Open the
	// pinned parent as an os.Root so RemoveAll receives a single name; a
	// symlink at that name is itself removable without following its target.
	parentFD, err := openChild(fd, filepath.Dir(relative), unix.O_RDONLY|unix.O_DIRECTORY)
	if err != nil {
		return classifyPhoneDeleteError(err)
	}
	defer unix.Close(parentFD)
	parent, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", parentFD))
	if err != nil {
		return classifyPhoneDeleteError(err)
	}
	defer parent.Close()
	name := filepath.Base(relative)
	if _, err := parent.Lstat(name); err != nil {
		return classifyPhoneDeleteError(err)
	}
	if apiErr := beginPublication(ctx); apiErr != nil {
		return apiErr
	}
	if err := phoneRemoveAll(parent, name); err != nil {
		return classifyPhoneDeleteError(err)
	}
	return nil
}

func classifyPhoneDeleteError(err error) *APIError {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return apiError(errCancelled, msgCancelled)
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.EXDEV), errors.Is(err, unix.ENOTDIR):
		return apiError(errBadTarget, msgPhoneDeletePath)
	case errors.Is(err, unix.ENOTCONN), errors.Is(err, unix.ENODEV),
		errors.Is(err, unix.ENXIO), errors.Is(err, unix.EIO):
		return apiError(errDeviceNotFound, msgDeviceNotFound)
	}
	apiErr := classifyOpError(err)
	if apiErr.Code == errOperation && apiErr.Message == msgOperation {
		return apiError(errOperation, msgPhoneDeleteFailed)
	}
	return apiErr
}

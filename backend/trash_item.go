// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// The home Trash lives under the XDG data directory. The base directory
// specification ignores relative values, including an empty setting.
func trashFilesRoot() (string, *APIError) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return "", apiError(errNoHome, msgNoHome)
		}
		data = filepath.Join(home, ".local", "share")
	}
	trash := filepath.Join(data, "Trash")
	files := filepath.Join(trash, "files")
	// GIO can create these on the first move. Never treat a redirected
	// Trash or files directory as authority to delete its target.
	for _, dir := range []string{trash, files} {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			break
		}
		if err != nil || !info.IsDir() {
			return "", apiError(errBadTarget, msgTrashFolder)
		}
	}
	return files, nil
}

// deleteTrashItem removes one item from the desktop Trash permanently. The
// path must sit inside one of the enumerated trash roots, and the delete is
// confined to that root with os.Root, so a path outside any Trash cannot
// delete anything else. The root itself must be a real directory:
// os.OpenRoot follows a symlinked root name, which would delete through the
// link. There is no shell and no network here.
func deleteTrashItem(ctx context.Context, path string) *APIError {
	if strings.Contains(path, "\x00") {
		return apiError(errBadPath, msgBadPath)
	}
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return pathErr
	}
	rootPath := matchingTrashRoot(clean)
	if rootPath == "" {
		return apiError(errBadTarget, msgNotInTrash)
	}
	relative, err := filepath.Rel(rootPath, clean)
	if err != nil || relative == "." || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(relative) {
		return apiError(errBadTarget, msgNotInTrash)
	}

	if err := ctx.Err(); err != nil {
		return apiError(errCancelled, msgCancelled)
	}

	// F12: refuse a symlinked root. Resolving it and deleting through the
	// target would legitimise a delete outside Trash, so we never do that.
	info, err := os.Lstat(rootPath)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return apiError(errBadTarget, msgNotInTrash)
	}

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return apiError(errOperation, msgOperation)
	}
	defer root.Close()
	infoDir, _ := openTrashInfoDir(rootPath)
	if infoDir != nil {
		defer infoDir.Close()
	}
	_, apiErr := removeTrashEntry(root, relative, infoDir)
	return apiErr
}

// OB-025: both single and bulk deletion stay inside the opened root.
// Nested entries keep their top-level folder's metadata. The boolean reports
// whether the entry itself was removed, even if its metadata cleanup failed.
func removeTrashEntry(root *os.Root, relative string, infoDir *os.File) (bool, *APIError) {
	dir, err := root.Open(".")
	if err != nil {
		return false, classifyOpError(err)
	}
	defer dir.Close()
	if err := removeAllAt(int(dir.Fd()), relative); err != nil {
		return false, classifyOpError(err)
	}
	if infoDir != nil && filepath.Base(relative) == relative {
		if err := unix.Unlinkat(int(infoDir.Fd()), relative+".trashinfo", 0); err != nil && err != unix.ENOENT {
			return true, apiError(errOperation, msgTrashMetadata)
		}
	}
	return true, nil
}

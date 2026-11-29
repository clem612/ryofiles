package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// trashFilesRoot is the same desktop Trash the UI browses. It is derived from
// HOME, not from a path the UI sends.
func trashFilesRoot() (string, *APIError) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", apiError(errNoHome, msgNoHome)
	}
	return filepath.Join(home, ".local", "share", "Trash", "files"), nil
}

// deleteTrashItem removes one item from the desktop Trash permanently. The
// path is confined to the Trash root with os.Root, so a symlinked parent or a
// path outside Trash cannot delete anything else. There is no shell and no
// network here.
func deleteTrashItem(ctx context.Context, path string) *APIError {
	if strings.Contains(path, "\x00") {
		return apiError(errBadPath, msgBadPath)
	}
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return pathErr
	}
	rootPath, rootErr := trashFilesRoot()
	if rootErr != nil {
		return rootErr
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

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return apiError(errOperation, msgOperation)
	}
	defer root.Close()
	// OB-025: os.Root keeps the delete inside Trash even through symlinks.
	if err := root.RemoveAll(relative); err != nil {
		return apiError(errOperation, msgOperation)
	}
	return nil
}

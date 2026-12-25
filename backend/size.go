// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"io/fs"
	"path/filepath"
)

// folderSizes sums the contents of directories in one batched request. A
// directory's own stat size is only its inode, so it cannot answer "how much
// data is in here". The walk does not follow symlinks and is cancellable, so a
// large folder never blocks the request queue. An unreadable descendant marks
// the row invalid and keeps the readable totals; the frontend labels those
// partial totals instead of showing them as exact.
func folderSizes(ctx context.Context, paths []string) (FolderSizeResult, *APIError) {
	if err := checkBatch(paths); err != nil {
		return FolderSizeResult{}, err
	}

	result := FolderSizeResult{Sizes: make([]FolderSize, 0, len(paths))}
	for _, path := range paths {
		if ctx.Err() != nil {
			return FolderSizeResult{}, apiError(errCancelled, msgCancelled)
		}
		clean, info, rowErr := resolveBatchPath(path)
		if rowErr != "" {
			result.Sizes = append(result.Sizes, FolderSize{Path: clean, Error: rowErr})
			continue
		}
		if !info.IsDir() {
			result.Sizes = append(result.Sizes, FolderSize{
				Path: clean, Size: info.Size(), Valid: true,
			})
			continue
		}

		size, files, folders, cause, err := walkFolderSize(ctx, clean)
		if err != nil {
			return FolderSizeResult{}, apiError(errCancelled, msgCancelled)
		}
		result.Sizes = append(result.Sizes, FolderSize{
			Path: clean, Size: size, Files: files, Folders: folders,
			Valid: cause == "", Error: cause,
		})
	}
	return result, nil
}

// walkFolderSize keeps walking after a descendant read error so the readable
// part is still reported with a pinned cause. Keep any entries returned
// alongside an enumeration error.
func walkFolderSize(ctx context.Context, root string) (int64, int, int, string, error) {
	size, files, folders := int64(0), 0, 0
	rootFailed, partial := false, false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if walkErr != nil {
			if path == root {
				rootFailed = true
			} else {
				partial = true
				// The directory was counted on entry before WalkDir tried to
				// read it. Drop it so counts cover only readable entries and a
				// folder whose only child is unreadable has no invented data.
				if entry != nil && entry.IsDir() && folders > 0 {
					folders--
				}
			}
			return nil
		}
		if path == root {
			rootFailed = !entry.IsDir()
			return nil
		}
		if entry.IsDir() {
			folders++
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			partial = true
			return nil
		}
		size += info.Size()
		files++
		return nil
	})
	if err != nil {
		return 0, 0, 0, "", err
	}
	if rootFailed && files == 0 && folders == 0 {
		return size, files, folders, msgCouldNotOpenFolder, nil
	}
	if partial || rootFailed {
		return size, files, folders, msgPartialFolder, nil
	}
	return size, files, folders, "", nil
}

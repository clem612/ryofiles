package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// folderSizes sums the contents of directories in one batched request. A
// directory's own stat size is only its inode, so it cannot answer "how much
// data is in here". The walk does not follow symlinks and is cancellable, so a
// large folder never blocks the request queue.
func folderSizes(ctx context.Context, paths []string) (FolderSizeResult, *APIError) {
	if len(paths) == 0 {
		return FolderSizeResult{}, apiError(errBadRequest, msgNoPaths)
	}
	if len(paths) > maxStatPaths {
		return FolderSizeResult{}, apiError(errBadRequest, msgTooManyPaths)
	}

	result := FolderSizeResult{Sizes: make([]FolderSize, 0, len(paths))}
	for _, path := range paths {
		if strings.Contains(path, "\x00") {
			result.Sizes = append(result.Sizes, FolderSize{Path: path, Error: msgBadPath})
			continue
		}
		clean, pathErr := expandPath(path)
		if pathErr != nil {
			result.Sizes = append(result.Sizes, FolderSize{Path: path, Error: pathErr.Message})
			continue
		}
		info, err := os.Stat(clean)
		if err != nil {
			result.Sizes = append(result.Sizes, FolderSize{Path: clean, Error: msgCouldNotRead})
			continue
		}
		if !info.IsDir() {
			result.Sizes = append(result.Sizes, FolderSize{Path: clean, Size: info.Size()})
			continue
		}

		size, files, folders := int64(0), 0, 0
		err = filepath.WalkDir(clean, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if entry.IsDir() {
				if path != clean {
					folders++
				}
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			size += info.Size()
			files++
			return nil
		})
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return FolderSizeResult{}, apiError(errCancelled, msgCancelled)
			}
			result.Sizes = append(result.Sizes, FolderSize{Path: clean, Error: msgCouldNotRead})
			continue
		}

		result.Sizes = append(result.Sizes, FolderSize{
			Path: clean, Size: size, Files: files, Folders: folders,
		})
	}
	return result, nil
}

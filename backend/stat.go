package main

import (
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

// A batch is bounded so one request cannot make us stat an unbounded list.
const maxStatPaths = 2048

// statPaths reads metadata for a batch of paths in one request. One bad path
// is reported on that entry alone; it never fails the whole batch.
func statPaths(paths []string) (StatResult, *APIError) {
	if len(paths) == 0 {
		return StatResult{}, apiError(errBadRequest, msgNoPaths)
	}
	if len(paths) > maxStatPaths {
		return StatResult{}, apiError(errBadRequest, msgTooManyPaths)
	}

	result := StatResult{Stats: make([]FileStat, 0, len(paths))}
	for _, path := range paths {
		if strings.Contains(path, "\x00") {
			result.Stats = append(result.Stats, FileStat{Path: path, Error: msgBadPath})
			continue
		}
		clean, pathErr := expandPath(path)
		if pathErr != nil {
			result.Stats = append(result.Stats, FileStat{Path: path, Error: pathErr.Message})
			continue
		}
		info, err := os.Stat(clean)
		if err != nil {
			result.Stats = append(result.Stats, FileStat{Path: clean, Error: msgCouldNotRead})
			continue
		}

		kind := "file"
		if info.IsDir() {
			kind = "dir"
		} else if info.Mode()&os.ModeSymlink != 0 {
			kind = "link"
		}

		owner, group := ownerAndGroup(info)

		files, folders := 0, 0
		if info.IsDir() {
			entries, err := os.ReadDir(clean)
			if err != nil {
				result.Stats = append(result.Stats, FileStat{Path: clean,
					Error: msgCouldNotRead})
				continue
			}
			for _, entry := range entries {
				if entry.IsDir() {
					folders++
				} else {
					files++
				}
			}
		}

		result.Stats = append(result.Stats, FileStat{
			Path:        clean,
			Kind:        kind,
			Size:        info.Size(),
			Modified:    info.ModTime().Unix(),
			Owner:       owner,
			Group:       group,
			Permissions: info.Mode().String(),
			Files:       files,
			Folders:     folders,
		})
	}
	return result, nil
}

// ownerAndGroup keeps a numeric id when there is no name to resolve, so a
// missing passwd or group entry still yields a useful, stable label.
func ownerAndGroup(info os.FileInfo) (string, string) {
	uid, gid := uint32(0), uint32(0)
	if sys, ok := info.Sys().(*syscall.Stat_t); ok {
		uid, gid = sys.Uid, sys.Gid
	}

	owner := strconv.FormatUint(uint64(uid), 10)
	if found, err := user.LookupId(owner); err == nil && found.Username != "" {
		owner = found.Username
	}

	group := strconv.FormatUint(uint64(gid), 10)
	if found, err := user.LookupGroupId(group); err == nil && found.Name != "" {
		group = found.Name
	}

	return owner, group
}

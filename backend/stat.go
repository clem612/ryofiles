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

// checkBatch rejects an empty or oversized path batch. The two batch handlers
// return different result types, so the caller supplies its own empty value.
func checkBatch(paths []string) *APIError {
	if len(paths) == 0 {
		return apiError(errBadRequest, msgNoPaths)
	}
	if len(paths) > maxStatPaths {
		return apiError(errBadRequest, msgTooManyPaths)
	}
	return nil
}

// resolveBatchPath expands and stats one path in a batch. It returns the path
// and error message a result entry records; info is nil when rowErr is set. A
// bad entry is reported on its own row and never fails the batch.
func resolveBatchPath(path string) (string, os.FileInfo, string) {
	if strings.Contains(path, "\x00") {
		return path, nil, msgBadPath
	}
	clean, err := expandPath(path)
	if err != nil {
		return path, nil, err.Message
	}
	info, statErr := os.Stat(clean)
	if statErr != nil {
		return clean, nil, msgCouldNotRead
	}
	return clean, info, ""
}

// statPaths reads metadata for a batch of paths in one request. One bad path
// is reported on that entry alone; it never fails the whole batch.
func statPaths(paths []string) (StatResult, *APIError) {
	if err := checkBatch(paths); err != nil {
		return StatResult{}, err
	}

	result := StatResult{Stats: make([]FileStat, 0, len(paths))}
	for _, path := range paths {
		clean, info, rowErr := resolveBatchPath(path)
		if rowErr != "" {
			result.Stats = append(result.Stats, FileStat{Path: clean, Error: rowErr})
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

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// A historyGuard lives for one operation. Ordinary callers need no tracking.
// A distinct wire command keeps older backends from silently replaying a
// mutation after ignoring an unknown identity field.
type historyGuard struct {
	expected, destination string
	expectedList          []string
	id, sourceID          string
	ids                   []string
}

type historyResult struct {
	value        any
	id, sourceID string
	ids          []string
}

func historyChanged() *APIError {
	return apiError(errHistoryChanged, msgHistoryChanged)
}

func (req Request) operation() string {
	if req.Cmd == "history" {
		return req.HistoryCmd
	}
	return req.Cmd
}

func handleHistory(ctx context.Context, req Request) (any, *APIError) {
	h := &historyGuard{}
	if req.Cmd == "history" {
		// Named replays have their own historyCmd so a backend without
		// exact-name support rejects them instead of losing the chosen name.
		named := false
		switch req.HistoryCmd {
		case "moveNamed":
			req.Cmd = "move"
			named = true
		case "copyNamed":
			req.Cmd = "copy"
			named = true
		default:
			req.Cmd = req.HistoryCmd
		}
		if req.Conflict != "" || (req.HistoryName != "" && !named) {
			return nil, historyChanged()
		}
		switch req.Cmd {
		case "createFile", "createFolder", "createDocument", "extract", "compress", "shrink":
			// Creation cannot overwrite an occupied name.
		case "renameAll":
			if len(req.Paths) == 0 || len(req.HistoryIDs) != len(req.Paths) {
				return nil, historyChanged()
			}
			for _, id := range req.HistoryIDs {
				if id == "" {
					return nil, historyChanged()
				}
			}
			h.expectedList = req.HistoryIDs
		case "rename", "move", "copy", "link", "setPermissions", "trash", "restoreTrashItem":
			if req.HistoryID == "" {
				return nil, historyChanged()
			}
			h.expected = req.HistoryID
			if req.Cmd == "restoreTrashItem" {
				if req.HistoryDestination == "" {
					return nil, historyChanged()
				}
				h.destination = req.HistoryDestination
			}
			if req.Cmd == "move" {
				req.NoCrossDevice = true
			}
			if named {
				if req.HistoryName == "" || req.Name != "" || validNewName(req.HistoryName) != nil {
					return nil, historyChanged()
				}
				req.Name = req.HistoryName
				req.Conflict = conflictKeepBoth
			}
			// Give a consistent reason even if the name disappeared or
			// changed type. Check again at the operation's pinned source.
			clean, err := expandTargetPath(req.Path)
			if err != nil || h.check(unix.AT_FDCWD, clean) != nil {
				return nil, historyChanged()
			}
		default:
			return nil, apiError(errUnknownCommand, msgUnknownCommand)
		}
	}
	result, err := handleCommand(ctx, req, h)
	if err != nil {
		if _, ok := result.(resultOnError); ok {
			return result, err
		}
		return nil, err
	}
	return historyResult{result, h.id, h.sourceID, h.ids}, nil
}

// Birth time distinguishes reused inode numbers without invalidating older
// entries on each rename or chmod. Never fall back to a path or mtime.
// Keep inode numbers out of JavaScript's floating-point representation.
func historyIDAt(dir int, name string) string {
	const mask = unix.STATX_INO | unix.STATX_TYPE | unix.STATX_BTIME
	var st unix.Statx_t
	if unix.Statx(dir, name, unix.AT_SYMLINK_NOFOLLOW|unix.AT_EMPTY_PATH, mask, &st) != nil ||
		st.Mask&mask != mask || st.Btime == (unix.StatxTimestamp{}) {
		return ""
	}
	return fmt.Sprintf("%x:%x:%x:%x:%x:%x", st.Dev_major, st.Dev_minor, st.Ino, st.Mode&unix.S_IFMT, uint64(st.Btime.Sec), st.Btime.Nsec)
}

func (h *historyGuard) check(dir int, name string) *APIError {
	if h == nil {
		return nil
	}
	h.id = historyIDAt(dir, name)
	if h.expected != "" && h.id != h.expected {
		return historyChanged()
	}
	return nil
}

func (h *historyGuard) created(dir int, name string) {
	if h != nil {
		h.id = historyIDAt(dir, name)
	}
}

func (h *historyGuard) published(d *transferDestination, landed fileStamp) {
	if h != nil {
		h.created(d.fd(), d.name)
		if !landed.matchesAt(d.fd(), d.name) {
			h.id = ""
		}
	}
}

func (h *historyGuard) createdPath(path string) {
	if h != nil {
		h.id = historyIDAt(unix.AT_FDCWD, path)
	}
}

func (h *historyGuard) createdChild(root *os.Root, name string) {
	if h == nil {
		return
	}
	h.id = ""
	if dir, err := root.Open("."); err == nil {
		defer dir.Close()
		h.created(int(dir.Fd()), name)
	}
}

func extractArchiveWithHistory(ctx context.Context, archive, target, only, password string, h *historyGuard) (string, *APIError) {
	out, err := extractArchive(ctx, archive, target, only, password)
	if err == nil {
		h.createdPath(out)
	}
	return out, err
}

func compressEntriesWithHistory(ctx context.Context, paths []string, target, name string, h *historyGuard) (string, *APIError) {
	out, err := compressEntries(ctx, paths, target, name)
	if err == nil {
		h.createdPath(out)
	}
	return out, err
}

func shrinkPictureWithHistory(ctx context.Context, path string, longest, quality int, h *historyGuard) (string, *APIError) {
	out, err := shrinkPicture(ctx, path, longest, quality)
	if err == nil {
		h.createdPath(out)
	}
	return out, err
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Kept as a seam to exercise changes reported by a device during rename.
var publishAt = func(parent int, name string, dest int, chosen string) error {
	return unix.Renameat2(parent, name, dest, chosen, unix.RENAME_NOREPLACE)
}

// Only a matching Trash record AND the old inode justify an automatic
// rollback. Use the already pinned destination, and never displace a late
// claimant. If identity cannot be proved leave the Trash item recoverable.
func (d *transferDestination) recoverReplacement(trashed string) bool {
	if trashed == "" || !d.stillHere() {
		return false
	}
	root, name := filepath.Dir(trashed), filepath.Base(trashed)
	if matchingTrashRoot(trashed) != root {
		return false
	}
	src, err := openDirNoSymlinks(root)
	if err != nil {
		return false
	}
	defer unix.Close(src)
	info, err := openTrashInfoDir(root)
	if err != nil {
		return false
	}
	defer info.Close()
	record, ok := readTrashInfoAt(info, name, trashBaseDir(root))
	if !ok || record.OriginalPath != d.path() {
		return false
	}
	if _, ok := d.replace.afterRename(src, name); !ok {
		return false
	}
	if err := publishAt(src, name, d.fd(), d.name); err != nil {
		return false
	}
	if unix.Fsync(d.fd()) != nil {
		return false
	}
	_ = unix.Unlinkat(int(info.Fd()), name+".trashinfo", 0)
	return true
}

// GIO needs the original pathname for a usable .trashinfo record. Check
// both the parent and the selected entry after taking the Trash inventory.
// Once Trash starts, finish publication or rollback even on cancellation.
func (d *transferDestination) publishReplacement(ctx context.Context, parent int, name string, ready fileStamp) *APIError {
	before := trashEntryPaths(trashRootsOf(d.path()))
	if err := ctx.Err(); err != nil {
		return classifyOpError(err)
	}
	if !ready.matchesAt(parent, name) {
		return apiError(errBadSource, msgSourceChanged)
	}
	if !d.stillHere() || !d.replace.matchesAt(d.fd(), d.name) {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	if err := beginPublication(ctx); err != nil {
		return err
	}
	timed, cancel := gioContext(context.WithoutCancel(ctx))
	defer cancel()
	err := gioRunner(timed, "trash", "--", d.path())
	var failure *APIError
	switch {
	case err != nil:
		if d.replace.matchesAt(d.fd(), d.name) {
			return gioError(timed, err)
		}
		failure = gioError(timed, err)
	case !d.stillHere():
		failure = apiError(errBadTarget, msgDestinationChanged)
	case !ready.matchesAt(parent, name):
		failure = apiError(errBadSource, msgSourceChanged)
	default:
		if err := publishAt(parent, name, d.fd(), d.name); err == nil {
			return nil
		} else {
			failure = renameError(err)
		}
	}
	if d.recoverReplacement(findNewTrashEntry(d.path(), before)) {
		return failure
	}
	return apiError(errOperation, msgReplaceRecovery)
}

// EXDEV can only trigger the copy fallback before Trash. A race for an
// automatically numbered name can retry without copying the payload again.
func (d *transferDestination) publish(ctx context.Context, parent int, name, original string, ready fileStamp, nativeMove bool) (cross bool, result *APIError) {
	for {
		if err := ctx.Err(); err != nil {
			return false, classifyOpError(err)
		}
		if !d.stillHere() {
			return false, apiError(errBadTarget, msgDestinationChanged)
		}
		if !ready.matchesAt(parent, name) {
			return false, apiError(errBadSource, msgSourceChanged)
		}
		if d.replace != nil {
			if !d.replace.matchesAt(d.fd(), d.name) {
				return false, apiError(errBadTarget, msgDestinationChanged)
			}
			if !nativeMove {
				return false, d.publishReplacement(ctx, parent, name, ready)
			}
		}
		rename := publishAt
		if nativeMove {
			rename = renameNoReplaceAt
		}
		if err := beginPublication(ctx); err != nil {
			return false, err
		}
		err := rename(parent, name, d.fd(), d.name)
		if err != nil {
			resumeTransfer(ctx)
		}
		switch {
		case err == nil:
			return false, nil
		case nativeMove && errors.Is(err, unix.EXDEV):
			return true, nil
		case errors.Is(err, unix.EEXIST) && d.replace != nil:
			return false, d.publishReplacement(ctx, parent, name, ready)
		case errors.Is(err, unix.EEXIST) && d.autoName:
			d.name, result = freeName(d.root, original)
			if result != nil {
				return false, result
			}
		default:
			return false, renameError(err)
		}
	}
}

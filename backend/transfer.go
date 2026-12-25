// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

func copyEntry(ctx context.Context, path, target string) (string, *APIError) {
	return copyEntryWithConflict(ctx, path, target, conflictRefuse, "")
}

func copyEntryWithConflict(ctx context.Context, path, target, conflict, chosen string) (string, *APIError) {
	full, _, _, err := transferEntry(ctx, path, target, false, false, conflict, chosen, nil)
	return full, err
}

func moveEntry(ctx context.Context, path, target string) (string, *APIError) {
	full, _, _, err := moveEntryChecked(ctx, path, target, false, conflictRefuse, "")
	return full, err
}

func moveEntryChecked(ctx context.Context, path, target string, noCrossDevice bool, conflict, chosen string) (string, string, bool, *APIError) {
	return transferEntry(ctx, path, target, true, noCrossDevice, conflict, chosen, nil)
}

func transferEntry(ctx context.Context, path, target string, move, noCrossDevice bool, conflict, chosen string, h *historyGuard) (string, string, bool, *APIError) {
	if err := validConflict(conflict); err != nil {
		return "", "", false, err
	}
	clean, apiErr := expandTargetPath(path)
	if apiErr != nil {
		return "", "", false, apiErr
	}
	folder, apiErr := expandTargetPath(target)
	if apiErr != nil {
		return "", "", false, apiErr
	}
	if err := checkSourceExists(clean); err != nil {
		return "", "", false, err
	}
	if targetInsideSource(clean, folder) {
		return "", "", false, apiError(errBadTarget, msgOutsideSource)
	}
	if err := ctx.Err(); err != nil {
		return "", "", false, classifyOpError(err)
	}
	// Paused before it began: the old one stays where it is until then, and what
	// is there is looked at afterwards.
	if conflict == conflictReplace && waitWhilePaused(ctx) != nil {
		return "", "", false, apiError(errCancelled, msgCancelled)
	}
	d, apiErr := selectDestination(clean, folder, conflict, chosen)
	if apiErr != nil {
		return "", "", false, apiErr
	}
	defer d.close()
	if d.skip {
		return "", "", false, nil
	}

	parent, err := filepath.EvalSymlinks(filepath.Dir(clean))
	if err != nil {
		return "", "", false, apiError(errBadSource, msgBadSource)
	}
	if !utf8.ValidString(parent) {
		return "", "", false, apiError(errBadSource, msgUnsupportedName)
	}
	src, err := openDirNoSymlinks(parent)
	if err != nil {
		return "", "", false, apiError(errBadSource, msgBadSource)
	}
	defer unix.Close(src)
	name := filepath.Base(clean)
	source, err := transferStampAt(src, name)
	if err != nil {
		return "", "", false, classifyOpError(err)
	}
	if containsDir(source, d.fd()) {
		return "", "", false, apiError(errBadTarget, msgOutsideSource)
	}
	if d.replace != nil {
		if d.replace.sameObject(source) {
			return "", "", false, apiError(errBadTarget, msgSameItem)
		}
		if containsDir(*d.replace, src) {
			return "", "", false, apiError(errBadTarget, msgReplaceHoldsSource)
		}
	}
	if h != nil {
		if err := h.check(src, name); err != nil || !source.matchesAt(src, name) {
			return "", "", false, historyChanged()
		}
		if !move {
			h.sourceID = h.id
		}
	}
	original := filepath.Join(parent, name)
	if move {
		cross, err := d.publish(ctx, src, name, name, source, true)
		if err != nil {
			return "", "", false, err
		}
		if !cross {
			return d.path(), original, false, nil
		}
		if noCrossDevice {
			return "", "", false, apiError(errBadTarget, msgCrossDeviceMove)
		}
	}
	defer measure(ctx, original)()
	r := &copyRecord{name: name, src: source}
	if err := r.stageAndPublish(ctx, src, d, move); err != nil {
		return "", "", false, err
	}
	if move && h != nil {
		h.id = ""
	} else {
		h.published(d, r.dst)
	}
	return d.path(), original, move, nil
}

// Stage the entire tree under a private sibling. No cancellation, short
// write, metadata failure, or pre-publication sync failure can expose a
// partial tree at the final name or displace an existing destination.
func (r *copyRecord) stageAndPublish(ctx context.Context, src int, d *transferDestination, move bool) (result *APIError) {
	stage, err := newTransferStage(d.fd(), ".ryofiles-copy-")
	if err != nil {
		return classifyOpError(err)
	}
	parent, payload := stage.fd, "item"
	if r.src.isDir() {
		// Moving a read-only directory between parents requires write
		// permission on it to update "..". Keep the same parent throughout.
		parent, payload = d.fd(), stage.name
		r.dst = stage.stamp
	}
	published := false
	defer func() {
		var cleanupErr error
		if !published {
			cleanupErr = r.discard(parent, payload)
		}
		if r.src.isDir() {
			unix.Close(stage.fd)
		} else if published {
			stage.finish()
		} else if err := stage.close(); err != nil {
			cleanupErr = err
		}
		if cleanupErr != nil {
			result = apiError(errOperation, msgCleanupFailed)
		}
	}()
	r.move = move
	if err := r.copyAt(ctx, src, parent, payload, d.name, nil); err != nil {
		return classifyOpError(err)
	}
	if err := syncCopy(parent); err != nil {
		return classifyOpError(err)
	}
	if err := r.verify(ctx, src, r.name, parent, payload); err != nil {
		return classifyOpError(err)
	}
	if _, err := d.publish(ctx, parent, payload, r.name, r.dst, false); err != nil {
		return err
	}
	published = true
	landed, ok := r.dst.afterRename(d.fd(), d.name)
	if !ok {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	r.dst = landed
	// fsyncing a file alone does not make its new directory entry durable.
	if syncTransferFD(d.fd()) != nil {
		return apiError(errOperation, msgSyncPublished)
	}
	if move {
		return r.retireSource(src, d)
	}
	return nil
}

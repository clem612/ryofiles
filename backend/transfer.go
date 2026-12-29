// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

func handleTransfer(ctx context.Context, req Request, h *historyGuard) (any, *APIError) {
	move := req.Cmd == "move"
	lost := new(atomic.Bool)
	if move {
		ctx = context.WithValue(ctx, lostNotesKey{}, lost)
	}
	phone := phoneTransfer{contentsOnly: req.PhoneContentsOnly}
	path, source, cross, err := transferEntry(ctx, req.Path, req.Target, move, req.NoCrossDevice, req.Conflict, req.Name, h, &phone)
	if err != nil {
		if phone.result != (transferDetails{}) {
			return phone.result, err
		}
		return nil, err
	}
	if move || phone.toPhone {
		if !move {
			source = ""
		}
		result := transferResult{
			path: path, source: source, crossDevice: cross,
			phoneDestination: phone.toPhone, phoneMetadataChanged: phone.metadataChanged,
		}
		if move {
			result.notesLost = lost.Load()
		}
		return result, nil
	}
	return path, nil
}

func copyEntry(ctx context.Context, path, target string) (string, *APIError) {
	return copyEntryWithConflict(ctx, path, target, conflictRefuse, "")
}

func copyEntryWithConflict(ctx context.Context, path, target, conflict, chosen string) (string, *APIError) {
	full, _, _, err := transferEntry(ctx, path, target, false, false, conflict, chosen, nil, nil)
	return full, err
}

func moveEntry(ctx context.Context, path, target string) (string, *APIError) {
	full, _, _, err := moveEntryChecked(ctx, path, target, false, conflictRefuse, "")
	return full, err
}

func moveEntryChecked(ctx context.Context, path, target string, noCrossDevice bool, conflict, chosen string) (string, string, bool, *APIError) {
	return transferEntry(ctx, path, target, true, noCrossDevice, conflict, chosen, nil, nil)
}

func transferEntry(ctx context.Context, path, target string, move, noCrossDevice bool, conflict, chosen string, h *historyGuard, phone *phoneTransfer) (string, string, bool, *APIError) {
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
	base := gvfsRootDir()
	sourceScheme, _ := phoneTransferPath(base, clean)
	targetScheme, _ := phoneTransferPath(base, folder)
	if apiErr := refusePhoneWrite(targetScheme); apiErr != nil {
		return "", "", false, apiErr
	}
	phoneGateHeld := false
	acquirePhoneGate := func() *APIError {
		if phoneGateHeld {
			return nil
		}
		if err := beginPhoneOperation(ctx); err != nil {
			return err
		}
		phoneGateHeld = true
		return nil
	}
	defer func() {
		if phoneGateHeld {
			phoneGateHeld = false
			endPhoneOperation()
		}
	}()
	// Take the serialized phone gate before any path lookup or stat reaches
	// MTP. Otherwise parallel copy requests contend on the single GVfs MTP
	// session before they even queue here.
	if sourceScheme != "" || targetScheme != "" {
		if err := acquirePhoneGate(); err != nil {
			return "", "", false, err
		}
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
	original := filepath.Join(parent, name)
	fromScheme, fromPath := phoneTransferPath(base, parent)
	toScheme, toPath := phoneTransferPath(base, d.parent)
	fromPhone, toPhone := fromPath != "", toPath != ""
	if parent == base {
		if scheme, _ := phoneTransferPath(base, original); scheme != "" {
			return "", "", false, apiError(errBadTarget, msgPhoneTransferRoot)
		}
	}
	if fromPhone && gvfsPTPStoreRootAt(base, original) {
		return "", "", false, apiError(errBadTarget, msgPhoneTransferRoot)
	}
	if apiErr := refusePhoneWrite(toScheme); apiErr != nil {
		return "", "", false, apiErr
	}
	if phone != nil && phone.contentsOnly && (move || !toPhone) {
		return "", "", false, apiError(errBadTarget, msgPhoneCopyTarget)
	}
	if fromPhone || toPhone {
		if err := acquirePhoneGate(); err != nil {
			return "", "", false, err
		}
		if phone == nil {
			phone = &phoneTransfer{}
		}
		phone.fromPhone, phone.toPhone = fromPhone, toPhone
		phone.fromScheme, phone.toScheme = fromScheme, toScheme
		phone.sourceParent = parent
		if phone.fromPhone {
			if err := verifyPhoneParent(base, fromPath, src); err != nil {
				return "", "", false, err
			}
		}
		if phone.toPhone {
			if err := verifyPhoneParent(base, toPath, d.fd()); err != nil {
				return "", "", false, err
			}
			if d.replace != nil {
				return "", "", false, apiError(errTrashUnsupported, msgTrashUnsupported)
			}
		}
		if move && noCrossDevice {
			return "", "", false, apiError(errBadTarget, msgPhoneMoveConfirm)
		}
	} else {
		phone = nil
	}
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
	if move && phone == nil {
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
	if source.isDir() {
		defer measure(ctx, original)()
	} else if source.mode&unix.S_IFMT == unix.S_IFREG {
		// A regular file's total is already known. Avoid a background stat
		// (which would reach MTP) just to measure it again.
		progressOf(ctx).total.Store(source.size)
	}
	r := &copyRecord{name: name, src: source, phone: phone}
	if err := r.stageAndPublish(ctx, src, d, move); err != nil {
		return "", "", false, err
	}
	if h != nil && (move || toPhone) {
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
	onPhone := r.phone != nil && r.phone.toPhone
	parent, payload := d.fd(), ""
	var stage *transferStage
	switch {
	case onPhone && !r.src.isDir():
		// GVfs implements a change of both parent and name with two
		// distinct MTP operations. Publish at a sibling name instead.
		payload = transferStageName(".ryofiles-copy-", d.name)
	default:
		var err error
		stage, err = newTransferStage(parent, ".ryofiles-copy-")
		if err != nil {
			return classifyOpError(err)
		}
		if r.src.isDir() {
			// A read-only directory can be renamed within its own parent.
			payload, r.dst = stage.name, stage.stamp
		} else {
			parent, payload = stage.fd, "item"
		}
	}
	published := false
	defer func() {
		var cleanupErr error
		if !published {
			cleanupErr = r.discard(parent, payload)
		}
		if stage != nil {
			if r.src.isDir() {
				unix.Close(stage.fd)
			} else if published {
				stage.finish()
			} else if err := stage.close(); err != nil {
				cleanupErr = err
			}
		}
		if cleanupErr != nil {
			if r.phone != nil {
				r.phone.result.CleanupIncomplete = true
			} else {
				result = apiError(errOperation, msgCleanupFailed)
			}
		}
	}()
	r.move = move
	if err := r.copyAt(ctx, src, parent, payload, d.name, nil); err != nil {
		return classifyOpError(err)
	}
	if err := syncCopy(parent); err != nil {
		return classifyOpError(err)
	}
	if err := r.verify(ctx, src, r.name, parent, payload, verifyStaged); err != nil {
		return classifyOpError(err)
	}
	if _, err := d.publish(ctx, parent, payload, r.name, r.dst, false); err != nil {
		return err
	}
	published = true
	var landed fileStamp
	var ok bool
	if onPhone {
		landed, ok = r.dst.mtpTimesAt(d.fd(), d.name)
	} else {
		landed, ok = r.dst.afterRename(d.fd(), d.name)
	}
	if r.phone != nil {
		r.phone.result.DestinationChanged = true
	}
	if !ok {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	r.dst = landed
	// fsyncing a file alone does not make its new directory entry durable.
	if syncTransferFD(d.fd()) != nil {
		return apiError(errOperation, msgSyncPublished)
	}
	if r.phone != nil {
		if !d.stillHere() {
			return apiError(errBadTarget, msgDestinationChanged)
		}
		// Publication is committed: a stop request no longer cancels this
		// context. The context is still used so a long published read-back
		// can pause and so closing the window ends a paused job.
		if err := r.verify(ctx, src, r.name, d.fd(), d.name, verifyPublished); err != nil {
			return classifyOpError(err)
		}
		r.phone.result.PublishedPath = d.path()
	}
	if move {
		return r.retireSource(ctx, src, d)
	}
	return nil
}

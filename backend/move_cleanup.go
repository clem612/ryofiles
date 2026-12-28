// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// OB-039: GVfs MTP can update a renamed root's times only after both trees are verified.
// Validate both complete trees before publishing and again before removing
// any source entry. A write to an existing child need not change the parent.
func (r *copyRecord) verify(ctx context.Context, src int, srcName string, dst int, dstName string, phase transferVerification) error {
	if r.phone != nil {
		defer progressOf(ctx).beginVerifying()()
	}
	r = r.primary()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !r.src.matchesAt(src, srcName) {
		return apiError(errBadSource, msgSourceChanged)
	}
	onPhone := r.phone != nil && r.phone.toPhone
	if onPhone {
		stamp, ok := r.dst.mtpTimesAt(dst, dstName)
		if !ok {
			return apiError(errBadTarget, msgDestinationChanged)
		}
		r.dst = stamp
		if phase == verifyPublished &&
			(r.src.mode != stamp.mode || r.src.uid != stamp.uid || r.src.gid != stamp.gid || r.src.mtime != stamp.mtime) {
			r.phone.metadataChanged = true
		}
	} else if !r.dst.matchesAt(dst, dstName) {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	if !r.src.isDir() {
		if r.phone != nil {
			return r.verifyPhoneFile(ctx, src, srcName, dst, dstName, phase)
		}
		return nil
	}
	in, err := r.src.openAt(src, srcName)
	if err != nil {
		return apiError(errBadSource, msgSourceChanged)
	}
	source := os.NewFile(uintptr(in), srcName)
	defer source.Close()
	out, err := r.dst.openAt(dst, dstName)
	if err != nil {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	destination := os.NewFile(uintptr(out), dstName)
	defer destination.Close()
	if r.phone != nil {
		if err := r.verifyPhoneChildren(ctx, source, apiError(errBadSource, msgSourceChanged)); err != nil {
			return err
		}
		if err := r.verifyPhoneChildren(ctx, destination, apiError(errBadTarget, msgDestinationChanged)); err != nil {
			return err
		}
	}
	for _, child := range r.children {
		if err := child.verify(ctx, in, child.name, out, child.name, phase); err != nil {
			return err
		}
	}
	return nil
}

// Removal has no ReadDir and no RemoveAll. Only names in the finished copy
// are candidates, rechecked at each step. An added child blocks rmdir.
func (r *copyRecord) removeCopied(ctx context.Context, src int, srcName string, dst int, dstName string, published func() bool) error {
	if r.phone != nil {
		defer progressOf(ctx).beginVerifying()()
	}
	r = r.primary()
	if !r.src.matchesAt(src, srcName) || !r.dst.matchesAt(dst, dstName) || !published() {
		return unix.ESTALE
	}
	if !r.src.isDir() {
		if r.phone != nil {
			// A phone can report the same timestamp for two same-size
			// writes. Recheck the MTP endpoint just before unlinking.
			if err := r.verifyPhoneFile(ctx, src, srcName, dst, dstName, verifyRetiredSource); err != nil {
				return err
			}
			if err := r.verifyPhoneFile(ctx, src, srcName, dst, dstName, verifyPublished); err != nil {
				return err
			}
			if !r.src.matchesAt(src, srcName) || !published() {
				return unix.ESTALE
			}
		}
		if r.dst.nlink > 1 && r.src.nlink > 1 {
			return r.unlinkShared(src, srcName)
		}
		return unix.Unlinkat(src, srcName, 0)
	}
	in, err := r.src.openAt(src, srcName)
	if err != nil {
		return err
	}
	defer unix.Close(in)
	out, err := r.dst.openAt(dst, dstName)
	if err != nil {
		return err
	}
	defer unix.Close(out)
	for _, child := range r.children {
		if err := child.removeCopied(ctx, in, child.name, out, child.name, published); err != nil {
			return err
		}
	}
	// Removing our children changed the directory timestamps.
	current, err := transferStampAt(src, srcName)
	if err != nil || !r.src.sameObject(current) || !r.dst.matchesAt(dst, dstName) || !published() {
		return unix.ESTALE
	}
	return unix.Unlinkat(src, srcName, unix.AT_REMOVEDIR)
}

// Take the source out of the public namespace before unlinking. A name
// claimed between validation and rename is checked again *inside* our
// private directory. Restore any remainder without overwriting a new item.
func (r *copyRecord) retireSource(ctx context.Context, src int, d *transferDestination) *APIError {
	partial := apiError(errOperation, msgMoveCopyLeftOriginal)
	// Publication is behind us: a late stop must not interrupt source cleanup,
	// but a long phone read-back should still pause and show its phase.
	ctx = context.WithoutCancel(ctx)
	if r.phone != nil {
		partial = apiError(errOperation, msgPhoneMovePartial)
	}
	if !d.stillHere() || (r.phone == nil && r.verify(ctx, src, r.name, d.fd(), d.name, verifyPublished) != nil) {
		return partial
	}
	if r.phone.retireInPlace() {
		if !r.src.matchesAt(src, r.name) {
			return partial
		}
		published := func() bool {
			return r.dst.matchesAt(d.fd(), d.name) && d.stillHere()
		}
		if r.verify(ctx, src, r.name, d.fd(), d.name, verifyRetiredSource) != nil ||
			r.removeCopied(ctx, src, r.name, d.fd(), d.name, published) != nil {
			return partial
		}
		return nil
	}
	onPhone := r.phone != nil && r.phone.fromPhone
	parent, name := src, ""
	var recoveryDir string
	if r.phone != nil {
		recoveryDir = r.phone.sourceParent
	}
	if onPhone {
		name = transferStageName(".ryofiles-move-", r.name)
	} else {
		stage, err := newTransferStage(src, ".ryofiles-move-")
		if err != nil {
			return partial
		}
		defer stage.finish()
		parent, name = stage.fd, r.name
		recoveryDir = filepath.Join(recoveryDir, stage.name)
	}
	if !r.src.matchesAt(src, r.name) {
		return partial
	}
	if err := publishAt(src, r.name, parent, name); err != nil {
		if onPhone && r.phoneRecoveryAt(src, name, recoveryDir) {
			return apiError(errOperation, msgPhoneMoveRecovery)
		}
		return partial
	}
	published := func() bool {
		return r.dst.matchesAt(d.fd(), d.name) && (r.phone == nil || d.stillHere())
	}
	var renamed fileStamp
	var ok bool
	if onPhone {
		renamed, ok = r.src.mtpTimesAt(parent, name)
	} else {
		renamed, ok = r.src.afterRename(parent, name)
	}
	if ok && published() {
		r.src = renamed
		if r.verify(ctx, parent, name, d.fd(), d.name, verifyRetiredSource) == nil &&
			r.removeCopied(ctx, parent, name, d.fd(), d.name, published) == nil {
			return nil
		}
	}
	current, err := transferStampAt(parent, name)
	if err != nil || !r.src.sameObject(current) || publishAt(parent, name, src, r.name) != nil {
		if r.phone != nil {
			r.phoneRecoveryAt(parent, name, recoveryDir)
		}
		if onPhone {
			return apiError(errOperation, msgPhoneMoveRecovery)
		}
		return apiError(errOperation, msgMoveRecovery)
	}
	return partial
}

// Include a recovery path only while the pinned stage still names the
// original inode and the same directory is reachable at the reported path.
func (r *copyRecord) phoneRecoveryAt(parent int, name, dir string) bool {
	staged, err := transferStampAt(parent, name)
	if err != nil || !r.src.sameObject(staged) {
		return false
	}
	fd, err := openDirNoSymlinks(dir)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	if !staged.matchesAt(fd, name) {
		return false
	}
	r.phone.result.RecoveryPath = filepath.Join(dir, name)
	return true
}

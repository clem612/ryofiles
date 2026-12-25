// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"

	"golang.org/x/sys/unix"
)

// Validate both complete trees before publishing and again before removing
// any source entry. A write to an existing child need not change the parent.
func (r *copyRecord) verify(ctx context.Context, src int, srcName string, dst int, dstName string) error {
	r = r.primary()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !r.src.matchesAt(src, srcName) {
		return apiError(errBadSource, msgSourceChanged)
	}
	if !r.dst.matchesAt(dst, dstName) {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	if !r.src.isDir() {
		return nil
	}
	in, err := r.src.openAt(src, srcName)
	if err != nil {
		return apiError(errBadSource, msgSourceChanged)
	}
	defer unix.Close(in)
	out, err := r.dst.openAt(dst, dstName)
	if err != nil {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	defer unix.Close(out)
	for _, child := range r.children {
		if err := child.verify(ctx, in, child.name, out, child.name); err != nil {
			return err
		}
	}
	return nil
}

// Removal has no ReadDir and no RemoveAll. Only names in the finished copy
// are candidates, rechecked at each step. An added child blocks rmdir.
func (r *copyRecord) removeCopied(src int, srcName string, dst int, dstName string, published func() bool) error {
	r = r.primary()
	if !r.src.matchesAt(src, srcName) || !r.dst.matchesAt(dst, dstName) || !published() {
		return unix.ESTALE
	}
	if !r.src.isDir() {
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
		if err := child.removeCopied(in, child.name, out, child.name, published); err != nil {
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
func (r *copyRecord) retireSource(src int, d *transferDestination) *APIError {
	partial := apiError(errOperation, msgMoveCopyLeftOriginal)
	ctx := context.Background()
	if !d.stillHere() || r.verify(ctx, src, r.name, d.fd(), d.name) != nil {
		return partial
	}
	stage, err := newTransferStage(src, ".ryofiles-move-")
	if err != nil {
		return partial
	}
	defer stage.finish()
	if !r.src.matchesAt(src, r.name) || publishAt(src, r.name, stage.fd, r.name) != nil {
		return partial
	}
	published := func() bool { return r.dst.matchesAt(d.fd(), d.name) }
	renamed, ok := r.src.afterRename(stage.fd, r.name)
	if ok && d.stillHere() {
		r.src = renamed
		if r.verify(ctx, stage.fd, r.name, d.fd(), d.name) == nil &&
			r.removeCopied(stage.fd, r.name, d.fd(), d.name, published) == nil {
			return nil
		}
	}
	if publishAt(stage.fd, r.name, src, r.name) != nil {
		return apiError(errOperation, msgMoveRecovery)
	}
	return partial
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"

	"golang.org/x/sys/unix"
)

// errLinkPending tells the tree scheduler to park a file whose hard-link origin
// is still being copied by another worker, instead of blocking a worker.
var errLinkPending = errors.New("hard link origin is not ready")

func (o *linkOrigin) settled() (pending bool, err error) {
	select {
	case <-o.ready:
		return false, o.err
	default:
		return true, nil
	}
}

// copyFileEntry copies one regular file and returns the work its close and date
// still need, so FAT can move that off the worker. It records the created entry
// in parentRec, or leaves the record alone for a top-level call with nil. It
// returns pending when a hard-link follower must wait for another worker.
func (j *copier) copyFileEntry(parentRec *copyRecord, srcParent, dstParent int, rec *copyRecord, dstName, relative string, umask uint32, buf *[]byte, share func(int64)) (end func() error, pending bool, err error) {
	origin, isOrigin := j.links.startLink(rec, relative)
	if origin != nil {
		pending, err := origin.settled()
		if pending {
			return nil, true, nil
		}
		if err != nil {
			return nil, false, err
		}
		if parentRec != nil {
			parentRec.addChild(rec)
		}
		if err := origin.linkAfter(j.ctx, j.links.root, rec, srcParent, dstParent, dstName); err != nil {
			return nil, false, err
		}
		if !rec.src.matchesAt(srcParent, rec.name) {
			return nil, false, apiError(errBadSource, msgSourceChanged)
		}
		if !rec.dst.matchesAt(dstParent, dstName) {
			return nil, false, apiError(errBadTarget, msgDestinationChanged)
		}
		return nil, false, nil
	}
	if parentRec != nil {
		parentRec.addChild(rec)
	}
	finish := func(err error) {
		if isOrigin {
			j.links.finishOrigin(rec, err)
		}
	}
	fail := func(err error) (func() error, bool, error) {
		finish(err)
		return nil, false, err
	}

	if err := waitWhilePaused(j.ctx); err != nil {
		return fail(err)
	}
	fireCopyTrap(dstParent, srcParent, dstName)
	src, err := rec.src.openAt(srcParent, rec.name)
	if err != nil {
		return fail(err)
	}
	defer unix.Close(src)
	var st unix.Stat_t
	if err := unix.Fstat(src, &st); err != nil {
		return fail(err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG {
		return fail(apiError(errUnsupported, msgCopySpecial))
	}
	if stamped(&st) != rec.src {
		return fail(apiError(errBadSource, msgSourceChanged))
	}
	r, err := fileRights(src, &st, umask, j.move)
	if err != nil {
		return fail(transferMetadataError(err))
	}
	if share != nil {
		share(st.Size)
	}
	dst, err := unix.Openat(dstParent, dstName, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o600)
	if err != nil {
		return fail(err)
	}
	rec.created = true
	created, err := stampFD(dst)
	if err != nil {
		unix.Close(dst)
		return fail(err)
	}
	rec.dst = created
	if j.move {
		if err := checkMoveMetadata(rec.src, created, dst, src, r); err != nil {
			unix.Close(dst)
			return fail(transferMetadataError(err))
		}
	}
	if testCopyCount.Load() {
		watchEnter()
		defer testCopyBusy.Add(-1)
		if h := testCopyHold.Load(); h != nil {
			(*h)()
		}
	}
	written, err := j.transfer(src, dst, &st, buf)
	if err != nil {
		unix.Close(dst)
		return fail(err)
	}
	j.keepNotes(src, dst)
	end = func() error {
		r.give(dst)
		setStampTime(dst, st.Mtim)
		err := syncCopy(dst)
		if err == nil {
			var final fileStamp
			final, err = stampFD(dst)
			if err == nil {
				if cerr := unix.Close(dst); cerr != nil {
					err = cerr
				}
				dst = -1
				rec.dst = final
				if err == nil && final.size != written {
					err = apiError(errOperation, msgSyncFailed)
				}
				if err == nil && !rec.src.matchesAt(srcParent, rec.name) {
					err = apiError(errBadSource, msgSourceChanged)
				}
				if err == nil && !rec.dst.matchesAt(dstParent, dstName) {
					err = apiError(errBadTarget, msgDestinationChanged)
				}
			}
		}
		if dst >= 0 {
			unix.Close(dst)
		}
		finish(err)
		return err
	}
	return end, false, nil
}

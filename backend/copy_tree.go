// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"hash"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// This is also the complete list of names a cross-device move may remove.
// A second directory listing must never grant permission to delete anything.
type copyRecord struct {
	name     string
	src, dst fileStamp
	// created is set once the entry exists, before its first stamp is read, so
	// cleanup can still remove it if that stamp fails.
	created  bool
	children []*copyRecord
	linkedTo *copyRecord
	move     bool
	phone    *phoneTransfer
	digest   [sha256.Size]byte
	final    *dirFinal // a copied folder's rights, applied after the whole tree lands

	mu sync.Mutex // serializes child records added by parallel workers
}

// dirFinal is what a copied folder still needs once the whole tree has landed:
// its rights, its date and the stamp it had when it was first created.
type dirFinal struct {
	rights  rights
	mtim    unix.Timespec
	created fileStamp
}

func (r *copyRecord) addChild(child *copyRecord) {
	r.mu.Lock()
	r.children = append(r.children, child)
	r.mu.Unlock()
}

func (r *copyRecord) copyAt(ctx context.Context, srcParent, dstParent int, dstName, relative string, links *copyLinks) error {
	if err := waitWhilePaused(ctx); err != nil {
		return err
	}
	var err error
	kind := r.src.mode & unix.S_IFMT
	var target string
	if r.phone != nil {
		if !utf8.ValidString(r.name) {
			return apiError(errUnsupported, msgUnsupportedName)
		}
		if kind == unix.S_IFLNK {
			return apiError(errUnsupported, msgPhoneCopyLink)
		}
	}
	if kind == unix.S_IFLNK {
		// The same symlink text may be safe in one directory but escape
		// the destination at another name of the very same inode.
		target, err = r.linkTarget(srcParent, relative)
		if err != nil {
			return err
		}
	}
	if kind != unix.S_IFLNK && kind != unix.S_IFDIR && kind != unix.S_IFREG {
		return apiError(errUnsupported, msgCopySpecial)
	}
	if r.phone != nil || kind == unix.S_IFLNK {
		err = r.copyAtSequential(ctx, srcParent, dstParent, dstName, relative, target, links)
	} else {
		err = r.copyAtLocal(ctx, srcParent, dstParent, dstName, relative, links)
	}
	if errors.Is(err, unix.EXDEV) {
		return apiError(errUnsupported, msgCopyMount)
	}
	if err != nil {
		return err
	}
	return r.checkCopied(srcParent, dstParent, dstName)
}

// copyAtSequential handles phone transfers and symlinks, where a single worker
// keeps device-session and link ordering simple.
func (r *copyRecord) copyAtSequential(ctx context.Context, srcParent, dstParent int, dstName, relative, target string, links *copyLinks) error {
	kind := r.src.mode & unix.S_IFMT
	origin, isOrigin := links.startLink(r, relative)
	if origin != nil {
		if r.phone != nil && r.phone.toPhone {
			return apiError(errUnsupported, msgCopyHardLink)
		}
		return origin.linkAfter(ctx, links.root, r, srcParent, dstParent, dstName)
	}
	var err error
	if kind == unix.S_IFLNK {
		err = r.copyLink(dstParent, dstName, target)
	} else {
		err = r.copyData(ctx, srcParent, dstParent, dstName, relative, links)
	}
	if isOrigin {
		links.finishOrigin(r, err)
	}
	return err
}

func (r *copyRecord) checkCopied(srcParent, dstParent int, dstName string) error {
	if !r.src.matchesAt(srcParent, r.name) {
		return apiError(errBadSource, msgSourceChanged)
	}
	var matches bool
	if r.phone != nil && r.phone.toPhone {
		observed, ok := r.dst.mtpTimesAt(dstParent, dstName)
		matches = ok
		if ok {
			r.dst = observed
		}
	} else {
		matches = r.dst.matchesAt(dstParent, dstName)
	}
	if !matches {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	return nil
}

// copyAtLocal copies a local regular file or whole folder. A folder fans out to
// local workers while every created entry stays in this copyRecord tree.
func (r *copyRecord) copyAtLocal(ctx context.Context, srcParent, dstParent int, dstName, relative string, links *copyLinks) error {
	if r.src.isDir() {
		src, err := r.src.openAt(srcParent, r.name)
		if err != nil {
			return err
		}
		dst, err := r.dst.openAt(dstParent, dstName)
		if err != nil {
			unix.Close(src)
			return err
		}
		if links == nil {
			links = &copyLinks{root: dst}
		}
		var st unix.Stat_t
		if err := unix.Fstat(src, &st); err != nil {
			unix.Close(src)
			unix.Close(dst)
			return err
		}
		rights, err := fileRights(src, &st, 0, r.move)
		if err != nil {
			unix.Close(src)
			unix.Close(dst)
			return transferMetadataError(err)
		}
		top := &copyNode{
			name: r.name, src: src, dst: dst, rel: relative, rec: r,
			rights: rights, created: r.dst, mtim: st.Mtim, umask: umaskIn(dst),
		}
		top.refs.Store(1)
		j, cancel := newCopier(ctx, r.move, links)
		defer cancel()
		j.prepare(dst)
		w, fat := copyWorkers(copyFDPath(src), copyFDPath(dst), dst)
		return j.runTree(top, w, fat)
	}
	j, cancel := newCopier(ctx, r.move, links)
	defer cancel()
	j.prepare(dstParent)
	var buf []byte
	end, pending, err := j.copyFileEntry(nil, srcParent, dstParent, r, dstName, relative, umaskIn(dstParent), &buf, nil)
	if err != nil {
		return err
	}
	if pending {
		return errLinkPending
	}
	if end != nil {
		if err := end(); err != nil {
			return err
		}
	}
	return nil
}

func (r *copyRecord) linkTarget(srcParent int, relative string) (string, error) {
	var buf [readlinkBufBytes]byte
	n, err := unix.Readlinkat(srcParent, r.name, buf[:])
	if err != nil {
		return "", err
	}
	target := string(buf[:n])
	// Check against the eventual location. The hidden staging directory
	// must not give a link one extra level to climb.
	if n == len(buf) || !safeLinkTarget(relative, target) {
		return "", apiError(errBadTarget, msgUnsafeLink)
	}
	return target, nil
}

func (r *copyRecord) copyLink(dstParent int, dstName, target string) error {
	if err := unix.Symlinkat(target, dstParent, dstName); err != nil {
		return err
	}
	r.created = true
	var err error
	r.dst, err = transferStampAt(dstParent, dstName)
	if err != nil {
		return err
	}
	times := []unix.Timespec{{Nsec: unix.UTIME_OMIT}, r.src.mtime}
	if err := unix.UtimesNanoAt(dstParent, dstName, times, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return apiError(errOperation, msgCopyMetadata)
	}
	updated, err := transferStampAt(dstParent, dstName)
	if err != nil || !r.dst.sameObject(updated) {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	r.dst = updated
	return nil
}

func (r *copyRecord) createAt(parent int, name string) (int, error) {
	perm := r.src.mode & 0o777
	if r.phone != nil && r.phone.toPhone {
		perm = 0o600
	} else if r.phone.syntheticSource() {
		perm = 0o600
		if r.src.isDir() {
			perm = 0o700
		}
	}
	if r.src.isDir() {
		// For the top directory the private stage itself is the copy.
		if r.dst.isDir() {
			return r.dst.openAt(parent, name)
		}
		if err := unix.Mkdirat(parent, name, perm|0o700); err != nil {
			return -1, err
		}
		r.created = true
		var err error
		r.dst, err = transferStampAt(parent, name)
		if err != nil {
			return -1, err
		}
		return r.dst.openAt(parent, name)
	}
	// Setting user attributes needs owner-write permission, even when the
	// final file is read-only. The rights policy removes this temporary bit.
	fd, err := unix.Openat(parent, name, unix.O_WRONLY|unix.O_CLOEXEC|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW, perm|0o200)
	if err == nil {
		r.created = true
	}
	return fd, err
}

// copyData is the sequential path used for phone transfers. Local trees use the
// parallel engine in copy_worker.go.
func (r *copyRecord) copyData(ctx context.Context, srcParent, dstParent int, dstName, relative string, links *copyLinks) (retErr error) {
	src, err := r.src.openAt(srcParent, r.name)
	if err != nil {
		return err
	}
	in := os.NewFile(uintptr(src), r.name)
	defer in.Close()
	dst, err := r.createAt(dstParent, dstName)
	if err != nil {
		return err
	}
	out := os.NewFile(uintptr(dst), dstName)
	defer func() {
		if out != nil {
			if err := out.Close(); retErr == nil {
				retErr = err
			}
		}
	}()
	r.dst, err = stampFD(dst)
	if err != nil {
		return err
	}
	toPhone := r.phone != nil && r.phone.toPhone
	if toPhone {
		if err := r.phone.checkMetadata(src, r.src, r.dst, r.move); err != nil {
			return transferMetadataError(err)
		}
	}
	if r.src.isDir() {
		if links == nil {
			links = &copyLinks{root: dst}
		}
		if err := r.copyChildren(ctx, in, dst, relative, links); err != nil {
			return err
		}
	} else {
		// Bound a growing source and require the promised byte count.
		reader := &io.LimitedReader{R: in, N: r.src.size + 1}
		var data io.Reader = reader
		var digest hash.Hash
		if r.phone != nil {
			digest = sha256.New()
			data = io.TeeReader(reader, digest)
		}
		if err := copyWithContext(ctx, out, data); err != nil {
			return err
		}
		if reader.N != 1 {
			return apiError(errBadSource, msgSourceChanged)
		}
		if digest != nil {
			digest.Sum(r.digest[:0])
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !toPhone && !r.phone.syntheticSource() {
		if err := applySequentialRights(ctx, src, dst, dstParent, r); err != nil {
			return err
		}
	}
	if err := syncCopy(dst); err != nil {
		return err
	}
	final, err := stampFD(dst)
	if err != nil {
		return err
	}
	if toPhone && !r.src.isDir() {
		err := out.Close()
		out = nil
		if err != nil {
			return apiError(errOperation, msgPhoneTransferVerify)
		}
		// GVfs closes an MTP edit when the writer closes. The new stamp
		// must still describe the created object. Verification reopens it.
		closed, err := transferStampAt(dstParent, dstName)
		if err != nil || !final.sameObject(closed) || final.mode != closed.mode ||
			final.uid != closed.uid || final.gid != closed.gid || final.nlink != closed.nlink {
			return apiError(errBadTarget, msgDestinationChanged)
		}
		final = closed
	}
	if !r.src.isDir() && final.size != r.src.size {
		return apiError(errOperation, msgSyncFailed)
	}
	r.dst = final
	return nil
}

// applySequentialRights keeps the phone path's metadata policy while using the
// same rights and note rules as local copies.
func applySequentialRights(ctx context.Context, src, dst, dstParent int, rec *copyRecord) error {
	var st unix.Stat_t
	if err := unix.Fstat(src, &st); err != nil {
		return err
	}
	umask := uint32(0)
	if !rec.src.isDir() {
		umask = umaskIn(dstParent)
	}
	r, err := fileRights(src, &st, umask, rec.move)
	if err != nil {
		return transferMetadataError(err)
	}
	if rec.move {
		created, err := stampFD(dst)
		if err != nil {
			return err
		}
		if err := checkMoveMetadata(rec.src, created, dst, src, r); err != nil {
			return transferMetadataError(err)
		}
	}
	var noNotes atomic.Bool
	keepNotesOf(src, dst, &noNotes, rec.move, lostNotesFor(ctx))
	r.give(dst)
	setStampTime(dst, st.Mtim)
	return nil
}

func transferMetadataError(err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) || errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) {
		return err
	}
	return apiError(errOperation, msgCopyMetadata)
}

func (r *copyRecord) copyChildren(ctx context.Context, in *os.File, dst int, relative string, links *copyLinks) error {
	src := int(in.Fd())
	for {
		names, err := in.Readdirnames(128)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, name := range names {
			if err := waitWhilePaused(ctx); err != nil {
				return err
			}
			stamp, err := transferStampAt(src, name)
			if err != nil {
				return err
			}
			child := &copyRecord{name: name, src: stamp, move: r.move, phone: r.phone}
			r.addChild(child)
			if err := child.copyAt(ctx, src, dst, name, filepath.Join(relative, name), links); err != nil {
				return err
			}
		}
	}
}

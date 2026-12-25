// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// This is also the complete list of names a cross-device move may remove.
// A second directory listing must never grant permission to delete anything.
type copyRecord struct {
	name     string
	src, dst fileStamp
	children []*copyRecord
	linkedTo *copyRecord
	move     bool
}

func (r *copyRecord) copyAt(ctx context.Context, srcParent, dstParent int, dstName, relative string, links *copyLinks) error {
	if err := waitWhilePaused(ctx); err != nil {
		return err
	}
	var err error
	kind := r.src.mode & unix.S_IFMT
	var target string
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
	if first := links.track(r, relative); first != nil {
		err = first.link(links.root, r, srcParent, dstParent, dstName)
	} else if kind == unix.S_IFLNK {
		err = r.copyLink(dstParent, dstName, target)
	} else {
		err = r.copyData(ctx, srcParent, dstParent, dstName, relative, links)
	}
	if errors.Is(err, unix.EXDEV) {
		return apiError(errUnsupported, msgCopyMount)
	}
	if err != nil {
		return err
	}
	if !r.src.matchesAt(srcParent, r.name) {
		return apiError(errBadSource, msgSourceChanged)
	}
	if !r.dst.matchesAt(dstParent, dstName) {
		return apiError(errBadTarget, msgDestinationChanged)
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
	if r.src.isDir() {
		// For the top directory the private stage itself is the copy.
		if r.dst.isDir() {
			return r.dst.openAt(parent, name)
		}
		if err := unix.Mkdirat(parent, name, perm|0o700); err != nil {
			return -1, err
		}
		var err error
		r.dst, err = transferStampAt(parent, name)
		if err != nil {
			return -1, err
		}
		return r.dst.openAt(parent, name)
	}
	// Setting user attributes needs owner-write permission, even when the
	// final file is read-only. copyMetadata removes this temporary bit.
	return unix.Openat(parent, name, unix.O_WRONLY|unix.O_CLOEXEC|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW, perm|0o200)
}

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
		if err := out.Close(); retErr == nil {
			retErr = err
		}
	}()
	r.dst, err = stampFD(dst)
	if err != nil {
		return err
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
		if err := copyWithContext(ctx, out, reader); err != nil {
			return err
		}
		if reader.N != 1 {
			return apiError(errBadSource, msgSourceChanged)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := copyMetadata(src, dst, r.src, r.move); err != nil {
		if errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) {
			return err
		}
		return apiError(errOperation, msgCopyMetadata)
	}
	if err := syncCopy(dst); err != nil {
		return err
	}
	final, err := stampFD(dst)
	if err != nil {
		return err
	}
	if !r.src.isDir() && final.size != r.src.size {
		return apiError(errOperation, msgSyncFailed)
	}
	r.dst = final
	return nil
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
			child := &copyRecord{name: name, src: stamp, move: r.move}
			r.children = append(r.children, child)
			if err := child.copyAt(ctx, src, dst, name, filepath.Join(relative, name), links); err != nil {
				return err
			}
		}
	}
}

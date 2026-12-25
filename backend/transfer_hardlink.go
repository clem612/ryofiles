// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/unix"
)

// One table per staged tree. Reopen the first copy beneath its pinned root
// so the number of open files does not grow with the number of link groups.
type copyLinks struct {
	root  int
	files map[linkKey]*linkOrigin
}

type linkKey struct{ dev, ino uint64 }

type linkOrigin struct {
	first *copyRecord
	path  string
}

func (l *copyLinks) track(r *copyRecord, relative string) *linkOrigin {
	if l == nil || r.src.isDir() || r.src.nlink < 2 {
		return nil
	}
	key := linkKey{r.src.dev, r.src.ino}
	if first := l.files[key]; first != nil {
		return first
	}
	if l.files == nil {
		l.files = make(map[linkKey]*linkOrigin)
	}
	// relative includes the eventual top-level name. root is already
	// inside that directory, which still has its private staging name.
	_, path, _ := strings.Cut(relative, "/")
	l.files[key] = &linkOrigin{first: r, path: path}
	return nil
}

func (r *copyRecord) primary() *copyRecord {
	if r.linkedTo != nil {
		return r.linkedTo
	}
	return r
}

// linkat and unlinkat change the inode's ctime and link count. Only accept
// the exact expected count on the pinned inode, keeping all other checks.
// The observed ctime becomes mandatory at the next name.
func (s fileStamp) afterLinkChange(fd int, count uint64) (fileStamp, bool) {
	got, err := stampFD(fd)
	s.ctime, s.nlink = got.ctime, count
	return got, err == nil && got == s
}

// Like document creation, link our own open descriptor. A substituted
// pathname must never become the source of a new hard link.
var linkStagedFile = func(fd, parent int, name string) error {
	return unix.Linkat(unix.AT_FDCWD, fmt.Sprintf("/proc/self/fd/%d", fd),
		parent, name, unix.AT_SYMLINK_FOLLOW)
}

func (o *linkOrigin) link(root int, r *copyRecord, srcParent, parent int, name string) error {
	if r.src != o.first.src {
		return apiError(errBadSource, msgSourceChanged)
	}
	// Even an alias must pass the source mount and no-follow checks.
	src, err := r.src.openChecked(srcParent, r.name, unix.O_PATH)
	if errors.Is(err, unix.EXDEV) {
		return err
	}
	if err != nil {
		return apiError(errBadSource, msgSourceChanged)
	}
	defer unix.Close(src)
	before := o.first.dst
	fd, err := before.openChecked(root, o.path, unix.O_PATH)
	if err != nil {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	defer unix.Close(fd)
	if err := linkStagedFile(fd, parent, name); err != nil {
		switch {
		case errors.Is(err, unix.ENOSPC), errors.Is(err, unix.EDQUOT),
			errors.Is(err, unix.EROFS), errors.Is(err, unix.EACCES):
			return err
		case errors.Is(err, unix.EEXIST):
			return apiError(errBadTarget, msgDestinationChanged)
		default:
			return apiError(errUnsupported, msgCopyHardLink)
		}
	}
	r.dst = before // Keep the exact identity for cleanup even on error.
	after, ok := before.afterLinkChange(fd, before.nlink+1)
	if !ok {
		return apiError(errBadTarget, msgDestinationChanged)
	}
	r.linkedTo = o.first
	o.first.dst, r.dst = after, after
	return nil
}

func (r *copyRecord) unlinkShared(parent int, name string) error {
	fd, err := r.src.openChecked(parent, name, unix.O_PATH)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := unix.Unlinkat(parent, name, 0); err != nil {
		return err
	}
	after, ok := r.src.afterLinkChange(fd, r.src.nlink-1)
	if !ok {
		return unix.ESTALE
	}
	r.src = after
	return nil
}

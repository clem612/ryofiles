// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"golang.org/x/sys/unix"
)

// atime may change when we read. Changes to data, permissions, names or
// links must instead invalidate the snapshot, even for equal-length files.
type fileStamp struct {
	dev, ino, nlink uint64
	size            int64
	mode, uid, gid  uint32
	mtime, ctime    unix.Timespec
}

func stamped(st *unix.Stat_t) fileStamp {
	return fileStamp{dev: uint64(st.Dev), ino: st.Ino, nlink: uint64(st.Nlink), size: st.Size,
		mode: st.Mode, uid: st.Uid, gid: st.Gid, mtime: st.Mtim, ctime: st.Ctim}
}

func transferStampAt(fd int, name string) (fileStamp, error) {
	var st unix.Stat_t
	err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW)
	return stamped(&st), err
}

func stampFD(fd int) (fileStamp, error) {
	var st unix.Stat_t
	err := unix.Fstat(fd, &st)
	return stamped(&st), err
}

func (s fileStamp) isDir() bool { return s.mode&unix.S_IFMT == unix.S_IFDIR }
func (s fileStamp) sameObject(t fileStamp) bool {
	return s.dev == t.dev && s.ino == t.ino && s.mode&unix.S_IFMT == t.mode&unix.S_IFMT
}

func (s fileStamp) matchesAt(fd int, name string) bool {
	actual, err := transferStampAt(fd, name)
	return err == nil && actual == s
}

// Only the entry we just renamed may have changed ctime. Descendants
// still have to match exactly.
func (s fileStamp) afterRename(fd int, name string) (fileStamp, bool) {
	actual, err := transferStampAt(fd, name)
	s.ctime = actual.ctime
	return actual, err == nil && actual == s
}

func openChild(fd int, name string, flags int) (int, error) {
	if flags&unix.O_PATH == 0 {
		flags |= unix.O_NONBLOCK
	}
	return unix.Openat2(fd, name, &unix.OpenHow{
		Flags:   uint64(flags | unix.O_CLOEXEC | unix.O_NOFOLLOW),
		Resolve: unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV | unix.RESOLVE_BENEATH,
	})
}

// Never read a substituted FIFO or descend into a substituted directory.
func (s fileStamp) openAt(parent int, name string) (int, error) {
	flags := unix.O_RDONLY
	if s.isDir() {
		flags |= unix.O_DIRECTORY
	}
	return s.openChecked(parent, name, flags)
}

func (s fileStamp) openChecked(parent int, name string, flags int) (int, error) {
	fd, err := openChild(parent, name, flags)
	if err != nil {
		return -1, err
	}
	got, err := stampFD(fd)
	if err != nil || s != got {
		unix.Close(fd)
		return -1, unix.ESTALE
	}
	return fd, nil
}

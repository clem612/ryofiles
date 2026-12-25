// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"errors"
	"strings"

	"golang.org/x/sys/unix"
)

// Linux limits both the list of attribute names and a single value to 64 KiB.
// A change between the size probe and the read is an error, never truncation.
const maxXattrBytes = 64 << 10

func readAttribute(read func([]byte) (int, error)) ([]byte, error) {
	n, err := read(nil)
	if err != nil {
		return nil, err
	}
	if n < 0 || n > maxXattrBytes {
		return nil, unix.E2BIG
	}
	buf := make([]byte, n)
	got, err := read(buf)
	if err != nil {
		return nil, err
	}
	if got != n {
		return nil, unix.ESTALE
	}
	return buf, nil
}

func attribute(fd int, key string) ([]byte, error) {
	return readAttribute(func(b []byte) (int, error) { return unix.Fgetxattr(fd, key, b) })
}

func storeAttribute(fd int, key string, value []byte) error {
	if err := unix.Fsetxattr(fd, key, value, 0); err != nil {
		return err
	}
	actual, err := attribute(fd, key)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, value) {
		return unix.EIO
	}
	return nil
}

// Copy only user metadata. Privileged security labels and capabilities
// must never be transferred from untrusted files by the file manager.
func copyUserAttributes(src, dst int, move bool) error {
	names, err := readAttribute(func(b []byte) (int, error) { return unix.Flistxattr(src, b) })
	if errors.Is(err, unix.ENOTSUP) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, key := range strings.Split(string(names), "\x00") {
		if move && key == "security.capability" {
			return unix.EPERM
		}
		if !strings.HasPrefix(key, "user.") {
			continue
		}
		value, err := attribute(src, key)
		if err != nil {
			return err
		}
		if err := storeAttribute(dst, key, value); err != nil {
			return err
		}
	}
	return nil
}

// A destination default ACL can introduce grants or restrictions absent
// from the source. Never silently discard a restriction on either side.
// Only carry an extended ACL across when owner and group keep their meaning.
func copyACL(src, dst int, key string, source, created fileStamp) (bool, error) {
	from, err := attribute(src, key)
	if err != nil && !aclAbsent(err) {
		return false, err
	}
	has := err == nil
	inherited, err := attribute(dst, key)
	if err != nil && !aclAbsent(err) {
		return false, err
	}
	if err == nil && (!has || !bytes.Equal(from, inherited)) {
		return false, unix.EPERM
	}
	if !has {
		return false, nil
	}
	if source.uid != created.uid || source.gid != created.gid {
		return false, unix.EPERM
	}
	return true, storeAttribute(dst, key, from)
}

func copyMetadata(src, dst int, source fileStamp, move bool) error {
	created, err := stampFD(dst)
	if err != nil {
		return err
	}
	if move && (source.uid != created.uid || source.gid != created.gid || source.mode&unix.S_ISUID != 0 ||
		!source.isDir() && source.mode&unix.S_ISGID != 0) {
		return unix.EPERM
	}
	if err := copyUserAttributes(src, dst, move); err != nil {
		return err
	}
	// Sticky protects shared directories from deletions by other users.
	// Setgid controls group inheritance. Never transfer a set-id executable.
	var special uint32
	if source.isDir() {
		special = source.mode & (unix.S_ISVTX | unix.S_ISGID)
		if special&unix.S_ISGID != 0 && created.gid != source.gid {
			return unix.EPERM
		}
		if err := unix.Fchmod(dst, created.mode&0o777|special); err != nil {
			return err
		}
	}
	hasACL, err := copyACL(src, dst, accessACL, source, created)
	if err != nil {
		return err
	}
	if source.isDir() {
		if _, err := copyACL(src, dst, defaultACL, source, created); err != nil {
			return err
		}
	}
	// File creation already applied the umask. As in the original directory
	// copy, restore directory access bits only after populating the tree.
	perm := source.mode & created.mode & 0o777
	if source.isDir() || move {
		perm = source.mode & 0o777
	}
	if hasACL {
		// chmod would change the mask. Setting the ACL restored the mode.
		perm = source.mode & 0o777
	} else {
		group, other := (perm>>3)&7, perm&7
		if created.gid != source.gid && group != other {
			return unix.EPERM
		}
		if err := unix.Fchmod(dst, perm|special); err != nil {
			return err
		}
	}
	actual, err := stampFD(dst)
	if err != nil {
		return err
	}
	if actual.mode&0o7777 != perm|special {
		return unix.EPERM
	}
	times := []unix.Timespec{{Nsec: unix.UTIME_OMIT}, source.mtime}
	return unix.UtimesNanoAt(dst, "", times, unix.AT_EMPTY_PATH)
}

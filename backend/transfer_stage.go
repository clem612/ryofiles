// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Both temporary copies and the short source cleanup phase live behind
// owner-only directories. Never clean up through a public destination name.
type transferStage struct {
	parent, fd int
	name       string
	stamp      fileStamp
}

func newTransferStage(parent int, prefix string) (*transferStage, error) {
	name := transferStageName(prefix, "")
	if err := unix.Mkdirat(parent, name, 0o700); err != nil {
		return nil, err
	}
	fd, err := openChild(parent, name, unix.O_RDONLY|unix.O_DIRECTORY)
	if err != nil {
		_ = unix.Unlinkat(parent, name, unix.AT_REMOVEDIR)
		return nil, err
	}
	stamp, err := stampFD(fd)
	s := &transferStage{parent, fd, name, stamp}
	if err != nil || stamp.uid != uint32(os.Geteuid()) || stamp.mode&0o777 != 0o700 {
		s.close()
		return nil, apiError(errOperation, msgStagePrivate)
	}
	return s, nil
}

func transferStageName(prefix, original string) string {
	name := prefix + rand.Text()
	if ext := filepath.Ext(original); len(name)+len(ext) <= maxNameBytes {
		name += ext
	}
	return name
}

// Only remove an empty stage whose public name still matches our descriptor.
// A moved stage or an unrecorded child gets left alone.
func (s *transferStage) close() error {
	defer unix.Close(s.fd)
	current, err := transferStampAt(s.parent, s.name)
	if err != nil {
		return err
	}
	if !current.sameObject(s.stamp) {
		return unix.ESTALE
	}
	return unix.Unlinkat(s.parent, s.name, unix.AT_REMOVEDIR)
}

// Housekeeping after publication is separate from the operation result.
// Reporting failure after the original is gone invites an unsafe retry and
// would strand the .trashinfo record of a completed restore.
func (s *transferStage) finish() {
	if err := s.close(); err != nil {
		fmt.Fprintln(os.Stderr, "ryofiles: a transfer staging directory could not be removed")
	}
}

// Only entries created and recorded by this copy are eligible for cleanup.
// Temporarily make our own completed read-only folders writable again.
func (node *copyRecord) discard(parent int, name string) error {
	if node.dst == (fileStamp{}) {
		return nil
	}
	current, err := transferStampAt(parent, name)
	if err != nil {
		return err
	}
	if !node.dst.sameObject(current) {
		return unix.ESTALE
	}
	if !current.isDir() {
		return unix.Unlinkat(parent, name, 0)
	}
	fd, err := current.openAt(parent, name)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if current.uid != uint32(unix.Geteuid()) || current.mode&0o700 != 0o700 {
		if err := makeStageWritable(fd, 0o700); err != nil {
			return err
		}
	}
	for _, child := range node.children {
		if err := child.discard(fd, child.name); err != nil {
			return err
		}
	}
	return unix.Unlinkat(parent, name, unix.AT_REMOVEDIR)
}

var makeStageWritable = unix.Fchmod

// File and directory fsync must fail closed. Kept as a seam to test storage
// errors at each phase without damaging or filling a real device.
var syncTransferFD = unix.Fsync

func syncCopy(fd int) error {
	err := syncTransferFD(fd)
	if err == nil || errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) {
		return err
	}
	return apiError(errOperation, msgSyncFailed)
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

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

func chmodStageDir(fd int, mode uint32) error {
	if err := unix.Fchmod(fd, mode); err == nil || !errors.Is(err, unix.EBADF) {
		return err
	}
	// An O_PATH descriptor reached a folder others may not open; fchmodat2
	// can still widen our own directory through the pinned inode.
	return unix.Fchmodat(fd, "", mode, unix.AT_EMPTY_PATH)
}

var (
	makeStageWritable = chmodStageDir
	discardUnlinkat   = unix.Unlinkat
)

var errDiscardChanged = errors.New("staging entry changed")

const cleanupAttempts = 3

func retryableCleanupError(err error) bool {
	return errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) ||
		errors.Is(err, unix.ESTALE) || errors.Is(err, unix.EBUSY) ||
		errors.Is(err, unix.EIO) || errors.Is(err, unix.ETIMEDOUT)
}

func cleanupPause(attempt int) {
	time.Sleep(time.Duration(attempt+1) * 15 * time.Millisecond)
}

func cleanupStampAt(parent int, name string) (fileStamp, bool, error) {
	for attempt := range cleanupAttempts {
		current, err := transferStampAt(parent, name)
		if err == nil {
			return current, true, nil
		}
		if errors.Is(err, unix.ENOENT) {
			if attempt+1 == cleanupAttempts {
				return fileStamp{}, false, nil
			}
			cleanupPause(attempt)
			continue
		}
		if !retryableCleanupError(err) || attempt+1 == cleanupAttempts {
			return fileStamp{}, false, err
		}
		cleanupPause(attempt)
	}
	return fileStamp{}, false, nil
}

func retryCleanup(op func() error) error {
	var err error
	for attempt := range cleanupAttempts {
		if err = op(); err == nil || !retryableCleanupError(err) {
			return err
		}
		if attempt+1 < cleanupAttempts {
			cleanupPause(attempt)
		}
	}
	return err
}

// Only entries created and recorded by this copy are eligible for cleanup.
// Continue past one bad entry so a transient phone error cannot strand the
// rest of a stage. Temporarily make our own completed read-only folders
// writable again.
func (node *copyRecord) discard(parent int, name string) error {
	if node.dst == (fileStamp{}) {
		if !node.created {
			return nil
		}
		// The entry was made but its first stamp could not be read. It is
		// still our own unmodified object inside the private stage.
		flags := 0
		if node.src.isDir() {
			flags = unix.AT_REMOVEDIR
		}
		return retryCleanup(func() error {
			err := discardUnlinkat(parent, name, flags)
			if errors.Is(err, unix.ENOENT) {
				return nil
			}
			return err
		})
	}
	if node.dst.isDir() {
		return node.discardDir(parent, name)
	}
	return retryCleanup(func() error {
		current, present, err := cleanupStampAt(parent, name)
		if err != nil || !present {
			return err
		}
		if !node.dst.sameObject(current) {
			return errDiscardChanged
		}
		if err := discardUnlinkat(parent, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
			return err
		}
		return nil
	})
}

func (node *copyRecord) discardDir(parent int, name string) error {
	var (
		fd       = -1
		recorded fileStamp
		err      error
	)
	for attempt := range cleanupAttempts {
		var current fileStamp
		var present bool
		current, present, err = cleanupStampAt(parent, name)
		if err != nil || !present {
			return err
		}
		if !node.dst.sameObject(current) {
			return errDiscardChanged
		}
		fd, err = current.openAt(parent, name)
		if err == nil {
			recorded = current
			break
		}
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		if errors.Is(err, unix.EACCES) || errors.Is(err, unix.EPERM) {
			var widened bool
			fd, widened, err = reopenStageDir(parent, name, current)
			if err == nil {
				recorded = current
				if widened {
					recorded.mode |= 0o700
				}
				break
			}
		}
		if !retryableCleanupError(err) || attempt+1 == cleanupAttempts {
			return err
		}
		cleanupPause(attempt)
	}
	if fd < 0 {
		return unix.ESTALE
	}
	defer unix.Close(fd)
	if recorded.uid != uint32(unix.Geteuid()) || recorded.mode&0o700 != 0o700 {
		if err := retryCleanup(func() error { return makeStageWritable(fd, 0o700) }); err != nil {
			return err
		}
	}
	var childErrs []error
	for _, child := range node.children {
		if err := child.discard(fd, child.name); err != nil {
			childErrs = append(childErrs, fmt.Errorf("%s: %w", child.name, err))
		}
	}
	if err := retryCleanup(func() error {
		err := discardUnlinkat(parent, name, unix.AT_REMOVEDIR)
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return err
	}); err != nil {
		return errors.Join(append(childErrs, err)...)
	}
	return nil
}

// reopenStageDir reaches a completed folder whose mode keeps us out: it opens
// the pinned inode through O_PATH, widens our own folder, then reopens it for
// the cleanup walk. The inode identity is checked both times.
func reopenStageDir(parent int, name string, expected fileStamp) (int, bool, error) {
	pathFD, err := openChild(parent, name, unix.O_PATH|unix.O_DIRECTORY)
	if err != nil {
		return -1, false, err
	}
	got, err := stampFD(pathFD)
	if err != nil {
		unix.Close(pathFD)
		return -1, false, err
	}
	if !got.sameObject(expected) {
		unix.Close(pathFD)
		return -1, false, unix.ESTALE
	}
	if err := retryCleanup(func() error { return makeStageWritable(pathFD, 0o700) }); err != nil {
		unix.Close(pathFD)
		return -1, false, err
	}
	unix.Close(pathFD)
	fd, err := openChild(parent, name, unix.O_RDONLY|unix.O_DIRECTORY)
	if err != nil {
		return -1, false, err
	}
	got, err = stampFD(fd)
	if err != nil || !got.sameObject(expected) {
		unix.Close(fd)
		if err == nil {
			err = unix.ESTALE
		}
		return -1, false, err
	}
	return fd, true, nil
}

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

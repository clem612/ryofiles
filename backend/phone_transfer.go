// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// OB-038: MTP endpoints use their own metadata defaults and reject summarized changes.
type phoneTransfer struct {
	fromPhone, toPhone   bool
	fromScheme, toScheme string
	contentsOnly         bool
	sourceParent         string
	metadataChanged      bool
	result               transferDetails
}

// A GVfs MTP session processes one device operation at a time. A transfer
// waiting behind another transfer or a phone delete must still be stoppable.
var phoneOperations = make(chan struct{}, 1)

func beginPhoneOperation(ctx context.Context) *APIError {
	if gate := pauseOf(ctx); gate != nil {
		gate.seat.drop()
	}
	select {
	case <-ctx.Done():
		return classifyOpError(ctx.Err())
	case phoneOperations <- struct{}{}:
		if err := waitWhilePaused(ctx); err != nil {
			<-phoneOperations
			return classifyOpError(err)
		}
		return nil
	}
}

func endPhoneOperation() { <-phoneOperations }

func phoneTransferPath(base, path string) (scheme, relative string) {
	relative, err := filepath.Rel(base, path)
	if err != nil {
		return "", ""
	}
	mount, _, _ := strings.Cut(relative, string(filepath.Separator))
	scheme, ok := gvfsPhoneScheme(mount)
	if !ok {
		return "", ""
	}
	return scheme, relative
}

// PTP cameras and AFC iPhones/iPads have no verified no-replace publish path
// yet. Refuse writes instead of using their copy-and-delete rename or
// unverified AFC rename semantics.
func refusePhoneWrite(scheme string) *APIError {
	if scheme == "gphoto2" || scheme == "afc" {
		return apiError(errUnsupported, msgPhoneWriteUnsupported)
	}
	return nil
}

func refusePhoneWritePath(path string) *APIError {
	scheme, _ := phoneTransferPath(gvfsRootDir(), path)
	return refusePhoneWrite(scheme)
}

// PTP and AFC moves retire the source with guarded in-place deletion instead
// of a device-side rename, which PTP may implement by copying and deleting.
func (p *phoneTransfer) retireInPlace() bool {
	return p != nil && p.fromPhone && (p.fromScheme == "gphoto2" || p.fromScheme == "afc")
}

// PTP and AFC expose synthetic or transport-dependent permissions. Do not
// carry those onto local copies; use private local defaults instead.
func (p *phoneTransfer) syntheticSource() bool {
	return p != nil && p.fromPhone && (p.fromScheme == "gphoto2" || p.fromScheme == "afc")
}

// Derive the policy from the pinned operation endpoint. The storage and every
// directory below it must be on the same owner-only GVfs mount, without a
// symlink or mount crossing after the GVfs root.
func verifyPhoneParent(base, relative string, parent int) *APIError {
	mountName, belowMount, hasBelow := strings.Cut(relative, string(filepath.Separator))
	scheme, ok := gvfsPhoneScheme(mountName)
	if !ok {
		return apiError(errBadTarget, msgPhoneTransferRoot)
	}
	if gvfsPhoneHasStorageDirs(scheme, mountName) {
		if !hasBelow {
			return apiError(errBadTarget, msgPhoneTransferRoot)
		}
		storage, _, _ := strings.Cut(belowMount, string(filepath.Separator))
		if !validGVFSName(storage) || strings.HasPrefix(storage, ".") {
			return apiError(errBadTarget, msgPhoneTransferRoot)
		}
	}
	changed := apiError(errDeviceChanged, msgDeviceChanged)
	root, err := openDirNoSymlinks(base)
	if err != nil {
		return changed
	}
	defer unix.Close(root)
	info, err := stampFD(root)
	if err != nil || info.uid != uint32(unix.Getuid()) || info.mode&0o077 != 0 {
		return changed
	}
	if gvfsRootOverride == "" {
		var fs unix.Statfs_t
		if err := unix.Fstatfs(root, &fs); err != nil || fs.Type != unix.FUSE_SUPER_MAGIC {
			return changed
		}
	}
	fd, err := openChild(root, relative, unix.O_RDONLY|unix.O_DIRECTORY)
	if err != nil {
		return changed
	}
	defer unix.Close(fd)
	want, err := stampFD(parent)
	if err != nil {
		return changed
	}
	actual, err := stampFD(fd)
	if err != nil || !actual.sameObject(want) {
		return changed
	}
	return nil
}

// GVfs MTP provides projected owner-only permissions. Timestamps and ordinary
// shared mode bits can differ. Refuse to drop explicit attributes, executable
// bits or restrictions without a separate, contents-only Copy.
func (p *phoneTransfer) checkMetadata(src int, source, created fileStamp, move bool) error {
	expected := uint32(0o600)
	if source.isDir() {
		expected = 0o700
	}
	if created.uid != uint32(unix.Geteuid()) || created.mode&0o7777 != expected {
		return apiError(errOperation, msgStagePrivate)
	}
	names, err := readAttribute(func(b []byte) (int, error) { return unix.Flistxattr(src, b) })
	if err != nil && !errors.Is(err, unix.ENOTSUP) {
		return err
	}
	needsConsent := source.uid != created.uid || expected&^source.mode != 0 ||
		source.mode&0o7000 != 0 || !source.isDir() && source.mode&0o111 != 0
	for key := range strings.SplitSeq(string(names), "\x00") {
		if strings.HasPrefix(key, "user.") || key == accessACL || key == defaultACL || key == "security.capability" {
			needsConsent = true
		}
	}
	if needsConsent {
		if move {
			return apiError(errUnsupported, msgPhoneMoveMetadata)
		}
		if p.contentsOnly {
			p.metadataChanged = true
			return nil
		}
		return apiError(errPhoneCopyMetadata, msgPhoneCopyMetadata)
	}
	return nil
}

// Refresh times after our own phone edit or rename. All other fields must
// match, and the caller still verifies the names and bytes.
func (s fileStamp) mtpTimesAt(fd int, name string) (fileStamp, bool) {
	actual, err := transferStampAt(fd, name)
	return actual, err == nil && s.sameExceptTimes(actual)
}

func (s fileStamp) sameExceptTimes(actual fileStamp) bool {
	s.ctime, s.mtime = actual.ctime, actual.mtime
	return actual == s
}

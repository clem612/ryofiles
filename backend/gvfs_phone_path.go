// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// gvfsPhoneStoragePath locates clean inside a validated local GVfs phone
// mount and one of its storage roots. It returns the storage root, the path
// relative to it and the root's Lstat identity when the path belongs to phone
// storage. An empty root with no error means the path is somewhere else
// entirely; an error means the path looked like phone storage but the mount or
// a FUSE read failed. The caller pins the storage directory and compares it
// with the returned identity before using it to resolve a target.
//
// A normal MTP path names its storage root directly below the mount, so one
// Lstat resolves it without re-reading and statting every mount child on each
// delete. Mount-as-root transports such as gphoto2 still scan the mount root.
func gvfsPhoneStoragePath(clean string) (string, string, os.FileInfo, *APIError) {
	base := gvfsRootDir()
	relativeToBase, err := filepath.Rel(base, clean)
	if err != nil || relativeToBase == "." || relativeToBase == ".." ||
		strings.HasPrefix(relativeToBase, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(relativeToBase) {
		return "", "", nil, nil
	}
	mountName, rest, hasRest := strings.Cut(relativeToBase, string(os.PathSeparator))
	if _, ok := gvfsPhoneScheme(mountName); !ok || !validGVFSRoot(base) {
		return "", "", nil, nil
	}
	mountPath := filepath.Join(base, mountName)
	if filepath.Dir(mountPath) != base {
		return "", "", nil, nil
	}
	mountInfo, err := os.Lstat(mountPath)
	if err != nil {
		if isGVFSUnavailable(err) {
			return "", "", nil, apiError(errDeviceNotFound, msgDeviceNotFound)
		}
		return "", "", nil, classifyPhoneDeleteError(err)
	}
	if !mountInfo.IsDir() || mountInfo.Mode()&os.ModeSymlink != 0 {
		return "", "", nil, nil
	}
	if !hasRest {
		return mountPath, ".", mountInfo, nil
	}

	first, tail, hasTail := strings.Cut(rest, string(os.PathSeparator))
	if validGVFSName(first) && !strings.HasPrefix(first, ".") {
		candidate := filepath.Join(mountPath, first)
		if filepath.Dir(candidate) == mountPath {
			info, err := os.Lstat(candidate)
			if err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
				relative := "."
				if hasTail && tail != "" {
					relative = tail
				}
				if validPhoneRelative(relative) {
					return candidate, relative, info, nil
				}
				return "", "", nil, nil
			}
			if err != nil && !errors.Is(err, unix.ENOENT) {
				return "", "", nil, classifyPhoneDeleteError(err)
			}
		}
	}

	hasStores, scanErr := gvfsMountHasStorageDirs(mountPath)
	if scanErr != nil {
		return "", "", nil, scanErr
	}
	if hasStores {
		return "", "", nil, nil
	}
	if !validPhoneRelative(rest) {
		return "", "", nil, nil
	}
	return mountPath, rest, mountInfo, nil
}

func validPhoneRelative(relative string) bool {
	return relative != "" && !filepath.IsAbs(relative) && relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(os.PathSeparator))
}

// gvfsMountHasStorageDirs reports whether a phone mount exposes any real
// storage directories. It is only needed when the requested path does not
// itself start with a real storage directory.
func gvfsMountHasStorageDirs(mountPath string) (bool, *APIError) {
	children, err := os.ReadDir(mountPath)
	if err != nil {
		if isGVFSUnavailable(err) {
			return false, apiError(errDeviceNotFound, msgDeviceNotFound)
		}
		return false, classifyPhoneDeleteError(err)
	}
	for _, child := range children {
		name := child.Name()
		if !validGVFSName(name) || strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(mountPath, name)
		childInfo, err := os.Lstat(path)
		if err != nil {
			return false, classifyPhoneDeleteError(err)
		}
		if !childInfo.IsDir() || childInfo.Mode()&os.ModeSymlink != 0 {
			continue
		}
		return true, nil
	}
	return false, nil
}

func isGVFSUnavailable(err error) bool {
	return errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ENOTCONN) ||
		errors.Is(err, unix.ENODEV) || errors.Is(err, unix.ENXIO) ||
		errors.Is(err, unix.EIO)
}

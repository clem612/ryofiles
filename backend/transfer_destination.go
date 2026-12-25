// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

type transferDestination struct {
	root           *os.Root
	dir            *os.File
	parent, name   string
	skip, autoName bool
	replace        *fileStamp
}

func (d *transferDestination) close() {
	d.dir.Close()
	d.root.Close()
}

func (d *transferDestination) fd() int      { return int(d.dir.Fd()) }
func (d *transferDestination) path() string { return filepath.Join(d.parent, d.name) }

// Selecting Replace is a read-only step. The exact entry is checked again
// immediately before Trash, once the incoming data is ready.
func selectDestination(path, target, conflict, chosen string) (*transferDestination, *APIError) {
	if err := validConflict(conflict); err != nil {
		return nil, err
	}
	if chosen != "" && conflict != conflictKeepBoth && conflict != conflictRefuse {
		return nil, apiError(errBadRequest, msgBadConflict)
	}
	name := filepath.Base(filepath.Clean(path))
	if name == "." || name == ".." || name == "/" || name == "" {
		return nil, apiError(errBadName, msgBadName)
	}
	if chosen != "" {
		if conflict == conflictRefuse {
			if !staysInFolder(chosen) {
				return nil, apiError(errBadName, msgBadName)
			}
		} else if err := validNewName(chosen); err != nil {
			return nil, err
		}
		name = chosen
	}
	root, parent, apiErr := openDestinationFolder(target)
	if apiErr != nil {
		return nil, apiErr
	}
	dir, err := root.Open(".")
	if err != nil {
		root.Close()
		return nil, apiError(errBadTarget, msgUnusableFolder)
	}
	d := &transferDestination{
		root: root, dir: dir, parent: parent, name: name,
		autoName: conflict == conflictKeepBoth && chosen == "",
	}
	old, err := transferStampAt(d.fd(), name)
	switch {
	case errors.Is(err, unix.ENOENT):
		return d, nil
	case err != nil:
		d.close()
		return nil, apiError(errBadTarget, msgCannotCheck)
	}
	switch conflict {
	case conflictRefuse:
		d.close()
		return nil, apiError(errExists, msgExists)
	case conflictSkip:
		d.skip = true
	case conflictKeepBoth:
		d.name, apiErr = conflictDestinationName(root, name, chosen)
		if apiErr != nil {
			d.close()
			return nil, apiErr
		}
	case conflictReplace:
		d.replace = &old
	}
	return d, nil
}

// A directory descriptor stays usable after a rename, but the path reported
// to the UI or handed to GIO must still name that very directory.
func (d *transferDestination) stillHere() bool {
	fd, err := openDirNoSymlinks(d.parent)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	here, err := stampFD(fd)
	if err != nil {
		return false
	}
	original, err := stampFD(d.fd())
	return err == nil && original.sameObject(here)
}

// Refuse moving a folder into itself or replacing a folder containing the
// source, including through a bind mount. Walk ancestors of the pinned fd.
func containsDir(folder fileStamp, fd int) bool {
	if !folder.isDir() {
		return false
	}
	cur, err := unix.Openat(fd, ".", unix.O_DIRECTORY|unix.O_PATH|unix.O_CLOEXEC, 0)
	if err != nil {
		return true
	}
	defer func() { unix.Close(cur) }()
	for {
		here, err := stampFD(cur)
		if err != nil || folder.sameObject(here) {
			return true
		}
		next, err := unix.Openat(cur, "..", unix.O_DIRECTORY|unix.O_PATH|unix.O_CLOEXEC, 0)
		if err != nil {
			return true
		}
		unix.Close(cur)
		cur = next
		parent, err := stampFD(cur)
		if err != nil {
			return true
		}
		if here.sameObject(parent) {
			return false
		}
	}
}

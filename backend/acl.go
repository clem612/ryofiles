// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"

	"golang.org/x/sys/unix"
)

const (
	accessACL  = "system.posix_acl_access"
	defaultACL = "system.posix_acl_default"
)

func aclAbsent(err error) bool {
	return errors.Is(err, unix.ENODATA) || errors.Is(err, unix.ENOTSUP)
}

// The group bits of a file with an extended ACL represent its mask.
// chmod would change effective rights for every named user and group.
// Read through the pinned proc fd for edits. The listing is only a hint.
func aclState(path string, dir bool, get func(string, string, []byte) (int, error)) (present, unknown bool) {
	for _, key := range []string{accessACL, defaultACL} {
		if key == defaultACL && !dir {
			break
		}
		if _, err := get(path, key, nil); err == nil {
			return true, false
		} else if !aclAbsent(err) {
			return false, true
		}
	}
	return false, false
}

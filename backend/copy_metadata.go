// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import "golang.org/x/sys/unix"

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

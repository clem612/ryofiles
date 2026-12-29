// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

// vars so a test can count the calls and play a drive that refuses
var listNotes, getNote, setNote = unix.Flistxattr, unix.Fgetxattr, unix.Fsetxattr

var noteBufs = sync.Pool{New: func() any { b := make([]byte, 4096); return &b }}

// lostNotesKey is where a move's caller hears that the copy could not keep them all
type lostNotesKey struct{}

// lostNotesFor is the move's shared report that a note did not come across.
func lostNotesFor(ctx context.Context) *atomic.Bool {
	if lost, ok := ctx.Value(lostNotesKey{}).(*atomic.Bool); ok && lost != nil {
		return lost
	}
	return new(atomic.Bool)
}

// keepNotes carries the user. attributes over, tags and notes of other programs.
// A reflink brings none, and no failure here fails a copy.
func (j *copier) keepNotes(src, dst int) {
	keepNotesOf(src, dst, &j.noNotes, j.move, j.lost)
}

func keepNotesOf(src, dst int, noNotes *atomic.Bool, move bool, lost *atomic.Bool) {
	// a move reads on past a refusing drive until it knows something was lost
	if noNotes.Load() && (!move || (lost != nil && lost.Load())) {
		return
	}
	buf := noteBufs.Get().(*[]byte)
	defer noteBufs.Put(buf)
	list, err := whole(buf, func(b []byte) (int, error) { return listNotes(src, b) })
	if err != nil {
		if !errors.Is(err, unix.EOPNOTSUPP) && lost != nil {
			lost.Store(true)
		}
		return
	}
	if len(list) == 0 {
		return
	}
	for _, name := range strings.Split(string(list), "\x00") {
		if !strings.HasPrefix(name, "user.") {
			continue
		}
		if !noNotes.Load() {
			value, err := whole(buf, func(b []byte) (int, error) { return getNote(src, name, b) })
			if errors.Is(err, unix.ENODATA) {
				continue // taken off meanwhile
			}
			if err == nil {
				err = setNote(dst, name, value, 0)
				if errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.EPERM) {
					noNotes.Store(true)
				}
			}
			if err == nil {
				continue
			}
		}
		// where a download came from is no loss worth telling
		if name != "user.xdg.origin.url" && name != "user.xdg.referrer.url" && lost != nil {
			lost.Store(true)
		}
	}
}

// whole reads a list or a value into buf, growing it until it fits, so nothing is cut
func whole(buf *[]byte, ask func([]byte) (int, error)) ([]byte, error) {
	for try := 1; ; try++ {
		n, err := ask(*buf)
		if err == nil {
			return (*buf)[:n], nil
		}
		if !errors.Is(err, unix.ERANGE) || try == 3 {
			return nil, err
		}
		*buf = make([]byte, 8*len(*buf))
	}
}

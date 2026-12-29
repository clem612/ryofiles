// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

// folders are only opened below their parent's descriptor, so a swapped link leads nowhere
const manyRemovers = 8

var testRemoveWorkers atomic.Int32

// for tests, run before each entry; quiet says no other worker has work
var testRemoveHook atomic.Pointer[func(dirFd int, rel string, quiet func() bool)]

// only the one who counts left down to zero may close the folder, or a reused
// descriptor number could name somebody else's
type leaving struct {
	parent *leaving
	name   string
	rel    string
	src    int
	left   atomic.Int32
}

type remover struct {
	mu      sync.Mutex
	cond    *sync.Cond
	stack   []*leaving
	live    int // folders queued or being listed
	waiting int
	workers int
	err     error
}

// the walk goes on past an error, one entry that stays must not keep the others
func (r *remover) fail(err error) {
	if err == nil || errors.Is(err, unix.ENOENT) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err == nil {
		r.err = err
	}
}

func removeTree(parentFd int, name, relative string, workers int) error {
	r := &remover{workers: workers}
	r.cond = sync.NewCond(&r.mu)
	// the folder above the tree has no parent, so it is never closed or removed here
	r.entry(&leaving{src: parentFd}, name, relative, false)
	if r.live == 0 {
		return r.err
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.work()
		}()
	}
	wg.Wait()
	return r.err
}

func (r *remover) work() {
	buf := make([]byte, walkBuffer)
	r.mu.Lock()
	defer r.mu.Unlock()
	for {
		for r.live > 0 && len(r.stack) == 0 {
			r.waiting++
			r.cond.Wait()
			r.waiting--
		}
		if r.live == 0 {
			return
		}
		f := r.stack[len(r.stack)-1]
		r.stack = r.stack[:len(r.stack)-1]
		r.mu.Unlock()
		r.folder(f, buf)
		r.mu.Lock()
		if r.live--; r.live == 0 {
			r.cond.Broadcast()
		}
	}
}

func (r *remover) folder(f *leaving, buf []byte) {
	if err := r.open(f); err != nil {
		// an empty folder that may not be read still goes, and what took its
		// name since it was listed goes as a file
		if unix.Unlinkat(f.parent.src, f.name, unix.AT_REMOVEDIR) != nil && unix.Unlinkat(f.parent.src, f.name, 0) != nil {
			r.fail(err)
		}
		r.release(f.parent)
		return
	}
	names, err := dirNamesWith(f.src, buf)
	r.fail(err)
	for _, one := range names {
		r.entry(f, one.name, f.rel+"/"+one.name, one.kind.IsDir())
	}
	r.release(f)
}

func (r *remover) open(f *leaving) error {
	src, err := openBeneath(f.parent.src, f.name)
	if err != nil {
		return err
	}
	f.src = src
	return nil
}

func (r *remover) release(f *leaving) {
	for ; f.parent != nil && f.left.Add(-1) == 0; f = f.parent {
		unix.Close(f.src)
		r.fail(unix.Unlinkat(f.parent.src, f.name, unix.AT_REMOVEDIR))
	}
}

func (r *remover) entry(d *leaving, name, rel string, folder bool) {
	if hook := testRemoveHook.Load(); hook != nil {
		(*hook)(d.src, rel, func() bool {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.workers == 1 || len(r.stack) == 0 && r.waiting == r.workers-1
		})
	}
	var st unix.Stat_t
	if folder {
		st.Mode = unix.S_IFDIR // as listed, folder() sees when it is none any more
	} else {
		err := unix.Unlinkat(d.src, name, 0)
		if err == nil {
			return
		}
		// Linux says EACCES for a folder too when its parent may not be written
		if lookAt(d.src, name, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
			r.fail(err)
			return
		}
	}
	if st.Mode&unix.S_IFMT == unix.S_IFDIR {
		f := &leaving{parent: d, name: name, src: -1}
		f.rel = rel
		f.left.Store(1)
		d.left.Add(1)
		r.mu.Lock()
		r.stack = append(r.stack, f)
		r.live++
		r.cond.Signal()
		r.mu.Unlock()
		return
	}
	r.fail(unix.Unlinkat(d.src, name, 0))
}

// more workers are no faster on btrfs, and a turning disk takes one reader.
// at is only compared as text: a statfs by name would follow a link to a dead share
func removeWorkers(fd int, at string) int {
	if n := int(testRemoveWorkers.Load()); n > 0 {
		return n
	}
	for _, disk := range disks.oneReader(at) {
		if disk != "" {
			return 1
		}
	}
	var st unix.Statfs_t
	if unix.Fstatfs(fd, &st) == nil && st.Type == unix.BTRFS_SUPER_MAGIC {
		return 1
	}
	return manyRemovers
}

func removeAllAt(rootFd int, relative string) error {
	parent := rootFd
	if above := filepath.Dir(relative); above != "." {
		fd, err := openDeep(rootFd, above)
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		if err != nil {
			return err
		}
		defer unix.Close(fd)
		parent = fd
	}
	name := filepath.Base(relative)
	return removeTree(parent, name, name, removeWorkers(parent, filepath.Join(fdPath(parent), name)))
}

// openBeneath pins a directory below its parent without following links or
// crossing into another mount.
func openBeneath(parent int, name string) (int, error) {
	return openChild(parent, name, unix.O_RDONLY|unix.O_DIRECTORY)
}

// fdPath names the folder an open descriptor stands on, so the disk rules can
// be asked without threading a path through the walk.
func fdPath(fd int) string {
	p, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return ""
	}
	return p
}

// the kernel takes no more than PathMax bytes of path in one call
func openDeep(root int, rel string) (int, error) {
	at := root
	for {
		step, rest := rel, ""
		if len(rel) >= unix.PathMax {
			cut := strings.LastIndexByte(rel[:unix.PathMax], '/')
			if cut < 0 {
				cut = len(rel)
			}
			step, rest = rel[:cut], strings.TrimPrefix(rel[cut:], "/")
		}
		next, err := openBeneath(at, step)
		if at != root {
			unix.Close(at)
		}
		if err != nil || rest == "" {
			return next, err
		}
		at, rel = next, rest
	}
}

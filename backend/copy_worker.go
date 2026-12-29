// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

// copier carries the state of one local tree copy, shared by its workers.
type copier struct {
	ctx      context.Context
	move     bool
	lost     *atomic.Bool // notes lost; reported for moves
	links    *copyLinks
	far      *progress
	tr       *treeJob
	cancel   context.CancelFunc
	cloneOff atomic.Bool // a reflink was refused: do not ask again this job
	noNotes  atomic.Bool // the same for user attributes
	hollows  bool        // the destination's filesystem keeps holes
	reserves bool        // ext4 is quicker when the space is set aside first
	settled  int64       // btrfs: a small file unchanged since then is reflinked
}

func newCopier(ctx context.Context, move bool, links *copyLinks) (*copier, context.CancelFunc) {
	jctx, cancel := context.WithCancel(ctx)
	return &copier{ctx: jctx, move: move, lost: lostNotesFor(ctx), links: links, far: progressOf(ctx), cancel: cancel}, cancel
}

func (j *copier) prepare(dst int) {
	j.hollows = keepsHoles(dst)
	var st unix.Statfs_t
	if unix.Fstatfs(dst, &st) == nil {
		j.reserves = st.Type == unix.EXT4_SUPER_MAGIC
		if st.Type == unix.BTRFS_SUPER_MAGIC {
			j.settled = time.Now().Add(-settleTime).Unix()
		}
	}
}

// copyNode is one job on the stack: a folder to lay out, or a list of at most
// batchFiles regular files to copy inside a folder. A folder node holds both
// of its own descriptors; a file list holds none and borrows its folder's
// through parent. refs counts who still needs the node open, and the last of
// them closes the folder and hands its own hold back to its parent, so a
// folder stays open exactly as long as one of its children or file lists is
// still working.
type copyNode struct {
	parent *copyNode
	name   string
	isList bool
	files  []string
	src    int
	dst    int
	rel    string
	rec    *copyRecord
	refs   atomic.Int32
	// finish is what a folder still gets once all below it is done: notes,
	// rights and its date, set through its own descriptor just before closing.
	rights  rights
	created fileStamp
	mtim    unix.Timespec
	umask   uint32
}

func (j *copier) fail(err error) {
	if err == nil {
		return
	}
	if j.tr != nil {
		j.tr.noteFirst(err)
	}
}

func (n *copyNode) release(j *copier) {
	if n.refs.Add(-1) != 0 {
		return
	}
	if n.isList {
		if n.parent != nil {
			n.parent.release(j)
		}
		return
	}
	var first error
	setErr := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	ok := j.tr == nil || !j.tr.failed()
	if n.src >= 0 && n.dst >= 0 {
		if ok && n.rec != nil {
			// The notes are read through the pinned pair before the folder's
			// rights change. Rights, date and sync wait for the whole tree so
			// a read-only source folder can be filled and a failed copy stays
			// removable.
			j.keepNotes(n.src, n.dst)
			if n.parent != nil && !n.rec.src.matchesAt(n.parent.src, n.name) {
				setErr(apiError(errBadSource, msgSourceChanged))
				ok = false
			}
			if ok {
				n.rec.final = &dirFinal{rights: n.rights, mtim: n.mtim, created: n.created}
				if n.parent == nil {
					if err := finalizeDirTree(n.src, n.dst, n.rec, true); err != nil {
						setErr(err)
						ok = false
					}
				}
			}
		}
		unix.Close(n.src)
		unix.Close(n.dst)
		n.src, n.dst = -1, -1
	} else {
		if n.src >= 0 {
			unix.Close(n.src)
			n.src = -1
		}
		if n.dst >= 0 {
			unix.Close(n.dst)
			n.dst = -1
		}
	}
	if first != nil {
		j.fail(first)
	}
	if n.parent != nil {
		n.parent.release(j)
	}
}

// finalizeDirTree gives every copied folder its rights, date and sync once the
// entire tree is complete, deepest first. It walks the recorded tree through
// pinned parent descriptors, so no path is ever resolved again from outside.
// The top folder has no parent entry to recheck.
func finalizeDirTree(srcParent, dstParent int, rec *copyRecord, top bool) error {
	for _, child := range rec.children {
		if child.final == nil {
			continue
		}
		if !child.src.matchesAt(srcParent, child.name) {
			return apiError(errBadSource, msgSourceChanged)
		}
		src, err := child.src.openAt(srcParent, child.name)
		if err != nil {
			if errors.Is(err, unix.ESTALE) || errors.Is(err, unix.ENOENT) {
				return apiError(errBadSource, msgSourceChanged)
			}
			return err
		}
		dst, err := openChild(dstParent, child.name, unix.O_RDONLY|unix.O_DIRECTORY)
		if err != nil {
			unix.Close(src)
			return err
		}
		current, err := stampFD(dst)
		if err != nil || !current.sameObject(child.dst) {
			unix.Close(src)
			unix.Close(dst)
			if err != nil {
				return err
			}
			return apiError(errBadTarget, msgDestinationChanged)
		}
		if err := finalizeDirTree(src, dst, child, false); err != nil {
			unix.Close(src)
			unix.Close(dst)
			return err
		}
		err = finishDir(src, dst, child)
		if err == nil && !child.src.matchesAt(srcParent, child.name) {
			err = apiError(errBadSource, msgSourceChanged)
		}
		if err == nil && !child.dst.matchesAt(dstParent, child.name) {
			err = apiError(errBadTarget, msgDestinationChanged)
		}
		unix.Close(src)
		unix.Close(dst)
		if err != nil {
			return err
		}
	}
	if top && rec.final != nil {
		if err := finishDir(srcParent, dstParent, rec); err != nil {
			return err
		}
	}
	return nil
}

// finishDir applies a copied folder's rights and date through its pinned
// descriptor, syncs it and records the resulting exact stamp.
func finishDir(src, dst int, rec *copyRecord) error {
	if rec.move {
		if err := checkMoveMetadata(rec.src, rec.final.created, dst, src, rec.final.rights); err != nil {
			return transferMetadataError(err)
		}
	}
	rec.final.rights.give(dst)
	setStampTime(dst, rec.final.mtim)
	if err := syncCopy(dst); err != nil {
		return err
	}
	final, err := stampFD(dst)
	if err != nil {
		return err
	}
	rec.dst = final
	return nil
}

func (n *copyNode) open(j *copier) error {
	src, err := n.rec.src.openAt(n.parent.src, n.name)
	if err != nil {
		return err
	}
	dst, err := n.rec.dst.openAt(n.parent.dst, n.name)
	if err != nil {
		unix.Close(src)
		return err
	}
	var st unix.Stat_t
	if err := unix.Fstat(src, &st); err != nil {
		unix.Close(src)
		unix.Close(dst)
		return err
	}
	r, err := fileRights(src, &st, 0, j.move)
	if err != nil {
		unix.Close(src)
		unix.Close(dst)
		return transferMetadataError(err)
	}
	n.created = n.rec.dst
	n.src, n.dst = src, dst
	n.rights = r
	n.mtim = st.Mtim
	n.umask = umaskIn(dst)
	return nil
}

func (j *copier) runTree(top *copyNode, workers int, fat bool) error {
	if workers < 1 {
		workers = 1
	}
	if workers > maxCopyWorkers {
		workers = maxCopyWorkers
	}
	t := &treeJob{copier: j, fat: fat, sem: make(chan struct{}, fatEnds)}
	t.cond = sync.NewCond(&t.mu)
	j.tr = t
	err := t.run(top, workers)
	j.tr = nil
	return err
}

// treeJob is the stack of folder nodes that a group of workers drains. A
// folder node is counted in live from the moment it is made until it is laid
// out, so live reaches zero only once the whole tree is done, which is when
// the workers may stop.
type treeJob struct {
	*copier
	fat   bool
	stack []*copyNode
	live  int
	mu    sync.Mutex
	cond  *sync.Cond
	ends  sync.WaitGroup
	sem   chan struct{}
	err   error
	stop  bool
	idle  atomic.Int32
}

func (t *treeJob) run(top *copyNode, workers int) error {
	t.stack = []*copyNode{top}
	t.live = 1
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go t.work(&wg)
	}
	wg.Wait()
	t.ends.Wait()
	return t.err
}

func (t *treeJob) work(wg *sync.WaitGroup) {
	defer wg.Done()
	var scratch []byte // one buffer per worker, kept for the whole job
	for {
		t.mu.Lock()
		for t.live > 0 && len(t.stack) == 0 {
			t.idle.Add(1)
			t.cond.Wait()
			t.idle.Add(-1)
		}
		if t.live == 0 {
			t.mu.Unlock()
			return
		}
		n := t.stack[len(t.stack)-1]
		t.stack = t.stack[:len(t.stack)-1]
		t.mu.Unlock()
		if err := t.job(n, &scratch); err != nil {
			t.noteFirst(err)
		}
		n.release(t.copier)
		t.mu.Lock()
		t.live--
		if t.live == 0 {
			t.cond.Broadcast()
		}
		t.mu.Unlock()
	}
}

func (t *treeJob) job(n *copyNode, buf *[]byte) error {
	if t.dead() {
		return t.ctx.Err()
	}
	if n.isList {
		return t.copyFiles(n, buf)
	}
	if n.src < 0 {
		if err := n.open(t.copier); err != nil {
			return copyMountErr(err)
		}
	}
	return t.process(n, buf)
}

func (t *treeJob) push(n *copyNode) {
	t.mu.Lock()
	t.stack = append(t.stack, n)
	t.live++
	t.cond.Signal()
	t.mu.Unlock()
}

// pushBottom parks a file list below the other work, so origins already on
// the stack are processed before a follower tries again.
func (t *treeJob) pushBottom(n *copyNode) {
	t.mu.Lock()
	t.stack = append([]*copyNode{n}, t.stack...)
	t.live++
	t.cond.Signal()
	t.mu.Unlock()
}

func (t *treeJob) dead() bool {
	t.mu.Lock()
	s := t.stop
	t.mu.Unlock()
	return s
}

func (t *treeJob) failed() bool {
	t.mu.Lock()
	f := t.stop || t.err != nil
	t.mu.Unlock()
	return f
}

func (t *treeJob) noteFirst(err error) {
	t.mu.Lock()
	if t.err == nil {
		t.err = err
		t.stop = true
		t.cancel()
	}
	t.mu.Unlock()
}

// process lays out the children of one folder whose sides are both pinned.
// Child folders are queued unopened; regular files ride the stack in lists of
// batchFiles, and the last list is copied here and now.
func (t *treeJob) process(n *copyNode, buf *[]byte) error {
	children, err := dirNames(n.src)
	if err != nil {
		return err
	}
	var files []string
	list := func() *copyNode {
		kid := &copyNode{parent: n, isList: true, src: -1, dst: -1, rel: n.rel, files: files}
		kid.refs.Store(1)
		n.refs.Add(1)
		files = nil
		return kid
	}
	for _, entry := range children {
		child := entry.name
		if err := waitWhilePaused(t.ctx); err != nil {
			return err
		}
		if t.dead() {
			return t.ctx.Err()
		}
		if entry.kind.IsRegular() {
			if files = append(files, child); len(files) == batchFiles {
				t.push(list())
			}
			continue
		}
		stamp, err := transferStampAt(n.src, child)
		if err != nil {
			return err
		}
		rel := n.rel + "/" + child
		childRec := &copyRecord{name: child, src: stamp, move: t.move}
		n.rec.addChild(childRec)
		switch stamp.mode & unix.S_IFMT {
		case unix.S_IFLNK:
			if err := t.createSymlinkEntry(n, childRec, child, rel); err != nil {
				return copyMountErr(err)
			}
		case unix.S_IFDIR:
			if err := unix.Mkdirat(n.dst, child, 0o700); err != nil {
				return err
			}
			childRec.created = true
			childRec.dst, err = transferStampAt(n.dst, child)
			if err != nil {
				return err
			}
			kid := &copyNode{parent: n, name: child, src: -1, dst: -1, rel: rel, rec: childRec}
			kid.refs.Store(1)
			n.refs.Add(1)
			t.push(kid)
		default:
			return apiError(errUnsupported, msgCopySpecial)
		}
	}
	if len(files) == 0 {
		return nil
	}
	last := list()
	defer last.release(t.copier)
	return t.copyFiles(last, buf)
}

func (t *treeJob) createSymlinkEntry(n *copyNode, rec *copyRecord, child, rel string) error {
	target, err := rec.linkTarget(n.src, rel)
	if err != nil {
		return err
	}
	origin, isOrigin := t.links.startLink(rec, rel)
	check := func() error {
		if !rec.src.matchesAt(n.src, rec.name) {
			return apiError(errBadSource, msgSourceChanged)
		}
		if !rec.dst.matchesAt(n.dst, child) {
			return apiError(errBadTarget, msgDestinationChanged)
		}
		return nil
	}
	if origin != nil {
		if err := origin.linkAfter(t.ctx, t.links.root, rec, n.src, n.dst, child); err != nil {
			return err
		}
		return check()
	}
	err = rec.copyLink(n.dst, child, target)
	if err == nil {
		// Check the first name before releasing followers: they update this
		// record's destination stamp as each link raises its count, and that
		// shared stamp is only safe to touch under the link lock or the ready
		// channel.
		err = check()
	}
	if isOrigin {
		t.links.finishOrigin(rec, err)
	}
	return err
}

func (t *treeJob) copyFiles(n *copyNode, buf *[]byte) error {
	parent := n.parent
	files := n.files
	share := func(size int64) {
		if size < shareSize || len(files) == 0 || t.idle.Load() == 0 {
			return
		}
		half := &copyNode{parent: parent, isList: true, src: -1, dst: -1, rel: n.rel, files: files[len(files)/2:]}
		half.refs.Store(1)
		parent.refs.Add(1)
		files = files[:len(files)/2]
		t.push(half)
	}
	for len(files) > 0 {
		child := files[0]
		files = files[1:]
		if err := waitWhilePaused(t.ctx); err != nil {
			return err
		}
		if t.dead() {
			return t.ctx.Err()
		}
		stamp, err := transferStampAt(parent.src, child)
		if err != nil {
			return err
		}
		rel := n.rel + "/" + child
		childRec := &copyRecord{name: child, src: stamp, move: t.move}
		end, pending, err := t.copier.copyFileEntry(parent.rec, parent.src, parent.dst, childRec, child, rel, parent.umask, buf, share)
		if pending {
			rest := &copyNode{parent: parent, isList: true, src: -1, dst: -1, rel: n.rel, files: append([]string{child}, files...)}
			rest.refs.Store(1)
			parent.refs.Add(1)
			t.pushBottom(rest)
			time.Sleep(time.Millisecond)
			return nil
		}
		if err != nil {
			return copyMountErr(err)
		}
		if end != nil {
			if t.fat {
				t.endFile(parent, end, n)
			} else if err := end(); err != nil {
				return copyMountErr(err)
			}
		}
	}
	return nil
}

// endFile runs a finished file's close and its date. On a FAT drive the slow
// close goes to its own goroutine, one place in a fixed pool taken before it
// starts, and it holds both the folder and its file list open until it is done.
func (t *treeJob) endFile(dir *copyNode, end func() error, list *copyNode) {
	select {
	case t.sem <- struct{}{}:
	case <-t.ctx.Done():
		if err := end(); err != nil {
			t.noteFirst(err)
		}
		return
	}
	dir.refs.Add(1)
	list.refs.Add(1)
	t.ends.Add(1)
	go func() {
		err := end()
		<-t.sem
		if err != nil {
			t.noteFirst(err)
		}
		dir.release(t.copier)
		list.release(t.copier)
		t.ends.Done()
	}()
}

func copyMountErr(err error) error {
	if errors.Is(err, unix.EXDEV) {
		return apiError(errUnsupported, msgCopyMount)
	}
	return err
}

// dirNames lists the entries of a pinned directory, self names left out.
func dirNames(fd int) ([]inFolder, error) {
	return dirNamesWith(fd, make([]byte, walkBuffer))
}

var _ = context.Background

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

const (
	// smaller ones are read, asking for a reflink mostly costs a call that fails
	smallCopyMax = 64 << 10
	// cfrChunk is how much copy_file_range is asked for at a time.
	cfrChunk = 4 << 20
	// rwChunk is the buffer the bytes go through when both a reflink and
	// copy_file_range are refused.
	rwChunk = 1 << 20

	// maxCopyWorkers is the fan-out ceiling; the disks usually ask for less.
	maxCopyWorkers = 32
	// fatEnds is how many file ends may be closing on a FAT drive at once.
	fatEnds = 32
	// batchFiles is how many files ride the stack as one job.
	batchFiles = 64
	shareSize  = 256 << 10
)

// btrfs has written a small file out by then, a reflink before that waits for the disk
var settleTime = time.Minute

// testCopyWorkers, when a test sets it above zero, fixes the worker count the
// tree copy uses, so one test can prove a single worker and several agree.
var testCopyWorkers atomic.Int32

// testCopyNoClone, when a test sets it, stops transfer from reflinking, so a test
// can watch the region walk that only runs where a clone is refused.
var testCopyNoClone atomic.Bool

// testCopyCount, when a test sets it, makes every file copy record how many are
// running at once, so a test can prove a flat folder still fans out to workers.
var testCopyCount atomic.Bool
var testCopyBusy, testCopyPeak atomic.Int32

// testCopyHold, when a test sets it, runs inside the counted window of each file,
// so a test can hold several files mid-copy at once and see the fan-out.
var testCopyHold atomic.Pointer[func()]

// watchEnter notes one more file is being copied and keeps the high water mark.
func watchEnter() {
	n := testCopyBusy.Add(1)
	for {
		p := testCopyPeak.Load()
		if n <= p || testCopyPeak.CompareAndSwap(p, n) {
			return
		}
	}
}

// testCopyTrap, when a test sets it, runs once just before a file is opened on
// either side, so the test can plant a destination name or swap a source entry
// mid-copy. It clears itself after the first call. Nil in normal use.
var testCopyTrap atomic.Pointer[func(dstFd, srcFd int, name string)]

func fireCopyTrap(dstFd, srcFd int, name string) {
	p := testCopyTrap.Swap(nil)
	if p != nil {
		(*p)(dstFd, srcFd, name)
	}
}

// copyWorkers picks how many workers a tree copy runs with, and whether its
// destination wants the slow close moved off the worker. One spinning or untold
// disk (a network share, FUSE) is read by a single head, so the whole copy stays
// on one worker; a btrfs destination shares a tree lock that more workers only
// queue behind. The disk rule comes from spindle.go, the same one walk.go uses.
func copyWorkers(srcPath, dstPath string, dstFd int) (int, bool) {
	var st unix.Statfs_t
	known := unix.Fstatfs(dstFd, &st) == nil
	fat := known && st.Type == unix.MSDOS_SUPER_MAGIC
	if n := int(testCopyWorkers.Load()); n > 0 {
		return n, fat
	}
	if disks.oneReader(dstPath)[dstPath] != "" {
		return 1, fat
	}
	for _, disk := range disks.oneReader(srcPath) {
		if disk != "" {
			return 1, fat
		}
	}
	if known && st.Type == unix.BTRFS_SUPER_MAGIC {
		return 4, fat
	}
	return 8, fat
}

// testNoHoles, when a test sets it, makes every destination one that keeps no holes.
var testNoHoles atomic.Bool

// keepsHoles says whether a hole costs nothing on the filesystem fd stands on. FAT,
// exFAT and NTFS fill one with zeros inside a single call that no stop and no pause
// can reach, minutes for a big image, so only the ones known to keep holes get them.
func keepsHoles(fd int) bool {
	var st unix.Statfs_t
	if testNoHoles.Load() || unix.Fstatfs(fd, &st) != nil {
		return false
	}
	switch uint32(st.Type) {
	case unix.EXT4_SUPER_MAGIC, unix.BTRFS_SUPER_MAGIC, unix.XFS_SUPER_MAGIC, unix.F2FS_SUPER_MAGIC,
		unix.BCACHEFS_SUPER_MAGIC, unix.TMPFS_MAGIC, unix.OVERLAYFS_SUPER_MAGIC, unix.NFS_SUPER_MAGIC, zfsMagic:
		return true
	}
	return false
}

// zfsMagic is what ZFS calls itself; the kernel's own headers do not name it.
const zfsMagic = 0x2fc12fc1

// fdPath names the folder an open descriptor stands on, so the disk rules can
// be asked without threading a path through the copy.
func copyFDPath(fd int) string {
	p, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return ""
	}
	return p
}

// setStampTime sets the date of an open file or folder. A filesystem that cannot store it
// keeps the copy anyway.
func setStampTime(fd int, to unix.Timespec) {
	_ = unix.UtimesNanoAt(fd, "", []unix.Timespec{to, to}, unix.AT_EMPTY_PATH)
}

func setLinkStampTime(dir int, name string, to unix.Timespec) {
	_ = unix.UtimesNanoAt(dir, name, []unix.Timespec{to, to}, unix.AT_SYMLINK_NOFOLLOW)
}

// transfer moves the bytes and says how long the copy came to. A clone is asked
// for first, then the holes are kept, then the rest is read to its real end.
func (j *copier) transfer(src, dst int, st *unix.Stat_t, buf *[]byte) (int64, error) {
	size := st.Size
	// One reflink shares a whole file, holes included, so a sparse image stays one
	// clone instead of being laid out extent by extent. A file too small to be worth
	// a reflink is read instead. The length of the copy is what the disk says it
	// is, not what the source claimed.
	small := size <= smallCopyMax && st.Ctim.Sec >= j.settled
	if size > 0 && !small && !j.cloneOff.Load() && !testCopyNoClone.Load() {
		if cerr := unix.IoctlFileClone(dst, src); cerr == nil {
			j.far.add(size)
			var cs unix.Stat_t
			if serr := unix.Fstat(dst, &cs); serr != nil {
				return 0, serr
			}
			return cs.Size, nil
		} else if errors.Is(cerr, unix.EOPNOTSUPP) || errors.Is(cerr, unix.ENOTTY) || errors.Is(cerr, unix.EXDEV) {
			j.cloneOff.Store(true)
		}
	}
	// A file with holes is copied a region at a time so the hollow stays hollow,
	// whether or not it is small, where the destination can keep it so.
	if j.hollows && size > 0 && int64(st.Blocks)*512 < size {
		end, holes, err := j.copySparse(src, dst, size, buf)
		if err != nil {
			return 0, err
		}
		if holes {
			// The size was a hint. What grew past it still belongs to the file.
			return j.copyStream(src, dst, end, buf, true)
		}
	}
	// A small file is read straight into the worker's buffer and written back: no
	// copy_file_range, and one more read at the spot says where the file ends.
	if size <= smallCopyMax {
		return j.copyStream(src, dst, 0, buf, true)
	}
	// A known length: copy_file_range fills it, then one read at that place decides
	// whether anything lies past it. There is no second copy_file_range that only
	// answers zero at the end of the file.
	if j.reserves {
		_ = unix.Fallocate(dst, unix.FALLOC_FL_KEEP_SIZE, 0, size)
	}
	end, err := j.copyRun(src, dst, 0, size, true, buf)
	if err != nil {
		return 0, err
	}
	if j.reserves && end < size {
		// the file ended early, so give back what was set aside behind it
		if err := unix.Ftruncate(dst, end); err != nil {
			return end, err
		}
	}
	return j.copyStream(src, dst, end, buf, true)
}

// copyStream carries bytes by hand from off to a real end of the read, through the
// worker's buffer, which is made once and kept. One read that brings nothing is the
// end, so a file that reports no size (every file under /proc) or that grew while it
// was read arrives whole. count adds the bytes to the progress.
func (j *copier) copyStream(src, dst int, off int64, buf *[]byte, count bool) (int64, error) {
	for {
		if err := waitWhilePaused(j.ctx); err != nil {
			return off, err
		}
		if *buf == nil {
			*buf = make([]byte, rwChunk)
		}
		m, err := unix.Pread(src, *buf, off)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return off, err
		}
		if m == 0 {
			return off, nil
		}
		if err := copyWriteAll(dst, (*buf)[:m], off); err != nil {
			return off, err
		}
		if count {
			j.far.add(int64(m))
		}
		off += int64(m)
	}
}

// copyWriteAll puts a whole buffer at a place, again and again until it is all there.
func copyWriteAll(fd int, b []byte, off int64) error {
	w := 0
	for w < len(b) {
		k, err := unix.Pwrite(fd, b[w:], off+int64(w))
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return err
		}
		w += k
	}
	return nil
}

// copyRun moves the bytes of [off, to) with copy_file_range in pieces of at most
// cfrChunk. A call refused before the first byte means this pair cannot use it, and
// the rest goes by hand through the worker's buffer. Every pass asks the pause gate
// first, so a cancel is returned and never taken for the end of the region. It says
// how far it came: short of to means the file ended there, whatever its size claims.
func (j *copier) copyRun(src, dst int, off, to int64, count bool, buf *[]byte) (int64, error) {
	useRW := false
	cur := off
	for cur < to {
		if err := waitWhilePaused(j.ctx); err != nil {
			return cur, err
		}
		if !useRW {
			want := cfrChunk
			if to-cur < int64(want) {
				want = int(to - cur)
			}
			so, do := cur, cur
			got, err := unix.CopyFileRange(src, &so, dst, &do, want, 0)
			if err == nil {
				if got == 0 {
					// A zero before the known end: the read decides if words remain.
					useRW = true
					continue
				}
				if count {
					j.far.add(int64(got))
				}
				cur = so
				continue
			}
			if errors.Is(err, unix.EINTR) {
				continue
			}
			// A refusal only swaps to read/write before any byte landed; after
			// that a failure is real.
			if cur != off || !copyByHand(err) {
				return cur, err
			}
			useRW = true
		}
		if *buf == nil {
			*buf = make([]byte, rwChunk)
		}
		read := int64(len(*buf))
		if to-cur < read {
			read = to - cur
		}
		m, err := unix.Pread(src, (*buf)[:read], cur)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return cur, err
		}
		if m == 0 {
			return cur, nil
		}
		if err := copyWriteAll(dst, (*buf)[:m], cur); err != nil {
			return cur, err
		}
		if count {
			j.far.add(int64(m))
		}
		cur += int64(m)
	}
	return cur, nil
}

// copySparse copies only the data of a file that has holes, then sets its length
// so the holes stay, and says where the file ended. That can be short of size: a
// file under /sys claims 4096 bytes and holds eighteen, and another may be cut
// while it is read. A filesystem that will not report holes says EINVAL on the
// first seek, and the whole file is read instead. Progress moves as each region
// and each hollow is passed, so a large image fills the bar while it runs.
func (j *copier) copySparse(src, dst int, size int64, buf *[]byte) (end int64, holes bool, err error) {
	// hollow counts what is empty up to a place, or up to where the file ends by now.
	hollow := func(to int64) error {
		var now unix.Stat_t
		if err := unix.Fstat(src, &now); err != nil {
			return err
		}
		if to = min(to, now.Size); to > end {
			j.far.add(to - end)
			end = to
		}
		return nil
	}
	for end < size {
		data, err := copySeek(src, end, unix.SEEK_DATA)
		if errors.Is(err, unix.ENXIO) {
			if err := hollow(size); err != nil {
				return end, true, err
			}
			break
		}
		if errors.Is(err, unix.EINVAL) {
			return 0, false, nil
		}
		if err != nil {
			return end, true, err
		}
		hole, err := copySeek(src, data, unix.SEEK_HOLE)
		if err != nil && !errors.Is(err, unix.ENXIO) {
			return end, true, err
		}
		if errors.Is(err, unix.ENXIO) || hole > size {
			hole = size
		}
		if hole <= data {
			// The kernel gave a hole that does not lie past its data. That is not read
			// as "the rest is hollow": the whole rest is copied by reading, so no region
			// is ever skipped.
			data, hole = end, size
		}
		came, err := j.copyRun(src, dst, data, hole, false, buf)
		if err != nil {
			return end, true, err
		}
		if came == data {
			// Not one byte where there was data: the file was cut at or before it.
			if err := hollow(data); err != nil {
				return end, true, err
			}
			break
		}
		j.far.add(came - end) // the data copied and the hollow skipped
		end = came
		if came < hole {
			break // the file ended inside this region
		}
	}
	if err := unix.Ftruncate(dst, end); err != nil {
		return end, true, err
	}
	return end, true, nil
}

// copyByHand is copy_file_range saying no for a reason that means the bytes must
// be carried by hand: not the file's fault, the pair's or the kernel's.
func copyByHand(err error) bool {
	return errors.Is(err, unix.EXDEV) || errors.Is(err, unix.EINVAL) ||
		errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EOPNOTSUPP) ||
		errors.Is(err, unix.EPERM)
}

// copySeek is Seek with the two names the kernel gives it, retried on a signal.
func copySeek(fd int, off int64, whence int) (int64, error) {
	for {
		n, err := unix.Seek(fd, off, whence)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		return n, err
	}
}

// readCopyLink reads a shortcut's target without following it or any name on the way.
func readCopyLink(dirFd int, name string) (string, error) {
	buf := make([]byte, readlinkBufBytes)
	n, err := unix.Readlinkat(dirFd, name, buf)
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

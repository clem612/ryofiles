// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// spindleWaits is how long the mount table is believed before it is read again.
// Drives come and go, and the rail asks for them more often than this already.
const spindleWaits = 2 * time.Second

// spindle is one device that turns; the walk lets only one reader use it at a
// time. The map caches nil for devices known to answer at once.
type spindle struct{}

// spindles is the mount table with one spindle for each device that turns.
type spindles struct {
	mu     sync.Mutex
	at     time.Time
	read   bool
	mounts []mountEntry        // longest point first
	forced []string            // prefixes named as slow, longest first
	byKey  map[string]*spindle // device, or a named prefix, nil for a fast one
	slow   func(string) bool   // asks a device about its queue
}

var disks = &spindles{slow: rotates}

// look reads the mount table and the names given as slow. Both are asked at most
// once every spindleWaits.
func (d *spindles) look(now time.Time) {
	d.at, d.read = now, true
	forced := slowMounts()
	var mounts []mountEntry
	if data, err := os.ReadFile(mountinfoPath); err == nil {
		mounts = parseMounts(data)
		sort.SliceStable(mounts, func(a, b int) bool { return len(mounts[a].point) > len(mounts[b].point) })
		// btrfs gives each volume a number of its own that no disk answers to
		for n, one := range mounts {
			var st unix.Stat_t
			if strings.HasPrefix(one.device, "0:") && strings.HasPrefix(one.source, "/dev/") && unix.Stat(one.source, &st) == nil {
				mounts[n].device = fmt.Sprintf("%d:%d", unix.Major(st.Rdev), unix.Minor(st.Rdev))
			}
		}
	}
	// A drive that is gone leaves its number to the next one, and that disk may not
	// turn at all, so the answers of the old table go with it.
	if !reflect.DeepEqual(mounts, d.mounts) || !reflect.DeepEqual(forced, d.forced) {
		d.byKey = nil
	}
	d.mounts, d.forced = mounts, forced
}

// oneReader names, for root and for every mount below it, the disk that only one
// reader at a time may walk, or "" where many may. That is a disk that turns, and
// one nobody can tell: a network share or a drive behind FUSE.
func (d *spindles) oneReader(root string) map[string]string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if now := time.Now(); !d.read || now.Sub(d.at) > spindleWaits {
		d.look(now)
	}
	name := func(path string) string {
		if key := longest(d.forced, path); key != "" {
			return key
		}
		for _, mount := range d.mounts {
			if within(path, mount.point) {
				if mount.untold() || d.head(mount.device, false) != nil {
					return mount.device
				}
				return ""
			}
		}
		return ""
	}
	out := map[string]string{root: name(root)}
	for _, mount := range d.mounts {
		if within(mount.point, root) {
			out[mount.point] = name(mount.point)
		}
	}
	for _, point := range d.forced {
		if within(point, root) {
			out[point] = name(point)
		}
	}
	return out
}

// untold says that nothing tells what a mount stands on. Memory is no disk at all.
func (m mountEntry) untold() bool {
	switch m.kind {
	case "", "tmpfs", "ramfs", "overlay":
		return false
	}
	return strings.HasPrefix(m.kind, "fuse") || !strings.HasPrefix(m.source, "/dev/")
}

// head answers the spindle of one key, asking the device the first time it is
// named. A key given as slow is believed without asking.
func (d *spindles) head(key string, given bool) *spindle {
	if d.byKey == nil {
		d.byKey = map[string]*spindle{}
	}
	if out, seen := d.byKey[key]; seen {
		return out
	}
	var out *spindle
	if given || d.slow(key) {
		out = &spindle{}
	}
	d.byKey[key] = out
	return out
}

// rotates answers whether a device turns. A partition has no queue of its own, so
// the disk above it is asked as well.
func rotates(device string) bool {
	folder, err := filepath.EvalSymlinks(filepath.Join(blockRoot, device))
	if err != nil {
		return false
	}
	for _, name := range []string{folder, filepath.Dir(folder)} {
		if value, err := os.ReadFile(filepath.Join(name, "queue", "rotational")); err == nil {
			return strings.TrimSpace(string(value)) == "1"
		}
	}
	return false
}

// blockRoot is where the kernel answers for a device. A var so a test can hold a
// disk of its own.
var blockRoot = "/sys/dev/block"

// slowMounts names path prefixes to treat as one head, for a device the kernel
// cannot describe: tests/slow-drive.sh uses it for the disk of its own making.
func slowMounts() []string {
	var out []string
	for _, one := range strings.Split(os.Getenv("RYOFILES_SLOW_MOUNT"), ",") {
		if one = filepath.Clean(one); one != "." && filepath.IsAbs(one) {
			out = append(out, one)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return len(out[a]) > len(out[b]) })
	return out
}

// longest answers which of the points, longest first, holds path.
func longest(points []string, path string) string {
	for _, one := range points {
		if path == one || strings.HasPrefix(path, one+"/") {
			return one
		}
	}
	return ""
}

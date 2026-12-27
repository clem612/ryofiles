// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// gvfsRootOverride points GVfs enumeration at a fixture directory in tests.
// Production leaves it empty and uses XDG_RUNTIME_DIR/gvfs.
var gvfsRootOverride = ""

// gvfsScanMu keeps a stuck FUSE scan from accumulating goroutines and
// unbounded work while the device list keeps refreshing.
var gvfsScanMu sync.Mutex

const (
	gvfsDevicePrefix = "gvfs:"
	gvfsScanTimeout  = 2 * time.Second
)

// gvfsRootDir returns the local GVfs FUSE mount root. XDG_RUNTIME_DIR is a
// per-user absolute directory; when it is missing or relative the standard
// /run/user/<uid> location is tried instead.
func gvfsRootDir() string {
	if gvfsRootOverride != "" {
		return filepath.Clean(gvfsRootOverride)
	}
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir != "" && filepath.IsAbs(runtimeDir) {
		return filepath.Join(filepath.Clean(runtimeDir), "gvfs")
	}
	return filepath.Join("/run/user", fmt.Sprintf("%d", os.Getuid()), "gvfs")
}

// validGVFSRoot accepts only this user's real directory or FUSE mount point.
// Override fixtures skip the FUSE check but still must be owned directories.
func validGVFSRoot(path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) || info.Mode().Perm()&0o077 != 0 {
		return false
	}
	if gvfsRootOverride != "" {
		return true
	}
	var fs unix.Statfs_t
	if err := unix.Statfs(path, &fs); err != nil {
		return false
	}
	return fs.Type == unix.FUSE_SUPER_MAGIC
}

// validGVFSName keeps a single mount or storage component inside the root.
func validGVFSName(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 255 || !utf8.ValidString(name) {
		return false
	}
	for _, r := range name {
		if r == '/' || r == 0 || r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// gvfsPhoneScheme accepts only local phone and camera transport mounts.
// Network and desktop schemes such as smb, sftp and trash stay hidden.
func gvfsPhoneScheme(mountName string) (string, bool) {
	if !validGVFSName(mountName) {
		return "", false
	}
	scheme, rest, ok := strings.Cut(mountName, ":")
	if !ok || rest == "" || rest == "." || rest == ".." {
		return "", false
	}
	switch scheme {
	case "mtp", "gphoto2", "afc":
		return scheme, true
	}
	return "", false
}

func gvfsMountLabel(mountName string) string {
	scheme, rest, ok := strings.Cut(mountName, ":")
	if !ok || rest == "" {
		return mountName
	}
	for _, item := range strings.Split(rest, ",") {
		key, value, found := strings.Cut(item, "=")
		if !found || key != "host" || value == "" {
			continue
		}
		host := value
		if decoded, err := url.QueryUnescape(value); err == nil {
			host = decoded
		}
		if label := lookupGVFSMountLabel(scheme, host); label != "" {
			return label
		}
		break
	}
	if decoded, err := url.QueryUnescape(rest); err == nil {
		return decoded
	}
	return rest
}

// gvfsPhoneHasStorageDirs reports whether a phone mount exposes separate
// storage or app roots below the mount. MTP and AFC house-arrest mounts do;
// PTP cameras and ordinary AFC device mounts are rooted at the mount itself.
func gvfsPhoneHasStorageDirs(scheme, mountName string) bool {
	switch scheme {
	case "mtp":
		return true
	case "afc":
		_, rest, ok := strings.Cut(mountName, ":")
		if !ok {
			return false
		}
		for _, item := range strings.Split(rest, ",") {
			key, value, found := strings.Cut(item, "=")
			if found && key == "port" && value == "3" {
				return true
			}
		}
	}
	return false
}

// humanDeviceSize formats a byte count like lsblk's compact sizes.
func humanDeviceSize(bytes uint64) string {
	if bytes == 0 {
		return ""
	}
	units := []string{"B", "K", "M", "G", "T", "P"}
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	text := fmt.Sprintf("%.1f", value)
	text = strings.TrimSuffix(text, ".0")
	return text + units[unit]
}

// gvfsCapacity reads the mounted storage's reported size. If the mount does
// not expose filesystem statistics, the size stays empty instead of guessed.
func gvfsCapacity(path string) string {
	var fs unix.Statfs_t
	if err := unix.Statfs(path, &fs); err != nil || fs.Blocks == 0 || fs.Bsize <= 0 {
		return ""
	}
	blockSize := uint64(fs.Bsize)
	if fs.Blocks > ^uint64(0)/blockSize {
		return ""
	}
	return humanDeviceSize(fs.Blocks * blockSize)
}

// gvfsDevicesFromDir lists mounted MTP/PTP/phone storage volumes under base.
// Each phone storage unit becomes a mounted device row; non-phone schemes,
// symlinks and invalid names are skipped. The bool is false when a readable
// phone mount fails mid-scan, so an unavailable FUSE mount is not mistaken for
// a disconnected phone.
func gvfsDevicesFromDir(base string) ([]Device, bool) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, false
	}
	complete := true
	out := make([]Device, 0)
	for _, entry := range entries {
		mountName := entry.Name()
		scheme, ok := gvfsPhoneScheme(mountName)
		if !ok {
			continue
		}
		mountPath := filepath.Join(base, mountName)
		if filepath.Dir(mountPath) != base {
			continue
		}
		info, err := os.Lstat(mountPath)
		if err != nil {
			complete = false
			continue
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		type storage struct {
			name string
			path string
			root bool
		}
		var stores []storage
		if !gvfsPhoneHasStorageDirs(scheme, mountName) {
			stores = append(stores, storage{name: gvfsMountLabel(mountName), path: mountPath, root: true})
		} else {
			children, err := os.ReadDir(mountPath)
			if err != nil {
				complete = false
				continue
			}
			for _, child := range children {
				name := child.Name()
				if !validGVFSName(name) || strings.HasPrefix(name, ".") {
					continue
				}
				path := filepath.Join(mountPath, name)
				childInfo, err := os.Lstat(path)
				if err != nil {
					complete = false
					continue
				}
				if !childInfo.IsDir() || childInfo.Mode()&os.ModeSymlink != 0 {
					continue
				}
				stores = append(stores, storage{name: name, path: path})
			}
			if len(stores) == 0 {
				stores = append(stores, storage{name: gvfsMountLabel(mountName), path: mountPath, root: true})
			}
		}
		for _, store := range stores {
			id := gvfsDevicePrefix + mountName
			if !store.root {
				id += "/" + store.name
			}
			out = append(out, Device{
				Name: store.name, Label: store.name, Path: store.path,
				Kind: "phone", Size: gvfsCapacity(store.path), Mount: store.path,
				Device: id, FSType: scheme, Mounted: true,
			})
		}
	}
	return out, complete
}

// scanGVFSDevices validates the root and reads phone storage in one pass.
// A missing root is complete (no phone mounts exist yet); an unsafe root is
// incomplete so the UI does not treat it as a disconnected phone.
func scanGVFSDevices(base string) ([]Device, bool) {
	if !validGVFSRoot(base) {
		if _, err := os.Lstat(base); os.IsNotExist(err) {
			return nil, true
		}
		return nil, false
	}
	return gvfsDevicesFromDir(base)
}

// gvfsPhoneScanComplete combines the FUSE mount scan with the latest GVfs
// volume-monitor snapshot. Until the first volume list succeeds, after a list
// failure, or while a connected phone is still waiting for or retrying its
// mount, the scan is incomplete so the UI never treats a transition as a
// disconnect.
func gvfsPhoneScanComplete(dirComplete, known, listOK bool, unmountedVolumes int) bool {
	if !dirComplete || !known || !listOK {
		return false
	}
	return unmountedVolumes == 0
}

// loadGVFSDevices enumerates phone storage without letting a stuck FUSE call
// or GVfs volume listing hold a backend worker past the scan deadline. It also
// starts a background volume discovery so connected but unmounted phones are
// mounted without blocking the device reply. The bool reports whether the
// scan was complete; a timeout, busy scan, unreadable root, failed discovery
// or pending mount leaves it false.
func loadGVFSDevices(ctx context.Context) ([]Device, bool) {
	base := gvfsRootDir()
	if !gvfsScanMu.TryLock() {
		return nil, false
	}
	scanCtx, cancel := context.WithTimeout(ctx, gvfsScanTimeout)
	defer cancel()
	type scanResult struct {
		devices  []Device
		complete bool
	}
	result := make(chan scanResult, 1)
	go func() {
		defer gvfsScanMu.Unlock()
		devices, complete := scanGVFSDevices(base)
		result <- scanResult{devices: devices, complete: complete}
	}()
	var found scanResult
	select {
	case <-scanCtx.Done():
		return nil, false
	case found = <-result:
	}
	known, listOK, _, unmountedVolumes := gvfsVolumeSummary()
	triggerGVFSPhoneDiscovery()
	complete := gvfsPhoneScanComplete(found.complete, known, listOK, unmountedVolumes)
	return found.devices, complete
}

// devicesWithGVFS combines the block inventory with non-block phone storage.
func devicesWithGVFS(ctx context.Context, parsed lsblkOutput) ([]Device, bool) {
	devices := devicesFromTree(parsed)
	extra, complete := loadGVFSDevices(ctx)
	return append(devices, extra...), complete
}

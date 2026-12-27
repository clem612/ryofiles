// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	gvfsVolumeListTimeout     = 2 * time.Second
	gvfsVolumeListInterval    = 500 * time.Millisecond
	gvfsMountTimeout          = 15 * time.Second
	gvfsMountRetryDelay       = 5 * time.Second
	gvfsMountConcurrentLimit  = 4
	gvfsVolumeListMaxBytes    = 256 * 1024
	gvfsVolumeMaxURIBytes     = 2048
	gvfsVolumeMaxTrackedItems = 256
)

// gvfsPhoneVolume is one phone, camera or iPhone exposed by a GVfs volume
// monitor. URI is the activation root used to ask GVfs to mount it.
type gvfsPhoneVolume struct {
	URI      string
	Mounted  bool
	CanMount bool
}

// Hooks keep tests away from the host session bus and let them verify the
// mount request without touching a real phone.
var (
	gvfsListPhoneVolumes = realListGVFSPhoneVolumes
	gvfsMountPhoneVolume = realMountGVFSPhoneVolume
)

var gvfsOutputTooLarge = errors.New("gio volume list too large")

// gvfsMountLabelState caches the friendly names of currently mounted phone
// volumes reported by `gio mount -li`. The FUSE mount directory name is
// transport-derived (for PTP it embeds a percent-encoded USB address), so the
// cached display name keeps the sidebar readable without extra probes.
var gvfsMountLabelState = struct {
	mu     sync.Mutex
	labels map[string]string
}{labels: make(map[string]string)}

const gvfsMountLabelLimit = 64

// parseGVFSMountLabels reads top-level `Mount(N): Name -> uri` lines from
// `gio mount -li` and maps each phone mount identity to its display name.
func parseGVFSMountLabels(output string) map[string]string {
	labels := make(map[string]string)
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if !strings.HasPrefix(line, "Mount(") {
			continue
		}
		_, rest, ok := strings.Cut(line, "): ")
		if !ok {
			continue
		}
		name, uri, ok := strings.Cut(rest, " -> ")
		name = strings.TrimSpace(name)
		if !ok || name == "" || len(name) > 255 || !utf8.ValidString(name) {
			continue
		}
		valid := true
		for _, r := range name {
			if r < 0x20 || r == 0x7f {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		scheme, rest, ok := strings.Cut(uri, "://")
		if !ok {
			continue
		}
		switch scheme {
		case "mtp", "gphoto2", "afc":
		default:
			continue
		}
		host := rest
		if end := strings.IndexAny(host, "/?#"); end >= 0 {
			host = host[:end]
		}
		if host == "" || host == "." || host == ".." {
			continue
		}
		if decoded, err := url.PathUnescape(host); err == nil {
			host = decoded
		}
		if len(labels) >= gvfsMountLabelLimit {
			break
		}
		labels[scheme+":"+host] = name
	}
	return labels
}

func rememberGVFSMountLabels(labels map[string]string) {
	next := make(map[string]string, len(labels))
	for key, value := range labels {
		next[key] = value
	}
	gvfsMountLabelState.mu.Lock()
	gvfsMountLabelState.labels = next
	gvfsMountLabelState.mu.Unlock()
}

func lookupGVFSMountLabel(scheme, host string) string {
	gvfsMountLabelState.mu.Lock()
	defer gvfsMountLabelState.mu.Unlock()
	return gvfsMountLabelState.labels[scheme+":"+host]
}

var gvfsMountTracker = struct {
	mu        sync.Mutex
	inFlight  map[string]bool
	completed map[string]time.Time
}{
	inFlight:  make(map[string]bool),
	completed: make(map[string]time.Time),
}

// gvfsVolumeState caches the latest volume-monitor snapshot so a devices reply
// stays fast while discovery runs in the background. known distinguishes an
// initial pending discovery from a completed empty list; ok is false when the
// latest listing failed and must not be treated as a disconnect.
type gvfsVolumeStateData struct {
	mu          sync.Mutex
	known       bool
	ok          bool
	mounted     int
	unmounted   int
	lastAttempt time.Time
	inFlight    bool
	queued      bool
	waiters     []func()
}

var gvfsVolumeState gvfsVolumeStateData

// validGVFSPhoneVolumeURI accepts only local phone-transport activation roots.
// Network schemes are rejected before any helper is called, and visible ASCII
// only keeps control characters out of the single argv argument.
func validGVFSPhoneVolumeURI(uri string) bool {
	if uri == "" || len(uri) > gvfsVolumeMaxURIBytes || !utf8.ValidString(uri) {
		return false
	}
	for _, r := range uri {
		if r < 0x21 || r > 0x7e {
			return false
		}
	}
	scheme, rest, ok := strings.Cut(uri, "://")
	if !ok {
		return false
	}
	switch scheme {
	case "mtp", "gphoto2", "afc":
	default:
		return false
	}
	if rest == "" || rest[0] == '/' {
		return false
	}
	host := rest
	if end := strings.IndexByte(rest, '/'); end >= 0 {
		host = rest[:end]
	}
	return host != "" && host != "." && host != ".."
}

// parseGVFSPhoneVolumes reads the structured blocks of `gio mount -li`.
// Only Volume blocks with a phone activation_root are kept; a nested Mount
// line means GVfs already has that volume mounted. Unrelated drives, mounts
// and network volumes are ignored.
func parseGVFSPhoneVolumes(output string) []gvfsPhoneVolume {
	lines := strings.Split(output, "\n")
	out := make([]gvfsPhoneVolume, 0)
	index := make(map[string]int)
	inVolume := false
	current := gvfsPhoneVolume{CanMount: true}
	active := false
	flush := func() {
		if !inVolume || !active || !validGVFSPhoneVolumeURI(current.URI) {
			return
		}
		if at, ok := index[current.URI]; ok {
			out[at].Mounted = out[at].Mounted || current.Mounted
			out[at].CanMount = out[at].CanMount || current.CanMount
			return
		}
		if len(out) >= gvfsVolumeMaxTrackedItems {
			return
		}
		index[current.URI] = len(out)
		out = append(out, current)
	}
	for _, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		if line == "" {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			flush()
			inVolume = strings.HasPrefix(line, "Volume(")
			current = gvfsPhoneVolume{CanMount: true}
			active = false
			continue
		}
		if !inVolume {
			continue
		}
		if strings.HasPrefix(line, "  activation_root=") {
			uri := strings.TrimPrefix(line, "  activation_root=")
			if validGVFSPhoneVolumeURI(uri) {
				if active && current.URI != uri {
					flush()
					current = gvfsPhoneVolume{CanMount: true}
					active = false
				}
				current.URI = uri
				active = true
			}
			continue
		}
		if strings.HasPrefix(line, "  Mount(") {
			current.Mounted = true
		}
		if strings.TrimSpace(line) == "can_mount=0" {
			current.CanMount = false
		}
	}
	flush()
	return out
}

type gvfsOutputBuffer struct {
	buf       bytes.Buffer
	remaining int
	exceeded  bool
}

func (b *gvfsOutputBuffer) Write(p []byte) (int, error) {
	if len(p) > b.remaining {
		b.exceeded = true
		return 0, gvfsOutputTooLarge
	}
	b.remaining -= len(p)
	return b.buf.Write(p)
}

// gvfsSystemModuleDir is the system profile's GIO module directory on NixOS.
// A session that already exports GIO_EXTRA_MODULES keeps it; a bare shell
// from the package gets this trusted read-only path so the gvfs volume
// monitors load.
var gvfsSystemModuleDir = "/run/current-system/sw/lib/gio/modules"

func validGVFSModuleDir(path string) bool {
	if path == "" || !strings.HasPrefix(path, "/") {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0o022 == 0
}

// gvfsGioEnvironment keeps the desktop session environment for D-Bus and GVfs
// services, forces the C locale for stable structural output, and supplies a
// trusted module fallback only when GIO_EXTRA_MODULES is missing or empty.
func gvfsGioEnvironment(env []string, fallbackDir string) []string {
	out := make([]string, 0, len(env)+3)
	modules := ""
	foundModules := false
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "GIO_EXTRA_MODULES="); ok {
			modules = value
			foundModules = true
			continue
		}
		if strings.HasPrefix(entry, "LC_ALL=") || strings.HasPrefix(entry, "LANG=") {
			continue
		}
		out = append(out, entry)
	}
	out = append(out, "LC_ALL=C", "LANG=C")
	if !foundModules || modules == "" {
		if validGVFSModuleDir(fallbackDir) {
			out = append(out, "GIO_EXTRA_MODULES="+fallbackDir)
		}
	} else {
		out = append(out, "GIO_EXTRA_MODULES="+modules)
	}
	return out
}

// gvfsGioCommand builds a fixed-argv pinned-gio command. It inherits the
// desktop session environment so GVfs D-Bus services and GIO modules work,
// while forcing the C locale for stable structural output.
func gvfsGioCommand(ctx context.Context, args ...string) (*exec.Cmd, error) {
	info, err := os.Stat(gioBin)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 {
		return nil, errors.New("gio unavailable")
	}
	cmd := exec.CommandContext(ctx, gioBin, args...)
	cmd.Env = gvfsGioEnvironment(os.Environ(), gvfsSystemModuleDir)
	cmd.Stdin = nil
	return cmd, nil
}

func realListGVFSPhoneVolumes(ctx context.Context) ([]gvfsPhoneVolume, error) {
	listCtx, cancel := context.WithTimeout(ctx, gvfsVolumeListTimeout)
	defer cancel()
	cmd, err := gvfsGioCommand(listCtx, "mount", "-li")
	if err != nil {
		return nil, err
	}
	stdout := &gvfsOutputBuffer{remaining: gvfsVolumeListMaxBytes}
	cmd.Stdout = stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	if stdout.exceeded {
		return nil, gvfsOutputTooLarge
	}
	output := stdout.buf.String()
	rememberGVFSMountLabels(parseGVFSMountLabels(output))
	return parseGVFSPhoneVolumes(output), nil
}

func realMountGVFSPhoneVolume(ctx context.Context, uri string) error {
	if !validGVFSPhoneVolumeURI(uri) {
		return errors.New("invalid phone volume")
	}
	mountCtx, cancel := context.WithTimeout(ctx, gvfsMountTimeout)
	defer cancel()
	cmd, err := gvfsGioCommand(mountCtx, "mount", "--", uri)
	if err != nil {
		return err
	}
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}

// scheduleGVFSMount asks GVfs to mount one validated phone volume in the
// background. It is single-flight per URI, retries failed mounts after a
// short delay, and never lets the device poll wait for a phone handshake.
func scheduleGVFSMount(uri string) {
	scheduleGVFSMountRetry(uri, false)
}

// scheduleGVFSMountOnAdded mounts a newly added volume immediately even if a
// previous failed attempt is still inside the retry window. A single-flight
// guard still keeps repeated events from spawning duplicate mounts.
func scheduleGVFSMountOnAdded(uri string) {
	scheduleGVFSMountRetry(uri, true)
}

func scheduleGVFSMountRetry(uri string, fresh bool) {
	if !validGVFSPhoneVolumeURI(uri) {
		return
	}
	now := time.Now()
	tracker := &gvfsMountTracker
	tracker.mu.Lock()
	if tracker.inFlight[uri] {
		tracker.mu.Unlock()
		return
	}
	if fresh {
		delete(tracker.completed, uri)
	} else if last, ok := tracker.completed[uri]; ok && now.Sub(last) < gvfsMountRetryDelay {
		tracker.mu.Unlock()
		return
	}
	if len(tracker.inFlight) >= gvfsMountConcurrentLimit {
		tracker.mu.Unlock()
		return
	}
	tracker.inFlight[uri] = true
	tracker.mu.Unlock()
	mount := gvfsMountPhoneVolume
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), gvfsMountTimeout)
		_ = mount(ctx, uri)
		cancel()
		tracker.mu.Lock()
		delete(tracker.inFlight, uri)
		tracker.completed[uri] = time.Now()
		tracker.mu.Unlock()
	}()
}

// gvfsVolumeSummary returns the cached volume-monitor snapshot used when
// deciding whether a device scan is complete.
func gvfsVolumeSummary() (known, ok bool, mounted, unmounted int) {
	state := &gvfsVolumeState
	state.mu.Lock()
	defer state.mu.Unlock()
	return state.known, state.ok, state.mounted, state.unmounted
}

// discoverGVFSPhoneVolumes asks GVfs for local phone volumes, schedules
// mounts for unmounted ones, and updates the cached snapshot. It runs in its
// own goroutine from the device scanner so a slow volume monitor never delays
// the sidebar.
func discoverGVFSPhoneVolumes(ctx context.Context) {
	list := gvfsListPhoneVolumes
	volumes, err := list(ctx)
	mountedCount, unmountedCount := 0, 0
	if err == nil {
		seen := make([]string, 0, len(volumes))
		for _, volume := range volumes {
			if !validGVFSPhoneVolumeURI(volume.URI) {
				continue
			}
			seen = append(seen, volume.URI)
			if volume.Mounted {
				mountedCount++
			} else if volume.CanMount {
				unmountedCount++
				scheduleGVFSMount(volume.URI)
			}
		}
		pruneGVFSMountTracker(seen)
	}
	state := &gvfsVolumeState
	var waiters []func()
	var rerun bool
	state.mu.Lock()
	state.known = true
	state.ok = err == nil
	if err == nil {
		state.mounted = mountedCount
		state.unmounted = unmountedCount
	} else {
		state.mounted = 0
		state.unmounted = 0
	}
	if state.queued {
		state.queued = false
		state.inFlight = true
		state.lastAttempt = time.Now()
		rerun = true
	} else {
		state.inFlight = false
		waiters = state.waiters
		state.waiters = nil
	}
	state.mu.Unlock()
	if rerun {
		go discoverGVFSInBackground()
		return
	}
	for _, waiter := range waiters {
		if waiter != nil {
			waiter()
		}
	}
}

func discoverGVFSInBackground() {
	ctx, cancel := context.WithTimeout(context.Background(), gvfsVolumeListTimeout)
	defer cancel()
	discoverGVFSPhoneVolumes(ctx)
}

// triggerGVFSPhoneDiscovery starts one background discovery if none is in
// flight and the previous attempt is old enough. The cached snapshot keeps
// the devices reply fast across poll bursts.
func triggerGVFSPhoneDiscovery() {
	startGVFSPhoneDiscovery(false, nil)
}

// triggerGVFSPhoneDiscoveryNow bypasses the poll interval after a GVfs
// volume or mount event. The done callback runs after discovery (including
// any queued follow-up) has refreshed the cached snapshot.
func triggerGVFSPhoneDiscoveryNow(done func()) {
	startGVFSPhoneDiscovery(true, done)
}

func startGVFSPhoneDiscovery(force bool, done func()) {
	state := &gvfsVolumeState
	now := time.Now()
	state.mu.Lock()
	if state.inFlight {
		if force {
			state.queued = true
		}
		if done != nil {
			state.waiters = append(state.waiters, done)
		}
		state.mu.Unlock()
		return
	}
	if !force && !state.lastAttempt.IsZero() && now.Sub(state.lastAttempt) < gvfsVolumeListInterval {
		state.mu.Unlock()
		if done != nil {
			done()
		}
		return
	}
	state.inFlight = true
	state.lastAttempt = now
	if done != nil {
		state.waiters = append(state.waiters, done)
	}
	state.mu.Unlock()
	go discoverGVFSInBackground()
}

// pruneGVFSMountTracker forgets completed URIs that a successful volume scan
// no longer reports, so reconnecting the same phone mounts immediately.
func pruneGVFSMountTracker(seen []string) {
	keep := make(map[string]bool, len(seen))
	for _, uri := range seen {
		keep[uri] = true
	}
	tracker := &gvfsMountTracker
	tracker.mu.Lock()
	for uri := range tracker.completed {
		if !keep[uri] {
			delete(tracker.completed, uri)
		}
	}
	tracker.mu.Unlock()
}

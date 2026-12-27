// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func waitForGVFSIdle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		gvfsVolumeState.mu.Lock()
		inFlight := gvfsVolumeState.inFlight
		gvfsVolumeState.mu.Unlock()
		gvfsMountTracker.mu.Lock()
		mounts := len(gvfsMountTracker.inFlight)
		gvfsMountTracker.mu.Unlock()
		if !inFlight && mounts == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("GVfs background work did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func resetGVFSVolumesForTest(t *testing.T) {
	t.Helper()
	waitForGVFSIdle(t)
	gvfsVolumeState.mu.Lock()
	gvfsVolumeState.known = false
	gvfsVolumeState.ok = false
	gvfsVolumeState.mounted = 0
	gvfsVolumeState.unmounted = 0
	gvfsVolumeState.lastAttempt = time.Time{}
	gvfsVolumeState.inFlight = false
	gvfsVolumeState.queued = false
	gvfsVolumeState.waiters = nil
	gvfsVolumeState.mu.Unlock()
	gvfsMountTracker.mu.Lock()
	gvfsMountTracker.inFlight = make(map[string]bool)
	gvfsMountTracker.completed = make(map[string]time.Time)
	gvfsMountTracker.mu.Unlock()
}

func useGVFSVolumeHooks(t *testing.T, list func(context.Context) ([]gvfsPhoneVolume, error), mount func(context.Context, string) error) {
	t.Helper()
	originalList, originalMount := gvfsListPhoneVolumes, gvfsMountPhoneVolume
	resetGVFSVolumesForTest(t)
	if list != nil {
		gvfsListPhoneVolumes = list
	}
	if mount != nil {
		gvfsMountPhoneVolume = mount
	}
	t.Cleanup(func() {
		resetGVFSVolumesForTest(t)
		gvfsListPhoneVolumes = originalList
		gvfsMountPhoneVolume = originalMount
		// Keep later tests that call loadGVFSDevices on fixture mounts from
		// waiting on a fresh volume listing.
		gvfsVolumeState.mu.Lock()
		gvfsVolumeState.known = true
		gvfsVolumeState.ok = true
		gvfsVolumeState.mu.Unlock()
	})
}

func TestValidGVFSPhoneVolumeURI(t *testing.T) {
	valid := []string{
		"mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/",
		"mtp://Phone/",
		"mtp://Phone2/storage/DCIM",
		"gphoto2://[usb:001,004]/",
		"afc://iPhone/",
		"mtp://host/$(id)",
	}
	for _, uri := range valid {
		if !validGVFSPhoneVolumeURI(uri) {
			t.Errorf("rejected %q", uri)
		}
	}
	invalid := []string{
		"", "mtp://", "mtp:", "mtp:/Phone", "mtp:///Phone",
		"mtp://./", "mtp://../", "mtp://../secret",
		"smb://server/share/", "sftp://host/", "file:///etc/",
		"trash:///", "http://host/", "mtp://host\n/", "mtp://host name/",
		"mtp://hôst/", "mtp://" + strings.Repeat("a", gvfsVolumeMaxURIBytes),
	}
	for _, uri := range invalid {
		if validGVFSPhoneVolumeURI(uri) {
			t.Errorf("accepted %q", uri)
		}
	}
}

func TestParseGVFSPhoneVolumes(t *testing.T) {
	output := strings.Join([]string{
		"Drive(0): SAMSUNG MZVLB256HBHQ-000L2",
		"  Type: GProxyDrive (GProxyVolumeMonitorUDisks2)",
		"Volume(0): RMX3636",
		"  Type: GProxyVolume (GProxyVolumeMonitorMTP)",
		"  ids:",
		"   unix-device: '/dev/bus/usb/001/016'",
		"  activation_root=mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/",
		"  can_mount=1",
		"  Mount(0): RMX3636 -> mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/",
		"    Type: GProxyShadowMount (GProxyVolumeMonitorMTP)",
		"Mount(1): mtp -> mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/",
		"  Type: GDaemonMount",
		"Volume(1): Camera",
		"  activation_root=gphoto2://[usb:001,004]/",
		"  can_mount=1",
		"Volume(2): Locked",
		"  activation_root=mtp://locked/",
		"  can_mount=0",
		"Volume(3): Network",
		"  activation_root=smb://server/share/",
		"  can_mount=1",
		"Volume(4): Duplicate",
		"  activation_root=mtp://locked/",
		"  can_mount=0",
		"Volume(5): Unrelated",
		"  Type: GProxyVolume (GProxyVolumeMonitorUDisks2)",
	}, "\n")
	volumes := parseGVFSPhoneVolumes(output)
	if len(volumes) != 3 {
		t.Fatalf("volumes = %+v", volumes)
	}
	if volumes[0].URI != "mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/" ||
		!volumes[0].Mounted || !volumes[0].CanMount {
		t.Fatalf("mounted phone = %+v", volumes[0])
	}
	if volumes[1].URI != "gphoto2://[usb:001,004]/" || volumes[1].Mounted || !volumes[1].CanMount {
		t.Fatalf("camera = %+v", volumes[1])
	}
	if volumes[2].URI != "mtp://locked/" || volumes[2].Mounted || volumes[2].CanMount {
		t.Fatalf("locked phone = %+v", volumes[2])
	}

	// A duplicate URI is merged, keeping a later mount or mountability flag.
	merged := parseGVFSPhoneVolumes(strings.Join([]string{
		"Volume(0): Phone",
		"  activation_root=mtp://Phone/",
		"  can_mount=0",
		"Volume(1): Phone Again",
		"  activation_root=mtp://Phone/",
		"  can_mount=1",
		"  Mount(0): Phone -> mtp://Phone/",
	}, "\n"))
	if len(merged) != 1 || !merged[0].Mounted || !merged[0].CanMount {
		t.Fatalf("merged = %+v", merged)
	}

	// Output cannot grow the tracked volume list without bound.
	var capped strings.Builder
	for i := 0; i < gvfsVolumeMaxTrackedItems+20; i++ {
		fmt.Fprintf(&capped, "Volume(%d): Phone\n  activation_root=mtp://phone%d/\n  can_mount=1\n", i, i)
	}
	if got := len(parseGVFSPhoneVolumes(capped.String())); got != gvfsVolumeMaxTrackedItems {
		t.Fatalf("parsed %d volumes, want cap %d", got, gvfsVolumeMaxTrackedItems)
	}
}

func TestGVFSGioEnvironment(t *testing.T) {
	fallback := t.TempDir()
	env := gvfsGioEnvironment([]string{
		"HOME=/home/user", "GIO_EXTRA_MODULES=/session/modules", "LC_ALL=de_DE.UTF-8", "LANG=de_DE.UTF-8",
	}, fallback)
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "GIO_EXTRA_MODULES=/session/modules") ||
		!strings.Contains(joined, "LC_ALL=C\n") || !strings.Contains(joined, "LANG=C\n") {
		t.Fatalf("session env = %q", env)
	}
	if strings.Contains(joined, fallback) {
		t.Fatalf("fallback replaced session modules: %q", env)
	}

	fallbackEnv := gvfsGioEnvironment([]string{"HOME=/home/user", "GIO_EXTRA_MODULES="}, fallback)
	if !containsEnv(fallbackEnv, "GIO_EXTRA_MODULES="+fallback) {
		t.Fatalf("empty session modules did not add fallback: %q", fallbackEnv)
	}
	if countEnvKey(fallbackEnv, "GIO_EXTRA_MODULES") != 1 {
		t.Fatalf("duplicate GIO_EXTRA_MODULES in %q", fallbackEnv)
	}

	unsafe := t.TempDir()
	if err := os.Chmod(unsafe, 0o777); err != nil {
		t.Fatal(err)
	}
	if containsEnvPrefix(gvfsGioEnvironment([]string{}, unsafe), "GIO_EXTRA_MODULES=") {
		t.Fatalf("loaded modules from group-writable directory")
	}
}

func containsEnv(env []string, want string) bool {
	for _, entry := range env {
		if entry == want {
			return true
		}
	}
	return false
}

func containsEnvPrefix(env []string, prefix string) bool {
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return true
		}
	}
	return false
}

func countEnvKey(env []string, key string) int {
	count := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			count++
		}
	}
	return count
}

func TestGVFSGioRunsPinnedHelperWithFixedArgv(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log.txt")
	fake := filepath.Join(dir, "gio")
	script := fmt.Sprintf(`#!/bin/sh
log='%s'
{
  printf 'argc=%%s\n' "$#"
  for arg in "$@"; do printf 'arg=[%%s]\n' "$arg"; done
  printf 'LC_ALL=%%s\n' "$LC_ALL"
} >> "$log"
if [ "$1" = "mount" ] && [ "$2" = "-li" ]; then
  printf 'Volume(0): TestPhone\n  activation_root=mtp://TestPhone/\n  can_mount=1\n'
  exit 0
fi
if [ "$1" = "mount" ] && [ "$2" = "--" ]; then
  exit 0
fi
exit 3
`, logPath)
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	original := gioBin
	gioBin = fake
	t.Cleanup(func() { gioBin = original })
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("GIO_EXTRA_MODULES", "/session/modules")

	volumes, err := realListGVFSPhoneVolumes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(volumes) != 1 || volumes[0].URI != "mtp://TestPhone/" || volumes[0].Mounted {
		t.Fatalf("volumes = %+v", volumes)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(data)
	if !strings.Contains(log, "argc=2\narg=[mount]\narg=[-li]\nLC_ALL=C\n") {
		t.Fatalf("list invocation = %q", log)
	}

	uri := "mtp://host/$(id)"
	if err := realMountGVFSPhoneVolume(context.Background(), uri); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log = string(data)
	if !strings.Contains(log, "argc=3\narg=[mount]\narg=[--]\narg=["+uri+"]\n") {
		t.Fatalf("mount invocation = %q", log)
	}
	if err := realMountGVFSPhoneVolume(context.Background(), "smb://server/share/"); err == nil {
		t.Fatal("mount accepted a non-phone scheme")
	}

	if err := os.Chmod(fake, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := realListGVFSPhoneVolumes(context.Background()); err == nil {
		t.Fatal("ran a group or other writable helper")
	}
}

func TestGVFSOutputBufferLimit(t *testing.T) {
	buffer := gvfsOutputBuffer{remaining: 8}
	if _, err := buffer.Write([]byte("12345678")); err != nil || buffer.exceeded {
		t.Fatalf("write within limit = %v exceeded=%v", err, buffer.exceeded)
	}
	if _, err := buffer.Write([]byte("more")); !errors.Is(err, gvfsOutputTooLarge) || !buffer.exceeded {
		t.Fatalf("oversized write = %v exceeded=%v", err, buffer.exceeded)
	}
}

func TestGVFSDiscoverySchedulesAndThrottlesMount(t *testing.T) {
	mounted := make(chan string, 4)
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			return []gvfsPhoneVolume{{URI: "mtp://Phone/", CanMount: true}}, nil
		},
		func(_ context.Context, uri string) error {
			mounted <- uri
			return nil
		},
	)
	ctx := context.Background()
	discoverGVFSPhoneVolumes(ctx)
	select {
	case uri := <-mounted:
		if uri != "mtp://Phone/" {
			t.Fatalf("mounted %q", uri)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("unmounted phone was not scheduled")
	}
	waitForGVFSIdle(t)
	known, ok, _, unmounted := gvfsVolumeSummary()
	if !known || !ok || unmounted != 1 {
		t.Fatalf("summary known=%v ok=%v unmounted=%d", known, ok, unmounted)
	}

	// The completed attempt waits out the retry delay instead of respawning.
	discoverGVFSPhoneVolumes(ctx)
	select {
	case uri := <-mounted:
		t.Fatalf("retried immediately: %q", uri)
	case <-time.After(60 * time.Millisecond):
	}

	// A successful scan that no longer sees the volume clears the record so
	// reconnecting the same phone mounts at once.
	gvfsListPhoneVolumes = func(context.Context) ([]gvfsPhoneVolume, error) {
		return nil, nil
	}
	discoverGVFSPhoneVolumes(ctx)
	waitForGVFSIdle(t)
	gvfsListPhoneVolumes = func(context.Context) ([]gvfsPhoneVolume, error) {
		return []gvfsPhoneVolume{{URI: "mtp://Phone/", CanMount: true}}, nil
	}
	discoverGVFSPhoneVolumes(ctx)
	select {
	case uri := <-mounted:
		if uri != "mtp://Phone/" {
			t.Fatalf("remounted %q", uri)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reconnected phone was not scheduled")
	}
	waitForGVFSIdle(t)
}

func TestGVFSMountOnAddedBypassesRetryWindow(t *testing.T) {
	mounts := make(chan string, 2)
	useGVFSVolumeHooks(t, nil, func(_ context.Context, uri string) error {
		mounts <- uri
		return nil
	})
	scheduleGVFSMount("mtp://Phone/")
	select {
	case uri := <-mounts:
		if uri != "mtp://Phone/" {
			t.Fatalf("mounted %q", uri)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("initial mount did not run")
	}
	waitForGVFSIdle(t)

	// A normal schedule stays inside the retry window, while a fresh Volume
	// added event mounts the reconnected phone at once.
	scheduleGVFSMount("mtp://Phone/")
	select {
	case uri := <-mounts:
		t.Fatalf("retried inside the delay: %q", uri)
	case <-time.After(60 * time.Millisecond):
	}
	scheduleGVFSMountOnAdded("mtp://Phone/")
	select {
	case uri := <-mounts:
		if uri != "mtp://Phone/" {
			t.Fatalf("remounted %q", uri)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("newly added volume did not mount immediately")
	}
	waitForGVFSIdle(t)
}

func TestGVFSDiscoveryIgnoresUnmountableAndInvalidVolumes(t *testing.T) {
	mounts := make(chan string, 2)
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			return []gvfsPhoneVolume{
				{URI: "smb://server/share/", CanMount: true},
				{URI: "mtp://locked/", CanMount: false},
				{URI: "afc://iPhone/", Mounted: true, CanMount: true},
			}, nil
		},
		func(_ context.Context, uri string) error {
			mounts <- uri
			return nil
		},
	)
	discoverGVFSPhoneVolumes(context.Background())
	select {
	case uri := <-mounts:
		t.Fatalf("scheduled mount %q", uri)
	case <-time.After(60 * time.Millisecond):
	}
	known, ok, mounted, unmounted := gvfsVolumeSummary()
	if !known || !ok || mounted != 1 || unmounted != 0 {
		t.Fatalf("summary known=%v ok=%v mounted=%d unmounted=%d", known, ok, mounted, unmounted)
	}
}

func TestGVFSDiscoveryFailureIsIncompleteAndRecovers(t *testing.T) {
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			return nil, errors.New("session bus unavailable")
		},
		nil,
	)
	ctx := context.Background()
	discoverGVFSPhoneVolumes(ctx)
	known, ok, _, _ := gvfsVolumeSummary()
	if !known || ok {
		t.Fatalf("failure summary known=%v ok=%v", known, ok)
	}
	if gvfsPhoneScanComplete(true, known, ok, 0) {
		t.Fatal("failed volume discovery reported a complete scan")
	}

	gvfsListPhoneVolumes = func(context.Context) ([]gvfsPhoneVolume, error) {
		return nil, nil
	}
	discoverGVFSPhoneVolumes(ctx)
	known, ok, _, unmounted := gvfsVolumeSummary()
	if !known || !ok || unmounted != 0 || !gvfsPhoneScanComplete(true, known, ok, unmounted) {
		t.Fatalf("recovered summary known=%v ok=%v unmounted=%d", known, ok, unmounted)
	}
}

func TestGVFSScanCompletenessRequiresCleanTransitions(t *testing.T) {
	cases := []struct {
		name      string
		dirOK     bool
		known     bool
		listOK    bool
		unmounted int
		want      bool
	}{
		{"complete", true, true, true, 0, true},
		{"directory incomplete", false, true, true, 0, false},
		{"volume list pending", true, false, true, 0, false},
		{"volume list failed", true, true, false, 0, false},
		{"unmounted phone pending", true, true, true, 1, false},
	}
	for _, tc := range cases {
		if got := gvfsPhoneScanComplete(tc.dirOK, tc.known, tc.listOK, tc.unmounted); got != tc.want {
			t.Errorf("%s: complete = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestLoadGVFSDevicesDiscoversAndMountsUnmountedPhone(t *testing.T) {
	base := useGVFSFixture(t)
	ctx := context.Background()
	var mu sync.Mutex
	mounted := false
	mountCalls := 0
	listCalls := make(chan struct{}, 4)
	mountStarted := make(chan struct{}, 4)
	releaseMount := make(chan struct{})
	mountDone := make(chan struct{})
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			mu.Lock()
			isMounted := mounted
			mu.Unlock()
			select {
			case listCalls <- struct{}{}:
			default:
			}
			return []gvfsPhoneVolume{{URI: "mtp://Phone/", Mounted: isMounted, CanMount: true}}, nil
		},
		func(context.Context, string) error {
			mu.Lock()
			mountCalls++
			mu.Unlock()
			mountStarted <- struct{}{}
			<-releaseMount
			makeTestDirs(t, filepath.Join(base, "mtp:host=Phone", "Internal shared storage"))
			mu.Lock()
			mounted = true
			mu.Unlock()
			close(mountDone)
			return nil
		},
	)

	// The first device reply is fast and never waits for the phone handshake.
	devices, complete := loadGVFSDevices(ctx)
	if len(devices) != 0 || complete {
		t.Fatalf("initial scan devices=%+v complete=%v", devices, complete)
	}
	select {
	case <-mountStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("unmounted phone was not discovered")
	}

	// While the mount is still running the scan is incomplete, so an empty
	// device list is never treated as a disconnect.
	devices, complete = loadGVFSDevices(ctx)
	if len(devices) != 0 || complete {
		t.Fatalf("pending mount scan devices=%+v complete=%v", devices, complete)
	}

	close(releaseMount)
	select {
	case <-mountDone:
	case <-time.After(2 * time.Second):
		t.Fatal("mount hook did not finish")
	}

	// Allow the next discovery to observe the mounted volume, then the same
	// fixture appears as mounted phone storage with a complete scan.
	gvfsVolumeState.mu.Lock()
	gvfsVolumeState.lastAttempt = time.Time{}
	gvfsVolumeState.mu.Unlock()
	devices, complete = loadGVFSDevices(ctx)
	if len(devices) != 1 || complete {
		t.Fatalf("pre-discovery scan devices=%+v complete=%v", devices, complete)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		_, _, _, unmounted := gvfsVolumeSummary()
		if unmounted == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("volume discovery did not observe the mounted phone")
		}
		time.Sleep(5 * time.Millisecond)
	}
	devices, complete = loadGVFSDevices(ctx)
	if !complete || len(devices) != 1 ||
		devices[0].Device != "gvfs:mtp:host=Phone/Internal shared storage" {
		t.Fatalf("mounted scan devices=%+v complete=%v", devices, complete)
	}
	mu.Lock()
	calls := mountCalls
	mu.Unlock()
	if calls != 1 {
		t.Fatalf("mount calls = %d, want 1", calls)
	}
}

func TestLoadGVFSDevicesSlowVolumeListDoesNotBlock(t *testing.T) {
	useGVFSFixture(t)
	started := make(chan struct{})
	release := make(chan struct{})
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			close(started)
			<-release
			return nil, errors.New("stopped")
		},
		nil,
	)
	start := time.Now()
	devices, complete := loadGVFSDevices(context.Background())
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("devices reply waited %v for the volume list", elapsed)
	}
	if len(devices) != 0 || complete {
		t.Fatalf("devices=%+v complete=%v", devices, complete)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("background volume discovery did not start")
	}
	close(release)
}

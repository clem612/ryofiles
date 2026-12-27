// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestGVFSMonitorEventLine(t *testing.T) {
	events := []string{
		"Mount added:        'RMX3636'",
		"Mount removed:      'RMX3636'",
		"Mount changed:      'mtp'\r",
		"Volume added:       'Phone'",
		"Volume removed:     'Phone'",
		"Volume changed:     'Phone'",
		"Drive added:        'Phone'",
		"Drive removed:      'Phone'",
		"Drive changed:      'Phone'",
	}
	for _, line := range events {
		if !gvfsMonitorEventLine(line) {
			t.Errorf("ignored event %q", line)
		}
	}
	for _, line := range []string{
		"", "Monitoring events. Press Ctrl+C to quit.",
		"Mount added", "Volume is not a phone", "random",
		strings.Repeat("a", gvfsMonitorLineMax+1),
	} {
		if gvfsMonitorEventLine(line) {
			t.Errorf("accepted non-event %q", line)
		}
	}
}

func TestGVFSMonitorActivationRoot(t *testing.T) {
	if uri, ok := gvfsMonitorActivationRoot("    activation_root=mtp://Phone%202/"); !ok || uri != "mtp://Phone%202/" {
		t.Fatalf("activation root = %q, %v", uri, ok)
	}
	for _, line := range []string{
		"activation_root=smb://server/share/",
		"activation_root=mtp://../",
		"activation_root=file:///etc/",
		"activation_root=",
		"Type: GProxyVolume",
		strings.Repeat("a", gvfsMonitorLineMax+1),
	} {
		if uri, ok := gvfsMonitorActivationRoot(line); ok {
			t.Errorf("accepted %q as %q", line, uri)
		}
	}
}

func TestScanGVFSMonitorMountsOnlyAddedOrChangedPhoneVolumes(t *testing.T) {
	input := strings.Join([]string{
		"Monitoring events. Press Ctrl+C to quit.",
		"Volume added:       'Phone 2'",
		"  Volume(0): Phone 2",
		"    activation_root=mtp://Phone%202/",
		"    can_mount=1",
		"",
		"Volume added:       'Disabled'",
		"  Volume(0): Disabled",
		"    activation_root=gphoto2://Camera/",
		"    can_mount=0",
		"",
		"Volume added:       'Network'",
		"  Volume(0): Network",
		"    activation_root=smb://server/share/",
		"    can_mount=1",
		"",
		"Volume removed:     'Phone 2'",
		"  Volume(0): Phone 2",
		"    activation_root=mtp://Phone%202/",
		"    can_mount=1",
		"",
		"Mount added:        'RMX3636'",
		"  Mount(0): RMX3636 -> mtp://Phone%202/",
		"",
		"Volume changed:     'Phone 2'",
		"  Volume(0): Phone 2",
		"    activation_root=mtp://Phone%202/",
		"",
	}, "\n")
	type mountCall struct {
		uri   string
		added bool
	}
	changes := 0
	var mounts []mountCall
	err := scanGVFSMonitor(strings.NewReader(input),
		func() { changes++ },
		func(uri string, added bool) { mounts = append(mounts, mountCall{uri, added}) },
	)
	if err {
		t.Fatal("scan reported a stream error")
	}
	if changes != 6 {
		t.Fatalf("change events = %d, want 6", changes)
	}
	if len(mounts) != 2 {
		t.Fatalf("mount callbacks = %#v, want 2", mounts)
	}
	if mounts[0] != (mountCall{"mtp://Phone%202/", true}) ||
		mounts[1] != (mountCall{"mtp://Phone%202/", false}) {
		t.Fatalf("mount callbacks = %#v", mounts)
	}
}

func TestRealGVFSMonitorEmitsEventsAndStops(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log.txt")
	fake := filepath.Join(dir, "gio")
	script := "#!/bin/sh\n" +
		"{\n" +
		"  printf 'args=%s\\n' \"$*\"\n" +
		"  printf 'LC_ALL=%s\\n' \"$LC_ALL\"\n" +
		"} >> '" + logPath + "'\n" +
		"printf 'Monitoring events. Press Ctrl+C to quit.\\n'\n" +
		"printf 'Noise line\\n'\n" +
		"printf 'Mount added:        '\\''Phone'\\''\\n'\n" +
		"printf 'Volume changed:     '\\''Phone'\\''\\n'\n" +
		"printf '  activation_root=mtp://Phone/\\n'\n" +
		"printf '  can_mount=1\\n'\n" +
		"printf '\\n'\n" +
		"exec sleep 30\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	original := gioBin
	gioBin = fake
	t.Cleanup(func() { gioBin = original })

	events := make(chan struct{}, 4)
	mounts := make(chan string, 2)
	stop := realStartGVFSVolumeMonitor(context.Background(), func() {
		events <- struct{}{}
	}, func(uri string, added bool) {
		if added {
			uri += " added"
		}
		mounts <- uri
	})
	if mount := <-mounts; mount != "mtp://Phone/" {
		stop()
		t.Fatalf("mount callback = %q", mount)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-events:
		case <-time.After(2 * time.Second):
			stop()
			t.Fatalf("monitor event %d was not emitted", i+1)
		}
	}
	select {
	case <-events:
		stop()
		t.Fatal("monitor emitted an event for a non-event line")
	case <-time.After(80 * time.Millisecond):
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		stop()
		t.Fatal(err)
	}
	if log := string(data); !strings.Contains(log, "args=mount -o -i\n") || !strings.Contains(log, "LC_ALL=C\n") {
		stop()
		t.Fatalf("monitor invocation = %q", log)
	}
	start := time.Now()
	stop()
	stop()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("monitor stop took %v", elapsed)
	}
}

func TestGVFSVolumeMonitorDiesWithBackend(t *testing.T) {
	if os.Getenv("RYOFILES_MONITOR_PARENT") == "1" {
		gioBin = os.Getenv("RYOFILES_MONITOR_GIO")
		realStartGVFSVolumeMonitor(context.Background(), nil, nil)
		for {
			time.Sleep(time.Hour)
		}
	}
	dir := t.TempDir()
	pidPath := filepath.Join(dir, "pid")
	fake := filepath.Join(dir, "gio")
	script := "#!/bin/sh\nprintf '%s\\n' \"$$\" > '" + pidPath + "'\nexec sleep 30\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	parent := exec.Command(os.Args[0], "-test.run=^TestGVFSVolumeMonitorDiesWithBackend$")
	parent.Env = append(os.Environ(),
		"RYOFILES_MONITOR_PARENT=1",
		"RYOFILES_MONITOR_GIO="+fake,
	)
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(pidPath)
		if err == nil {
			pid, err = strconv.Atoi(strings.TrimSpace(string(data)))
			if err != nil || pid <= 0 {
				_ = parent.Process.Kill()
				t.Fatalf("monitor pid file = %q", data)
			}
			break
		}
		if time.Now().After(deadline) {
			_ = parent.Process.Kill()
			t.Fatal("monitor child did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := parent.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()
	deadline = time.Now().Add(2 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if err == syscall.ESRCH {
			break
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("monitor child %d survived backend death", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestGVFSVolumeMonitorOversizedLineStops(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "gio")
	script := "#!/bin/sh\n" +
		"printf 'Monitoring events. Press Ctrl+C to quit.\\n'\n" +
		"head -c 5000 /dev/zero | tr '\\0' a\n" +
		"printf '\\nMount added:        '\\''Phone'\\''\\n'\n" +
		"exec sleep 30\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	original := gioBin
	gioBin = fake
	t.Cleanup(func() { gioBin = original })

	events := make(chan struct{}, 1)
	stop := realStartGVFSVolumeMonitor(context.Background(), func() {
		events <- struct{}{}
	}, nil)
	defer stop()
	select {
	case <-events:
		t.Fatal("emitted an event after an oversized monitor line")
	case <-time.After(150 * time.Millisecond):
	}
	start := time.Now()
	stop()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("monitor stop after oversized line took %v", elapsed)
	}
}

func TestGVFSTriggerNowQueuesFollowUpDiscovery(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{}, 2)
	calls := 0
	useGVFSVolumeHooks(t,
		func(context.Context) ([]gvfsPhoneVolume, error) {
			calls++
			started <- struct{}{}
			<-release
			return nil, nil
		},
		nil,
	)
	firstDone := make(chan struct{})
	secondDone := make(chan struct{})
	triggerGVFSPhoneDiscoveryNow(func() { close(firstDone) })
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first discovery did not start")
	}
	triggerGVFSPhoneDiscoveryNow(func() { close(secondDone) })
	release <- struct{}{}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("queued discovery did not start")
	}
	select {
	case <-firstDone:
		t.Fatal("first callback ran before the queued discovery finished")
	case <-time.After(50 * time.Millisecond):
	}
	release <- struct{}{}
	for i, done := range []chan struct{}{firstDone, secondDone} {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("discovery callback %d did not run", i+1)
		}
	}
	if calls != 2 {
		t.Fatalf("discovery calls = %d, want 2", calls)
	}
}

func TestServePushesDevicesChangedFromMonitor(t *testing.T) {
	type monitorHook struct {
		onChange func()
		onMount  func(string, bool)
	}
	original := startGVFSVolumeMonitor
	started := make(chan monitorHook, 1)
	stopped := make(chan struct{}, 1)
	startGVFSVolumeMonitor = func(_ context.Context, onChange func(), onMount func(string, bool)) func() {
		started <- monitorHook{onChange: onChange, onMount: onMount}
		return func() { stopped <- struct{}{} }
	}
	t.Cleanup(func() { startGVFSVolumeMonitor = original })
	mounts := make(chan string, 1)
	useGVFSVolumeHooks(t, nil, func(_ context.Context, uri string) error {
		mounts <- uri
		return nil
	})

	inW, out, done := startServe(t, HandleContext)
	var hook monitorHook
	select {
	case hook = <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not start the volume monitor")
	}
	hook.onChange()
	waitFor(t, func() bool {
		return strings.Contains(out.String(), `"event":"devicesChanged"`)
	}, "serve did not emit devicesChanged")
	if hook.onMount == nil {
		t.Fatal("serve did not wire the monitor mount callback")
	}
	hook.onMount("mtp://Phone/", true)
	select {
	case uri := <-mounts:
		if uri != "mtp://Phone/" {
			t.Fatalf("mounted %q", uri)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("monitor volume event did not schedule a mount")
	}
	if err := inW.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not stop")
	}
	select {
	case <-stopped:
	default:
		t.Fatal("serve did not stop the volume monitor")
	}
}

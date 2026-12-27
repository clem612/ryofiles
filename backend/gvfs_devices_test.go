// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func useGVFSFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	original := gvfsRootOverride
	gvfsRootOverride = root
	t.Cleanup(func() { gvfsRootOverride = original })
	return root
}

func makeTestDirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGVFSDevicesFromDir(t *testing.T) {
	base := useGVFSFixture(t)
	phone := filepath.Join(base, "mtp:host=Phone1")
	internal := filepath.Join(phone, "Internal shared storage")
	card := filepath.Join(phone, "SD card")
	camera := filepath.Join(base, "gphoto2:host=Camera")
	iphone := filepath.Join(base, "afc:host=iPhone")
	apps := filepath.Join(base, "afc:host=iPad,port=3")
	documents := filepath.Join(apps, "Documents")
	otherApp := filepath.Join(apps, "Other App")
	makeTestDirs(t, internal, card, camera, iphone, documents, otherApp,
		filepath.Join(camera, "DCIM", "album"),
		filepath.Join(iphone, "DCIM", "album"),
		filepath.Join(phone, ".hidden"),
		filepath.Join(base, "smb:server", "share"))
	if err := os.WriteFile(filepath.Join(phone, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(phone, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(phone, filepath.Join(base, "mtp:host=Link")); err != nil {
		t.Fatal(err)
	}
	badMount := filepath.Join(base, "mtp:host=Bad\nName", "Storage")
	makeTestDirs(t, badMount)
	badChild := filepath.Join(base, "mtp:host=Child\nBad", "Storage")
	makeTestDirs(t, badChild)

	devices, complete := gvfsDevicesFromDir(base)
	if !complete {
		t.Fatal("complete fixture scan was reported incomplete")
	}
	byID := make(map[string]Device)
	for _, device := range devices {
		byID[device.Device] = device
	}
	if len(devices) != 6 {
		t.Fatalf("got %d devices, want 6: %+v", len(devices), devices)
	}
	cases := []struct {
		id       string
		name     string
		path     string
		fsType   string
		wantSize bool
	}{
		{"gvfs:mtp:host=Phone1/Internal shared storage", "Internal shared storage", internal, "mtp", true},
		{"gvfs:mtp:host=Phone1/SD card", "SD card", card, "mtp", true},
		{"gvfs:gphoto2:host=Camera", "host=Camera", camera, "gphoto2", true},
		{"gvfs:afc:host=iPhone", "host=iPhone", iphone, "afc", true},
		{"gvfs:afc:host=iPad,port=3/Documents", "Documents", documents, "afc", false},
		{"gvfs:afc:host=iPad,port=3/Other App", "Other App", otherApp, "afc", false},
	}
	for _, tc := range cases {
		device, ok := byID[tc.id]
		if !ok {
			t.Errorf("missing %q in %+v", tc.id, devices)
			continue
		}
		if device.Name != tc.name || device.Label != tc.name || device.Path != tc.path || device.Mount != tc.path {
			t.Errorf("device %q = %+v", tc.id, device)
		}
		if device.Kind != "phone" || device.FSType != tc.fsType || !device.Mounted {
			t.Errorf("device %q shape = %+v", tc.id, device)
		}
		if device.Removable || device.Unmountable {
			t.Errorf("GVfs device %q offers block actions: %+v", tc.id, device)
		}
		if tc.wantSize && device.Size != gvfsCapacity(tc.path) {
			t.Errorf("device %q size = %q, want %q", tc.id, device.Size, gvfsCapacity(tc.path))
		}
	}
}

func TestGVFSPhoneHasStorageDirs(t *testing.T) {
	cases := []struct {
		scheme, mount string
		want          bool
	}{
		{"mtp", "mtp:host=Phone", true},
		{"gphoto2", "gphoto2:host=Camera", false},
		{"afc", "afc:host=iPhone", false},
		{"afc", "afc:host=iPhone,port=2", false},
		{"afc", "afc:host=iPhone,port=3", true},
		{"afc", "afc:port=3,host=iPhone", true},
		{"afc", "afc:host=iPhone,port=30", false},
	}
	for _, tc := range cases {
		if got := gvfsPhoneHasStorageDirs(tc.scheme, tc.mount); got != tc.want {
			t.Errorf("gvfsPhoneHasStorageDirs(%q, %q) = %v, want %v", tc.scheme, tc.mount, got, tc.want)
		}
	}
}

func TestGVFSPhoneSchemeAndNames(t *testing.T) {
	for _, name := range []string{"mtp:host=Phone", "gphoto2:host=Camera", "afc:host=iPhone"} {
		if _, ok := gvfsPhoneScheme(name); !ok {
			t.Errorf("rejected phone mount %q", name)
		}
	}
	for _, name := range []string{
		"", "mtp", "mtp:", "mtp:.", "smb:server", "sftp:host=server", "trash:",
		"mtp:host/name", "mtp:..", "mtp:host\nname", "mtp:host\x00name",
		"unknown:value",
	} {
		if _, ok := gvfsPhoneScheme(name); ok {
			t.Errorf("accepted mount %q", name)
		}
	}
}

func TestGVFSRootValidation(t *testing.T) {
	base := useGVFSFixture(t)
	if !validGVFSRoot(base) {
		t.Fatal("fixture root rejected")
	}
	if validGVFSRoot("") || validGVFSRoot("relative/gvfs") || validGVFSRoot(filepath.Join(base, "missing")) {
		t.Fatal("invalid root accepted")
	}
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if validGVFSRoot(file) {
		t.Fatal("file accepted as GVfs root")
	}
	link := filepath.Join(t.TempDir(), "gvfs-link")
	if err := os.Symlink(base, link); err != nil {
		t.Fatal(err)
	}
	if validGVFSRoot(link) {
		t.Fatal("symlink accepted as GVfs root")
	}
	if err := os.Chmod(base, 0o777); err != nil {
		t.Fatal(err)
	}
	if validGVFSRoot(base) {
		t.Fatal("group or other writable root accepted")
	}
	if err := os.Chmod(base, 0o700); err != nil {
		t.Fatal(err)
	}

	original64 := gvfsRootOverride
	gvfsRootOverride = ""
	t.Cleanup(func() { gvfsRootOverride = original64 })
	nonFuse := t.TempDir()
	if err := os.Chmod(nonFuse, 0o700); err != nil {
		t.Fatal(err)
	}
	if validGVFSRoot(nonFuse) {
		t.Fatal("non-FUSE directory accepted as production GVfs root")
	}
}

func TestGVFSRootDirectory(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	original := gvfsRootOverride
	gvfsRootOverride = ""
	t.Cleanup(func() { gvfsRootOverride = original })
	if got := gvfsRootDir(); got != filepath.Join(runtimeDir, "gvfs") {
		t.Fatalf("gvfsRootDir() = %q", got)
	}
	t.Setenv("XDG_RUNTIME_DIR", "relative")
	if got, want := gvfsRootDir(), filepath.Join("/run/user", strconv.Itoa(os.Getuid()), "gvfs"); got != want {
		t.Fatalf("relative XDG_RUNTIME_DIR gave %q, want %q", got, want)
	}
	gvfsRootOverride = filepath.Join(runtimeDir, "fixture")
	if got := gvfsRootDir(); got != filepath.Join(runtimeDir, "fixture") {
		t.Fatalf("override root = %q", got)
	}
}

func TestHumanDeviceSize(t *testing.T) {
	cases := []struct {
		bytes uint64
		want  string
	}{
		{0, ""},
		{512, "512B"},
		{1024, "1K"},
		{1536, "1.5K"},
		{1024 * 1024, "1M"},
		{1024 * 1024 * 1024, "1G"},
		{5 * 1024 * 1024 * 1024 / 2, "2.5G"},
	}
	for _, tc := range cases {
		if got := humanDeviceSize(tc.bytes); got != tc.want {
			t.Errorf("humanDeviceSize(%d) = %q, want %q", tc.bytes, got, tc.want)
		}
	}
}

func TestLoadGVFSDevices(t *testing.T) {
	base := useGVFSFixture(t)
	makeTestDirs(t, filepath.Join(base, "mtp:host=Phone", "Internal shared storage"))
	devices, complete := loadGVFSDevices(context.Background())
	if !complete || len(devices) != 1 || devices[0].Device != "gvfs:mtp:host=Phone/Internal shared storage" {
		t.Fatalf("devices = %+v, complete = %v", devices, complete)
	}
	if err := os.Chmod(base, 0o777); err != nil {
		t.Fatal(err)
	}
	if got, complete := loadGVFSDevices(context.Background()); complete || len(got) != 0 {
		t.Fatalf("unsafe root returned devices %+v with complete %v", got, complete)
	}
	if err := os.Chmod(base, 0o750); err != nil {
		t.Fatal(err)
	}
	if got, complete := loadGVFSDevices(context.Background()); complete || len(got) != 0 {
		t.Fatalf("group-readable root returned devices %+v with complete %v", got, complete)
	}
	if err := os.Chmod(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(base); err != nil {
		t.Fatal(err)
	}
	if got, complete := loadGVFSDevices(context.Background()); !complete || len(got) != 0 {
		t.Fatalf("missing root returned devices %+v with complete %v", got, complete)
	}
	if err := os.Mkdir(base, 0o700); err != nil {
		t.Fatal(err)
	}
	gvfsScanMu.Lock()
	got, complete := loadGVFSDevices(context.Background())
	gvfsScanMu.Unlock()
	if complete || len(got) != 0 {
		t.Fatalf("busy scan returned devices %+v with complete %v", got, complete)
	}
}

func TestGVFSIncompletePhoneMountScan(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read a 000 directory")
	}
	base := useGVFSFixture(t)
	blockedMount := filepath.Join(base, "mtp:host=Phone")
	makeTestDirs(t, filepath.Join(blockedMount, "Internal shared storage"),
		filepath.Join(base, "mtp:host=Other", "Storage"))
	if err := os.Chmod(blockedMount, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(blockedMount, 0o700) })

	devices, complete := gvfsDevicesFromDir(base)
	if complete {
		t.Fatalf("unreadable mount reported a complete scan: %+v", devices)
	}
	if len(devices) != 1 || devices[0].Device != "gvfs:mtp:host=Other/Storage" {
		t.Fatalf("devices = %+v", devices)
	}
}

func TestListDevicesIncludesGVFSPhoneStorage(t *testing.T) {
	useFakeLSBLKJSON(t, sampleLSBLK)
	base := useGVFSFixture(t)
	storage := filepath.Join(base, "mtp:host=Phone", "Internal shared storage")
	makeTestDirs(t, storage)

	result, apiErr := listDevices(context.Background())
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Devices) != 4 {
		t.Fatalf("devices = %+v", result.Devices)
	}
	phone := result.Devices[3]
	if phone.Device != "gvfs:mtp:host=Phone/Internal shared storage" ||
		phone.Path != storage || phone.Kind != "phone" || phone.FSType != "mtp" || !phone.Mounted {
		t.Fatalf("phone device = %+v", phone)
	}

	line, err := HandleLine(`{"id":9,"cmd":"devices"}`)
	if err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatal(err)
	}
	var decoded DevicesResult
	if err := json.Unmarshal(resp.Result, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Devices) != 4 || decoded.Devices[3].Device != phone.Device || !decoded.PhoneScanComplete {
		t.Fatalf("decoded devices = %+v complete = %v", decoded.Devices, decoded.PhoneScanComplete)
	}
}

func TestDeviceActionsRejectGVFSTargets(t *testing.T) {
	base := useGVFSFixture(t)
	makeTestDirs(t, filepath.Join(base, "mtp:host=Phone", "Internal shared storage"))
	logPath := useFakeDeviceTools(t, "#!/bin/sh\necho '{\"blockdevices\":[]}'\n", recordingUdisks)
	targets := []string{
		"gvfs:mtp:host=Phone/Internal shared storage",
		"gvfs:../etc",
	}
	for _, target := range targets {
		if _, apiErr := mountDevice(context.Background(), target); apiErr == nil ||
			apiErr.Code != errBadPath || apiErr.Message != msgBadPath {
			t.Errorf("mountDevice(%q) = %+v, want %s", target, apiErr, errBadPath)
		}
		if _, apiErr := unmountDevice(context.Background(), target); apiErr == nil ||
			apiErr.Code != errBadPath || apiErr.Message != msgBadPath {
			t.Errorf("unmountDevice(%q) = %+v, want %s", target, apiErr, errBadPath)
		}
		if _, apiErr := ejectDevice(context.Background(), target); apiErr == nil ||
			apiErr.Code != errBadPath || apiErr.Message != msgBadPath {
			t.Errorf("ejectDevice(%q) = %+v, want %s", target, apiErr, errBadPath)
		}
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran for GVfs target: %q", got)
	}
}

func TestGVFSMountLabelUsesVolumeDisplayName(t *testing.T) {
	output := strings.Join([]string{
		"Mount(0): RMX3636 -> gphoto2://[usb:001,022]/",
		"  Type: GDaemonMount",
		"  Mount(1): Nested -> mtp://ignored/",
		"Mount(2): Pixel 9 -> mtp://Pixel%209/",
		"Mount(3): Share -> smb://server/share/",
	}, "\n")
	labels := parseGVFSMountLabels(output)
	if len(labels) != 2 {
		t.Fatalf("labels = %+v", labels)
	}
	t.Cleanup(func() { rememberGVFSMountLabels(map[string]string{}) })
	rememberGVFSMountLabels(labels)
	if got := gvfsMountLabel("gphoto2:host=%5Busb%3A001%2C022%5D"); got != "RMX3636" {
		t.Fatalf("gphoto2 label = %q", got)
	}
	if got := gvfsMountLabel("mtp:host=Pixel%209"); got != "Pixel 9" {
		t.Fatalf("mtp label = %q", got)
	}
	rememberGVFSMountLabels(map[string]string{})
	if got := gvfsMountLabel("gphoto2:host=%5Busb%3A001%2C022%5D"); got != "host=[usb:001,022]" {
		t.Fatalf("decoded fallback label = %q", got)
	}
}

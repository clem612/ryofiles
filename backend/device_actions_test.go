// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unmountedUSB = `{"blockdevices":[
  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[
    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":null,"size":"8G"},
    {"name":"sdb2","label":"No FS","type":"part","fstype":null,"mountpoint":null,"size":"1G"}
  ]}
]}`

const mountedUSB = `{"blockdevices":[
  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[
    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":"/media/user/USB","size":"8G"},
    {"name":"sdb2","label":"Other","type":"part","fstype":"ext4","mountpoint":"/media/user/Other","size":"4G"}
  ]}
]}`

const mountedInternal = `{"blockdevices":[
  {"name":"sda","type":"disk","rota":true,"rm":false,"hotplug":false,"children":[
    {"name":"sda1","label":"Storage","type":"part","fstype":"btrfs","mountpoint":"/mnt/storage","size":"931G"}
  ]}
]}`

const systemDisk = `{"blockdevices":[
  {"name":"nvme0n1","type":"disk","rota":false,"rm":false,"hotplug":false,"children":[
    {"name":"nvme0n1p1","type":"part","fstype":"vfat","mountpoint":"/boot","parttype":"c12a7328-f81f-11d2-ba4b-00a0c93ec93b"},
    {"name":"nvme0n1p2","type":"part","fstype":"btrfs","mountpoint":"/","mountpoints":["/","/home"]},
    {"name":"nvme0n1p4","type":"part","fstype":"ntfs","mountpoint":null}
  ]}
]}`

const mountedUSBBoot = `{"blockdevices":[
  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"children":[
    {"name":"sdb1","label":"USB","type":"part","fstype":"exfat","mountpoint":"/run/media/user/USB"},
    {"name":"sdb2","label":"EFI","type":"part","fstype":"vfat","mountpoint":"/run/media/user/EFI","parttype":"0xef"}
  ]}
]}`

// useFakeDeviceTools replaces lsblk and udisksctl with scripts in a temp dir
// and returns the path where udisksctl records each argv line.
func useFakeDeviceTools(t *testing.T, lsblkBody, udisksBody string) string {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "udisks.log")
	marker := filepath.Join(dir, "changed")
	lsblk := filepath.Join(dir, "lsblk")
	udisks := filepath.Join(dir, "udisksctl")
	lsblkBody = strings.ReplaceAll(lsblkBody, "CHANGED", marker)
	udisksBody = strings.ReplaceAll(udisksBody, "LOG", logPath)
	udisksBody = strings.ReplaceAll(udisksBody, "CHANGED", marker)
	if err := os.WriteFile(lsblk, []byte(lsblkBody), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(udisks, []byte(udisksBody), 0o755); err != nil {
		t.Fatal(err)
	}
	originalLSBLK, originalUdisks := lsblkBin, udisksctlBin
	lsblkBin, udisksctlBin = lsblk, udisks
	t.Cleanup(func() {
		lsblkBin, udisksctlBin = originalLSBLK, originalUdisks
	})
	return logPath
}

func switchOnChange(lsblkBefore, lsblkAfter string) string {
	return "#!/bin/sh\nif [ -f 'CHANGED' ]; then\ncat <<'JSON'\n" + lsblkAfter +
		"\nJSON\nelse\ncat <<'JSON'\n" + lsblkBefore + "\nJSON\nfi\n"
}

const recordingUdisks = "#!/bin/sh\necho \"$@\" >> 'LOG'\ntouch 'CHANGED'\nexit 0\n"

func readLog(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(data)
}

func TestMountDeviceSuccess(t *testing.T) {
	logPath := useFakeDeviceTools(t,
		switchOnChange(unmountedUSB, mountedUSB), recordingUdisks)
	result, apiErr := mountDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != "/media/user/USB" {
		t.Fatalf("path = %q", result.Path)
	}
	if len(result.Devices) != 2 || !result.Devices[0].Mounted || result.Devices[0].Path != "/media/user/USB" {
		t.Fatalf("devices = %+v", result.Devices)
	}
	want := "mount --block-device /dev/sdb1 --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestMountDeviceAlreadyMountedSkipsHelper(t *testing.T) {
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+mountedUSB+"\nJSON\n", recordingUdisks)
	result, apiErr := mountDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != "/media/user/USB" {
		t.Fatalf("path = %q", result.Path)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran: %q", got)
	}
}

func TestMountDeviceRejectsBadTargets(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+unmountedUSB+"\nJSON\n", recordingUdisks)
	cases := []struct {
		device string
		code   string
		msg    string
	}{
		{"/dev/../etc", errBadPath, msgBadPath},
		{"/dev/sdz1", errDeviceNotFound, msgDeviceNotFound},
		{"/dev/sdb2", errDeviceNotMountable, msgDeviceNotMountable},
	}
	for _, tc := range cases {
		_, apiErr := mountDevice(context.Background(), tc.device)
		if apiErr == nil || apiErr.Code != tc.code || apiErr.Message != tc.msg {
			t.Errorf("mountDevice(%q) = %+v, want %s %s", tc.device, apiErr, tc.code, tc.msg)
		}
	}
}

func TestUnmountDeviceSuccess(t *testing.T) {
	logPath := useFakeDeviceTools(t,
		switchOnChange(mountedUSB, unmountedUSB), recordingUdisks)
	result, apiErr := unmountDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Devices) != 1 || result.Devices[0].Device != "/dev/sdb1" || result.Devices[0].Mounted {
		t.Fatalf("devices = %+v", result.Devices)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestUnmountDeviceRefusesSystemAndHiddenTargets(t *testing.T) {
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+systemDisk+"\nJSON\n", recordingUdisks)
	if _, apiErr := unmountDevice(context.Background(), "/dev/nvme0n1p2"); apiErr == nil ||
		apiErr.Code != errDeviceSystemMount || apiErr.Message != msgDeviceSystemMount {
		t.Fatalf("system unmount error = %+v", apiErr)
	}
	for _, device := range []string{"/dev/nvme0n1p1", "/dev/nvme0n1p4"} {
		if _, apiErr := unmountDevice(context.Background(), device); apiErr == nil ||
			apiErr.Code != errDeviceSystem || apiErr.Message != msgDeviceSystem {
			t.Errorf("unmountDevice(%q) = %+v, want %s", device, apiErr, errDeviceSystem)
		}
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran for refused unmount: %q", got)
	}
}

func TestUnmountDeviceRejectsBadTargets(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+unmountedUSB+"\nJSON\n", recordingUdisks)
	cases := []struct {
		device string
		code   string
		msg    string
	}{
		{"/dev/../etc", errBadPath, msgBadPath},
		{"/dev/sdz1", errDeviceNotFound, msgDeviceNotFound},
		{"/dev/sdb1", errDeviceNotMounted, msgDeviceNotMounted},
	}
	for _, tc := range cases {
		_, apiErr := unmountDevice(context.Background(), tc.device)
		if apiErr == nil || apiErr.Code != tc.code || apiErr.Message != tc.msg {
			t.Errorf("unmountDevice(%q) = %+v, want %s %s", tc.device, apiErr, tc.code, tc.msg)
		}
	}
}

func TestUnmountDeviceHelperFailure(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+mountedUSB+"\nJSON\n", "#!/bin/sh\nexit 1\n")
	_, apiErr := unmountDevice(context.Background(), "/dev/sdb1")
	if apiErr == nil || apiErr.Code != errDeviceUnmount || apiErr.Message != msgDeviceUnmountFailed {
		t.Fatalf("error = %+v", apiErr)
	}
}

func TestMountDeviceHelperFailure(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+unmountedUSB+"\nJSON\n", "#!/bin/sh\nexit 1\n")
	_, apiErr := mountDevice(context.Background(), "/dev/sdb1")
	if apiErr == nil || apiErr.Code != errDeviceMount || apiErr.Message != msgDeviceMountFailed {
		t.Fatalf("error = %+v", apiErr)
	}
}

func TestEjectDeviceUnmountsAllThenPowersOffDrive(t *testing.T) {
	logPath := useFakeDeviceTools(t,
		switchOnChange(mountedUSB, `{"blockdevices":[]}`), recordingUdisks)
	result, apiErr := ejectDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.Devices) != 0 {
		t.Fatalf("devices after eject = %+v", result.Devices)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n" +
		"unmount --block-device /dev/sdb2 --no-user-interaction\n" +
		"power-off --block-device /dev/sdb --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestEjectDeviceRefusesNonRemovableDrive(t *testing.T) {
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+mountedInternal+"\nJSON\n", recordingUdisks)
	_, apiErr := ejectDevice(context.Background(), "/dev/sda1")
	if apiErr == nil || apiErr.Code != errDeviceNotRemovable || apiErr.Message != msgDeviceNotRemovable {
		t.Fatalf("error = %+v", apiErr)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran on internal drive: %q", got)
	}
}

func TestEjectDeviceStopsWhenUnmountFails(t *testing.T) {
	logPath := useFakeDeviceTools(t,
		"#!/bin/sh\ncat <<'JSON'\n"+mountedUSB+"\nJSON\n",
		"#!/bin/sh\necho \"$@\" >> 'LOG'\nexit 1\n")
	_, apiErr := ejectDevice(context.Background(), "/dev/sdb1")
	if apiErr == nil || apiErr.Code != errDeviceEject || apiErr.Message != msgDeviceEjectFailed {
		t.Fatalf("error = %+v", apiErr)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestMountAndEjectRejectHiddenSystemDevices(t *testing.T) {
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+systemDisk+"\nJSON\n", recordingUdisks)
	for _, device := range []string{"/dev/nvme0n1p1", "/dev/nvme0n1p4"} {
		if _, apiErr := mountDevice(context.Background(), device); apiErr == nil ||
			apiErr.Code != errDeviceSystem || apiErr.Message != msgDeviceSystem {
			t.Errorf("mountDevice(%q) = %+v, want %s", device, apiErr, errDeviceSystem)
		}
		if _, apiErr := ejectDevice(context.Background(), device); apiErr == nil ||
			apiErr.Code != errDeviceSystem || apiErr.Message != msgDeviceSystem {
			t.Errorf("ejectDevice(%q) = %+v, want %s", device, apiErr, errDeviceSystem)
		}
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran for hidden system devices: %q", got)
	}
}

func TestMountedSystemPartitionOpensAtRoot(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+systemDisk+"\nJSON\n", recordingUdisks)
	result, apiErr := mountDevice(context.Background(), "/dev/nvme0n1p2")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != "/" {
		t.Fatalf("path = %q", result.Path)
	}
	if len(result.Devices) != 1 || result.Devices[0].Path != "/" || result.Devices[0].Name != "Files" {
		t.Fatalf("devices = %+v", result.Devices)
	}
	_, apiErr = ejectDevice(context.Background(), "/dev/nvme0n1p2")
	if apiErr == nil || apiErr.Code != errDeviceNotRemovable {
		t.Fatalf("eject error = %+v", apiErr)
	}
}

func TestMountDeviceUsesAllMountpoints(t *testing.T) {
	data := `{"blockdevices":[{"name":"sdb","type":"disk","rm":true,"children":[
		{"name":"sdb1","label":"USB","type":"part","fstype":"exfat","mountpoint":null,"mountpoints":["/run/media/user/USB"]}
	]}]}`
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+data+"\nJSON\n", recordingUdisks)
	result, apiErr := mountDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != "/run/media/user/USB" {
		t.Fatalf("path = %q", result.Path)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran for mounted device: %q", got)
	}
}

func TestEjectDeviceUnmountsHiddenBootPartitionToo(t *testing.T) {
	logPath := useFakeDeviceTools(t,
		switchOnChange(mountedUSBBoot, `{"blockdevices":[]}`), recordingUdisks)
	if _, apiErr := ejectDevice(context.Background(), "/dev/sdb1"); apiErr != nil {
		t.Fatal(apiErr)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n" +
		"unmount --block-device /dev/sdb2 --no-user-interaction\n" +
		"power-off --block-device /dev/sdb --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestEjectDeviceRejectsBadTargets(t *testing.T) {
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+mountedUSB+"\nJSON\n", recordingUdisks)
	for _, device := range []string{"", "sdb1", "/dev/../sda1", "/dev/sdz1"} {
		if _, apiErr := ejectDevice(context.Background(), device); apiErr == nil {
			t.Errorf("ejectDevice(%q) succeeded", device)
		}
	}
}

func TestEjectDeviceReportsAllDriveRemovedMounts(t *testing.T) {
	data := `{"blockdevices":[
	  {"name":"sda","type":"disk","rm":false,"children":[
	    {"name":"sda1","label":"Storage","type":"part","fstype":"ext4","mountpoint":"/mnt/storage","mountpoints":["/mnt/storage"]}
	  ]},
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":null,"mountpoints":[]},
	    {"name":"sdb2","label":"Other","type":"part","fstype":"btrfs","mountpoint":"/media/user/Other","mountpoints":["/media/user/Other","/mnt/other-subvol"]},
	    {"name":"sdb3","label":"EFI","type":"part","fstype":"vfat","mountpoint":"/run/media/user/EFI","mountpoints":["/run/media/user/EFI"],"parttype":"0xef"}
	  ]}
	]}`
	after := `{"blockdevices":[
	  {"name":"sda","type":"disk","rm":false,"children":[
	    {"name":"sda1","label":"Storage","type":"part","fstype":"ext4","mountpoint":"/mnt/storage","mountpoints":["/mnt/storage"]}
	  ]}
	]}`
	useFakeDeviceTools(t, switchOnChange(data, after), recordingUdisks)
	result, apiErr := ejectDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	want := []string{"/media/user/Other", "/mnt/other-subvol", "/run/media/user/EFI"}
	if len(result.RemovedMounts) != len(want) {
		t.Fatalf("removedMounts = %v, want %v", result.RemovedMounts, want)
	}
	for i := range want {
		if result.RemovedMounts[i] != want[i] {
			t.Fatalf("removedMounts[%d] = %q, want %q", i, result.RemovedMounts[i], want[i])
		}
	}
}

func TestUnmountDeviceReportsOnlyUnmountedPartitionMounts(t *testing.T) {
	after := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":null,"size":"8G"},
	    {"name":"sdb2","label":"Other","type":"part","fstype":"ext4","mountpoint":"/media/user/Other","size":"4G"}
	  ]}
	]}`
	useFakeDeviceTools(t, switchOnChange(mountedUSB, after), recordingUdisks)
	result, apiErr := unmountDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(result.RemovedMounts) != 1 || result.RemovedMounts[0] != "/media/user/USB" {
		t.Fatalf("removedMounts = %v, want [/media/user/USB]", result.RemovedMounts)
	}
}

func TestEjectDeviceKeepsRemovedMountsWhenPostScanFails(t *testing.T) {
	useFakeDeviceTools(t,
		"#!/bin/sh\nif [ -f 'CHANGED' ]; then exit 1; fi\ncat <<'JSON'\n"+mountedUSB+"\nJSON\n",
		recordingUdisks)
	result, apiErr := ejectDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	want := []string{"/media/user/USB", "/media/user/Other"}
	if len(result.RemovedMounts) != len(want) || result.RemovedMounts[0] != want[0] || result.RemovedMounts[1] != want[1] {
		t.Fatalf("removedMounts = %v, want %v", result.RemovedMounts, want)
	}
}

func strPtr(v string) *string { return &v }
func boolPtr(v bool) *bool    { return &v }

func TestDeviceActionsRejectChangedIdentity(t *testing.T) {
	swappedUnmounted := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"NEW-SERIAL","children":[
	    {"name":"sdb1","label":"OtherUSB","type":"part","fstype":"exfat","uuid":"9999-8888","partuuid":"cccc-dddd","mountpoint":null,"size":"32G"}
	  ]}
	]}`
	swappedMounted := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"NEW-SERIAL","children":[
	    {"name":"sdb1","label":"OtherUSB","type":"part","fstype":"exfat","uuid":"9999-8888","partuuid":"cccc-dddd","mountpoint":"/media/user/OtherUSB","size":"32G"}
	  ]}
	]}`

	expectedOldUnmounted := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true), Mounted: boolPtr(false),
	}
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+swappedUnmounted+"\nJSON\n", recordingUdisks)
	res, apiErr := mountDeviceExpected(context.Background(), "/dev/sdb1", expectedOldUnmounted)
	if apiErr == nil || apiErr.Code != errDeviceChanged || apiErr.Message != msgDeviceChanged {
		t.Fatalf("mount error = %+v, want %s", apiErr, errDeviceChanged)
	}
	if len(res.Devices) != 1 || res.Devices[0].Label != "OtherUSB" {
		t.Fatalf("mount error result devices = %+v", res.Devices)
	}

	expectedOldMounted := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true), Mounted: boolPtr(true),
	}
	useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+swappedMounted+"\nJSON\n", recordingUdisks)
	res, apiErr = unmountDeviceExpected(context.Background(), "/dev/sdb1", expectedOldMounted)
	if apiErr == nil || apiErr.Code != errDeviceChanged || apiErr.Message != msgDeviceChanged {
		t.Fatalf("unmount error = %+v, want %s", apiErr, errDeviceChanged)
	}
	if len(res.Devices) != 1 || res.Devices[0].UUID != "9999-8888" {
		t.Fatalf("unmount error result devices = %+v", res.Devices)
	}

	expectedEject := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true),
	}
	res, apiErr = ejectDeviceExpected(context.Background(), "/dev/sdb1", expectedEject)
	if apiErr == nil || apiErr.Code != errDeviceChanged || apiErr.Message != msgDeviceChanged {
		t.Fatalf("eject error = %+v, want %s", apiErr, errDeviceChanged)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran on changed device: %q", got)
	}
}

func TestEjectDeviceExpectedAllowsUnmountedSameDrive(t *testing.T) {
	unmountedWithID := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"OLD-SERIAL","children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":null,"size":"8G"}
	  ]}
	]}`
	logPath := useFakeDeviceTools(t, switchOnChange(unmountedWithID, `{"blockdevices":[]}`), recordingUdisks)
	expectedEject := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true),
	}
	res, apiErr := ejectDeviceExpected(context.Background(), "/dev/sdb1", expectedEject)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(res.Devices) != 0 {
		t.Fatalf("devices after eject = %+v", res.Devices)
	}
	want := "power-off --block-device /dev/sdb --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestEjectDeviceExpectedRechecksAfterEachUnmount(t *testing.T) {
	before := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"OLD-SERIAL","children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":"/media/user/USB","size":"8G"}
	  ]}
	]}`
	after := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"OLD-SERIAL","children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":null,"size":"8G"}
	  ]}
	]}`
	logPath := useFakeDeviceTools(t, switchOnChange(before, after), recordingUdisks)
	expectedEject := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true),
	}
	if _, apiErr := ejectDeviceExpected(context.Background(), "/dev/sdb1", expectedEject); apiErr != nil {
		t.Fatal(apiErr)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n" +
		"power-off --block-device /dev/sdb --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestEjectDeviceStopsHalfwayWhenDriveIsSwapped(t *testing.T) {
	before := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"OLD-SERIAL","children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":"/media/user/USB","size":"8G"}
	  ]}
	]}`
	swapped := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"NEW-SERIAL","children":[
	    {"name":"sdb1","label":"OtherUSB","type":"part","fstype":"exfat","uuid":"9999-8888","partuuid":"cccc-dddd","mountpoint":"/media/user/OtherUSB","size":"32G"}
	  ]}
	]}`
	logPath := useFakeDeviceTools(t, switchOnChange(before, swapped), recordingUdisks)
	expectedEject := &DeviceIdentity{
		Kind: strPtr("partition"), Label: strPtr("USB"), Size: strPtr("8G"),
		Model: strPtr(""), FSType: strPtr("vfat"), UUID: strPtr("1111-2222"),
		PartUUID: strPtr("aaaa-bbbb"), Serial: strPtr("OLD-SERIAL"),
		Removable: boolPtr(true),
	}
	_, apiErr := ejectDeviceExpected(context.Background(), "/dev/sdb1", expectedEject)
	if apiErr == nil || apiErr.Code != errDeviceEject || apiErr.Message != msgDeviceEjectHalf {
		t.Fatalf("error = %+v, want %s %q", apiErr, errDeviceEject, msgDeviceEjectHalf)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
}

func TestHandleLineDeviceExpectedRejectsChangedDeviceWithFreshList(t *testing.T) {
	swapped := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"SER-NEW","children":[
	    {"name":"sdb1","label":"BackupUSB","type":"part","fstype":"exfat","uuid":"9999-8888","mountpoint":"/media/user/BackupUSB","size":"32G"}
	  ]}
	]}`
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+swapped+"\nJSON\n", recordingUdisks)
	line, err := HandleLine(`{"id":42,"cmd":"ejectDevice","device":"/dev/sdb1","deviceExpected":{"kind":"partition","label":"USB","size":"8G","uuid":"1111-2222","serial":"SER-OLD","removable":true}}`)
	if err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 42 || resp.OK || resp.Code != errDeviceChanged || resp.Error != msgDeviceChanged {
		t.Fatalf("response = %+v", resp)
	}
	var res DeviceActionResult
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		t.Fatalf("error result unmarshal: %v", err)
	}
	if len(res.Devices) != 1 || res.Devices[0].Label != "BackupUSB" || res.Devices[0].UUID != "9999-8888" {
		t.Fatalf("error result devices = %+v", res.Devices)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran: %q", got)
	}
}

func TestBootMountTargetsStayProtectedAndFullInventoryCheckedOnEject(t *testing.T) {
	sysWithExt4Boot := `{"blockdevices":[
	  {"name":"nvme0n1","type":"disk","children":[
	    {"name":"nvme0n1p1","label":"BOOT","type":"part","fstype":"ext4","mountpoint":"/boot","mountpoints":["/boot"],"parttype":"0x83"},
	    {"name":"nvme0n1p2","label":"EFI","type":"part","fstype":"vfat","mountpoint":"/efi","mountpoints":["/efi"],"parttype":"0x83"},
	    {"name":"nvme0n1p3","type":"part","fstype":"ext4","mountpoint":"/","mountpoints":["/"]},
	    {"name":"nvme0n1p4","type":"part","fstype":"ntfs","mountpoint":null}
	  ]}
	]}`
	logPath := useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+sysWithExt4Boot+"\nJSON\n", recordingUdisks)
	for _, dev := range []string{"/dev/nvme0n1p1", "/dev/nvme0n1p2", "/dev/nvme0n1p4"} {
		if _, apiErr := mountDevice(context.Background(), dev); apiErr == nil || apiErr.Code != errDeviceSystem {
			t.Errorf("mountDevice(%q) = %+v, want %s", dev, apiErr, errDeviceSystem)
		}
		if _, apiErr := unmountDevice(context.Background(), dev); apiErr == nil || apiErr.Code != errDeviceSystem {
			t.Errorf("unmountDevice(%q) = %+v, want %s", dev, apiErr, errDeviceSystem)
		}
		if _, apiErr := ejectDevice(context.Background(), dev); apiErr == nil || apiErr.Code != errDeviceSystem {
			t.Errorf("ejectDevice(%q) = %+v, want %s", dev, apiErr, errDeviceSystem)
		}
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran on protected targets: %q", got)
	}

	removableWithBoot := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"ext4","mountpoint":"/run/media/user/USB","parttype":"0x83"},
	    {"name":"sdb2","label":"BOOT","type":"part","fstype":"ext4","mountpoint":"/boot","parttype":"0x83"}
	  ]}
	]}`
	logPath = useFakeDeviceTools(t, "#!/bin/sh\ncat <<'JSON'\n"+removableWithBoot+"\nJSON\n", recordingUdisks)
	if _, apiErr := ejectDevice(context.Background(), "/dev/sdb1"); apiErr == nil ||
		apiErr.Code != errDeviceSystemMount || apiErr.Message != msgDeviceSystemMount {
		t.Fatalf("ejectDevice with hidden /boot partition = %+v, want %s", apiErr, errDeviceSystemMount)
	}
	if got := readLog(t, logPath); got != "" {
		t.Fatalf("udisksctl ran when drive holds /boot: %q", got)
	}

	removableWithXBoot := `{"blockdevices":[
	  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"children":[
	    {"name":"sdb1","label":"USB","type":"part","fstype":"ext4","mountpoint":"/run/media/user/USB","parttype":"0x83"},
	    {"name":"sdb2","label":"XBOOT","type":"part","fstype":"vfat","mountpoint":"/run/media/user/XBOOT","parttype":"bc13c2ff-59e6-4262-a352-b275fd6f7172"}
	  ]}
	]}`
	logPath = useFakeDeviceTools(t, switchOnChange(removableWithXBoot, `{"blockdevices":[]}`), recordingUdisks)
	res, apiErr := ejectDevice(context.Background(), "/dev/sdb1")
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	want := "unmount --block-device /dev/sdb1 --no-user-interaction\n" +
		"unmount --block-device /dev/sdb2 --no-user-interaction\n" +
		"power-off --block-device /dev/sdb --no-user-interaction\n"
	if got := readLog(t, logPath); got != want {
		t.Fatalf("udisksctl args = %q, want %q", got, want)
	}
	if len(res.RemovedMounts) != 2 || res.RemovedMounts[0] != "/run/media/user/USB" || res.RemovedMounts[1] != "/run/media/user/XBOOT" {
		t.Fatalf("removedMounts = %v", res.RemovedMounts)
	}
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var deviceActionMu sync.Mutex

type deviceActionErrorResult struct {
	DeviceActionResult
}

func (deviceActionErrorResult) keepResultOnError() {}

func matchesExpectedDevice(listed Device, expected *DeviceIdentity) bool {
	if expected == nil {
		return true
	}
	if expected.Kind != nil && listed.Kind != *expected.Kind {
		return false
	}
	if expected.Label != nil && listed.Label != *expected.Label {
		return false
	}
	if expected.Size != nil && listed.Size != *expected.Size {
		return false
	}
	if expected.Model != nil && listed.Model != *expected.Model {
		return false
	}
	if expected.FSType != nil && listed.FSType != *expected.FSType {
		return false
	}
	if expected.UUID != nil && listed.UUID != *expected.UUID {
		return false
	}
	if expected.PartUUID != nil && listed.PartUUID != *expected.PartUUID {
		return false
	}
	if expected.Serial != nil && listed.Serial != *expected.Serial {
		return false
	}
	if expected.Removable != nil && listed.Removable != *expected.Removable {
		return false
	}
	if expected.Mounted != nil && listed.Mounted != *expected.Mounted {
		return false
	}
	return true
}

// blockDeviceNode is one parsed row with the information mount and eject need
// beyond the sidebar shape: the parent drive and whether the drive is
// removable.
type blockDeviceNode struct {
	name        string
	device      string
	driveName   string
	typeName    string
	fsType      string
	mountpoint  string
	mountpoints []string
	removable   bool
	system      bool
}

// deviceNodeName validates a /dev node path and returns the kernel name.
func deviceNodeName(device string) (string, bool) {
	if !strings.HasPrefix(device, "/dev/") {
		return "", false
	}
	name := strings.TrimPrefix(device, "/dev/")
	if !validDeviceName(name) {
		return "", false
	}
	return name, true
}

// blockDeviceNodes flattens the lsblk tree with the same skip rules as the
// sidebar listing, keeping the parent drive name and removable flag.
func blockDeviceNodes(parsed lsblkOutput) []blockDeviceNode {
	var out []blockDeviceNode
	var walk func(lsblkDevice, string, bool)
	walk = func(item lsblkDevice, driveName string, inheritedRemovable bool) {
		if item.Type != "disk" && item.Type != "part" {
			return
		}
		if item.Tran == "loop" || strings.HasPrefix(item.Name, "loop") || strings.HasPrefix(item.Name, "zram") {
			return
		}
		if !validDeviceName(item.Name) {
			return
		}
		removable := inheritedRemovable || item.RM || item.Hotplug
		if item.Type == "disk" || driveName == "" {
			driveName = item.Name
		}
		points := deviceMountpoints(item)
		mount := preferredMountpoint(points)
		out = append(out, blockDeviceNode{
			name: item.Name, device: "/dev/" + item.Name, driveName: driveName,
			typeName: item.Type, fsType: item.FSType, mountpoint: mount,
			mountpoints: points, removable: removable, system: hasSystemMount(item),
		})
		for _, sub := range item.Children {
			walk(sub, driveName, removable)
		}
	}
	for _, item := range parsed.BlockDevices {
		walk(item, "", false)
	}
	return out
}

func itemMountpoint(item lsblkDevice) string {
	return preferredMountpoint(deviceMountpoints(item))
}

// listedDevice reports whether the node is in the sidebar device list. Mount
// and eject act only on devices the user can see, never hidden system or
// boot partitions.
func listedDevice(parsed lsblkOutput, name string) (Device, bool) {
	for _, device := range devicesFromTree(parsed) {
		if device.Device == "/dev/"+name {
			return device, true
		}
	}
	return Device{}, false
}

func findBlockNode(nodes []blockDeviceNode, name string) (blockDeviceNode, bool) {
	for _, node := range nodes {
		if node.name == name {
			return node, true
		}
	}
	return blockDeviceNode{}, false
}

func mountpointsSet(nodes []blockDeviceNode) map[string]bool {
	mounts := make(map[string]bool)
	for _, node := range nodes {
		for _, mount := range node.mountpoints {
			if mount != "" {
				mounts[mount] = true
			}
		}
	}
	return mounts
}

// removedMountpoints returns the non-root mount points from nodes selected by
// include that are no longer mounted in after (or all selected mount points if
// the post-action scan is unavailable).
func removedMountpoints(before []blockDeviceNode, include func(blockDeviceNode) bool, after *lsblkOutput) []string {
	var remaining map[string]bool
	if after != nil {
		remaining = mountpointsSet(blockDeviceNodes(*after))
	}
	seen := make(map[string]bool)
	var removed []string
	for _, node := range before {
		if !include(node) {
			continue
		}
		for _, mount := range node.mountpoints {
			if mount == "" || mount == "/" || seen[mount] {
				continue
			}
			if remaining != nil && remaining[mount] {
				continue
			}
			seen[mount] = true
			removed = append(removed, mount)
		}
	}
	return removed
}

func (node blockDeviceNode) mountable() bool {
	if node.mountpoint != "" {
		return false
	}
	if node.typeName != "disk" && node.typeName != "part" {
		return false
	}
	switch node.fsType {
	case "", "swap", "crypto_LUKS", "linux_raid_member", "LVM2_member":
		return false
	}
	return true
}

// runUdisksctl invokes the pinned helper with a fixed argv array. It never
// runs through a shell, and the helper is checked like lsblk before use.
func runUdisksctl(ctx context.Context, args ...string) error {
	info, err := os.Stat(udisksctlBin)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 {
		return errors.New("udisksctl unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, udisksctlBin, args...)
	command.Stdin = nil
	return command.Run()
}

type preparedDeviceAction struct {
	name           string
	parsed         lsblkOutput
	nodes          []blockDeviceNode
	currentDevices []Device
	node           blockDeviceNode
	listed         Device
	isListed       bool
}

// prepareDeviceAction resolves and validates the target device against the live
// block tree before any udisksctl call runs.
func prepareDeviceAction(ctx context.Context, device string) (preparedDeviceAction, DeviceActionResult, *APIError) {
	name, ok := deviceNodeName(device)
	if !ok {
		return preparedDeviceAction{}, DeviceActionResult{}, apiError(errBadPath, msgBadPath)
	}
	parsed, apiErr := loadLSBLK(ctx)
	if apiErr != nil {
		return preparedDeviceAction{}, DeviceActionResult{}, apiErr
	}
	nodes := blockDeviceNodes(parsed)
	currentDevices, _ := devicesWithGVFS(ctx, parsed)
	errRes := DeviceActionResult{Devices: currentDevices}
	node, found := findBlockNode(nodes, name)
	if !found {
		return preparedDeviceAction{}, errRes, apiError(errDeviceNotFound, msgDeviceNotFound)
	}
	listed, isListed := listedDevice(parsed, name)
	return preparedDeviceAction{
		name:           name,
		parsed:         parsed,
		nodes:          nodes,
		currentDevices: currentDevices,
		node:           node,
		listed:         listed,
		isListed:       isListed,
	}, DeviceActionResult{}, nil
}

func validateExpectedListed(prep preparedDeviceAction, expected *DeviceIdentity) *APIError {
	if !prep.isListed {
		if expected != nil {
			return apiError(errDeviceChanged, msgDeviceChanged)
		}
		return apiError(errDeviceSystem, msgDeviceSystem)
	}
	if !matchesExpectedDevice(prep.listed, expected) {
		return apiError(errDeviceChanged, msgDeviceChanged)
	}
	return nil
}

// stillExpected looks again after a slow unmount, for a drive that could have
// been swapped under its /dev name. Without an expected identity, as from an
// older window, the name has to do.
func stillExpected(ctx context.Context, name string, expected *DeviceIdentity) bool {
	if expected == nil {
		return true
	}
	parsed, apiErr := loadLSBLK(ctx)
	if apiErr != nil {
		return false
	}
	listed, found := listedDevice(parsed, name)
	return found && matchesExpectedDevice(listed, expected)
}

func wrapDeviceActionReply(res DeviceActionResult, apiErr *APIError) (any, *APIError) {
	if apiErr != nil && res.Devices != nil {
		return deviceActionErrorResult{res}, apiErr
	}
	return res, apiErr
}

// mountDevice mounts one unmounted block device through udisks and returns
// the refreshed device list plus the new mount point when lsblk reports it.
func mountDevice(ctx context.Context, device string) (DeviceActionResult, *APIError) {
	return mountDeviceExpected(ctx, device, nil)
}

func mountDeviceExpected(ctx context.Context, device string, expected *DeviceIdentity) (DeviceActionResult, *APIError) {
	deviceActionMu.Lock()
	defer deviceActionMu.Unlock()
	prep, errRes, apiErr := prepareDeviceAction(ctx, device)
	if apiErr != nil {
		return errRes, apiErr
	}
	if expected == nil {
		if prep.node.mountpoint == "" && !prep.node.mountable() {
			return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceNotMountable, msgDeviceNotMountable)
		}
	}
	if apiErr := validateExpectedListed(prep, expected); apiErr != nil {
		return DeviceActionResult{Devices: prep.currentDevices}, apiErr
	}
	if prep.node.mountpoint != "" {
		return DeviceActionResult{Path: prep.node.mountpoint, Devices: prep.currentDevices}, nil
	}
	if !prep.node.mountable() {
		return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceNotMountable, msgDeviceNotMountable)
	}
	if err := runUdisksctl(ctx, "mount", "--block-device", prep.node.device, "--no-user-interaction"); err != nil {
		return DeviceActionResult{}, apiError(errDeviceMount, msgDeviceMountFailed)
	}
	after, apiErr := loadLSBLK(ctx)
	if apiErr != nil {
		// The mount already happened; keep the last honest device list and
		// report success rather than falsely saying the mount failed.
		return DeviceActionResult{Devices: prep.currentDevices}, nil
	}
	path := ""
	for _, candidate := range blockDeviceNodes(after) {
		if candidate.name == prep.name && candidate.mountpoint != "" {
			path = candidate.mountpoint
			break
		}
	}
	afterDevices, _ := devicesWithGVFS(ctx, after)
	return DeviceActionResult{Path: path, Devices: afterDevices}, nil
}

// unmountDevice unmounts one listed, user-mounted filesystem through udisks.
// System partitions are refused so the installed system cannot be detached.
func unmountDevice(ctx context.Context, device string) (DeviceActionResult, *APIError) {
	return unmountDeviceExpected(ctx, device, nil)
}

func unmountDeviceExpected(ctx context.Context, device string, expected *DeviceIdentity) (DeviceActionResult, *APIError) {
	deviceActionMu.Lock()
	defer deviceActionMu.Unlock()
	prep, errRes, apiErr := prepareDeviceAction(ctx, device)
	if apiErr != nil {
		return errRes, apiErr
	}
	if apiErr := validateExpectedListed(prep, expected); apiErr != nil {
		return DeviceActionResult{Devices: prep.currentDevices}, apiErr
	}
	if prep.node.mountpoint == "" {
		return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceNotMounted, msgDeviceNotMounted)
	}
	if prep.node.system {
		return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceSystemMount, msgDeviceSystemMount)
	}
	if err := runUdisksctl(ctx, "unmount", "--block-device", prep.node.device, "--no-user-interaction"); err != nil {
		return DeviceActionResult{}, apiError(errDeviceUnmount, msgDeviceUnmountFailed)
	}
	include := func(candidate blockDeviceNode) bool {
		return candidate.name == prep.name
	}
	after, apiErr := loadLSBLK(ctx)
	if apiErr != nil {
		return DeviceActionResult{
			Devices:       prep.currentDevices,
			RemovedMounts: removedMountpoints(prep.nodes, include, nil),
		}, nil
	}
	afterDevices, _ := devicesWithGVFS(ctx, after)
	return DeviceActionResult{
		Devices:       afterDevices,
		RemovedMounts: removedMountpoints(prep.nodes, include, &after),
	}, nil
}

// ejectDevice unmounts every mounted filesystem on a removable drive and
// powers it off through udisks. Non-removable drives are refused so an
// internal disk can never be powered off by this command.
func ejectDevice(ctx context.Context, device string) (DeviceActionResult, *APIError) {
	return ejectDeviceExpected(ctx, device, nil)
}

func ejectDeviceExpected(ctx context.Context, device string, expected *DeviceIdentity) (DeviceActionResult, *APIError) {
	deviceActionMu.Lock()
	defer deviceActionMu.Unlock()
	prep, errRes, apiErr := prepareDeviceAction(ctx, device)
	if apiErr != nil {
		return errRes, apiErr
	}
	if apiErr := validateExpectedListed(prep, expected); apiErr != nil {
		return DeviceActionResult{Devices: prep.currentDevices}, apiErr
	}
	driveName := prep.node.driveName
	if driveName == "" {
		driveName = prep.node.name
	}
	drive, ok := findBlockNode(prep.nodes, driveName)
	if !ok || !drive.removable {
		return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceNotRemovable, msgDeviceNotRemovable)
	}
	for _, node := range prep.nodes {
		if node.driveName != driveName && node.name != driveName {
			continue
		}
		if node.system {
			return DeviceActionResult{Devices: prep.currentDevices}, apiError(errDeviceSystemMount, msgDeviceSystemMount)
		}
	}
	for _, mounted := range prep.nodes {
		if mounted.driveName != driveName && mounted.name != driveName {
			continue
		}
		if len(mounted.mountpoints) == 0 {
			continue
		}
		if err := runUdisksctl(ctx, "unmount", "--block-device", mounted.device, "--no-user-interaction"); err != nil {
			return DeviceActionResult{}, apiError(errDeviceEject, msgDeviceEjectFailed)
		}
		if !stillExpected(ctx, prep.name, expected) {
			return DeviceActionResult{}, apiError(errDeviceEject, msgDeviceEjectHalf)
		}
	}
	driveDevice := "/dev/" + driveName
	if _, ok := deviceNodeName(driveDevice); !ok {
		return DeviceActionResult{}, apiError(errDeviceEject, msgDeviceEjectFailed)
	}
	if err := runUdisksctl(ctx, "power-off", "--block-device", driveDevice, "--no-user-interaction"); err != nil {
		return DeviceActionResult{}, apiError(errDeviceEject, msgDeviceEjectFailed)
	}
	include := func(candidate blockDeviceNode) bool {
		return candidate.driveName == driveName || candidate.name == driveName
	}
	after, apiErr := loadLSBLK(ctx)
	if apiErr != nil {
		return DeviceActionResult{
			Devices:       prep.currentDevices,
			RemovedMounts: removedMountpoints(prep.nodes, include, nil),
		}, nil
	}
	afterDevices, _ := devicesWithGVFS(ctx, after)
	return DeviceActionResult{
		Devices:       afterDevices,
		RemovedMounts: removedMountpoints(prep.nodes, include, &after),
	}, nil
}

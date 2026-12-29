// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const Devices = require("./devices.js");

const rootDev = {
    name: "nvme0n1p2",
    label: "Files",
    path: "/",
    mount: "/",
    kind: "partition",
    size: "200G",
    device: "/dev/nvme0n1p2",
    mounted: true,
    removable: false,
    unmountable: false
};

const usbDev = {
    name: "USB",
    label: "USB",
    path: "",
    kind: "partition",
    size: "8G",
    device: "/dev/sdb1",
    mounted: false,
    removable: true,
    unmountable: false
};

const labels = {
    loading: "Loading devices...",
    empty: "No devices found",
    unavailable: "Devices unavailable",
    stale: "Stale",
    openInNewTab: "Open in New Tab",
    mount: "Mount",
    unmount: "Unmount",
    eject: "Eject"
};

// Initial state is loading and produces a single loading status row, never sample disks.
{
    const s0 = Devices.initialState();
    assert.equal(s0.status, "loading");
    assert.equal(s0.stale, false);
    assert.deepEqual(s0.devices, []);

    const rows = Devices.sidebarRows(s0.devices, s0.status, s0.stale, labels);
    assert.equal(rows.length, 1);
    assert.equal(rows[0].statusKind, "loading");
    assert.equal(rows[0].label, "Loading devices...");
    assert.equal(rows[0].path, "");
    assert.equal(rows[0].device, "");
}

// Empty scan transitions to empty with no sample entries.
{
    const s1 = Devices.applySuccess(Devices.initialState(), []);
    assert.equal(s1.status, "empty");
    assert.equal(s1.stale, false);
    assert.deepEqual(s1.devices, []);

    const rows = Devices.sidebarRows(s1.devices, s1.status, s1.stale, labels);
    assert.equal(rows.length, 1);
    assert.equal(rows[0].statusKind, "empty");
    assert.equal(rows[0].label, "No devices found");
}

// Initial scan failure transitions to unavailable with no retained rows.
{
    const s1 = Devices.applyFailure(Devices.initialState(), "Could not read devices", "fallback");
    assert.equal(s1.status, "unavailable");
    assert.equal(s1.stale, false);
    assert.equal(s1.error, "Could not read devices");
    assert.deepEqual(s1.devices, []);

    const rows = Devices.sidebarRows(s1.devices, s1.status, s1.stale, labels);
    assert.equal(rows.length, 1);
    assert.equal(rows[0].statusKind, "unavailable");
    assert.equal(rows[0].label, "Devices unavailable");
}

// Ready state orders root partition first and exposes actions.
{
    const s1 = Devices.applySuccess(Devices.initialState(), [usbDev, rootDev]);
    assert.equal(s1.status, "ready");
    assert.equal(s1.stale, false);

    const rows = Devices.sidebarRows(s1.devices, s1.status, s1.stale, labels);
    assert.equal(rows.length, 2);
    assert.equal(rows[0].device, "/dev/nvme0n1p2");
    assert.equal(rows[1].device, "/dev/sdb1");
    assert.deepEqual(
        Devices.menuItems(usbDev, s1.stale, labels).map(entry => entry.action),
        ["mount", "eject"]
    );
}

// GVfs phone storage rows open and refresh like mounted folders, but offer no
// UDisks block actions.
{
    const phoneDev = {
        name: "Internal shared storage",
        label: "Internal shared storage",
        path: "/run/user/1000/gvfs/mtp:host=Phone/Internal shared storage",
        kind: "phone",
        size: "223.9G",
        fsType: "mtp",
        device: "gvfs:mtp:host=Phone/Internal shared storage",
        mounted: true,
        removable: false,
        unmountable: false
    };
    const state = Devices.applySuccess(Devices.initialState(), [rootDev, phoneDev]);
    assert.equal(state.status, "ready");
    const rows = Devices.sidebarRows(state.devices, state.status, state.stale, labels);
    assert.equal(rows.length, 2);
    assert.equal(rows[1].kind, "phone");
    assert.equal(rows[1].device, phoneDev.device);
    assert.deepEqual(
        Devices.menuItems(phoneDev, state.stale, labels).map(entry => entry.action),
        ["openInNewTab"]
    );
    assert.equal(Devices.deviceCoversPath([rootDev, phoneDev], phoneDev.path + "/DCIM"), true);
    assert.equal(Devices.deviceCoversPath([rootDev, phoneDev], phoneDev.path + "2"), false);
    assert.equal(Devices.phoneCoversPath([rootDev, phoneDev], phoneDev.path), true);
    assert.equal(Devices.phoneCoversPath([rootDev, phoneDev], phoneDev.path + "/DCIM/photo.jpg"), true);
    assert.equal(Devices.phoneCoversPath([rootDev, phoneDev], phoneDev.path + "2"), false);
    assert.equal(Devices.phoneCoversPath([rootDev], phoneDev.path + "/DCIM"), false);
    assert.equal(Devices.phoneCoversPath([rootDev, { ...phoneDev, kind: "drive" }], phoneDev.path + "/DCIM"), false);
    assert.equal(Devices.phoneCoversPath([rootDev, phoneDev], "trash:"), false);
    assert.equal(Devices.phoneCoversPath(null, phoneDev.path + "/DCIM"), false);
    assert.deepEqual(
        Devices.removedMountpoints([phoneDev], { devices: [] }, phoneDev),
        [phoneDev.path]
    );
}

// Failure after a successful scan retains data marked stale and disables all actions.
{
    const ready = Devices.applySuccess(Devices.initialState(), [usbDev, rootDev]);
    const stale = Devices.applyFailure(ready, "", "Could not list devices");
    assert.equal(stale.status, "stale");
    assert.equal(stale.stale, true);
    assert.equal(stale.error, "Could not list devices");
    assert.equal(stale.devices.length, 2);

    assert.deepEqual(Devices.menuItems(usbDev, stale.stale, labels), []);
    assert.deepEqual(Devices.menuItems(rootDev, stale.stale, labels), []);

    const rows = Devices.sidebarRows(stale.devices, stale.status, stale.stale, labels);
    assert.equal(rows.length, 3);
    assert.equal(rows[0].statusKind, "stale");
    assert.equal(rows[0].label, "Devices unavailable");
    assert.equal(rows[0].trailing, "Stale");
    assert.equal(rows[1].device, "/dev/nvme0n1p2");
    assert.equal(rows[1].stale, true);
    assert.equal(rows[1].trailing, "Stale");
    assert.equal(rows[2].device, "/dev/sdb1");
    assert.equal(rows[2].stale, true);
    assert.equal(rows[2].trailing, "Stale");

    // A fresh scan clears stale and restores actions or transitions to empty.
    const recovered = Devices.applySuccess(stale, [usbDev]);
    assert.equal(recovered.status, "ready");
    assert.equal(recovered.stale, false);
    assert.equal(recovered.error, "");
    assert.deepEqual(
        Devices.menuItems(usbDev, recovered.stale, labels).map(entry => entry.action),
        ["mount", "eject"]
    );

    const emptied = Devices.applySuccess(stale, []);
    assert.equal(emptied.status, "empty");
    assert.equal(emptied.stale, false);
    assert.deepEqual(emptied.devices, []);
}

// Mount path matching covers exact mounts and nested paths without sibling prefix collisions.
{
    assert.equal(Devices.normalizeMountPath("/media/user/USB/"), "/media/user/USB");
    assert.equal(Devices.normalizeMountPath("/"), "/");
    assert.equal(Devices.normalizeMountPath("trash:"), "");

    assert.equal(Devices.pathMatchesMount("/media/user/USB", "/media/user/USB"), true);
    assert.equal(Devices.pathMatchesMount("/media/user/USB/photos/2026", "/media/user/USB/"), true);
    assert.equal(Devices.pathMatchesMount("/media/user/USB2/photos", "/media/user/USB"), false);
    assert.equal(Devices.pathMatchesMount("/home/user", "/"), false);
    assert.equal(Devices.pathMatchesMount("trash:", "/media/user/USB"), false);
    assert.equal(Devices.pathInMountpoints("/media/user/Other/photos", ["/media/user/USB", "/media/user/Other"]), true);
    assert.equal(Devices.pathInMountpoints("/mnt/storage/work", ["/media/user/USB", "/media/user/Other"]), false);
}

// Removed mountpoints prefer backend removedMounts and fall back to pre/post inventory diff (P3).
{
    const sdb1 = { name: "USB", path: "/media/user/USB", device: "/dev/sdb1", mounted: true, removable: true, unmountable: true };
    const sdb2 = { name: "Other", path: "/media/user/Other", device: "/dev/sdb2", mounted: true, removable: true, unmountable: true };
    const sda1 = { name: "Backup", path: "/mnt/storage", device: "/dev/sda1", mounted: true, removable: false, unmountable: true };

    assert.deepEqual(
        Devices.removedMountpoints([sdb1, sdb2, sda1], {
            devices: [sda1],
            removedMounts: ["/media/user/USB/", "/media/user/Other", "/media/user/Other", "/"]
        }, sdb1),
        ["/media/user/USB", "/media/user/Other"]
    );

    // Older backend (omits removedMounts) ejecting unmounted sdb1 still finds mounted sibling sdb2.
    const unmountedSdb1 = { ...sdb1, mounted: false, path: "" };
    assert.deepEqual(
        Devices.removedMountpoints([unmountedSdb1, sdb2, sda1], { devices: [sda1] }, unmountedSdb1),
        ["/media/user/Other"]
    );

    // Older backend unmounting sdb1 leaves sibling sdb2 and unrelated sda1 alone.
    assert.deepEqual(
        Devices.removedMountpoints([sdb1, sdb2, sda1], { devices: [unmountedSdb1, sdb2, sda1] }, sdb1),
        ["/media/user/USB"]
    );

    assert.equal(Devices.deviceCoversPath([rootDev, sdb2], "/media/user/Other/photos"), true);
    assert.equal(Devices.deviceCoversPath([rootDev, unmountedSdb1], "/home/user"), false);
    assert.equal(Devices.deviceCoversPath([rootDev], "/media/user/Other/photos"), false);
}

// Identity snapshots and action revalidation catch missing, swapped, and invalid devices.
{
    const usb1 = {
        name: "USB", label: "USB", path: "", kind: "partition", size: "8G",
        model: "Flash", fsType: "vfat", uuid: "1111-2222", partUuid: "aaaa-bbbb",
        serial: "SER-1", device: "/dev/sdb1", mounted: false, removable: true, unmountable: false
    };
    const usb1Mounted = {
        ...usb1, path: "/media/user/USB", mounted: true, unmountable: true
    };
    const usb2Swapped = {
        ...usb1, name: "Other", label: "Other", size: "32G", uuid: "9999-8888", serial: "SER-2"
    };

    const mountSnap = Devices.identitySnapshot(usb1, "mount");
    assert.equal(mountSnap.uuid, "1111-2222");
    assert.equal(mountSnap.serial, "SER-1");
    assert.equal(mountSnap.mounted, false);

    const ejectSnap = Devices.identitySnapshot(usb1Mounted, "eject");
    assert.equal("mounted" in ejectSnap, false);

    assert.equal(Devices.sameIdentity(usb1, usb1Mounted), true);
    assert.equal(Devices.sameIdentity(usb1, usb2Swapped), false);
    assert.equal(Devices.sameIdentity(usb1, { ...usb1, name: "Renamed" }), false);

    // Shown before its identity was known, then the same visible drive gains one.
    const usbUnknown = { ...usb1, uuid: "", partUuid: "", serial: "" };
    assert.equal(Devices.sameIdentity(usbUnknown, usb1), true);
    assert.equal(Devices.sameIdentity(usbUnknown, { ...usb1, size: "16G" }), false);
    assert.equal(Devices.sameIdentity(usbUnknown, { ...usb1, label: "Other" }), false);
    assert.equal(Devices.sameIdentity(usbUnknown, { ...usb1, removable: false }), false);
    assert.equal(Devices.sameIdentity(usbUnknown, { ...usb1, name: "Renamed" }), false);
    assert.equal(Devices.sameIdentity(usb1, usbUnknown), false);
    assert.equal(Devices.sameIdentity({ ...usb1, serial: "" }, usb1), false, "partial identity stays strict");
    assert.equal(Devices.sameIdentity({ ...usb1, serial: "SER-2" }, usb1), false);

    const mountOk = Devices.revalidateAction("mount", usb1, [rootDev, usb1], labels);
    assert.equal(mountOk.ok, true);
    assert.equal(mountOk.device.device, "/dev/sdb1");

    const mountAlready = Devices.revalidateAction("mount", usb1, [rootDev, usb1Mounted], labels);
    assert.equal(mountAlready.ok, false);
    assert.equal(mountAlready.reason, "already_mounted");

    const ejectChanged = Devices.revalidateAction("eject", usb1Mounted, [rootDev, usb2Swapped], labels);
    assert.equal(ejectChanged.ok, false);
    assert.equal(ejectChanged.reason, "changed");

    const ejectMissing = Devices.revalidateAction("eject", usb1Mounted, [rootDev], labels);
    assert.equal(ejectMissing.ok, false);
    assert.equal(ejectMissing.reason, "missing");

    // Eject remains valid when the same physical drive was unmounted externally.
    const ejectUnmountedSame = Devices.revalidateAction("eject", usb1Mounted, [rootDev, usb1], labels);
    assert.equal(ejectUnmountedSame.ok, true);

    const unmountNotMounted = Devices.revalidateAction("unmount", usb1Mounted, [rootDev, usb1], labels);
    assert.equal(unmountNotMounted.ok, false);
    assert.equal(unmountNotMounted.reason, "not_mounted");

    const unmountSystem = Devices.revalidateAction("unmount", rootDev, [rootDev], labels);
    assert.equal(unmountSystem.ok, false);
    assert.equal(unmountSystem.reason, "system");
}

console.log("ok devices");

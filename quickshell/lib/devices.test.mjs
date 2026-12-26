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

console.log("ok devices");

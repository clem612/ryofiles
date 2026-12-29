// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Pure device inventory state for the sidebar: tracks loading, empty, ready,
// unavailable, and stale states so failed or empty scans never invent sample
// rows or leave stale device actions active.

function initialState() {
    return {
        devices: [],
        status: "loading",
        error: "",
        stale: false
    };
}

function applySuccess(state, list) {
    var items = Array.isArray(list) ? list.slice() : [];
    return {
        devices: items,
        status: items.length > 0 ? "ready" : "empty",
        error: "",
        stale: false
    };
}

function applyFailure(state, message, fallbackMessage) {
    var prev = state && Array.isArray(state.devices) ? state.devices : [];
    var err = typeof message === "string" && message.trim() !== ""
        ? message
        : (fallbackMessage || "Could not list devices");
    if (prev.length > 0) {
        return {
            devices: prev.slice(),
            status: "stale",
            error: err,
            stale: true
        };
    }
    return {
        devices: [],
        status: "unavailable",
        error: err,
        stale: false
    };
}

// Keep the root filesystem leading the device list without mutating input.
function ordered(devices) {
    if (!Array.isArray(devices) || devices.length === 0) return [];
    var main = -1;
    for (var i = 0; i < devices.length; i++) {
        if (devices[i] && (devices[i].path === "/" || devices[i].mount === "/")) {
            main = i;
            break;
        }
    }
    if (main <= 0) return devices.slice();
    var out = [devices[main]];
    for (var j = 0; j < devices.length; j++) {
        if (j !== main) out.push(devices[j]);
    }
    return out;
}

function menuItems(device, stale, labels) {
    if (!device || !device.device || stale) return [];
    var text = labels || {};
    var list = [];
    if (device.mounted !== false && device.path) {
        list.push({
            label: text.openInNewTab || "Open in New Tab",
            glyph: "add",
            action: "openInNewTab"
        });
    }
    if (device.mounted === false) {
        list.push({
            label: text.mount || "Mount",
            glyph: "login",
            action: "mount"
        });
    } else if (device.unmountable) {
        list.push({
            label: text.unmount || "Unmount",
            glyph: "logout",
            action: "unmount"
        });
    }
    if (device.removable) {
        list.push({
            label: text.eject || "Eject",
            glyph: "eject",
            action: "eject"
        });
    }
    return list;
}

function sidebarRows(devices, status, stale, labels) {
    var text = labels || {};
    var list = ordered(devices);
    if (list.length === 0) {
        if (status === "loading") {
            return [{
                statusKind: "loading",
                label: text.loading || "Loading devices...",
                icon: "",
                path: "",
                device: "",
                stale: false
            }];
        }
        if (status === "unavailable" || status === "stale") {
            return [{
                statusKind: "unavailable",
                label: text.unavailable || "Devices unavailable",
                icon: "",
                path: "",
                device: "",
                stale: false
            }];
        }
        return [{
            statusKind: "empty",
            label: text.empty || "No devices found",
            icon: "",
            path: "",
            device: "",
            stale: false
        }];
    }

    if (!stale) return list;

    var staleLabel = text.stale || "Stale";
    var rows = [{
        statusKind: "stale",
        label: text.unavailable || "Devices unavailable",
        trailing: staleLabel,
        icon: "",
        path: "",
        device: "",
        stale: true
    }];
    for (var i = 0; i < list.length; i++) {
        rows.push(Object.assign({}, list[i], {
            stale: true,
            trailing: staleLabel
        }));
    }
    return rows;
}

function normalizeMountPath(path) {
    if (typeof path !== "string" || path.length === 0 || path.charAt(0) !== "/") {
        return "";
    }
    if (path.length === 1) return "/";
    return path.replace(/\/+$/, "") || "/";
}

function pathMatchesMount(path, mount) {
    var cleanPath = normalizeMountPath(path);
    var cleanMount = normalizeMountPath(mount);
    if (!cleanPath || !cleanMount || cleanMount === "/") return false;
    return cleanPath === cleanMount || cleanPath.indexOf(cleanMount + "/") === 0;
}

function pathInMountpoints(path, mounts) {
    if (!Array.isArray(mounts) || mounts.length === 0) return false;
    for (var i = 0; i < mounts.length; i++) {
        if (pathMatchesMount(path, mounts[i])) return true;
    }
    return false;
}

function deviceMountPath(device) {
    if (!device || device.mounted === false) return "";
    return normalizeMountPath(device.path || device.mount || "");
}

function removedMountpoints(previousDevices, result, targetDevice) {
    var out = [];
    var seen = {};
    function pushMount(raw) {
        var clean = normalizeMountPath(raw);
        if (!clean || clean === "/" || seen[clean]) return;
        seen[clean] = true;
        out.push(clean);
    }

    if (result && Array.isArray(result.removedMounts)) {
        for (var i = 0; i < result.removedMounts.length; i++) {
            pushMount(result.removedMounts[i]);
        }
        return out;
    }

    // Policy P3: an older backend omits removedMounts, so diff the mounted
    // paths known before the action against the post-action inventory.
    var stillMounted = {};
    var next = result && Array.isArray(result.devices) ? result.devices : [];
    for (var j = 0; j < next.length; j++) {
        var active = deviceMountPath(next[j]);
        if (active) stillMounted[active] = true;
    }

    var prev = Array.isArray(previousDevices) ? previousDevices : [];
    for (var k = 0; k < prev.length; k++) {
        var prior = deviceMountPath(prev[k]);
        if (prior && !stillMounted[prior]) pushMount(prior);
    }
    var targetMount = deviceMountPath(targetDevice);
    if (targetMount && !stillMounted[targetMount]) pushMount(targetMount);
    return out;
}

function deviceCoversPath(devices, path) {
    if (!Array.isArray(devices) || !path) return false;
    for (var i = 0; i < devices.length; i++) {
        var mount = deviceMountPath(devices[i]);
        if (mount && pathMatchesMount(path, mount)) return true;
    }
    return false;
}

// GVfs phone storage has no desktop Trash, so actions on paths below a
// mounted phone volume need the explicit permanent-delete path.
function phoneCoversPath(devices, path) {
    if (!Array.isArray(devices) || !path) return false;
    for (var i = 0; i < devices.length; i++) {
        var device = devices[i];
        if (!device || device.kind !== "phone") continue;
        var mount = deviceMountPath(device);
        if (mount && pathMatchesMount(path, mount)) return true;
    }
    return false;
}

function identitySnapshot(device, action) {
    if (!device || !device.device) return null;
    var out = {
        kind: typeof device.kind === "string" ? device.kind : "",
        label: typeof device.label === "string" ? device.label : "",
        size: typeof device.size === "string" ? device.size : "",
        model: typeof device.model === "string" ? device.model : "",
        fsType: typeof device.fsType === "string" ? device.fsType : "",
        uuid: typeof device.uuid === "string" ? device.uuid : "",
        partUuid: typeof device.partUuid === "string" ? device.partUuid : "",
        serial: typeof device.serial === "string" ? device.serial : "",
        removable: !!device.removable
    };
    if (action === "mount" || action === "unmount") {
        out.mounted = device.mounted !== false;
    }
    return out;
}

function identityKnown(device) {
    var keys = ["uuid", "partUuid", "serial"];
    for (var i = 0; i < keys.length; i++) {
        if (typeof device[keys[i]] === "string" && device[keys[i]] !== "") return true;
    }
    return false;
}

function sameIdentity(expected, current) {
    if (!expected || !current || !expected.device || expected.device !== current.device) {
        return false;
    }
    var lookFields = ["kind", "label", "size", "model", "fsType"];
    for (var i = 0; i < lookFields.length; i++) {
        var lookKey = lookFields[i];
        var lookA = typeof expected[lookKey] === "string" ? expected[lookKey] : "";
        var lookB = typeof current[lookKey] === "string" ? current[lookKey] : "";
        if (lookA !== lookB) return false;
    }
    if (!!expected.removable !== !!current.removable) return false;
    // A drive shown before any identity was read is matched again by its
    // visible attributes; once one is known, the identity must stay the same.
    if (identityKnown(expected)) {
        var fields = ["uuid", "partUuid", "serial"];
        for (var j = 0; j < fields.length; j++) {
            var key = fields[j];
            var a = typeof expected[key] === "string" ? expected[key] : "";
            var b = typeof current[key] === "string" ? current[key] : "";
            if (a !== b) return false;
        }
    }
    if ((expected.mounted !== false) === (current.mounted !== false)) {
        var expectedName = typeof expected.name === "string" ? expected.name : "";
        var currentName = typeof current.name === "string" ? current.name : "";
        if (expectedName && currentName && expectedName !== currentName) return false;
    }
    return true;
}

function revalidateAction(action, expectedDevice, devices, labels) {
    var text = labels || {};
    if (!expectedDevice || !expectedDevice.device) {
        return {
            ok: false,
            reason: "missing",
            message: text.missing || "That device is no longer connected"
        };
    }
    var list = Array.isArray(devices) ? devices : [];
    var current = null;
    for (var i = 0; i < list.length; i++) {
        if (list[i] && list[i].device === expectedDevice.device) {
            current = list[i];
            break;
        }
    }
    if (!current) {
        return {
            ok: false,
            reason: "missing",
            message: text.missing || "That device is no longer connected"
        };
    }
    if (!sameIdentity(expectedDevice, current)) {
        return {
            ok: false,
            reason: "changed",
            message: text.changed || "That device changed before the action could run"
        };
    }
    if (action === "mount") {
        if (current.mounted !== false) {
            return {
                ok: false,
                reason: "already_mounted",
                message: text.alreadyMounted || "That device is already mounted"
            };
        }
    } else if (action === "unmount") {
        if (current.mounted === false) {
            return {
                ok: false,
                reason: "not_mounted",
                message: text.notMounted || "That device is not mounted"
            };
        }
        if (!current.unmountable) {
            return {
                ok: false,
                reason: "system",
                message: text.system || "System partitions cannot be unmounted"
            };
        }
    } else if (action === "eject") {
        if (!current.removable) {
            return {
                ok: false,
                reason: "not_removable",
                message: text.notRemovable || "Only removable devices can be ejected"
            };
        }
    }
    return { ok: true, device: current };
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        initialState: initialState,
        applySuccess: applySuccess,
        applyFailure: applyFailure,
        ordered: ordered,
        menuItems: menuItems,
        sidebarRows: sidebarRows,
        normalizeMountPath: normalizeMountPath,
        pathMatchesMount: pathMatchesMount,
        pathInMountpoints: pathInMountpoints,
        removedMountpoints: removedMountpoints,
        deviceCoversPath: deviceCoversPath,
        phoneCoversPath: phoneCoversPath,
        identitySnapshot: identitySnapshot,
        sameIdentity: sameIdentity,
        revalidateAction: revalidateAction
    };
}

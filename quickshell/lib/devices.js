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

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        initialState: initialState,
        applySuccess: applySuccess,
        applyFailure: applyFailure,
        ordered: ordered,
        menuItems: menuItems,
        sidebarRows: sidebarRows
    };
}

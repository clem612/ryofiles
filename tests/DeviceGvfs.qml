// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by device-gvfs.sh.
import QtQuick
import QtTest
import Quickshell
import Quickshell.Io
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 1280
        implicitHeight: 800
        MainWindow {
            id: main
            anchors.fill: parent
        }
    }

    Process {
        id: hostCommand
        command: ["sh", "-c", "true"]
        property bool finishedRun: true
        property int exitCode: 0
        onExited: (exitCode, exitStatus) => {
            hostCommand.exitCode = exitCode;
            hostCommand.finishedRun = true;
        }
        function run(script, arg) {
            finishedRun = false;
            exitCode = -1;
            command = ["sh", "-c", script, "sh", arg || ""];
            running = true;
        }
    }

    TestCase {
        when: main.usingBackend && main.devicesStatus === "ready"

        function runHost(script, arg) {
            hostCommand.run(script, arg);
            tryVerify(() => hostCommand.finishedRun);
            compare(hostCommand.exitCode, 0);
        }

        function sidebarRow(sidebar, path) {
            let found = null;
            (function walk(item) {
                if (item.objectName === "deviceRow" && item.device
                    && item.device.path === path) {
                    if (found === null) found = item;
                }
                const kids = item.children || [];
                for (let i = 0; i < kids.length; i++) walk(kids[i]);
            })(sidebar);
            return found;
        }

        function invokeBackend(fn) {
            let done = false;
            let ok = false;
            let res = null;
            let errMsg = "";
            let errCode = "";
            fn(
                result => { ok = true; res = result; done = true; },
                (msg, code, errResult) => { ok = false; errMsg = msg; errCode = code; res = errResult; done = true; }
            );
            tryVerify(() => done);
            return { ok: ok, result: res, error: errMsg, code: errCode };
        }

        function refreshDevicesNow() {
            main.refreshDevices();
            tryVerify(() => !main.devicesScanning, 2000);
        }

        function test_phone_storage_in_devices() {
            const root = Quickshell.env("GVFS_TEST_ROOT");
            const home = root + "/home";
            const phone = root + "/gvfs/mtp:host=Phone 2";
            const internalPath = phone + "/Internal shared storage";
            const sdPath = phone + "/SD card";
            const nestedPath = sdPath + "/photos";
            const sidebar = findChild(main, "ryofilesSidebar");
            verify(sidebar !== null, "sidebar missing");
            const deviceMenu = findChild(sidebar, "deviceMenu");
            const deviceMenuItems = findChild(sidebar, "deviceMenuItems");
            verify(deviceMenu !== null && deviceMenuItems !== null);

            // The connected but unmounted volume is discovered and mounted by
            // the pinned gio helper, then appears beside local devices.
            for (let i = 0; i < 40 && main.devices.length !== 3; i++) {
                refreshDevicesNow();
                wait(100);
            }
            tryVerify(() => main.devices.length === 3, 8000);
            runHost("test \"$(cat \"$1\")\" = \"mtp://Phone%202/\"", root + "/gio-mounts.log");
            // Let a complete volume listing observe the fresh mount so the
            // later removal is a real complete disconnect scan.
            wait(700);
            refreshDevicesNow();
            wait(300);
            refreshDevicesNow();
            const internal = main.devices.find(device => device.name === "Internal shared storage");
            const card = main.devices.find(device => device.name === "SD card");
            verify(internal && card, "phone storage rows missing");
            compare(internal.kind, "phone");
            compare(card.kind, "phone");
            compare(internal.path, internalPath);
            compare(card.path, sdPath);
            compare(internal.device, "gvfs:mtp:host=Phone 2/Internal shared storage");
            compare(card.device, "gvfs:mtp:host=Phone 2/SD card");
            compare(internal.fsType, "mtp");
            compare(internal.mounted, true);
            compare(internal.removable, false);
            compare(internal.unmountable, false);
            verify(internal.size.length > 0, "phone storage size missing");
            const internalDrive = sidebar.drives.find(row => row.device
                && row.device.path === internalPath);
            verify(internalDrive && internalDrive.glyph === "smartphone",
                "phone device glyph missing");
            verify(!main.devices.some(device => device.fsType === "smb"),
                "network GVfs mount listed as phone storage");

            // Sidebar rows offer open only, with no block-device actions.
            tryVerify(() => sidebarRow(sidebar, internalPath) !== null);
            const internalRow = sidebarRow(sidebar, internalPath);
            const cardRow = sidebarRow(sidebar, sdPath);
            verify(internalRow && cardRow, "phone sidebar rows missing");
            compare(internalRow.device.removable, false);
            compare(internalRow.device.unmountable, false);
            compare(sidebar.deviceMenuItems(internal).map(entry => entry.action).join(","),
                "openInNewTab");
            compare(findChild(internalRow, "deviceMount"), null);
            compare(findChild(internalRow, "deviceUnmount"), null);
            compare(findChild(internalRow, "deviceEject"), null);

            // The backend refuses block actions on GVfs identifiers without
            // touching UDisks.
            const blockActions = ["mount", "unmount", "eject"];
            for (let i = 0; i < blockActions.length; i++) {
                const action = blockActions[i];
                const result = invokeBackend((ok, fail) => {
                    if (action === "mount") Backend.mountDevice(internal.device, null, ok, fail);
                    else if (action === "unmount") Backend.unmountDevice(internal.device, null, ok, fail);
                    else Backend.ejectDevice(internal.device, null, ok, fail);
                });
                compare(result.ok, false);
                compare(result.code, "bad_path");
            }

            // Clicking a phone storage row opens it, and Refresh updates it.
            mouseClick(internalRow, internalRow.width / 2, internalRow.height / 2);
            tryCompare(main, "currentPath", internalPath);
            tryVerify(() => main.files.some(entry => entry.name === "note.txt"));
            tryVerify(() => main.files.some(entry => entry.name === "DCIM"));
            const internalTabId = main.activeTabId;
            runHost("printf 'fresh\\n' > \"$1\"", internalPath + "/fresh.txt");
            main.refreshFolder();
            tryVerify(() => main.files.some(entry => entry.name === "fresh.txt"));

            // Right-click offers only Open in New Tab, which opens the second
            // storage in a new tab.
            mouseClick(cardRow, cardRow.width / 2, cardRow.height / 2, Qt.RightButton);
            tryCompare(deviceMenu, "visible", true);
            compare(deviceMenuItems.items.map(entry => entry.action).join(","), "openInNewTab");
            deviceMenuItems.triggered(0);
            tryCompare(deviceMenu, "visible", false);
            tryCompare(main, "currentPath", sdPath);
            tryVerify(() => main.files.some(entry => entry.name === "card.txt"));
            compare(main.tabs.length, 2);

            // An active nested folder on one storage and an inactive tab on
            // the other both survive the first missing scan.
            main.navigate(nestedPath);
            tryCompare(main, "currentPath", nestedPath);
            tryVerify(() => main.files.some(entry => entry.name === "pic.jpg"));

            runHost("rm -f \"$1/monitor-events\" \"$1/gio-connected\"; rm -rf -- \"$1/gvfs/mtp:host=Phone 2\"", root);
            refreshDevicesNow();
            tryVerify(() => !main.devicesBusy && main.devices.length === 1);
            verify(!main.devices.some(device => device.kind === "phone"));
            compare(main.currentPath, nestedPath);
            verify(!main.activeTabUnavailable);

            // The second successful scan confirms the disconnect, returns the
            // active tab Home and marks the other phone tab unavailable.
            refreshDevicesNow();
            tryCompare(main, "currentPath", home);
            tryVerify(() => main.files.some(entry => entry.name === "Documents"));
            verify(!main.noticeIsError, main.notice);
            compare(main.notice, "Device disconnected");
            verify(!main.activeTabUnavailable);
            const internalTab = main.tabs.find(tab => tab.id === internalTabId);
            verify(internalTab && internalTab.unavailable, "inactive phone tab not marked unavailable");
            compare(internalTab.files.length, 0);

            // Reconnecting pushes GVfs volume and mount events, so both phone
            // rows return without a manual device refresh.
            runHost("touch \"$1/monitor-events\" \"$1/gio-connected\"", root);
            tryVerify(() => main.devices.length === 3, 5000);
            verify(main.devices.some(device => device.kind === "phone" && device.name === "Internal shared storage"),
                "reconnected phone storage missing");
            verify(main.devices.some(device => device.kind === "phone" && device.name === "SD card"),
                "reconnected phone SD card missing");
            verify(sidebarRow(sidebar, internalPath) !== null, "reconnected phone row missing");

            console.log("DeviceGvfs passed");
        }
    }
}

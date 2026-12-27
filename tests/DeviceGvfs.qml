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
            verify(card.size.length > 0, "SD card storage size missing");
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
            const freshPath = internalPath + "/fresh.txt";
            runHost("printf 'fresh\\n' > \"$1\"", freshPath);
            main.refreshFolder();
            tryVerify(() => main.files.some(entry => entry.name === "fresh.txt"));

            const opDialog = findChild(main, "operationDialog");
            const menu = findChild(main, "fileMenu");
            verify(menu && opDialog, "file menu or operation dialog missing");

            function contextItem(action) {
                return menu.items.find(entry => entry.action === action) || null;
            }

            function rightClickFile(name) {
                const box = findChild(main, "selectionBox");
                const index = main.shownFiles.findIndex(entry => entry.name === name);
                verify(index >= 0, "missing file " + name);
                box.view.positionViewAtIndex(index, main.detailsView ? ListView.Center : GridView.Center);
                tryVerify(() => !!box.view.itemAtIndex(index));
                wait(50);
                const hit = box.view.itemAtIndex(index).hitArea;
                mouseClick(hit, hit.width / 2, hit.height / 2, Qt.RightButton);
                tryCompare(menu, "visible", true);
            }

            function askDelete() {
                // A private headless compositor has no keyboard seat. Use
                // the same action there and exercise the key on offscreen.
                if (Quickshell.env("QT_QPA_PLATFORM") === "wayland" && !main.windowActive)
                    main.startOperation("trash", main.chosenPath);
                else
                    keyClick(Qt.Key_Delete);
            }

            // Phone storage refuses ordinary Trash and offers explicit
            // permanent delete instead of silently deleting or moving.
            let trashDone = false;
            let trashCode = "";
            let trashMessage = "";
            Backend.operation("trash", { path: freshPath }, (ok, code, message) => {
                compare(ok, false);
                trashCode = code;
                trashMessage = message;
                trashDone = true;
            });
            tryVerify(() => trashDone);
            compare(trashCode, "trash_unsupported");
            compare(trashMessage, "This location does not support moving items to Trash");
            verify(main.files.some(entry => entry.name === "fresh.txt"));

            rightClickFile("fresh.txt");
            compare(contextItem("trash"), null);
            const phoneDelete = contextItem("deletePhoneItem");
            verify(phoneDelete, "phone context delete missing");
            compare(phoneDelete.label, "Delete permanently");
            menu.trigger(menu.items.indexOf(phoneDelete));
            tryCompare(menu, "visible", false);
            tryCompare(opDialog, "opened", true);
            compare(main.operationKind, "deletePhoneItem");
            compare(opDialog.prompt, "Delete permanently");
            compare(opDialog.fieldLabel,
                "Permanently delete this item from phone storage? This cannot be undone.");
            compare(opDialog.undoable, false);
            compare(opDialog.paths.length, 1);
            compare(opDialog.paths[0], freshPath);
            opDialog.close();
            tryVerify(() => !opDialog.opened && !opDialog.visible);
            verify(main.files.some(entry => entry.name === "fresh.txt"));
            runHost("test -e \"$1\"", freshPath);

            // Delete on a selected phone item asks the same permanent
            // confirmation, removes it, and prunes the clipboard.
            main.setClipboard("copy", [freshPath]);
            verify(main.clipboard !== null);
            main.pickFile(freshPath, Qt.NoModifier);
            askDelete();
            tryCompare(opDialog, "opened", true);
            compare(main.operationKind, "deletePhoneItem");
            compare(opDialog.fieldLabel,
                "Permanently delete this item from phone storage? This cannot be undone.");
            verify(main.files.some(entry => entry.name === "fresh.txt"));
            opDialog.submit();
            tryVerify(() => !opDialog.visible);
            tryVerify(() => !main.files.some(entry => entry.name === "fresh.txt"));
            verify(!main.noticeIsError, main.notice);
            verify(main.clipboard === null, "deleted phone item stayed in clipboard");
            compare(main.undoLabel, "Undo");
            runHost("test ! -e \"$1\"", freshPath);

            // A folder on phone storage is removed recursively after confirm.
            const oldFolder = internalPath + "/Old Folder";
            rightClickFile("Old Folder");
            const folderDelete = contextItem("deletePhoneItem");
            verify(folderDelete, "phone folder delete missing");
            menu.trigger(menu.items.indexOf(folderDelete));
            tryCompare(menu, "visible", false);
            tryCompare(opDialog, "opened", true);
            compare(opDialog.paths.length, 1);
            compare(opDialog.paths[0], oldFolder);
            opDialog.submit();
            tryVerify(() => !opDialog.visible);
            tryVerify(() => !main.files.some(entry => entry.name === "Old Folder"));
            verify(!main.noticeIsError, main.notice);
            runHost("test ! -e \"$1\"", oldFolder);

            // Select all and permanently delete several phone items. The
            // task counts each item and the listing refreshes when it ends.
            const batchPath = internalPath + "/Batch";
            runHost("mkdir -p \"$1/Batch/Nested\"; chmod 700 \"$1\" \"$1/Batch\" \"$1/Batch/Nested\"; "
                + "printf '1\\n' > \"$1/Batch/f1.txt\"; printf '2\\n' > \"$1/Batch/f2.txt\"; "
                + "printf '3\\n' > \"$1/Batch/f3.txt\"; printf '4\\n' > \"$1/Batch/f4.txt\"; "
                + "printf '5\\n' > \"$1/Batch/f5.txt\"; printf 'deep\\n' > \"$1/Batch/Nested/deep.txt\"",
                internalPath);
            main.refreshFolder();
            tryVerify(() => main.files.some(entry => entry.name === "Batch"));
            main.navigate(batchPath);
            tryCompare(main, "currentPath", batchPath);
            tryVerify(() => main.files.length === 6 && main.shownFiles.length === 6);
            main.setClipboard("copy", [batchPath + "/f1.txt"]);
            verify(main.clipboard !== null);
            main.selectAll();
            compare(main.selectedPaths.length, 6);
            askDelete();
            tryCompare(opDialog, "opened", true);
            compare(main.operationKind, "deletePhoneItem");
            compare(opDialog.fieldLabel,
                "Permanently delete 6 items from phone storage? This cannot be undone.");
            compare(opDialog.paths.length, 6);
            const batchListing = main.lastListingId;
            opDialog.submit();
            tryVerify(() => !opDialog.visible);
            const batchTask = () => main.tasks.find(task =>
                task.kind === "deletePhoneItem" && task.total === 6);
            tryVerify(() => !!batchTask(), 2000);
            verify(batchTask() !== null, "phone batch task missing");
            compare(batchTask().label, "Deleting permanently");
            tryVerify(() => batchTask().finished);
            compare(batchTask().done, 6);
            compare(batchTask().failed, false);
            tryVerify(() => main.lastListingId > batchListing && main.files.length === 0);
            verify(!main.noticeIsError, main.notice);
            verify(main.clipboard === null, "batch-deleted phone item stayed in clipboard");
            compare(main.undoLabel, "Undo");
            runHost("test -z \"$(ls -A \"$1\")\"", batchPath);

            // While phone work runs, device polling and live refresh wait so
            // they do not contend with the single MTP session.
            verify(main.operationTouchesPhoneStorage([{ path: batchPath + "/from-phone", target: home }]),
                "phone source not detected");
            verify(main.operationTouchesPhoneStorage([{ paths: [batchPath + "/to-phone"], target: internalPath }]),
                "phone destination not detected");
            verify(!main.operationTouchesPhoneStorage([{ path: home, target: home }]),
                "local batch treated as phone storage");
            main._devicesRefreshPending = false;
            main._phoneOperations++;
            verify(main.phoneOperationActive, "phone work marker missing");
            const heldListing = main.lastListingId;
            main.refreshDevices();
            compare(main.devicesScanning, false);
            verify(main._devicesRefreshPending, "device scan was not deferred");
            runHost("printf 'held\\n' > \"$1/held.txt\"", batchPath);
            wait(400);
            compare(main.lastListingId, heldListing);
            main._phoneOperations--;
            verify(!main.phoneOperationActive, "phone work marker stuck");
            tryVerify(() => !main._devicesRefreshPending && !main.devicesScanning, 2000);
            tryVerify(() => main.files.some(entry => entry.name === "held.txt"), 2000);
            verify(main.lastListingId > heldListing, "live refresh did not resume");
            runHost("rm -f \"$1/held.txt\"", batchPath);
            main.refreshFolder();
            tryVerify(() => main.files.length === 0);
            main._devicesRefreshPending = false;

            // A failing item does not stop the remaining selected phone
            // items, and the failure is reported with the row still present.
            const partialPath = internalPath + "/Partial";
            runHost("mkdir -p \"$1/Locked\"; chmod 700 \"$1\"; "
                + "printf 'a\\n' > \"$1/p1.txt\"; printf 'b\\n' > \"$1/p2.txt\"; "
                + "printf 'c\\n' > \"$1/p3.txt\"; printf 'locked\\n' > \"$1/Locked/keep.txt\"; "
                + "chmod 500 \"$1/Locked\"", partialPath);
            main.navigate(internalPath);
            tryCompare(main, "currentPath", internalPath);
            main.refreshFolder();
            tryVerify(() => main.files.some(entry => entry.name === "Partial"));
            main.navigate(partialPath);
            tryCompare(main, "currentPath", partialPath);
            tryVerify(() => main.files.length === 4 && main.shownFiles.length === 4);
            main.selectAll();
            compare(main.selectedPaths.length, 4);
            askDelete();
            tryCompare(opDialog, "opened", true);
            compare(main.operationKind, "deletePhoneItem");
            compare(opDialog.fieldLabel,
                "Permanently delete 4 items from phone storage? This cannot be undone.");
            const partialListing = main.lastListingId;
            opDialog.submit();
            tryVerify(() => !opDialog.visible);
            const partialTask = () => main.tasks.find(task =>
                task.kind === "deletePhoneItem" && task.total === 4);
            tryVerify(() => !!partialTask() && partialTask().finished);
            compare(partialTask().done, 4);
            compare(partialTask().failed, true);
            const progress = findChild(main, "operationProgress");
            verify(progress !== null, "work progress missing");
            tryVerify(() => progress.implicitHeight > 0, 2000, "failed work stayed hidden");
            tryVerify(() => main.lastListingId > partialListing
                && main.files.length === 1 && main.files[0].name === "Locked");
            verify(main.noticeIsError, "partial phone delete failure not reported");
            compare(main.notice, "You do not have permission to write there");
            runHost("test -f \"$1/Locked/keep.txt\" && test ! -e \"$1/p1.txt\" && test ! -e \"$1/p2.txt\" && test ! -e \"$1/p3.txt\"", partialPath);
            main.navigate(internalPath);
            tryCompare(main, "currentPath", internalPath);
            tryVerify(() => !main.noticeIsError, main.notice);
            tryVerify(() => main.watchedPath === internalPath && !main._watchPending);
            runHost("chmod 700 \"$1/Locked\"; rm -rf -- \"$1\"", partialPath);

            // Clear finished work rows so the sidebar work panel does not
            // overlay the second storage row in taller styles.
            tryVerify(() => !main.tasks.some(task => !task.finished));
            main.clearCompletedTasks();
            tryVerify(() => main.tasks.length === 0);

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
            verify(main.pathsOnPhoneStorage([sdPath + "/card.txt"]),
                "SD card path not treated as phone storage");
            verify(main.operationTouchesPhoneStorage([{ path: sdPath + "/card.txt", target: internalPath }]),
                "cross-storage phone work not detected");

            // An active nested folder on one storage and an inactive tab on
            // the other both survive the first missing scan. Stop automatic
            // device polling so no timer scan can advance the disconnect
            // counter between the two manual scans below.
            main.navigate(nestedPath);
            tryCompare(main, "currentPath", nestedPath);
            tryVerify(() => main.files.some(entry => entry.name === "pic.jpg"));
            tryVerify(() => !main.devicesScanning, 2000);
            main._devicesRefreshPending = false;
            const pollTimer = findChild(main, "devicePollTimer");
            const eventTimer = findChild(main, "deviceEventTimer");
            verify(pollTimer && eventTimer, "device polling timers missing");
            pollTimer.stop();
            eventTimer.stop();
            main._missingDeviceMounts = {};

            // The fixture is a plain directory and removing it also fires
            // inotify. Keep this phase about the two device inventory scans.
            main._invalidateWatch();
            const unwatched = invokeBackend((ok, fail) => Backend.unwatchDir(ok, fail));
            verify(unwatched.ok, unwatched.error);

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

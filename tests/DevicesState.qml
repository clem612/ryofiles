// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by devices-state.sh.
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

        Process {
            id: stateWriter
            command: ["sh", "-c", "printf '%s\\n' \"$1\" > \"$2\"", "sh", "", ""]
            property bool exited: false
            property int code: -1
            running: false
            onExited: (exitCode, exitStatus) => {
                stateWriter.code = exitCode;
                stateWriter.exited = true;
            }
        }

        TestCase {
            when: main.usingBackend

            function writeStateFile(path, content) {
                stateWriter.command = ["sh", "-c", "printf '%s\\n' \"$1\" > \"$2\"", "sh", content, path];
                stateWriter.exited = false;
                stateWriter.code = -1;
                stateWriter.running = true;
                tryVerify(() => stateWriter.exited);
                compare(stateWriter.code, 0);
            }

            function setLsblkState(nextState) {
                writeStateFile(Quickshell.env("DEVICE_STATE_FILE"), nextState);
            }

            function hasSampleDisks(sidebar) {
                return sidebar.drives.some(row => row.label === "ryoku"
                    || row.label === "Basic data partition"
                    || row.path === "/mnt/storage");
            }

            function test_device_inventory_states() {
                const sidebar = findChild(main, "ryofilesSidebar");
                verify(sidebar !== null, "sidebar missing");
                verify(findChild(sidebar, "place-/mnt") !== null, "fork Network rail shortcut missing");

                // 1. Initial scan in flight shows loading state, never sample disks.
                compare(main.devicesStatus, "loading");
                const loadingRow = findChild(sidebar, "devicesStatusRow");
                verify(loadingRow !== null, "loading status row missing");
                compare(loadingRow.name, "Loading devices...");
                compare(loadingRow.enabled, false);
                verify(!hasSampleDisks(sidebar), "sample disks shown during loading");
                writeStateFile(Quickshell.env("DEVICE_RELEASE_FILE"), "go");

                // 2. Empty initial scan shows empty state and no sample disks.
                tryCompare(main, "devicesStatus", "empty");
                compare(main.devices.length, 0);
                const emptyRow = findChild(sidebar, "devicesStatusRow");
                verify(emptyRow !== null, "empty status row missing");
                compare(emptyRow.name, "No devices found");
                compare(emptyRow.enabled, false);
                compare(findChild(sidebar, "deviceRow"), null);
                verify(!hasSampleDisks(sidebar), "sample disks shown for empty inventory");

                // 3. Failure with no prior devices shows unavailable state.
                setLsblkState("fail");
                tryVerify(() => !main.devicesBusy);
                main.refreshDevices();
                tryCompare(main, "devicesStatus", "unavailable");
                compare(main.devices.length, 0);
                compare(main.devicesStale, false);
                verify(main.noticeIsError && main.notice !== "", "device error notice should appear");
                const unavailableRow = findChild(sidebar, "devicesStatusRow");
                verify(unavailableRow !== null, "unavailable status row missing");
                compare(unavailableRow.name, "Devices unavailable");
                compare(unavailableRow.enabled, false);
                verify(!hasSampleDisks(sidebar), "sample disks shown when unavailable");

                // 4. Successful scan recovers to ready and exposes device actions.
                setLsblkState("present");
                tryVerify(() => !main.devicesBusy);
                main.refreshDevices();
                tryCompare(main, "devicesStatus", "ready");
                compare(main.devices.length, 1);
                compare(main.devicesStale, false);
                compare(main.notice, "");
                const liveRow = findChild(sidebar, "deviceRow");
                verify(liveRow !== null && liveRow.enabled, "deviceRow should be enabled when ready");

                const deviceMenu = findChild(sidebar, "deviceMenu");
                verify(deviceMenu !== null, "deviceMenu missing");
                mouseClick(liveRow, liveRow.width / 2, liveRow.height / 2, Qt.RightButton);
                tryCompare(deviceMenu, "visible", true);

                // 5. Failed scan after a successful scan marks retained rows stale and disables actions.
                setLsblkState("fail");
                tryVerify(() => !main.devicesBusy);
                main.refreshDevices();
                tryCompare(main, "devicesStatus", "stale");
                compare(main.devicesStale, true);
                compare(main.devices.length, 1);
                tryCompare(deviceMenu, "visible", false);
                verify(main.noticeIsError && main.notice !== "", "stale error notice should appear");

                const staleStatus = findChild(sidebar, "devicesStatusRow");
                verify(staleStatus !== null, "stale status row missing");
                compare(staleStatus.name, "Devices unavailable");
                compare(staleStatus.note, "Stale");
                compare(staleStatus.enabled, false);

                const staleRow = findChild(sidebar, "deviceRow");
                verify(staleRow !== null, "retained device row missing when stale");
                compare(staleRow.enabled, false);
                compare(staleRow.note, "Stale");
                compare(sidebar.deviceMenuItems(main.devices[0]).length, 0);

                // Keyboard stepping skips disabled status/stale rows and reaches enabled Network row.
                const videosRow = findChild(sidebar, "place-~/Videos");
                const networkRow = findChild(sidebar, "place-/mnt");
                verify(videosRow !== null && networkRow !== null);
                videosRow.forceActiveFocus(Qt.TabFocusReason);
                sidebar.step(videosRow, 1);
                compare(networkRow.activeFocus, true);

                const mountConfirm = findChild(main, "mountConfirm");
                const ejectConfirm = findChild(main, "ejectConfirm");
                verify(mountConfirm !== null && ejectConfirm !== null);
                mouseClick(staleRow, staleRow.width / 2, staleRow.height / 2, Qt.RightButton);
                compare(deviceMenu.visible, false);
                mouseClick(staleRow);
                compare(mountConfirm.opened, false);
                main.requestMountDevice(main.devices[0]);
                compare(mountConfirm.opened, false);
                main.requestEjectDevice(main.devices[0]);
                compare(ejectConfirm.opened, false);

                // 6. Fresh scan clears stale state and re-enables device actions.
                setLsblkState("present");
                tryVerify(() => !main.devicesBusy);
                main.refreshDevices();
                tryCompare(main, "devicesStatus", "ready");
                compare(main.devicesStale, false);
                compare(main.notice, "");
                const recoveredRow = findChild(sidebar, "deviceRow");
                verify(recoveredRow !== null && recoveredRow.enabled, "deviceRow should re-enable after fresh scan");
                mouseClick(recoveredRow, recoveredRow.width / 2, recoveredRow.height / 2, Qt.RightButton);
                tryCompare(deviceMenu, "visible", true);
                deviceMenu.close();

                // 7. Removing the last drive transitions back to empty with no sample disks.
                setLsblkState("empty");
                tryVerify(() => !main.devicesBusy);
                main.refreshDevices();
                tryCompare(main, "devicesStatus", "empty");
                compare(main.devices.length, 0);
                compare(findChild(sidebar, "deviceRow"), null);
                verify(!hasSampleDisks(sidebar), "sample disks shown after last drive removed");
                verify(findChild(sidebar, "place-/mnt") !== null, "Network shortcut should remain in empty state");

                console.log("DevicesState passed");
                Qt.quit();
            }
        }
    }
}

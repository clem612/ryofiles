// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by device-polling-overlap.sh.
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
            id: fixtureWriter
            command: ["sh", "-c", "printf '%s\\n' \"$1\" > \"$2\"", "sh", "", ""]
            property bool exited: false
            property int code: -1
            running: false
            onExited: (exitCode, exitStatus) => {
                fixtureWriter.code = exitCode;
                fixtureWriter.exited = true;
            }
        }

        TestCase {
            when: main.usingBackend && main.devices.length === 1 && !main.devicesScanning

            function test_device_polling_overlap() {
                const root = Quickshell.env("POLL_TEST_ROOT");
                const usbMount = root + "/media/USB";
                const backupMount = root + "/media/BackupUSB";
                const mountConfirm = findChild(main, "mountConfirm");
                const ejectConfirm = findChild(main, "ejectConfirm");
                const pollTimer = findChild(main, "devicePollTimer");
                verify(mountConfirm !== null && ejectConfirm !== null && pollTimer !== null);
                // Drive the inventory explicitly so an extra periodic scan
                // cannot replace the identity-change notice with disconnect.
                pollTimer.stop();

                function writeFixture(name, content) {
                    fixtureWriter.command = ["sh", "-c", "printf '%s\\n' \"$1\" > \"$2\"", "sh", content, root + "/" + name];
                    fixtureWriter.exited = false;
                    fixtureWriter.code = -1;
                    fixtureWriter.running = true;
                    tryVerify(() => fixtureWriter.exited);
                    compare(fixtureWriter.code, 0);
                }

                // Enable 550 ms lsblk scan delay to match the RF-QA-015 reproduction.
                writeFixture("delay", "0.55");

                // Phase 1: Confirm Mount while a delayed inventory scan is running.
                const unmountedUsb = main.devices.find(d => d.device === "/dev/sdb1");
                verify(unmountedUsb && !unmountedUsb.mounted);
                main.requestMountDevice(unmountedUsb);
                tryVerify(() => mountConfirm.opened);
                main.refreshDevices();
                tryVerify(() => main.devicesScanning === true);
                verify(mountConfirm.text.indexOf("Refreshing devices") >= 0);
                mountConfirm.confirmed();
                mountConfirm.close();
                compare(main.notice, "Checking devices before mounting USB...");
                verify(!main.noticeIsError);

                tryCompare(main, "currentPath", usbMount, 6000);
                tryVerify(() => {
                    const d = main.devices.find(item => item.device === "/dev/sdb1");
                    return d && d.mounted && !main.devicesBusy;
                });
                compare(main.notice, "Mounted USB");

                // Phase 2: Request Unmount while a delayed inventory scan is running.
                main.refreshDevices();
                tryVerify(() => main.devicesScanning === true);
                const mountedUsb = main.devices.find(d => d.device === "/dev/sdb1");
                main.unmountDevice(mountedUsb);
                compare(main.notice, "Checking devices before unmounting USB...");
                tryVerify(() => {
                    const d = main.devices.find(item => item.device === "/dev/sdb1");
                    return d && !d.mounted && !main.devicesBusy;
                }, 6000);
                compare(main.notice, "Unmounted USB");
                tryVerify(() => main.currentPath !== usbMount);

                // Phase 3: Idle Mount control succeeds immediately.
                const unmountedAgain = main.devices.find(d => d.device === "/dev/sdb1");
                main.mountDevice(unmountedAgain);
                tryCompare(main, "currentPath", usbMount, 6000);
                tryVerify(() => !main.devicesBusy);

                // Phase 4: Confirm Eject while a delayed inventory scan is running (unchanged device).
                const usbForEject = main.devices.find(d => d.device === "/dev/sdb1");
                main.requestEjectDevice(usbForEject);
                tryVerify(() => ejectConfirm.opened);
                main.refreshDevices();
                tryVerify(() => main.devicesScanning === true);
                verify(ejectConfirm.text.indexOf("Refreshing devices") >= 0);
                ejectConfirm.confirmed();
                ejectConfirm.close();
                compare(main.notice, "Checking devices before ejecting USB...");
                tryVerify(() => !main.devices.some(d => d.device === "/dev/sdb1") && !main.devicesBusy, 6000);
                compare(main.notice, "Ejected USB");
                tryVerify(() => main.currentPath !== usbMount);

                // Phase 5: Confirm Eject during a delayed scan when /dev/sdb1 swaps identity mid-scan.
                writeFixture("delay", "0");
                writeFixture("state", "mounted");
                main.refreshDevices();
                tryVerify(() => {
                    const d = main.devices.find(item => item.device === "/dev/sdb1");
                    return d && d.label === "USB" && d.mounted && !main.devicesScanning;
                });

                writeFixture("delay", "0.55");
                const oldUsb = main.devices.find(d => d.device === "/dev/sdb1");
                main.requestEjectDevice(oldUsb);
                tryVerify(() => ejectConfirm.opened);
                main.refreshDevices();
                tryVerify(() => main.devicesScanning === true);
                writeFixture("state", "swapped_mounted");
                ejectConfirm.confirmed();
                ejectConfirm.close();
                compare(main.notice, "Checking devices before ejecting USB...");

                tryVerify(() => {
                    const d = main.devices.find(item => item.device === "/dev/sdb1");
                    return d && d.label === "BackupUSB" && !main.devicesBusy;
                }, 6000);
                verify(main.noticeIsError);
                compare(main.notice, "That device changed before the action could run");

                // Phase 6: An open confirmation dialog closes with explanation if a scan removes the device.
                writeFixture("delay", "0");
                const swappedUsb = main.devices.find(d => d.device === "/dev/sdb1");
                verify(swappedUsb && swappedUsb.label === "BackupUSB");
                main.requestEjectDevice(swappedUsb);
                tryVerify(() => ejectConfirm.opened);
                writeFixture("state", "ejected");
                main.refreshDevices();
                tryVerify(() => !ejectConfirm.opened && !main.devicesScanning);
                verify(main.noticeIsError);
                compare(main.notice, "That device is no longer connected");

                // Phase 7: Idle Eject control succeeds on BackupUSB.
                writeFixture("state", "swapped_mounted");
                main.refreshDevices();
                tryVerify(() => {
                    const d = main.devices.find(item => item.device === "/dev/sdb1");
                    return d && d.label === "BackupUSB" && !main.devicesScanning;
                });
                const backupDev = main.devices.find(d => d.device === "/dev/sdb1");
                main.requestEjectDevice(backupDev);
                tryVerify(() => ejectConfirm.opened);
                ejectConfirm.confirmed();
                ejectConfirm.close();
                tryVerify(() => !main.devices.some(d => d.device === "/dev/sdb1") && !main.devicesBusy, 6000);
                compare(main.notice, "Ejected BackupUSB");
                verify(!main.noticeIsError);
                verify(backupMount !== "");

                console.log("DevicePollingOverlap passed");
                Qt.quit();
            }
        }
    }
}

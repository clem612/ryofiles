// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by device-eject.sh.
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

        FileView {
            id: stateFile
            path: Quickshell.env("EJECT_TEST_ROOT") + "/state"
            blockWrites: true
            printErrors: false
        }

        TestCase {
            when: main.usingBackend && main.devices.length === 3

            function names() {
                return main.files.map(entry => entry.name);
            }

            function test_multi_partition_eject() {
                const root = Quickshell.env("EJECT_TEST_ROOT");
                const home = root + "/home";
                const usbMount = root + "/media/USB";
                const otherPhotos = root + "/media/Other/photos";
                const backupWork = root + "/media/Backup/work";
                const tabBar = findChild(main, "tabBar");
                verify(tabBar !== null, "tabBar missing");

                // Phase 1: Single-partition unmount on sdb1 leaves sibling sdb2 open,
                // while marking an inactive tab on sdb1 unavailable.
                const backupTabId = main.activeTabId;
                main.navigate(backupWork);
                tryCompare(main, "currentPath", backupWork);
                tryVerify(() => names().includes("note.txt"));

                const usbTabId = main.newTab(usbMount);
                tryCompare(main, "currentPath", usbMount);
                tryVerify(() => names().includes("usb.txt"));
                main.pickFile(usbMount + "/usb.txt", Qt.NoModifier);
                tryCompare(main, "selectedPath", usbMount + "/usb.txt");

                const siblingTabId = main.newTab(otherPhotos);
                tryCompare(main, "currentPath", otherPhotos);
                tryVerify(() => names().includes("pic.jpg"));
                tryCompare(main, "watchedPath", otherPhotos);

                const sdb1 = main.devices.find(device => device.device === "/dev/sdb1");
                verify(sdb1 && sdb1.mounted && sdb1.unmountable);
                main.unmountDevice(sdb1);
                tryVerify(() => {
                    const updated = main.devices.find(device => device.device === "/dev/sdb1");
                    return updated && !updated.mounted;
                });
                // Active sibling partition sdb2/photos stays open and unaffected.
                compare(main.currentPath, otherPhotos);
                verify(names().includes("pic.jpg"));
                compare(main.activeTabUnavailable, false);
                // Inactive tab on unmounted sdb1 is marked unavailable with stale rows cleared.
                const usbTabAfterUnmount = main.tabs.find(tab => tab.id === usbTabId);
                verify(usbTabAfterUnmount && usbTabAfterUnmount.unavailable);
                compare(usbTabAfterUnmount.files.length, 0);
                compare(usbTabAfterUnmount.selectedPaths.length, 0);
                // Unrelated drive tab stays healthy.
                const backupTabAfterUnmount = main.tabs.find(tab => tab.id === backupTabId);
                verify(backupTabAfterUnmount && !backupTabAfterUnmount.unavailable);
                verify(backupTabAfterUnmount.files.some(entry => entry.name === "note.txt"));

                // Phase 2: Remount sdb1 (which also recovers usbTabId), add an inactive tab
                // on sdb2/photos, and eject from sdb1 while active tab is on sdb2/photos.
                const unmountedSdb1 = main.devices.find(device => device.device === "/dev/sdb1");
                main.mountDevice(unmountedSdb1);
                tryVerify(() => {
                    const updated = main.devices.find(device => device.device === "/dev/sdb1");
                    return updated && updated.mounted;
                });
                tryCompare(main, "currentPath", usbMount);
                tryVerify(() => !main.tabs.find(tab => tab.id === usbTabId).unavailable);

                const inactiveOtherId = main.newTab(otherPhotos);
                tryCompare(main, "currentPath", otherPhotos);
                tryVerify(() => names().includes("pic.jpg"));
                main.pickFile(otherPhotos + "/pic.jpg", Qt.NoModifier);
                tryCompare(main, "selectedPath", otherPhotos + "/pic.jpg");

                main.selectTab(siblingTabId);
                main.navigate(otherPhotos);
                tryCompare(main, "currentPath", otherPhotos);
                tryVerify(() => names().includes("pic.jpg"));
                tryCompare(main, "watchedPath", otherPhotos);

                const mountedSdb1 = main.devices.find(device => device.device === "/dev/sdb1");
                const ejectConfirm = findChild(main, "ejectConfirm");
                verify(ejectConfirm !== null);
                main.requestEjectDevice(mountedSdb1);
                tryVerify(() => ejectConfirm.opened);
                ejectConfirm.confirmed();
                ejectConfirm.close();

                // Active tab on sibling partition nested folder returns Home cleanly.
                tryVerify(() => !main.devices.some(device => device.device === "/dev/sdb1" || device.device === "/dev/sdb2"));
                tryCompare(main, "currentPath", home);
                tryVerify(() => names().includes("Documents"));
                verify(!main.noticeIsError, main.notice);
                compare(main.notice, "Ejected USB");
                compare(main.activeTabUnavailable, false);

                // Inactive tabs on both partitions of the ejected drive are unavailable and empty.
                const inactiveOther = main.tabs.find(tab => tab.id === inactiveOtherId);
                verify(inactiveOther && inactiveOther.unavailable);
                compare(inactiveOther.files.length, 0);
                compare(inactiveOther.selectedPaths.length, 0);
                const unavailableStripTab = findChild(tabBar, "tab-" + inactiveOtherId);
                verify(unavailableStripTab !== null);
                compare(unavailableStripTab.unavailable, true);

                const inactiveUsb = main.tabs.find(tab => tab.id === usbTabId);
                verify(inactiveUsb && inactiveUsb.unavailable);
                compare(inactiveUsb.files.length, 0);

                // Unrelated drive tab remains intact.
                const backupAfterEject = main.tabs.find(tab => tab.id === backupTabId);
                verify(backupAfterEject && !backupAfterEject.unavailable);
                verify(backupAfterEject.files.some(entry => entry.name === "note.txt"));

                // Switching to an unavailable tab keeps the pane empty with a clear notice
                // instead of showing stale rows or reading an underlying directory.
                main.selectTab(inactiveOtherId);
                tryCompare(main, "activeTabId", inactiveOtherId);
                compare(main.currentPath, otherPhotos);
                compare(main.activeTabUnavailable, true);
                compare(main.files.length, 0);
                compare(main.canCreate, false);
                compare(main.statusText, "Unavailable");
                verify(main.noticeIsError);
                compare(main.notice, "This folder is no longer available");

                // Unrelated drive tab still works cleanly when selected.
                main.selectTab(backupTabId);
                tryCompare(main, "currentPath", backupWork);
                tryVerify(() => names().includes("note.txt"));
                verify(!main.noticeIsError, main.notice);
                main.setClipboard("copy", [backupWork + "/note.txt"]);

                // Switching back to the unavailable tab preserves its unavailable notice,
                // disables paste in the context menu, and navigating away clears the state.
                main.selectTab(inactiveOtherId);
                tryCompare(main, "activeTabId", inactiveOtherId);
                compare(main.activeTabUnavailable, true);
                compare(main.files.length, 0);
                verify(main.noticeIsError);
                const pane = findChild(main, "fileListPane");
                const fileMenu = findChild(main, "fileMenu");
                verify(pane !== null && fileMenu !== null);
                main.showContextMenu("", pane, 10, 10);
                compare(fileMenu.canPaste, false);
                fileMenu.visible = false;
                main.navigate(home);
                tryCompare(main, "currentPath", home);
                tryVerify(() => !main.activeTabUnavailable && names().includes("Documents"));
                verify(!main.noticeIsError, main.notice);

                // Phase 3: Ejecting via an unmounted sibling (sdb1) also moves an active tab
                // off the mounted sibling (sdb2/photos) and returns Home cleanly.
                stateFile.setText("sdb1_unmounted\n");
                main.refreshDevices();
                tryVerify(() => {
                    const s1 = main.devices.find(device => device.device === "/dev/sdb1");
                    const s2 = main.devices.find(device => device.device === "/dev/sdb2");
                    return s1 && !s1.mounted && s2 && s2.mounted;
                });
                main.navigate(otherPhotos);
                tryCompare(main, "currentPath", otherPhotos);
                tryVerify(() => names().includes("pic.jpg"));
                const unmountedTarget = main.devices.find(device => device.device === "/dev/sdb1");
                main.requestEjectDevice(unmountedTarget);
                tryVerify(() => ejectConfirm.opened);
                ejectConfirm.confirmed();
                ejectConfirm.close();
                tryVerify(() => !main.devices.some(device => device.device === "/dev/sdb2"));
                tryCompare(main, "currentPath", home);
                tryVerify(() => names().includes("Documents"));
                verify(!main.noticeIsError, main.notice);

                console.log("DeviceEject passed");
                Qt.quit();
            }
        }
    }
}

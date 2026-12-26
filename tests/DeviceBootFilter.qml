// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by device-boot-filter.sh.
import QtQuick
import QtTest
import Quickshell
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 1280
        implicitHeight: 800
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.usingBackend && main.devicesStatus === "ready"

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

            function collectDeviceRows(item, out) {
                if (!item) return;
                if (item.objectName === "deviceRow") {
                    out.push(item);
                }
                const kids = item.children || [];
                for (let i = 0; i < kids.length; i++) {
                    collectDeviceRows(kids[i], out);
                }
            }

            function test_boot_filter_and_safety_checks() {
                const sidebar = findChild(main, "ryofilesSidebar");
                verify(sidebar !== null, "sidebar missing");

                // Only /, /dev/sdb1, and /dev/sdc1 should be visible.
                compare(main.devices.length, 3);
                const devs = main.devices.map(d => d.device);
                verify(devs.includes("/dev/nvme0n1p3"), "root partition should be listed");
                verify(devs.includes("/dev/sdb1"), "removable USB partition should be listed");
                verify(devs.includes("/dev/sdc1"), "removable Data partition should be listed");
                verify(!devs.includes("/dev/nvme0n1p1"), "ext4 /boot must stay hidden");
                verify(!devs.includes("/dev/nvme0n1p2"), "/efi must stay hidden");
                verify(!devs.includes("/dev/nvme0n1p4"), "unmounted system partition must stay hidden");
                verify(!devs.includes("/dev/sdb2"), "EFI 0xef partition must stay hidden");
                verify(!devs.includes("/dev/sdc2"), "removable /boot partition must stay hidden");

                // Rendered sidebar rows must match the filtered device list.
                let rows = [];
                tryVerify(() => {
                    rows = [];
                    collectDeviceRows(sidebar, rows);
                    return rows.length === 3;
                });
                const renderedPaths = rows.map(r => r.place ? r.place.path : "").sort();
                const expectedPaths = main.devices.map(d => d.path).sort();
                verify(renderedPaths.join("\n") === expectedPaths.join("\n"),
                    "sidebar rows " + renderedPaths.join(", ") + " != " + expectedPaths.join(", "));
                verify(!renderedPaths.includes("/boot"), "sidebar rendered /boot row");
                verify(!renderedPaths.includes("/efi"), "sidebar rendered /efi row");

                // Root partition cannot be unmounted.
                const rootDev = main.devices.find(d => d.device === "/dev/nvme0n1p3");
                compare(rootDev.unmountable, false);
                const rootUnmount = invokeBackend((ok, fail) => Backend.unmountDevice("/dev/nvme0n1p3", null, ok, fail));
                compare(rootUnmount.ok, false);
                compare(rootUnmount.code, "device_system_mount");

                // Hidden boot/system partitions stay refused directly by backend.
                const hiddenTargets = ["/dev/nvme0n1p1", "/dev/nvme0n1p2", "/dev/nvme0n1p4", "/dev/sdc2"];
                for (let i = 0; i < hiddenTargets.length; i++) {
                    const target = hiddenTargets[i];
                    const m = invokeBackend((ok, fail) => Backend.mountDevice(target, null, ok, fail));
                    compare(m.ok, false);
                    compare(m.code, "device_system");
                    const u = invokeBackend((ok, fail) => Backend.unmountDevice(target, null, ok, fail));
                    compare(u.ok, false);
                    compare(u.code, "device_system");
                    const e = invokeBackend((ok, fail) => Backend.ejectDevice(target, null, ok, fail));
                    compare(e.ok, false);
                    compare(e.code, "device_system");
                }

                // Ejecting sdc1 checks full drive inventory and refuses because hidden sdc2 holds /boot.
                const sdc1 = main.devices.find(d => d.device === "/dev/sdc1");
                verify(sdc1 && sdc1.removable);
                const sdcEject = invokeBackend((ok, fail) => Backend.ejectDevice("/dev/sdc1", null, ok, fail));
                compare(sdcEject.ok, false);
                compare(sdcEject.code, "device_system_mount");

                // Ejecting sdb1 through the UI unmounts both sdb1 and hidden 0xef sdb2 and powers off sdb.
                const sdb1 = main.devices.find(d => d.device === "/dev/sdb1");
                verify(sdb1 && sdb1.removable);
                main.requestEjectDevice(sdb1);
                const ejectConfirm = findChild(main, "ejectConfirm");
                verify(ejectConfirm !== null);
                tryCompare(ejectConfirm, "opened", true);
                main.ejectDevice(main.ejectTarget);
                ejectConfirm.close();
                tryVerify(() => !main.devices.some(d => d.device === "/dev/sdb1"));
                compare(main.notice, "Ejected USB");

                console.log("DeviceBootFilter passed");
                Qt.quit();
            }
        }
    }
}

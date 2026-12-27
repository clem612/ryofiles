// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by update-install-type.sh.
import QtQuick
import QtTest
import Quickshell
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 640
        implicitHeight: 600
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.usingBackend
            property string phase: Quickshell.env("UPDATE_PHASE")

            function test_install_type() {
                // The fork builds Settings only when first asked for it.
                main.openSettings(2);
                const settingsWin = main.settingsWindow;
                verify(settingsWin !== null, "settings window missing");
                settingsWin.visible = true;
                settingsWin.currentTab = 2;
                tryCompare(settingsWin, "visible", true);

                const toggle = findChild(settingsWin, "autoUpdateToggle");
                const button = findChild(settingsWin, "updateActionButton");
                verify(toggle !== null && button !== null, "update controls missing");
                tryVerify(() => Updater._infoSettled, 8000);

                if (phase === "system-package") {
                    compare(Updater.installState, "system_install");
                    verify(Updater.optedOut);
                    verify(Updater.packageManaged);
                    verify(Updater.installUnavailable);
                    compare(settingsWin.updateAutoCheckLabel(), "Package managed");
                    compare(settingsWin.updateStatusBadge(), "Package managed");
                    verify(settingsWin.updateStatusText().includes("package manager"));
                    verify(!toggle.enabled);
                    verify(!button.enabled);
                } else if (phase === "user-optout") {
                    compare(Updater.installState, "user");
                    verify(Updater.optedOut);
                    verify(!Updater.packageManaged);
                    verify(!Updater.installUnavailable);
                    compare(settingsWin.updateAutoCheckLabel(), "Opted out");
                    compare(settingsWin.updateStatusBadge(), "Opted out");
                    verify(settingsWin.updateStatusText().includes("RYOFILES_AUTOUPDATE=0"));
                    verify(!toggle.enabled);
                    verify(!button.enabled);
                } else if (phase === "system-no-env") {
                    compare(Updater.installState, "system_install");
                    verify(!Updater.optedOut);
                    verify(Updater.packageManaged);
                    verify(Updater.installUnavailable);
                    compare(settingsWin.updateAutoCheckLabel(), "Package managed");
                    compare(settingsWin.updateStatusBadge(), "Package managed");
                    verify(settingsWin.updateStatusText().includes("package manager"));
                    verify(!toggle.enabled);
                    verify(!button.enabled);
                } else {
                    fail("unknown phase " + phase);
                }

                // Give the startup poll a chance to fire if the classification
                // failed to keep it off; the shell script checks the call log.
                wait(600);
                console.log("UpdateInstallType " + phase + " passed");
                Qt.quit();
            }
        }
    }
}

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

        SignalSpy {
            id: backendTransitions
            target: Backend
            signalName: "readyChanged"
        }

        TestCase {
            when: main.usingBackend
            property string phase: Quickshell.env("UPDATE_PHASE")

            function test_install_type() {
                // A shortcut can arrive while the menu is still warming the panel.
                verify(main.settingsWindow === null);
                if (phase === "unstable")
                    main.warmSettings();
                main.openSettings(2);
                tryVerify(() => main.settingsWindow !== null, 5000, "settings window missing");
                const settingsWin = main.settingsWindow;
                tryCompare(settingsWin, "visible", true);
                compare(settingsWin.currentTab, 2);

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
                } else if (phase === "stable" || phase === "unstable") {
                    compare(Updater.installState, "user");
                    compare(Updater.releaseChannel, phase);
                    verify(settingsWin.updateVersionTitle().endsWith("(" + phase + ")"));
                    verify(Updater.optedOut);
                    verify(!button.enabled);
                    // A new window can receive the prior window's completion.
                    // A check that found no newer release has no target at all.
                    tryCompare(Backend, "ready", true);
                    backendTransitions.clear();
                    const done = { state: "done" };
                    if (phase === "stable")
                        done.to = Config.version;
                    Updater._handleStatus({ ok: true, result: done });
                    compare(Updater.lastCheckState, "up_to_date");
                    compare(main.notice, done.to ? "Updated to " + Config.version : "Already up to date");
                } else if (phase === "user-optout") {
                    compare(Updater.releaseChannel, "");
                    compare(settingsWin.updateVersionTitle(), "Version " + Config.version);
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

                // Observe past both the startup poll and, for completion
                // receipts, the updater's 1500 ms delayed shell reload.
                const completion = phase === "stable" || phase === "unstable";
                wait(completion ? 1800 : 600);
                if (completion) {
                    compare(backendTransitions.count, 0, "The loaded version must keep its backend");
                    verify(main.settingsWindow === settingsWin && settingsWin.visible);
                }
                console.log("UpdateInstallType " + phase + " passed");
                Qt.quit();
            }
        }
    }
}

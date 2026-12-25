// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by backend-exit-recovery.sh.
import QtQuick
import QtTest
import Quickshell
import Quickshell.Io
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 900
        implicitHeight: 650
        MainWindow {
            id: main
            anchors.fill: parent
        }

        FileView {
            id: failFile
            path: Quickshell.env("BACKEND_RESTART_ROOT") + "/fail-count"
            blockWrites: true
            printErrors: false
        }

        Process {
            id: shellRunner
            command: ["sh", "-c", ""]
            property bool done: false
            property int code: -1
            running: false
            onExited: (exitCode, exitStatus) => {
                shellRunner.code = exitCode;
                shellRunner.done = true;
            }
        }

        TestCase {
            when: Quickshell.env("BACKEND_RESTART_PHASE") !== ""
            property string phase: Quickshell.env("BACKEND_RESTART_PHASE")
            property string root: Quickshell.env("BACKEND_RESTART_ROOT")
            property string home: root + "/home/Documents"

            function runShell(script, arg1 = "") {
                shellRunner.command = ["sh", "-c", script, "sh", arg1];
                shellRunner.done = false;
                shellRunner.code = -1;
                shellRunner.running = true;
                tryVerify(() => shellRunner.done);
                compare(shellRunner.code, 0);
            }

            function homeNames() {
                return main.files.map(file => file.name);
            }

            function waitForHome() {
                tryVerify(() => main.usingBackend && main.currentPath === home
                    && homeNames().includes("alpha.txt"), 12000);
                tryVerify(() => main.watchedPath === home, 6000);
            }

            function waitForListingAdvance(before) {
                tryVerify(() => main.lastListingId > before && main.usingBackend
                    && main.currentPath === home
                    && homeNames().includes("alpha.txt"), 12000);
                tryVerify(() => main.watchedPath === home, 6000);
            }

            function test_backend_restart() {
                if (phase === "normal") {
                    waitForHome();
                    verify(!main.noticeIsError);
                    const live = home + "/live-normal.txt";
                    runShell('printf live > "$1"', live);
                    tryVerify(() => homeNames().includes("live-normal.txt"), 6000);
                } else if (phase === "exhausted") {
                    // Seven early exits must stop after the three-restart guard,
                    // not keep launching forever.
                    tryVerify(() => Backend.restartStopped === true, 15000);
                    verify(main.noticeIsError);
                    compare(main.notice, "Backend stopped after repeated failures");
                    compare(Backend._restarts, 3);
                    const stage = findChild(main, "stage");
                    verify(stage !== null);
                    const retry = findChild(stage.front, "backendRetryButton");
                    verify(retry !== null && retry.visible);
                    compare(retry.text, "Retry");

                    // A mutation submitted while the backend is down fails
                    // honestly and is never replayed after Retry.
                    let op = null;
                    Backend.operation("createFile",
                        { path: home, name: "ghost.txt" },
                        (ok, code, message) => { op = { ok: ok, code: code, message: message }; });
                    tryVerify(() => op !== null);
                    compare(op.ok, false);
                    compare(op.code, "backend_exit");
                    compare(op.message, "Backend exited");

                    failFile.setText("0\n");
                    wait(150);
                    retry.clicked();
                    waitForHome();
                    verify(!homeNames().includes("ghost.txt"));
                    runShell('test ! -e "$1"', home + "/ghost.txt");

                    // Live refresh works again once the recovered backend is healthy.
                    const live = home + "/live-recovered.txt";
                    runShell('printf live > "$1"', live);
                    tryVerify(() => homeNames().includes("live-recovered.txt"), 6000);
                    verify(!main.noticeIsError);
                } else if (phase === "reset") {
                    // One early exit recovers on the next launch; a successful
                    // listing reply and stable run reset the retry budget so
                    // later crashes each recover again.
                    waitForHome();
                    for (let i = 0; i < 3; i++) {
                        const before = main.lastListingId;
                        runShell('kill "$(cat "$1/backend.pid")"', root);
                        waitForListingAdvance(before);
                        verify(!main.noticeIsError);
                    }
                } else {
                    fail("unknown phase " + phase);
                }
                console.log("BackendExitRecovery " + phase + " passed");
                Qt.quit();
            }
        }
    }
}

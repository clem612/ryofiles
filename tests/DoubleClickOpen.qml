// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by double-click-open.sh.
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
        function run(script, arg, extra) {
            finishedRun = false;
            exitCode = -1;
            command = ["sh", "-c", script, "sh", arg || "", extra || ""];
            running = true;
        }
    }

    TestCase {
        when: main.usingBackend
        readonly property string root: Quickshell.env("DOUBLE_CLICK_ROOT")
        readonly property string docs: Quickshell.env("HOME") + "/Documents"

        function runHost(script, arg = "", extra = "") {
            hostCommand.run(script, arg, extra);
            tryVerify(() => hostCommand.finishedRun);
            compare(hostCommand.exitCode, 0);
        }

        function waitForOpen(expected, count) {
            const script = "for i in $(seq 1 120); do "
                + "[ -f \"$1/opens.log\" ] && [ \"$(wc -l < \"$1/opens.log\")\" -ge "
                + count + " ] && break; sleep 0.05; done; "
                + "test \"$(wc -l < \"$1/opens.log\" 2>/dev/null)\" -eq " + count
                + " && tail -n 1 \"$1/opens.log\" | grep -Fqx -- \"$2\"";
            runHost(script, root, expected);
        }

        function checkOpenCount(count) {
            runHost("test \"$(wc -l < \"$1/opens.log\" 2>/dev/null)\" -eq " + count, root);
        }

        function hitFor(name) {
            const index = main.shownFiles.findIndex(entry => entry.name === name);
            verify(index >= 0, "missing item " + name);
            const view = main.detailsView ? main.activeListing.rows : main.activeListing;
            view.positionViewAtIndex(index,
                main.detailsView ? ListView.Center : GridView.Center);
            wait(50);
            const item = view.itemAtIndex(index);
            verify(item && item.hitArea, "missing hit area for " + name);
            return item.hitArea;
        }

        function doubleClick(name, modifiers = Qt.NoModifier) {
            const hit = hitFor(name);
            mouseDoubleClickSequence(hit, hit.width / 2, hit.height / 2,
                Qt.LeftButton, modifiers);
        }

        function openAndWait(name, expected, count) {
            main.setNotice("", false);
            doubleClick(name);
            waitForOpen(expected, count);
            tryVerify(() => main.notice.indexOf("Opened ") === 0);
            compare(main.noticeIsError, false);
        }

        function visitAndWait(name, path, count) {
            doubleClick(name);
            tryVerify(() => main.currentPath === path && main.files.length === count && !main.updateBusy);
        }

        function backToDocs() {
            main.navigate(docs);
            tryVerify(() => main.currentPath === docs && main.files.length === 6);
        }

        function test_double_click_open() {
            tryVerify(() => main.currentPath === docs && main.files.length === 6);
            // With "open here" off, text files use the desktop handler path
            // that RF-QA-028 fixes. The fork's default open-here behavior has
            // its own coverage.
            Config.setOpenHere(false);
            const desktop = root + "/data/applications/test-editor.desktop";
            let opens = 0;

            // List, Grid and Details each open a regular file through the
            // guarded backend open operation.
            for (const layout of [1, 0, Config.detailsLayout]) {
                main.chooseLayout(layout);
                wait(150);
                openAndWait("note.txt", "open " + docs + "/note.txt", ++opens);
            }

            main.chooseLayout(1);
            wait(150);
            openAndWait("empty.txt", "launch " + desktop + " " + docs + "/empty.txt", ++opens);

            // Modifier double-clicks keep their selection behavior and do not
            // open the file.
            for (const modifier of [Qt.ControlModifier, Qt.ShiftModifier]) {
                main.setNotice("", false);
                doubleClick("linked.txt", modifier);
                wait(300);
                compare(main.notice, "");
                checkOpenCount(opens);
            }

            // Folders and links to folders navigate in place, without opening
            // anything through GIO.
            visitAndWait("folder", docs + "/folder", 1);
            backToDocs();
            visitAndWait("folder-link", docs + "/folder-link", 1);
            backToDocs();
            checkOpenCount(opens);

            // A link to a file opens its resolved target.
            openAndWait("file-link", "open " + docs + "/linked.txt", ++opens);
            console.log("DoubleClickOpen passed");
            Qt.quit();
        }
    }
}

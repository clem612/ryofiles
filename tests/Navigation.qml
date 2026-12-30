// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import QtQuick
import QtTest
import Quickshell
import Quickshell.Io
import "Singletons"
import "lib/protocol.js" as Protocol

ShellRoot {
    FloatingWindow {
        implicitWidth: 950
        implicitHeight: 680

        MainWindow {
            id: main
            anchors.fill: parent
        }

        FileView {
            id: releaseFile
            blockWrites: true
            printErrors: false
        }

        Process {
            id: changeMode
        }

        Case {
            id: test
            when: main.usingBackend
            readonly property string docs: Quickshell.env("HOME") + "/Documents"
            property var replies: new Set()

            Connections {
                target: Backend
                function onListing(id, path, entries, unsupportedNames) {
                    test.replies.add(id);
                }
                function onFailed(code, message, kind, id) {
                    if (kind === "listDir" || kind === "listTrash") test.replies.add(id);
                }
            }

            function waitReply(id) {
                verify(id > 0, "expected a listing request");
                tryVerify(() => replies.has(id));
            }

            function visit(path) {
                waitReply(main.navigate(path));
                compare(main.currentPath, path);
                verify(!main.noticeIsError, main.notice);
            }

            function failVisit(path, expectedNotice = "There is no folder at that path") {
                const before = main.currentPath;
                const history = main.history.slice();
                const index = main.historyIndex;
                const files = main.files;
                waitReply(main.navigate(path));
                compare(main.currentPath, before);
                compare(main.history, history);
                compare(main.historyIndex, index);
                compare(main.files, files);
                compare(main.notice, expectedNotice);
            }

            function chmod(mode, path) {
                changeMode.command = ["chmod", mode, path];
                changeMode.running = true;
                tryCompare(changeMode, "running", false);
            }

            function release(name, id) {
                releaseFile.path = Quickshell.env("NAV_RELEASE_DIR") + "/" + name;
                releaseFile.setText(name + ":" + id);
                waitReply(id);
            }

            function test_navigation() {
                const alpha = docs + "/alpha";
                const beta = docs + "/beta";
                const empty = docs + "/empty";
                const blocked = docs + "/blocked";

                if (Quickshell.env("NAV_PHASE") === "restore") {
                    compare(main.currentPath, alpha);
                    compare(main.history.slice(-2), [alpha, beta]);
                    compare(main.historyIndex, main.history.length - 2);
                    waitReply(main.goForward());
                    compare(main.currentPath, beta);
                    console.log("Navigation restore passed");
                    Qt.quit();
                    return;
                }

                compare(main.currentPath, docs);
                visit(alpha);
                visit(beta);
                main.pickFile(beta + "/beta.txt", Qt.NoModifier);
                failVisit(docs + "/missing-one");
                failVisit(docs + "/missing-two");
                failVisit(blocked, "This folder cannot be opened");
                compare(main.selectedPath, beta + "/beta.txt");

                waitReply(main.goBack());
                compare(main.currentPath, alpha);
                failVisit(docs + "/missing-with-forward");
                compare(main.history, [docs, alpha, beta]);
                waitReply(main.goForward());
                compare(main.currentPath, beta);

                chmod("000", alpha);
                waitReply(main.goBack());
                compare(main.currentPath, beta);
                compare(main.historyIndex, 2);
                compare(main.notice, "This folder cannot be opened");
                chmod("700", alpha);
                waitReply(main.goBack());
                compare(main.currentPath, alpha);
                visit(empty);
                compare(main.files.length, 0);
                compare(main.history, [docs, alpha, empty]);
                waitReply(main.navigate(empty + "/."));
                compare(main.history, [docs, alpha, empty]);

                const first = main.activeTabId;
                const openInFirst = main.navigate(docs + "/held-success");
                compare(main.currentPath, empty);
                const second = main.newTab();
                main.selectTab(first);
                // Returning to this tab can reread its visible folder while
                // the requested destination is still waiting. It must keep
                // the navigation, even across another switch.
                waitReply(main.refreshListing());
                compare(main.currentPath, empty);
                compare(main._tabListingPending[first].id, openInFirst);
                main.selectTab(second);
                release("held-success", openInFirst);
                compare(main.currentPath, empty);
                const background = main.tabs.find(tab => tab.id === first);
                compare(background.path, docs + "/held-success");
                compare(background.history, [docs, alpha, empty, background.path]);
                compare(background.historyIndex, 3);

                main.selectTab(first);
                const failInFirst = main.navigate(docs + "/held-missing");
                main.selectTab(second);
                release("held-missing", failInFirst);
                verify(!main.noticeIsError, main.notice);
                main.selectTab(first);
                compare(main.notice, "There is no folder at that path");
                compare(main.currentPath, background.path);

                const olderSuccess = main.navigate(docs + "/held-late-success");
                visit(alpha);
                release("held-late-success", olderSuccess);
                compare(main.currentPath, alpha);
                verify(!main.history.includes(docs + "/held-late-success"));

                const olderFailure = main.navigate(docs + "/held-late-missing");
                visit(empty);
                release("held-late-missing", olderFailure);
                verify(!main.noticeIsError, main.notice);

                main.selectTab(second);
                const closed = main.navigate(docs + "/held-close");
                main.closeTab(second);
                release("held-close", closed);
                compare(main.activeTabId, first);
                compare(main.currentPath, empty);
                compare(main.tabs.length, 1);

                const wrongTab = main.newTab(blocked);
                tryVerify(() => main.noticeIsError);
                compare(main.activeTabId, wrongTab);
                compare(main.currentPath, empty);
                compare(main.history, [empty]);
                main.closeTab(wrongTab);

                // Locally rejected requests still retire their listing slot.
                const oversized = docs + "/" + "x".repeat(Protocol.maxRequestCodeUnits);
                waitReply(main.navigate(oversized));
                compare(main.currentPath, empty);
                compare(main.notice, "Request too large");

                visit(alpha);
                visit(beta);
                waitReply(main.goBack());
                failVisit(docs + "/missing-before-save");
                main.saveSession();
                console.log("Navigation passed");
                Qt.quit();
            }
        }
    }
}

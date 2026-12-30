// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by live-refresh.sh.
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

        Process {
            id: writer
            command: ["sh", "-c", "printf 'changed longer content' > \"$1\"", "sh", ""]
            property string target: ""
            property bool exited: false
            property int code: -1
            running: false
            onExited: code => {
                writer.code = code;
                writer.exited = true;
            }
        }

        Case {
            when: main.usingBackend && main.files.length >= 2
            property var viewMenu

            function names() {
                return main.files.map(file => file.name);
            }

            function runExternal(script, ...args) {
                writer.command = ["sh", "-c", script, "sh", ...args];
                writer.exited = false;
                writer.running = true;
                tryVerify(() => writer.exited);
                compare(writer.code, 0);
            }

            function runOperation(cmd, fields) {
                let ok = false;
                Backend.operation(cmd, fields, (success, code, message) => {
                    ok = success;
                    if (!success) console.warn("test operation failed", cmd, code, message);
                });
                tryVerify(() => ok);
            }

            function test_live_refresh() {
                const root = main.currentPath;
                const sub = root + "/sub";
                tryVerify(() => main.watchedPath === root);
                wait(250);

                // 1. A file created outside the app appears without Refresh.
                main.pickFile(root + "/alpha.txt", Qt.NoModifier);
                tryCompare(main, "selectedPath", root + "/alpha.txt");
                const beforeListing = main.lastListingId;
                runOperation("createFile", { path: root, name: "external.txt" });
                tryVerify(() => main.lastListingId > beforeListing && names().includes("external.txt"));
                compare(main.selectedPath, root + "/alpha.txt");

                // 2. A rename and a delete also arrive live.
                runOperation("rename", { path: root + "/beta.txt", name: "renamed.txt" });
                tryVerify(() => names().includes("renamed.txt") && !names().includes("beta.txt"));
                runOperation("trash", { path: root + "/external.txt" });
                tryVerify(() => !names().includes("external.txt"));

                // 3. Editing a selected file refreshes its metadata and preview.
                const beforeRefresh = main.previewRefresh;
                const beforeSize = main.selectedStats ? main.selectedStats.size : -1;
                writer.command = ["sh", "-c", "printf 'changed longer content' > \"$1\"", "sh",
                    root + "/alpha.txt"];
                writer.exited = false;
                writer.running = true;
                tryVerify(() => writer.exited);
                tryVerify(() => main.selectedStats && main.selectedStats.size > beforeSize);
                verify(main.previewRefresh > beforeRefresh);
                compare(main.selectedPath, root + "/alpha.txt");
                // and a picture that another program writes over gets its new face.
                const face = () => findChild(main.activeListing.itemAtIndex(main.shownFiles.findIndex(file => file.name === "picture.png")), "filePreview").previewFile;
                wait(900);
                tryVerify(() => face() !== "");
                const first = face();
                writer.command = ["cp", Quickshell.env("OTHER"), root + "/picture.png"];
                writer.exited = false;
                writer.running = true;
                tryVerify(() => writer.exited && face() !== "" && face() !== first);

                // 4. The watch follows navigation to a subfolder.
                main.navigate(sub);
                tryCompare(main, "currentPath", sub);
                tryVerify(() => main.watchedPath === sub);
                wait(250);
                const subListing = main.lastListingId;
                runOperation("createFile", { path: sub, name: "inside-new.txt" });
                tryVerify(() => main.lastListingId > subListing && names().includes("inside-new.txt"));
                // A change in the old folder no longer refreshes this view.
                const subAfter = main.lastListingId;
                runOperation("createFile", { path: root, name: "old-folder.txt" });
                wait(350);
                compare(main.lastListingId, subAfter);
                verify(!names().includes("old-folder.txt"));

                // What came in after the folder was read and before its watch was there
                // shows too, without another change.
                main.watchUnsupported = true;
                main.navigate(root);
                tryCompare(main, "currentPath", root);
                runOperation("createFile", { path: root, name: "between.txt" });
                verify(!names().includes("between.txt"));
                main.watchUnsupported = false;
                main.syncWatch();
                tryVerify(() => names().includes("between.txt"));
                main.navigate(sub);
                tryCompare(main, "currentPath", sub);

                // 5. Search results refresh when the watched folder changes.
                main.navigate(root);
                tryCompare(main, "currentPath", root);
                tryVerify(() => main.watchedPath === root);
                main.runSearch("alpha", main.searchFilters, false);
                tryVerify(() => main.searchActive && !main.searchPending
                    && main.searchResults.length === 1);
                runOperation("createFile", { path: root, name: "alpha-extra.txt" });
                tryVerify(() => main.searchActive && !main.searchPending
                    && main.searchResults.length === 2);
                verify(main.searchResults.some(file => file.name === "alpha-extra.txt"));

                // 6. Trash is not watched.
                main.clearSearch();
                main.navigate("trash:");
                tryCompare(main, "currentPath", "trash:");
                tryVerify(() => main.watchedPath === "");

                // 7. A folder that is taken away while it is open gives way to the
                // nearest one above it, and Back does not lead into it again.
                main.navigate(sub);
                tryCompare(main, "currentPath", sub);
                runOperation("createFolder", { path: sub, name: "deep" });
                main.navigate(sub + "/deep");
                tryVerify(() => main.currentPath === sub + "/deep" && main.watchedPath === main.currentPath);
                wait(250);
                runOperation("trash", { path: sub + "/deep" });
                tryCompare(main, "currentPath", sub, 5000);
                compare(main.history.slice(-2).join(), "trash:," + sub);
                // and with what it lies in
                runOperation("createFolder", { path: sub, name: "deep" });
                main.navigate(sub + "/deep");
                tryVerify(() => main.currentPath === sub + "/deep");
                runOperation("trash", { path: sub });
                main.refreshListing();
                tryCompare(main, "currentPath", root, 5000);
                tryVerify(() => names().includes("alpha.txt"));
                verify(main.notice.includes("deep") && !main.noticeIsError, main.notice);
                compare(main.pathSteps[main.pathSteps.length - 1].path, root);
                compare(main.history[main.historyIndex], root);
                // a place that was typed wrong leaves the open one alone
                main.navigate(root + "/nothing/here");
                tryVerify(() => main.noticeIsError);
                compare(main.currentPath, root);
                compare(main.history[main.historyIndex], root);

                // A failed child visit must leave live updates working.
                compare(main.watchedPath, root);
                runExternal('printf live > "$1"', root + "/kept-watch.txt");
                tryVerify(() => names().includes("kept-watch.txt"));

                // Step up after an external move. The old inode stays silent.
                const moved = root + "/watched";
                const aside = root + "/watch-aside";
                runExternal('mkdir -- "$1"; printf old > "$1/old.txt"', moved);
                main.navigate(moved);
                tryVerify(() => main.currentPath === moved && main._watchedId > 0 && !main._watchPending);
                const beforeMove = main._watchedId;
                runExternal('mv -- "$1" "$2"', moved, aside);
                tryVerify(() => main.currentPath === root && main.watchedPath === root && !main._watchPending);
                verify(main.notice.includes("watched") && !main.noticeIsError);
                const afterMove = main.lastListingId;
                runExternal('printf ignored > "$1/ignored.txt"', aside);
                wait(350);
                compare(main.lastListingId, afterMove);

                // Reopening the recreated folder and F5 bind fresh watches.
                runExternal('mkdir -- "$1"; printf restored > "$1/restored.txt"', moved);
                main.navigate(moved);
                tryVerify(() => main.watchedPath === moved && !main._watchPending && main._watchedId > beforeMove);
                const beforeRefreshWatch = main._watchedId;
                main.refreshFolder();
                tryVerify(() => main.watchedPath === moved && !main._watchPending && main._watchedId > beforeRefreshWatch);
                const afterRefreshWatch = main._watchedId;
                Backend.dirChanged(moved, [], true, false, true, beforeRefreshWatch, false);
                Backend.dirChanged(moved, [], true, false, true, afterRefreshWatch, true);
                compare(main.watchedPath, moved);
                compare(main._watchedId, afterRefreshWatch);
                runExternal('printf live > "$1"', moved + "/live.txt");
                tryVerify(() => names().includes("live.txt") && !names().includes("old.txt"));

                // Replace the directory before the lost-watch refresh runs.
                const replacement = root + "/replacement";
                runExternal('mkdir -- "$1"; printf fast > "$1/fast.txt"', replacement);
                runExternal('mv -- "$1" "$2"; mv -- "$3" "$1"', moved, root + "/watch-old", replacement);
                tryVerify(() => main.currentPath === moved && names().includes("fast.txt")
                    && !names().includes("restored.txt") && !main._watchPending && main._watchedId > afterRefreshWatch);
                runExternal('printf second > "$1"', moved + "/fast-second.txt");
                tryVerify(() => names().includes("fast-second.txt"));

                // The second pane shares the event stream and reattaches its
                // own watch without replacing the main pane's watch.
                const second = root + "/beside";
                runExternal('mkdir -- "$1"; printf before > "$1/before.txt"', second);
                main.openBeside(second);
                const pane = findChild(main, "besidePane");
                const besideNames = () => pane.rows.map(file => file.name);
                tryVerify(() => pane.shown && besideNames().includes("before.txt"));
                runExternal('printf live > "$1"', second + "/beside-live.txt");
                tryVerify(() => besideNames().includes("beside-live.txt"));
                runExternal('mkdir -- "$1"; printf new > "$1/new.txt"', replacement);
                runExternal('mv -- "$1" "$2"; mv -- "$3" "$1"', second, root + "/beside-old", replacement);
                tryVerify(() => besideNames().includes("new.txt") && !besideNames().includes("before.txt"));
                runExternal('printf newer > "$1"; printf main > "$2"', second + "/next.txt", moved + "/main.txt");
                tryVerify(() => besideNames().includes("next.txt") && names().includes("main.txt"));
                compare(main.watchedPath, moved);

                console.log("LiveRefresh passed");
            }
        }
    }
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by drag-selection-actions.sh.
import QtQuick
import QtTest
import Quickshell
import "Singletons"
import "lib/protocol.js" as Protocol

ShellRoot {
    FloatingWindow {
        implicitWidth: 1280
        implicitHeight: 800
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.currentPath.endsWith("/delete") && main.files.length === 4

            function go(path, count) {
                main.closeAllMenus();
                main.navigate(path);
                tryCompare(main, "currentPath", path);
                tryVerify(() => main.files.length === count && main.shownFiles.length === count && !main.updateBusy);
                wait(120);
            }

            function currentHit(nameOrPath) {
                const index = main.shownFiles.findIndex(f => f.name === nameOrPath || f.path === nameOrPath
                    || f.originalPath === nameOrPath);
                verify(index >= 0, "missing item " + nameOrPath + " in "
                    + JSON.stringify(main.shownFiles.map(f => f.name)));
                const view = main.detailsView ? main.activeListing.rows : main.activeListing;
                view.positionViewAtIndex(index, main.detailsView ? ListView.Center : GridView.Center);
                tryVerify(() => !!view.itemAtIndex(index));
                wait(50);
                return view.itemAtIndex(index).hitArea;
            }

            function dragSelectHits(hitA, hitB, modifiers = Qt.NoModifier) {
                const box = findChild(main, "selectionBox");
                const from = hitA.mapToItem(box, -2, 1);
                const to = hitB.mapToItem(box, hitB.width / 2, hitB.height / 2);
                mousePress(box, from.x, from.y, Qt.LeftButton, modifiers);
                mouseMove(box, to.x, to.y, 10, Qt.LeftButton);
                verify(box.dragging, "selection box did not start dragging");
                mouseRelease(box, to.x, to.y, Qt.LeftButton, modifiers);
                wait(80);
            }

            function dragSelect(a, b, modifiers = Qt.NoModifier) {
                dragSelectHits(currentHit(a), currentHit(b), modifiers);
            }

            function rightClick(nameOrPath) {
                const hit = currentHit(nameOrPath);
                mouseClick(hit, hit.width / 2, hit.height / 2, Qt.RightButton);
                wait(120);
                const menu = findChild(main, "fileMenu");
                tryCompare(menu, "visible", true);
                return menu;
            }

            function actionIndex(menu, action) {
                const index = menu.items.findIndex(item => item.action === action);
                verify(index >= 0, "missing action " + action + " in "
                    + JSON.stringify(menu.items.map(i => i.action || i.label)));
                return index;
            }

            function runBackend(cmd, fields) {
                let outcome = null;
                Backend.operation(cmd, fields, (ok, code, message, result) => {
                    outcome = { ok: ok, code: code, message: message, result: result };
                });
                tryVerify(() => outcome !== null);
                return outcome;
            }

            function dropOn(sourceName, targetName, modifiers = Qt.NoModifier) {
                const source = currentHit(sourceName);
                const target = currentHit(targetName);
                mousePress(source, source.width / 2, source.height / 2, Qt.LeftButton, modifiers);
                mouseMove(source, source.width / 2 + 24, source.height / 2, 10, Qt.LeftButton);
                mouseMove(target, target.width / 2, target.height / 2, 10, Qt.LeftButton);
                mouseRelease(target, target.width / 2, target.height / 2, Qt.LeftButton, modifiers);
            }

            function test_drag_selection_actions() {
                const root = main.currentPath.replace(/\/delete$/, "");
                const deleteDir = root + "/delete";
                const contextDir = root + "/context";
                const copyDir = root + "/copy";
                const cutDir = root + "/cut";
                const moveDir = root + "/move";
                const refreshDir = root + "/refresh";
                const propsDir = root + "/props";
                const trashSrcDir = root + "/trashsrc";
                const opDialog = findChild(main, "operationDialog");
                const propDialog = findChild(main, "propertiesDialog");
                const dropMenu = findChild(main, "fileDropMenu");

                // 1. Drag-select produces a real selection list that survives
                // modifier clicks and feeds every action path lookup.
                dragSelect("d1", "d2");
                verify(Array.isArray(main.selectedPaths), "drag selection stays a plain JS Array");
                compare(main.selectedPaths.length, 2);
                compare(main.operationPaths("").length, 2);
                compare(main.dragPaths(deleteDir + "/d1").length, 2);
                let hit = currentHit("d3");
                mouseClick(hit, hit.width / 2, hit.height / 2, Qt.LeftButton, Qt.ControlModifier);
                wait(80);
                compare(main.selectedPaths.length, 3, "Ctrl-click after drag adds to the group");
                verify(main.selectedPaths.some(path => path.endsWith("/d3")));
                hit = currentHit("d1");
                mouseClick(hit, hit.width / 2, hit.height / 2, Qt.LeftButton, Qt.ControlModifier);
                wait(80);
                compare(main.selectedPaths.length, 2, "Ctrl-click removes a drag-selected item");
                verify(!main.selectedPaths.some(path => path.endsWith("/d1")));

                // 2. Delete shortcut opens a two-item confirmation and trashes both.
                main.clearSelection();
                wait(40);
                dragSelect("d1", "d2");
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_Delete);
                tryCompare(opDialog, "opened", true);
                compare(opDialog.fieldLabel, "Move 2 items to the trash?");
                compare(opDialog.paths.length, 2);
                verify(opDialog.paths.some(path => path.endsWith("/d1")));
                verify(opDialog.paths.some(path => path.endsWith("/d2")));
                let listing = main.lastListingId;
                opDialog.submit();
                tryCompare(opDialog, "opened", false);
                wait(200);
                tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                tryVerify(() => main.files.length === 2
                    && !main.files.some(f => f.name === "d1" || f.name === "d2"));

                // 3. Context menu sees the whole drag selection for Properties,
                // Copy and Move to Trash.
                go(contextDir, 3);
                dragSelect("c1", "c2");
                let menu = rightClick("c1");
                compare(menu.selectionCount, 2);
                menu.trigger(actionIndex(menu, "properties"));
                tryCompare(propDialog, "opened", true);
                verify(propDialog.summary && propDialog.summary.kind === "group");
                compare(propDialog.summary.count, 2);
                propDialog.close();
                tryCompare(propDialog, "opened", false);
                wait(200);

                main.clearSelection();
                wait(40);
                dragSelect("c1", "c2");
                menu = rightClick("c1");
                menu.trigger(actionIndex(menu, "copy"));
                wait(80);
                verify(main.clipboard !== null && main.clipboard.paths.length === 2);
                verify(main.clipboard.paths.some(path => path.endsWith("/c1")));
                verify(main.clipboard.paths.some(path => path.endsWith("/c2")));

                main.clearSelection();
                wait(40);
                dragSelect("c1", "c2");
                menu = rightClick("c1");
                menu.trigger(actionIndex(menu, "trash"));
                tryCompare(opDialog, "opened", true);
                compare(opDialog.fieldLabel, "Move 2 items to the trash?");
                compare(opDialog.paths.length, 2);
                listing = main.lastListingId;
                opDialog.submit();
                tryCompare(opDialog, "opened", false);
                tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                tryVerify(() => main.files.length === 1 && main.files[0].name === "c3");

                // 4. Ctrl+C and Ctrl+V act on the full drag selection.
                go(copyDir, 4);
                dragSelect("cp1", "cp2");
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_C, Qt.ControlModifier);
                wait(100);
                verify(main.clipboard !== null && main.clipboard.mode === "copy");
                compare(main.clipboard.paths.length, 2);
                go(copyDir + "/dest", 0);
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => !main.updateBusy);
                tryVerify(() => main.files.length === 2);
                verify(main.files.some(f => f.name === "cp1"));
                verify(main.files.some(f => f.name === "cp2"));

                // 5. Ctrl+X and paste moves the full drag selection.
                go(cutDir, 3);
                dragSelect("cu1", "cu2");
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_X, Qt.ControlModifier);
                wait(100);
                verify(main.clipboard !== null && main.clipboard.mode === "cut");
                compare(main.clipboard.paths.length, 2);
                go(cutDir + "/dest", 0);
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => !main.updateBusy);
                tryVerify(() => main.files.length === 2);
                verify(main.files.some(f => f.name === "cu1"));
                verify(main.files.some(f => f.name === "cu2"));
                go(cutDir, 1);
                verify(main.files[0].name === "dest");

                // 6. Drag-and-drop Move carries the whole drag selection. The
                // fork moves items directly on one disk, so no drop menu opens.
                // List layout keeps the two adjacent rows in one column.
                main.chooseLayout(Config.listLayout);
                wait(200);
                go(moveDir, 4);
                dragSelect("mv2", "mv3");
                compare(main.selectedPaths.length, 2);
                listing = main.lastListingId;
                dropOn("mv2", "dest");
                tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                verify(!dropMenu.visible, "one-disk drop moves directly without a drop menu");
                tryVerify(() => main.files.length === 2
                    && !main.files.some(f => f.name === "mv2" || f.name === "mv3"));

                // 7. Live refresh keeps a drag selection and prunes removed items.
                go(refreshDir, 3);
                dragSelect("r1", "r2");
                const created = runBackend("createFile", { path: refreshDir, name: "new1.txt" });
                verify(created.ok, created.message);
                tryVerify(() => main.files.some(f => f.name === "new1.txt"));
                tryVerify(() => main.selectedPaths.length === 2);
                verify(main.selectedPaths.some(path => path.endsWith("/r1")));
                verify(main.selectedPaths.some(path => path.endsWith("/r2")));
                const removed = runBackend("trash", { path: refreshDir + "/r2" });
                verify(removed.ok, removed.message);
                tryVerify(() => !main.files.some(f => f.name === "r2"));
                tryVerify(() => main.selectedPaths.length === 1);
                verify(main.selectedPaths[0].endsWith("/r1"));

                // 8. Properties shortcut also summarizes both chosen files.
                go(propsDir, 2);
                dragSelect("pr1", "pr2");
                main.startOperation("properties", main.selectedPath);
                tryCompare(propDialog, "opened", true);
                verify(propDialog.summary && propDialog.summary.kind === "group");
                compare(propDialog.summary.count, 2);
                propDialog.close();
                tryCompare(propDialog, "opened", false);
                wait(200);

                // 9. Trash: Delete permanently removes both drag-selected items,
                // and Restore returns both as a group. Details layout makes the
                // adjacent trash rows deterministic whatever the window width.
                main.chooseLayout(Config.detailsLayout);
                wait(200);
                for (const name of ["t1", "t2", "t3", "t4", "t5"]) {
                    const trashed = runBackend("trash", { path: trashSrcDir + "/" + name });
                    verify(trashed.ok, trashed.message);
                }
                main.navigate(Protocol.trashLocation);
                tryCompare(main, "currentPath", Protocol.trashLocation);
                tryVerify(() => main.files.length >= 6);
                wait(150);
                // The fork reports Trash originals through stat, not the listing.
                let byOriginal = {};
                Backend.stat(main.files.map(f => f.path), stats => {
                    for (let i = 0; i < stats.length; i++) {
                        if (stats[i].originalPath) byOriginal[stats[i].originalPath] = stats[i].path;
                    }
                });
                tryVerify(() => Object.keys(byOriginal).length >= 5);
                const t2 = byOriginal[trashSrcDir + "/t2"];
                const t3 = byOriginal[trashSrcDir + "/t3"];
                const t4 = byOriginal[trashSrcDir + "/t4"];
                const t5 = byOriginal[trashSrcDir + "/t5"];
                verify(t2 && t3 && t4 && t5, "missing trashed t2..t5");
                dragSelectHits(currentHit(t2), currentHit(t3));
                verify(Array.isArray(main.selectedPaths));
                compare(main.selectedPaths.length, 2);
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_Delete);
                tryCompare(opDialog, "opened", true);
                compare(opDialog.fieldLabel,
                    "Permanently delete 2 items from Trash? This cannot be undone.");
                compare(opDialog.paths.length, 2);
                const trashCount = main.files.length;
                listing = main.lastListingId;
                opDialog.submit();
                tryCompare(opDialog, "opened", false);
                wait(200);
                tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                tryVerify(() => main.files.length === trashCount - 2
                    && !main.files.some(f => f.path === t2 || f.path === t3));

                dragSelectHits(currentHit(t4), currentHit(t5));
                menu = rightClick(t4);
                const restoreIndex = actionIndex(menu, "restore");
                verify(!menu.items[restoreIndex].disabled, "group Restore should be enabled");
                const restoreCount = main.files.length;
                listing = main.lastListingId;
                menu.trigger(restoreIndex);
                tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                tryVerify(() => main.files.length === restoreCount - 2
                    && !main.files.some(f => f.path === t4 || f.path === t5));

                console.log("Drag selection actions passed");
                Qt.quit();
            }
        }
    }
}

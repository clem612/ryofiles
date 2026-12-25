// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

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
            when: main.files.length >= 2

            function triggerTransferConfirm() {
                const dialog = findChild(main, "transferDialog");
                tryVerify(() => dialog && dialog.visible);
                dialog.confirmed(dialog.mode);
                dialog.close();
                tryVerify(() => !dialog.visible);
            }

            function test_desktop_clipboard_fallback_and_transfer_dialog() {
                const here = main.currentPath;
                const target = here + "/target";
                const pane = main.activeListing;

                // Ensure empty paste reports Nothing to paste.
                pane.forceActiveFocus();
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => main.noticeIsError && main.notice.length > 0);

                // In-app fallback when Wayland data-control is absent: Copy + Paste.
                main.pickFile(here + "/alpha.txt", Qt.NoModifier);
                keyClick(Qt.Key_C, Qt.ControlModifier);
                tryVerify(() => main.clipboard !== null && main.clipboard.mode === "copy");

                main.navigate(target);
                tryCompare(main, "currentPath", target);
                let listing = main.lastListingId;
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => main.lastListingId > listing && main.files.some(f => f.name === "alpha.txt"));

                // Cut + Paste moves and clears clipboard.
                main.navigate(here);
                tryCompare(main, "currentPath", here);
                main.pickFile(here + "/beta.txt", Qt.NoModifier);
                keyClick(Qt.Key_X, Qt.ControlModifier);
                tryVerify(() => main.clipboard !== null && main.clipboard.mode === "cut");

                main.navigate(target);
                tryCompare(main, "currentPath", target);
                listing = main.lastListingId;
                main.activeListing.forceActiveFocus();
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => main.lastListingId > listing && main.files.some(f => f.name === "beta.txt"));
                compare(main.clipboard, null);

                // TransferDialog in copy mode copies external source.
                const dialog = findChild(main, "transferDialog");
                listing = main.lastListingId;
                dialog.openFor([here + "/extcopy.txt"], target, "copy");
                tryVerify(() => dialog.visible && dialog.mode === "copy");
                compare(dialog.title, "Copy into folder");
                triggerTransferConfirm();
                tryVerify(() => main.lastListingId > listing && main.files.some(f => f.name === "extcopy.txt"));

                // TransferDialog in cut mode moves external source.
                listing = main.lastListingId;
                dialog.openFor([here + "/extcut.txt"], target, "cut");
                tryVerify(() => dialog.visible && dialog.mode === "cut");
                compare(dialog.title, "Move into folder");
                triggerTransferConfirm();
                tryVerify(() => main.lastListingId > listing && main.files.some(f => f.name === "extcut.txt"));

                checkShortcutsWithoutPaneFocus();
                checkExternalDropMenu();
                checkEmptyTrashAndPartialPrune();
                console.log("DesktopClipboard passed");
                Qt.quit();
            }

            function checkEmptyTrashAndPartialPrune() {
                const docs = Quickshell.env("HOME") + "/Documents";
                const keepTarget = docs + "/keep-target";
                const opDialog = findChild(main, "operationDialog");

                main.navigate(docs);
                tryCompare(main, "currentPath", docs);
                tryVerify(() => main.files.some(f => f.name === "keep.txt")
                    && main.files.some(f => f.name === "trashed.txt")
                    && main.files.some(f => f.name === "dispose-dir")
                    && main.files.some(f => f.name === "partial-ok.txt"));

                // Copy keep.txt, then Trash an unrelated file.
                main.pickFile(docs + "/keep.txt", Qt.NoModifier);
                keyClick(Qt.Key_C, Qt.ControlModifier);
                tryVerify(() => main.clipboard !== null
                    && main.clipboard.mode === "copy"
                    && main.clipboard.paths.length === 1
                    && main.clipboard.paths[0] === docs + "/keep.txt");

                let listing = main.lastListingId;
                main.pickFile(docs + "/trashed.txt", Qt.NoModifier);
                keyClick(Qt.Key_Delete);
                tryCompare(opDialog, "opened", true);
                opDialog.submit();
                tryVerify(() => !opDialog.visible && main.lastListingId > listing);
                compare(main.clipboard.paths, [docs + "/keep.txt"]);

                // Cancel Empty Trash: Trash and clipboard stay intact.
                main.navigate(Protocol.trashLocation);
                tryCompare(main, "atTrash", true);
                tryVerify(() => main.files.some(f => f.name.includes("trashed")));
                main.startOperation("emptyTrash", "");
                tryCompare(opDialog, "opened", true);
                compare(main.operationKind, "emptyTrash");
                keyClick(Qt.Key_Escape);
                tryCompare(opDialog, "visible", false);
                verify(main.files.some(f => f.name.includes("trashed")));
                compare(main.clipboard.paths, [docs + "/keep.txt"]);

                // Confirm Empty Trash: unrelated clipboard survives and still pastes.
                listing = main.lastListingId;
                main.startOperation("emptyTrash", "");
                tryCompare(opDialog, "opened", true);
                opDialog.submit();
                tryVerify(() => !opDialog.visible && main.lastListingId > listing && main.files.length === 0);
                verify(main.clipboard !== null);
                compare(main.clipboard.mode, "copy");
                compare(main.clipboard.paths, [docs + "/keep.txt"]);

                main.navigate(keepTarget);
                tryCompare(main, "currentPath", keepTarget);
                listing = main.lastListingId;
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => main.lastListingId > listing && main.files.some(f => f.name === "keep.txt"));

                // Mixed selection including a file under a trashed folder: only
                // the descendant under the removed folder is pruned.
                main.navigate(docs);
                tryCompare(main, "currentPath", docs);
                main.setClipboard("copy", [docs + "/keep.txt", docs + "/dispose-dir/nested.txt"]);
                listing = main.lastListingId;
                main.pickFile(docs + "/dispose-dir", Qt.NoModifier);
                keyClick(Qt.Key_Delete);
                tryCompare(opDialog, "opened", true);
                opDialog.submit();
                tryVerify(() => !opDialog.visible && main.lastListingId > listing);
                verify(main.clipboard !== null);
                compare(main.clipboard.paths, [docs + "/keep.txt"]);

                // Individual permanent delete preserves an unrelated selection.
                main.navigate(Protocol.trashLocation);
                tryCompare(main, "atTrash", true);
                tryVerify(() => main.files.some(f => f.name.includes("dispose-dir")));
                const trashedDir = main.files.find(f => f.name.includes("dispose-dir"));
                listing = main.lastListingId;
                main.pickFile(trashedDir.path, Qt.NoModifier);
                keyClick(Qt.Key_Delete);
                tryCompare(opDialog, "opened", true);
                compare(main.operationKind, "deleteTrashItem");
                opDialog.submit();
                tryVerify(() => !opDialog.visible && main.lastListingId > listing
                    && !main.files.some(f => f.name.includes("dispose-dir")));
                verify(main.clipboard !== null);
                compare(main.clipboard.paths, [docs + "/keep.txt"]);

                // Partial batch failure prunes only the item that actually succeeded.
                main.navigate(docs);
                tryCompare(main, "currentPath", docs);
                main.setClipboard("copy", [
                    docs + "/keep.txt",
                    docs + "/partial-ok.txt",
                    docs + "/partial-missing.txt"
                ]);
                main.runOperations("trash", [
                    { path: docs + "/partial-ok.txt" },
                    { path: docs + "/partial-missing.txt" }
                ], "Moved");
                tryVerify(() => main.noticeIsError
                    && main.clipboard !== null
                    && main.clipboard.paths.length === 2);
                compare(main.clipboard.paths, [docs + "/keep.txt", docs + "/partial-missing.txt"]);
                listing = main.lastListingId;
                main.refreshListing();
                tryVerify(() => main.lastListingId > listing
                    && !main.files.some(f => f.name === "partial-ok.txt"));
                console.log("EmptyTrashClipboard passed");
            }

            function checkShortcutsWithoutPaneFocus() {
                const docs = Quickshell.env("HOME") + "/Documents";
                const target = docs + "/target";
                main.navigate(docs);
                tryCompare(main, "currentPath", docs);
                tryVerify(() => main.files.some(f => f.name === "gamma.txt"));

                main.pickFile(docs + "/gamma.txt", Qt.NoModifier);
                const box = findChild(main, "selectionBox");
                const fileMenu = findChild(main, "fileMenu");
                main.showContextMenu("", box, 3, box.height - 5);
                tryCompare(fileMenu, "visible", true);
                keyClick(Qt.Key_Escape);
                tryCompare(fileMenu, "visible", false);
                // Escape closed the menu and cleared the selection while focus
                // fell back to the window root. Select again without focusing
                // the pane.
                main.pickFile(docs + "/gamma.txt", Qt.NoModifier);

                // Window-level shortcuts keep working after a menu closes.
                keyClick(Qt.Key_C, Qt.ControlModifier);
                tryVerify(() => main.clipboard !== null && main.clipboard.paths.length === 1
                    && main.clipboard.paths[0] === docs + "/gamma.txt");

                // And while another part of the window holds focus.
                const sidebar = findChild(main, "ryofilesSidebar");
                const row = findChild(sidebar, "place-~/Downloads");
                row.forceActiveFocus();
                keyClick(Qt.Key_A, Qt.ControlModifier);
                compare(main.selectedPaths.length, main.shownFiles.length);

                main.navigate(target);
                tryCompare(main, "currentPath", target);
                const listing = main.lastListingId;
                keyClick(Qt.Key_V, Qt.ControlModifier);
                tryVerify(() => main.lastListingId > listing && !main.updateBusy
                    && main.files.some(f => f.name === "gamma.txt"));
                console.log("ShortcutsWithoutPaneFocus passed");
            }

            function checkExternalDropMenu() {
                const docs = Quickshell.env("HOME") + "/Documents";
                const target = docs + "/target";
                const menu = findChild(main, "fileDropMenu");
                const dialog = findChild(main, "transferDialog");
                const choices = findChild(menu, "dropChoices");
                main.navigate(docs);
                tryCompare(main, "currentPath", docs);

                function chooseDrop(file, action, mode, title) {
                    menu.openFor([docs + "/" + file], target, Qt.point(100, 100), true);
                    tryCompare(menu, "opened", true);
                    verify(menu.external);
                    const index = choices.items.findIndex(item => item.action === action);
                    verify(index >= 0, "missing drop action " + action);
                    choices.trigger(index);
                    tryCompare(menu, "visible", false);
                    tryVerify(() => dialog.visible);
                    compare(dialog.mode, mode);
                    compare(dialog.origin, "drop");
                    compare(dialog.title, title);
                    const listing = main.lastListingId;
                    dialog.confirmed(dialog.mode);
                    dialog.close();
                    tryVerify(() => !dialog.visible);
                    tryVerify(() => main.lastListingId > listing && !main.updateBusy);
                    verify(!main.noticeIsError, main.notice);
                }

                chooseDrop("extdropcopy.txt", "copy", "copy", "Copy into folder");
                chooseDrop("extdropmove.txt", "move", "cut", "Move into folder");
                chooseDrop("extdroplink.txt", "link", "link", "Link into folder");

                main.navigate(target);
                tryCompare(main, "currentPath", target);
                tryVerify(() => ["extdropcopy.txt", "extdropmove.txt", "extdroplink.txt"]
                    .every(name => main.files.some(f => f.name === name)));
                compare(main.files.find(f => f.name === "extdroplink.txt").kind, "link");
                console.log("ExternalDropMenu passed");
            }
        }
    }
}

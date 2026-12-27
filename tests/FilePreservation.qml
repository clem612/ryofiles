// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import QtQuick
import QtTest
import Quickshell
import "lib/properties.js" as Properties

ShellRoot {
    FloatingWindow {
        implicitWidth: 900
        implicitHeight: 700
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.usingBackend

            function verifyPath(list, index, displayed) {
                tryVerify(() => list.itemAtIndex(index) !== null);
                const label = list.itemAtIndex(index);
                compare(label.textFormat, Text.PlainText);
                compare(label.text, displayed);
            }

            function test_file_preservation() {
                const root = main.currentPath;
                const raw = "query-\n\u202e.txt";
                const escaped = "query-\\u000a\\u202e.txt";
                const literal = "query-\\u000a\\u202e.txt";
                const warning = findChild(main, "unsupportedNamesLabel");
                const op = findChild(main, "operationDialog");
                const conflict = findChild(main, "conflictDialog");
                const properties = findChild(main, "propertiesDialog");
                const docsTab = main.activeTabId;

                verify(main.files.some(entry => entry.name === raw));
                verify(main.files.some(entry => entry.name === literal));
                verify(!main.files.some(entry => entry.name.indexOf("\ufffd") >= 0));
                compare(main.listingUnsupportedNames, 1);
                verify(warning.visible && warning.height > 0 && warning.text.includes("not valid UTF-8"));

                main.runSearch("query", main.emptySearchFilters(), false);
                tryVerify(() => main.searchActive && !main.searchPending);
                compare(main.searchUnsupportedNames, 1);
                verify(main.searchResults.some(entry => entry.path === root + "/" + raw));
                verify(warning.visible);
                main.newTab(root + "/target");
                tryCompare(main, "currentPath", root + "/target");
                tryVerify(() => main.files.some(entry => entry.name === raw));
                verify(!warning.visible);
                main.selectTab(docsTab);
                compare(main.searchUnsupportedNames, 1);
                verify(warning.visible);
                main.clearSearch();

                // A plain name containing literal escape text remains distinct
                // from the actual newline and directional override.
                main.selectedPaths = [root + "/" + raw, root + "/" + literal];
                main.startOperation("trash", root + "/" + raw);
                tryCompare(op, "opened", true);
                const list = findChild(op.contentItem, "confirmationPaths");
                verifyPath(list, 0, root + "/" + escaped);
                verifyPath(list, 1, root + "/query-\\\\u000a\\\\u202e.txt");
                compare(main.pendingPaths[0], root + "/" + raw);
                op.close();
                tryCompare(op, "visible", false);

                main.transferFiles("copy", [root + "/" + raw], root + "/target");
                tryCompare(conflict, "opened", true);
                verifyPath(findChild(conflict.contentItem, "conflictSourcePaths"),
                    0, root + "/" + escaped);
                verifyPath(findChild(conflict.contentItem, "conflictExistingPaths"),
                    0, root + "/target/" + escaped);
                compare(conflict.itemPath, root + "/" + raw);
                conflict.choose("replace");
                tryVerify(() => !conflict.visible && !main.updateBusy);

                // A real ACL, where the fixture can create one, stays read-only.
                const acl = main.files.find(entry => entry.name === "acl.txt");
                if (acl) {
                    main.openProperties([root + "/" + raw, acl.path]);
                    tryCompare(properties, "opened", true);
                    verify(!findChild(properties.contentItem, "permissionsRows").visible);
                    verify(findChild(properties.contentItem, "permissionsHint").text.includes("an item has an access control list"));
                    properties.close();
                    tryCompare(properties, "visible", false);
                }

                // Unknown ACL metadata must keep the editor closed even in a group.
                const mode = { path: root + "/" + raw, kind: "file", mode: 0o644 };
                const unknown = { path: root + "/" + literal, kind: "file", mode: 0o644, aclUnknown: true };
                properties.openFor(Properties.summarize([mode.path, unknown.path], [mode, unknown]));
                tryCompare(properties, "opened", true);
                verify(!findChild(properties.contentItem, "permissionsRows").visible);
                verify(findChild(properties.contentItem, "permissionsHint").text.includes("could not be checked"));
                properties.close();
                tryCompare(properties, "visible", false);

                main.navigate("trash:");
                tryCompare(main, "currentPath", "trash:");
                compare(main.listingUnsupportedNames, 1);
                verify(warning.visible && warning.text.includes("Empty Trash is unavailable"));
                verify(!findChild(main, "emptyTrashButton").enabled);
                const menu = findChild(main, "fileMenu");
                menu.filePath = "";
                menu.atTrash = true;
                verify(menu.items.find(item => item.action === "emptyTrash").disabled);
                main.startOperation("emptyTrash", "");
                verify(!op.visible);

                const trashed = main.files.find(entry => entry.name === raw);
                verify(trashed !== undefined);
                main.selectedPaths = [trashed.path];
                main.startOperation("deleteTrashItem", trashed.path);
                tryCompare(op, "opened", true);
                verifyPath(findChild(op.contentItem, "confirmationPaths"),
                    0, trashed.path.slice(0, -raw.length) + escaped);
                op.submit();
                tryVerify(() => !main.files.some(entry => entry.path === trashed.path));
                verify(main.files.some(entry => entry.name === "untouched.txt"));
                compare(main.listingUnsupportedNames, 1);
                console.log("FilePreservation passed");
            }
        }
    }
}

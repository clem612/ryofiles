// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by icon-fallback.sh.
import QtQuick
import QtTest
import Lithic
import Quickshell
import Quickshell.Io
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 1150
        implicitHeight: 780
        MainWindow {
            id: main
            anchors.fill: parent
        }

        Process {
            id: switcher
            property int code: -1
            onExited: (exitCode, exitStatus) => switcher.code = exitCode
        }

        TestCase {
            when: main.usingBackend && main.files.length === 6
            readonly property string dir: Quickshell.env("RF022_DIR")
            property var pane
            property var photo

            function expected(glyph, themed) {
                return themed ? "file://" + dir + "/" + glyph + ".svg"
                    : String(Qt.resolvedUrl("icons/" + glyph + ".svg"));
            }

            function hit(name) {
                const index = main.shownFiles.findIndex(f => f.name === name);
                const view = main.detailsView ? main.activeListing.rows : main.activeListing;
                const row = index >= 0 && view ? view.itemAtIndex(index) : null;
                return row ? row.hitArea : null;
            }

            function artwork(name) {
                const pointer = hit(name);
                return pointer ? pointer.artwork : null;
            }

            function checkDrag(name, glyph) {
                const pointer = hit(name);
                const drag = pointer.transfer;
                drag.begin(pointer, pointer.entry, [pointer.entry.path]);
                verify(drag.active && !drag.snapshot);
                compare(String(drag.image), expected(glyph, false));
                // The drag image must load, even if the pointer leaves the
                // window before the snapshot of the full artwork arrives.
                const ghost = visibleImage(drag);
                verify(ghost && ghost.status === Image.Ready);
                compare(String(ghost.source), String(drag.image));
                tryVerify(() => drag.snapshot !== null);
                compare(String(drag.image), String(drag.snapshot.url));
                drag.cancel();
            }

            function visibleImage(item) {
                for (const child of item.children)
                    if (child instanceof Image && child.visible) return child;
                return null;
            }

            function checkBadge(preview, themed) {
                // The badge is the only direct Image over the fork's own
                // FolderArt, text page or Print. Search within this entry only.
                const badge = () => visibleImage(preview);
                tryVerify(() => badge() !== null && badge().status === Image.Ready
                    && String(badge().source) === expected("link", themed),
                    3000, "shortcut badge for " + preview.modelData.name);
            }

            function checkListing(themed) {
                for (const name of ["folder", "note.txt", "shortcut", "folder-link", "broken.png"]) {
                    const folder = name === "folder" || name === "folder-link";
                    tryVerify(() => artwork(name) && artwork(name).visible
                        && artwork(name).art && artwork(name).art.visible, 3000, name);
                    const preview = artwork(name);
                    compare(preview.isFolder, folder, name);
                    compare(String(preview.dragImage), expected(folder ? "folder" : "file", themed), name);
                    if (name === "shortcut" || name === "folder-link") checkBadge(preview, themed);
                }
                tryVerify(() => artwork("broken.png").failed);
                verify(artwork("broken.png").art.visible);
            }

            function select(name) {
                const path = main.currentPath + "/" + name;
                main.pickFile(path, Qt.NoModifier);
                tryVerify(() => pane.single && pane.path === path && pane.entry.name === name);
            }

            function checkPane(themed) {
                select("note.txt");
                tryVerify(() => pane.readable && !photo.visible);
                for (const name of ["folder", "shortcut", "folder-link"]) {
                    select(name);
                    const preview = () => findChild(pane.picture, "filePreview");
                    tryVerify(() => preview() && preview().visible && preview().modelData
                        && preview().modelData.name === name && preview().art && preview().art.visible);
                    compare(preview().isFolder, name !== "shortcut");
                    if (name !== "folder") checkBadge(preview(), themed);
                }
            }

            function orange(item) {
                if (!item || !item.visible || item.status !== Image.Ready) return false;
                const point = item.mapToItem(main, item.width / 2, item.height / 2);
                const snap = grabImage(main);
                const x = Math.floor(point.x), y = Math.floor(point.y);
                return x >= 0 && x < snap.width && y >= 0 && y < snap.height
                    && snap.red(x, y) > 220 && snap.green(x, y) > 95
                    && snap.green(x, y) < 160 && snap.blue(x, y) < 40;
            }

            function switchTheme(themed) {
                // Keep the same photo selected. A theme reload must leave
                // both generated pictures and their versioned URLs intact.
                select("photo.bmp");
                const tile = () => artwork("photo.bmp");
                tryVerify(() => tile() && orange(tile().art) && orange(photo));
                const tileSource = String(tile().art.source);
                const paneSource = String(photo.source);
                const before = Icons.rev;
                switcher.code = -1;
                switcher.command = ["cp", dir + (themed ? "/Test.ini" : "/hicolor.ini"),
                                    dir + "/config/gtk-3.0/settings.ini"];
                switcher.running = true;
                tryCompare(switcher, "code", 0);
                tryVerify(() => Icons.rev > before && Icons.has("folder") === themed);
                checkListing(themed);
                compare(String(tile().art.source), tileSource);
                compare(String(tile().dragImage), tileSource);
                compare(String(photo.source), paneSource);
                tryVerify(() => orange(tile().art) && orange(photo));
                checkPane(themed);
            }

            function test_fallback_and_theme_refresh() {
                compare(Lithic.design, Quickshell.env("LITHIC_DESIGN"));
                compare(Lithic.dark, Quickshell.env("LITHIC_MODE") === "dark");
                pane = findChild(main, "previewPane");
                photo = findChild(pane, "previewImage");
                tryVerify(() => pane.visible && Icons.rev > 0);
                compare(Object.keys(Icons.index).length, 0);
                compare(Icons.path("folder", true), "");
                verify(!Icons.has("folder"));
                compare(Icons.path("emblem-symbolic-link", ""), expected("link", false));
                for (const layout of [Config.listLayout, Config.daysLayout, Config.detailsLayout, Config.tilesLayout]) {
                    main.chooseLayout(layout);
                    tryCompare(Config, "currentLayout", layout);
                    checkListing(false);
                }
                checkDrag("folder", "folder");
                checkDrag("note.txt", "file");
                checkPane(false);
                switchTheme(true);
                switchTheme(false);
                console.log("Icon fallback passed", Lithic.design, Lithic.mode);
                Qt.quit();
            }
        }
    }
}

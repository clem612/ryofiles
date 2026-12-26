// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by thumbnail-replacement.sh.
import QtQuick
import QtTest
import Quickshell
import Quickshell.Io
import "Singletons"
import "lib/urls.js" as Urls

ShellRoot {
    FloatingWindow {
        implicitWidth: 1000
        implicitHeight: 700
        MainWindow {
            id: main
            anchors.fill: parent
        }

        Process {
            id: replacer
            command: ["true"]
            property bool exited: false
            property int code: -1
            running: false
            onExited: (exitCode, exitStatus) => {
                replacer.code = exitCode;
                replacer.exited = true;
            }
        }

        TestCase {
            when: main.usingBackend && main.files.length === 2

            property var pane
            property var previewImage
            property var settingsWin
            property string blueFixture: Quickshell.env("RF018_BLUE")
            property string greenFixture: Quickshell.env("RF018_GREEN")
            property string mtimeNs: Quickshell.env("RF018_MTIME_NS")
            property string probePath: Quickshell.env("RF018_PROBE")
            property string probeBlue: Quickshell.env("RF018_PROBE_BLUE")

            function replaceFile(fixture, target, stamp, extra = "0") {
                const script = "import os, sys\n"
                    + "data = open(sys.argv[1], 'rb').read()\n"
                    + "with open(sys.argv[2], 'wb') as f:\n"
                    + "    f.write(data)\n"
                    + "wanted = int(sys.argv[3]) + int(sys.argv[4])\n"
                    + "os.utime(sys.argv[2], ns=(wanted, wanted))\n"
                    + "st = os.stat(sys.argv[2])\n"
                    + "if st.st_size != len(data) or st.st_mtime_ns != wanted: sys.exit(3)\n";
                replacer.command = ["python3", "-c", script, fixture, target, String(stamp), String(extra)];
                replacer.exited = false;
                replacer.code = -1;
                replacer.running = true;
                tryVerify(() => replacer.exited);
                compare(replacer.code, 0);
            }

            function writeFile(fixture, target) {
                const script = "import shutil, sys\n"
                    + "shutil.copyfile(sys.argv[1], sys.argv[2])\n";
                replacer.command = ["python3", "-c", script, fixture, target];
                replacer.exited = false;
                replacer.code = -1;
                replacer.running = true;
                tryVerify(() => replacer.exited);
                compare(replacer.code, 0);
            }

            function pixelOf(item, root) {
                const point = item.mapToItem(root, item.width / 2, item.height / 2);
                const snap = grabImage(root);
                if (!snap || snap.width < 1 || snap.height < 1) return { r: -1, g: -1, b: -1 };
                const x = Math.max(0, Math.min(snap.width - 1, Math.floor(point.x)));
                const y = Math.max(0, Math.min(snap.height - 1, Math.floor(point.y)));
                return { r: snap.red(x, y), g: snap.green(x, y), b: snap.blue(x, y) };
            }

            function pixel() {
                return pixelOf(previewImage, main);
            }

            function isOrangeColor(c) {
                return c.r > 200 && c.g > 80 && c.b < 60;
            }

            function isBlueColor(c) {
                return c.b > 200 && c.g > 80 && c.r < 60;
            }

            function isGreenColor(c) {
                return c.g > 150 && c.r < 80 && c.b < 80;
            }

            function isOrange() {
                return isOrangeColor(pixel());
            }

            function isBlue() {
                return isBlueColor(pixel());
            }

            function isGreen() {
                return isGreenColor(pixel());
            }

            function collectTileImages(item, path, out) {
                if (!item) return;
                if (item.objectName === "filePreviewImage" && item.parent
                    && item.parent.modelData && item.parent.modelData.path === path)
                    out.push(item);
                const kids = item.children || [];
                for (let i = 0; i < kids.length; i++)
                    collectTileImages(kids[i], path, out);
                if (item.contentItem)
                    collectTileImages(item.contentItem, path, out);
            }

            function tileImage(path) {
                const out = [];
                collectTileImages(main, path, out);
                for (let i = 0; i < out.length; i++) {
                    if (out[i].visible && out[i].status === Image.Ready) return out[i];
                }
                return null;
            }

            function tilePixel(path) {
                const image = tileImage(path);
                return image ? pixelOf(image, main) : { r: -1, g: -1, b: -1 };
            }

            function isTileOrange(path) {
                return isOrangeColor(tilePixel(path));
            }

            function isTileBlue(path) {
                return isBlueColor(tilePixel(path));
            }

            function isTileGreen(path) {
                return isGreenColor(tilePixel(path));
            }

            function select(path) {
                main.pickFile(path, Qt.NoModifier);
                tryCompare(main, "selectedPath", path);
                tryVerify(() => main.selectedStats && main.selectedStats.path === path);
            }

            function triggerMenuAction(action) {
                const viewMenu = findChild(main, "viewMenu");
                const viewMenuItems = findChild(main, "viewMenuItems");
                verify(viewMenu !== null && viewMenuItems !== null);
                mouseClick(findChild(main, "menuButton"));
                tryCompare(viewMenu, "opened", true);
                const index = viewMenuItems.items.findIndex(item => item.menuAction === action);
                verify(index >= 0, "missing menu action " + action);
                viewMenuItems.triggered(index);
                tryCompare(viewMenu, "visible", false);
            }

            function openThumbnailsSettings() {
                const viewMenu = findChild(main, "viewMenu");
                const viewMenuItems = findChild(main, "viewMenuItems");
                verify(viewMenu !== null && viewMenuItems !== null);
                mouseClick(findChild(main, "menuButton"));
                tryCompare(viewMenu, "opened", true);
                // Opening the menu starts building Settings; wait for its row
                // before asking it to open, as the other menu tests do.
                tryVerify(() => main.settingsWindow !== null, 5000);
                const index = viewMenuItems.items.findIndex(item => item.menuAction === "settings");
                verify(index >= 0, "missing Settings menu action");
                viewMenuItems.triggered(index);
                tryCompare(viewMenu, "visible", false);
                settingsWin = main.settingsWindow;
                verify(settingsWin !== null);
                tryCompare(settingsWin, "visible", true);
                const navThumbnails = findChild(settingsWin.contentItem, "nav_thumbnails");
                verify(navThumbnails !== null);
                navThumbnails.clicked();
                tryCompare(settingsWin, "currentTab", 1);
            }

            // Home can request a folder cover twice before a visible tile
            // promotes the same image. Every caller still needs one answer.
            function checkPromotion(cancel) {
                const size = cancel ? 160 : 128;
                const key = Backend.thumbnailKey(blueFixture, size);
                const replies = [];
                const collect = who => (file, version) => replies.push({ who, file, version });
                verify(Backend.thumbnail(blueFixture, size, 1, collect("cover")));
                const first = Backend._thumbIds[key];
                verify(!Backend.thumbnail(blueFixture, size, 1, collect("joined")));
                verify(Backend.thumbnail(blueFixture, size, 0, collect("visible")));
                verify(first > 0 && Backend._thumbIds[key] !== first);
                if (cancel) Backend.cancelThumbnail(blueFixture, size);

                tryVerify(() => !Backend._pending[first] && !Backend.thumbnailPending(blueFixture, size)
                    && replies.length >= 3, 5000, "every thumbnail caller should finish");
                compare(replies.map(reply => reply.who).sort().join(), "cover,joined,visible");
                compare(Backend.thumbnailReady(blueFixture, size), !cancel);
                for (const reply of replies) {
                    compare(reply.file, cancel ? undefined : Backend.thumbnails[key]);
                    compare(reply.version, cancel ? undefined : Backend.thumbnailVersion(blueFixture, size));
                }
            }

            function test_replacement_and_restart() {
                const phase = Quickshell.env("RF018_PHASE");
                const here = main.currentPath;
                const swap = here + "/swap.bmp";
                const other = here + "/other.txt";
                pane = findChild(main, "previewPane");
                previewImage = findChild(main, "previewImage");
                verify(pane !== null && previewImage !== null);

                if (phase === "replace") {
                    checkPromotion(false);
                    checkPromotion(true);
                    tryVerify(() => main.watchedPath === here);
                    wait(250);
                    if (!Config.showPreview) triggerMenuAction("togglePreview");
                    tryVerify(() => Config.showPreview);
                    tryVerify(() => pane.visible);

                    select(swap);
                    tryVerify(() => pane.previewFile !== "");
                    tryVerify(() => previewImage.status === Image.Ready);
                    tryVerify(() => isOrange());
                    tryVerify(() => isTileOrange(swap));

                    // Same length and exact mtime, rewritten in place: only the
                    // inode change time differs between the two source states.
                    const firstFile = pane.previewFile;
                    replaceFile(blueFixture, swap, mtimeNs);
                    const firstUrl = String(previewImage.source);
                    verify(firstUrl.indexOf("?v=") > 0, firstUrl);
                    tryVerify(() => pane.previewFile !== "" && pane.previewFile !== firstFile, 5000);
                    tryVerify(() => previewImage.status === Image.Ready && isBlue(), 5000);
                    tryVerify(() => isTileBlue(swap), 5000);
                    const blueUrl = String(previewImage.source);
                    verify(blueUrl !== firstUrl, blueUrl);

                    // Refresh resets the frontend cache and reloads the same
                    // cache path through a new URL revision.
                    triggerMenuAction("refresh");
                    tryVerify(() => pane.previewFile !== "" && previewImage.status === Image.Ready, 5000);
                    tryVerify(() => String(previewImage.source) !== blueUrl, 5000);
                    tryVerify(() => isBlue());
                    tryVerify(() => isTileBlue(swap), 5000);

                    console.log("Thumbnail replace passed");
                    Qt.quit();
                    return;
                }

                // A fresh process over the same cache must not show the old
                // orange entry that was written before the replacement.
                select(swap);
                tryVerify(() => pane.previewFile !== "");
                tryVerify(() => previewImage.status === Image.Ready);
                tryVerify(() => isBlue());
                tryVerify(() => isTileBlue(swap));

                // An ordinary edit may keep its old preview while reloading.
                // Refreshing a different file should leave that stand-in alone.
                const otherKey = Backend.thumbnailKey(blueFixture, 128);
                Backend.thumbnail(blueFixture, 128, 1, null);
                tryVerify(() => Backend.thumbnailReady(blueFixture, 128));
                const standIn = Backend.thumbnails[otherKey];
                Backend.forgetThumbnailsForPath(blueFixture);
                compare(Backend.earlier[otherKey], standIn);

                // Individual preview refresh regenerates the same cache path.
                openThumbnailsSettings();
                const refreshBtn = findChild(settingsWin, "refreshPreviewButton");
                const refreshConf = findChild(settingsWin, "refreshPreviewConfirm");
                const thumbStatus = findChild(settingsWin, "thumbnailStatus");
                const beforeRefreshFile = pane.previewFile;
                const beforeRefreshUrl = String(previewImage.source);
                tryCompare(refreshBtn, "enabled", true);
                refreshBtn.clicked();
                tryCompare(refreshConf, "opened", true);
                refreshConf.confirmed();
                refreshConf.close();
                tryVerify(() => !settingsWin.thumbnailBusy && thumbStatus.text.includes("Preview refreshed"));
                tryVerify(() => pane.previewFile !== "" && previewImage.status === Image.Ready, 5000);
                tryVerify(() => String(previewImage.source) !== beforeRefreshUrl, 5000);
                compare(pane.previewFile, beforeRefreshFile);
                compare(Backend.earlier[otherKey], standIn);
                verify(!Object.keys(Backend.earlier).some(key => key.startsWith(swap + "|")));
                tryVerify(() => isBlue());
                tryVerify(() => isTileBlue(swap), 5000);

                // Clearing the whole cache also reloads the open preview.
                const clearBtn = findChild(settingsWin, "clearCacheButton");
                const clearConf = findChild(settingsWin, "clearCacheConfirm");
                const beforeClearUrl = String(previewImage.source);
                clearBtn.clicked();
                tryCompare(clearConf, "opened", true);
                clearConf.confirmed();
                clearConf.close();
                tryVerify(() => !settingsWin.thumbnailBusy && thumbStatus.text === "Thumbnail cache cleared");
                tryVerify(() => pane.previewFile !== "" && previewImage.status === Image.Ready, 5000);
                tryVerify(() => String(previewImage.source) !== beforeClearUrl, 5000);
                compare(Object.keys(Backend.earlier).length, 0);
                tryVerify(() => isBlue());
                tryVerify(() => isTileBlue(swap), 5000);

                settingsWin.visible = false;
                tryCompare(settingsWin, "visible", false);

                // Replace while another item is selected, then reselect the
                // replaced file: the preview must load the new pixels.
                select(other);
                const listingBefore = main.lastListingId;
                replaceFile(greenFixture, swap, mtimeNs);
                tryVerify(() => main.lastListingId > listingBefore, 5000);
                select(swap);
                tryVerify(() => pane.previewFile !== "" && previewImage.status === Image.Ready, 5000);
                tryVerify(() => isGreen(), 5000);
                tryVerify(() => isTileGreen(swap), 5000);

                // Control: an ordinary edit with a later timestamp updates on
                // the live refresh path too.
                replaceFile(blueFixture, swap, mtimeNs, "1000000000");
                tryVerify(() => previewImage.status === Image.Ready && isBlue(), 5000);
                tryVerify(() => isTileBlue(swap), 5000);
                verify(main.selectedPath === swap);

                // Replacing a cached image at the same path must reload through
                // a new URL: Qt's URL cache cannot keep the old pixels when the
                // regenerated cache file stays at the previous path.
                const probe = Qt.createQmlObject(
                    "import QtQuick; Image { width: 40; height: 40; cache: true }",
                    main, "thumbnailProbe");
                probe.x = 0;
                probe.y = 0;
                probe.z = 1000;
                probe.source = Urls.versionedFileUrl(probePath, "1");
                tryVerify(() => probe.status === Image.Ready);
                tryVerify(() => isOrangeColor(pixelOf(probe, main)), 5000);
                writeFile(probeBlue, probePath);
                probe.source = Urls.versionedFileUrl(probePath, "2");
                tryVerify(() => probe.status === Image.Ready);
                tryVerify(() => isBlueColor(pixelOf(probe, main)), 5000);
                probe.destroy();

                console.log("Thumbnail restart passed");
                Qt.quit();
            }
        }
    }
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by file-open-with.sh.
import QtQuick
import QtTest
import Quickshell
import Quickshell.Io
import Lithic
import "Singletons"

ShellRoot {
    FloatingWindow {
        // Match the application's minimum window, including the footer.
        implicitWidth: 480
        implicitHeight: 560
        MainWindow {
            id: main
            anchors.fill: parent
        }

        FileView {
            id: launchLog
            path: Quickshell.env("RYOFILES_GIO_LOG")
            blockLoading: true
            printErrors: false
        }

        FileView {
            id: mimeApps
            path: Quickshell.env("XDG_CONFIG_HOME") + "/mimeapps.list"
            blockLoading: true
            printErrors: false
        }

        Process {
            id: chmodProcess
            property bool exited: false
            property int code: -1
            running: false
            onExited: (exitCode, exitStatus) => {
                chmodProcess.code = exitCode;
                chmodProcess.exited = true;
            }
        }

        TestCase {
            when: main.usingBackend && main.files.length === 10

            property var menu
            property var openWith
            property var dialog
            property var search
            property var list
            readonly property string dataHome: Quickshell.env("XDG_DATA_HOME")
            readonly property string configHome: Quickshell.env("XDG_CONFIG_HOME")
            readonly property string appsDir: dataHome + "/applications"

            function deepFind(item, name) {
                if (!item) return null;
                if (item.objectName === name) return item;
                const kids = item.children || [];
                for (let i = 0; i < kids.length; ++i) {
                    const found = deepFind(kids[i], name);
                    if (found) return found;
                }
                if (item.contentItem && item.contentItem !== item) {
                    const found = deepFind(item.contentItem, name);
                    if (found) return found;
                }
                return null;
            }

            function byName(name) {
                return deepFind(dialog, name) || findChild(dialog, name);
            }

            function scanButton(item, text) {
                if (!item || item.visible === false) return null;
                if (typeof item.clicked === "function" && item.text === text)
                    return item;
                const kids = item.children || [];
                for (let i = 0; i < kids.length; ++i) {
                    const found = scanButton(kids[i], text);
                    if (found) return found;
                }
                if (item.contentItem && item.contentItem !== item) {
                    const found = scanButton(item.contentItem, text);
                    if (found) return found;
                }
                return null;
            }

            function actionButton(text) {
                return scanButton(dialog.contentItem, text) || scanButton(dialog, text);
            }

            function rowHeight(entry) {
                return entry && entry.divider ? Lithic.style.size.hairline : Tone.menuItem;
            }

            function rowY(panel, index) {
                let y = Tone.menuPad;
                for (let i = 0; i < index; ++i)
                    y += rowHeight(panel.items[i]) + Tone.menuItemGap;
                return y + rowHeight(panel.items[index]) / 2;
            }

            function clickButton(item) {
                // Filtering the list can move the footer before the next frame.
                verify(waitForPolish(main.Window.window));
                mouseMove(item, item.width / 2, item.height / 2);
                mouseClick(item, item.width / 2, item.height / 2);
            }

            function clickAction(text) {
                const button = actionButton(text);
                verify(button !== null, "dialog action missing: " + text);
                verify(button.enabled, "dialog action disabled: " + text);
                clickButton(button);
            }

            function rightClick(name) {
                const box = findChild(main, "selectionBox");
                if (name) {
                    const index = main.shownFiles.findIndex(item => item.name === name);
                    verify(index >= 0, "missing shown entry " + name);
                    box.view.positionViewAtIndex(index, main.detailsView ? ListView.Center : GridView.Center);
                    wait(50);
                    const hit = box.view.itemAtIndex(index).hitArea;
                    mouseClick(hit, hit.width / 2, hit.height / 2, Qt.RightButton);
                } else {
                    mouseClick(box, 3, box.height - 5, Qt.RightButton);
                }
                tryCompare(menu, "visible", true);
            }

            function openWithIndex() {
                return menu.items.findIndex(item => item.action === "openWith");
            }

            function openSubmenuWithPointer() {
                const index = openWithIndex();
                verify(index >= 0, "Open with row missing");
                // Move to the menu padding first so a repeated hover still sends
                // a pointer move to the row.
                mouseMove(menu, 1, 1);
                mouseMove(menu, menu.width / 2, rowY(menu, index));
                tryCompare(openWith, "visible", true);
                tryCompare(openWith, "loading", false);
            }

            function refreshRefs() {
                search = byName("openWithSearch");
                list = byName("openWithApps");
                verify(search !== null && list !== null, "dialog controls missing");
            }

            function openPicker(name = "notes.txt") {
                rightClick(name);
                openSubmenuWithPointer();
                const other = openWith.items.findIndex(item => item.action === "__other");
                verify(other >= 0, "Other Apps row missing");
                mouseClick(openWith, openWith.width / 2, rowY(openWith, other));
                tryCompare(dialog, "opened", true);
                tryCompare(dialog, "loading", false);
                // The shared dialog morphs and scales open; wait until it
                // stops moving so pointer clicks land on the controls.
                tryVerify(() => !dialog._morphing && dialog.opacity === 1
                    && dialog.scale === 1 && dialog.slideOffset === 0);
                refreshRefs();
                verify(dialog.y >= 0 && dialog.y + dialog.height <= main.height,
                    "Open with must keep the actions in the window");
            }

            function closePicker() {
                if (!dialog.visible) return;
                search.forceActiveFocus();
                if (search.text.length > 0) {
                    keyClick(Qt.Key_Escape);
                    tryCompare(search, "text", "");
                }
                keyClick(Qt.Key_Escape);
                tryCompare(dialog, "visible", false);
            }

            function launches() {
                launchLog.reload();
                launchLog.waitForJob();
                const raw = launchLog.text().trim();
                return raw.length === 0 ? [] : raw.split("\n");
            }

            function configText() {
                mimeApps.reload();
                mimeApps.waitForJob();
                return mimeApps.text();
            }

            function setConfigWritable(writable) {
                chmodProcess.command = ["chmod", writable ? "700" : "500", configHome];
                chmodProcess.exited = false;
                chmodProcess.code = -1;
                chmodProcess.running = true;
                tryVerify(() => chmodProcess.exited);
                compare(chmodProcess.code, 0);
            }

            function checkMenuHandlers() {
                menu = findChild(main, "fileMenu");
                openWith = findChild(main, "openWithMenu");
                dialog = findChild(main, "openWithDialog");
                verify(dialog !== null);
                const docs = main.currentPath;
                main.chooseLayout(0);
                wait(150);

                // A pointer hover opens the handler submenu on a fresh menu,
                // and Escape closes the submenu before the menu behind it.
                rightClick("notes.txt");
                openSubmenuWithPointer();
                verify(!openWith.activeFocus, "hover must leave keyboard focus on the host");
                const textHandlers = openWith.items.filter(item => item.action && item.action !== "__other");
                compare(textHandlers.map(item => item.action), ["writer.desktop", "vim.desktop"]);
                verify(!textHandlers.some(item => item.action === "quiet.desktop"),
                    "NoDisplay handler must not appear in the menu");
                keyClick(Qt.Key_Escape);
                tryCompare(openWith, "visible", false);
                verify(menu.visible);
                // A replay at the same spot after Escape must not undo it.
                const y = rowY(menu, openWithIndex());
                mouseMove(menu, menu.width / 2, y);
                verify(waitForPolish(main.Window.window));
                verify(!openWith.visible, "a stationary pointer reopened the submenu");
                mouseMove(menu, menu.width / 2 + 4, y);
                tryCompare(openWith, "visible", true);
                keyClick(Qt.Key_Escape);
                tryCompare(openWith, "visible", false);
                keyClick(Qt.Key_Escape);
                tryCompare(menu, "visible", false);

                // Folders, folder links and multi-selection have no Open with.
                for (const name of ["folder", "linkdir"]) {
                    rightClick(name);
                    verify(openWithIndex() < 0, "Open with must not be offered for " + name);
                    keyClick(Qt.Key_Escape);
                    tryCompare(menu, "visible", false);
                }
                main.selectAll();
                rightClick("notes.txt");
                verify(openWithIndex() < 0, "Open with must not be offered for several files");
                keyClick(Qt.Key_Escape);
                tryCompare(menu, "visible", false);

                // A single file opens the handler submenu, default first.
                main.pickFile(docs + "/notes.txt", Qt.NoModifier);
                rightClick("notes.txt");
                const index = openWithIndex();
                verify(index >= 0, "Open with row missing for a file");
                // A stationary pointer may resend its position as the rows
                // settle. Hover must not divert Home or Down to the child.
                openSubmenuWithPointer();
                keyClick(Qt.Key_Home);
                for (let i = 0; i < index; ++i)
                    if (!menu.items[i].divider) keyClick(Qt.Key_Down);
                compare(menu.focusedIndex, index);
                keyClick(Qt.Key_Return);
                tryCompare(openWith, "visible", true);
                tryCompare(openWith, "focusedIndex", 0);
                tryVerify(() => !openWith.loading && openWith.activeFocus);
                const handlers = openWith.items.filter(item => item.action && item.action !== "__other");
                compare(handlers.map(item => item.action), ["writer.desktop", "vim.desktop"]);
                const writer = openWith.items.find(item => item.action === "writer.desktop");
                compare(writer.extension, "Default");
                verify(openWith.items.some(item => item.action === "__other"));
                compare(openWith.items[openWith.focusedIndex].action, "writer.desktop");

                // Choosing the default handler launches it through the backend.
                keyClick(Qt.Key_Return);
                tryCompare(openWith, "visible", false);
                tryCompare(menu, "visible", false);
                tryVerify(() => launches().length === 1);
                compare(launches()[0], appsDir + "/writer.desktop|" + docs + "/notes.txt");
                tryCompare(main, "notice", "Opened notes.txt");
                verify(!main.noticeIsError);

                // GIO handler lookup failure still leaves Other Apps available.
                rightClick("failmime.txt");
                keyClick(Qt.Key_Home);
                for (let i = 0; i < openWithIndex(); ++i)
                    if (!menu.items[i].divider) keyClick(Qt.Key_Down);
                keyClick(Qt.Key_Return);
                tryCompare(openWith, "visible", true);
                tryVerify(() => !openWith.loading);
                verify(openWith.failure.length > 0);
                tryVerify(() => openWith.items[openWith.focusedIndex]?.action === "__other");
                keyClick(Qt.Key_Escape);
                verify(!openWith.visible && menu.visible);
                keyClick(Qt.Key_Escape);
                tryCompare(menu, "visible", false);

                // GIO only knows mpv and its NoDisplay umpv wrapper for mp4; VLC
                // is discovered from its desktop MimeType declaration. Valen
                // only handles audio and must not be offered for videos.
                rightClick("video.mp4");
                openSubmenuWithPointer();
                const videoHandlers = openWith.items.filter(item => item.action && item.action !== "__other");
                compare(videoHandlers.map(item => item.action), ["mpv.desktop", "vlc.desktop"]);
                compare(openWith.items.find(item => item.action === "mpv.desktop").extension, "Default");
                verify(!openWith.items.some(item => item.action === "umpv.desktop"),
                    "NoDisplay mpv wrapper must not appear in the menu");
                verify(!openWith.items.some(item => item.action === "valen.desktop"),
                    "Music-only Valen must not appear as a video handler");
                keyClick(Qt.Key_Escape);
                tryCompare(openWith, "visible", false);
                keyClick(Qt.Key_Escape);
                tryCompare(menu, "visible", false);

                // Each video container keeps its own handler list and default.
                rightClick("video.mkv");
                openSubmenuWithPointer();
                const mkvHandlers = openWith.items.filter(item => item.action && item.action !== "__other");
                compare(mkvHandlers.map(item => item.action), ["mkvplayer.desktop"]);
                compare(openWith.items.find(item => item.action === "mkvplayer.desktop").extension, "Default");
                keyClick(Qt.Key_Escape);
                tryCompare(openWith, "visible", false);
                keyClick(Qt.Key_Escape);
                tryCompare(menu, "visible", false);
            }

            function checkPickerAndLaunch() {
                const docs = main.currentPath;
                main.pickFile(docs + "/notes.txt", Qt.NoModifier);
                openPicker("notes.txt");

                compare(dialog.path, docs + "/notes.txt");
                compare(dialog.contentType, "text/plain");
                compare(dialog.typeLabel, "Plain text document");
                compare(dialog.canSetDefault, true);
                compare(dialog.defaultId, "writer.desktop");
                compare(dialog.defaultOverridden, false);
                compare(dialog.defaultName, "Writer");
                compare(dialog.showingAll, false);
                compare(dialog.appsLoaded, false, "Show all apps must load lazily");
                compare(dialog.apps.length, 0);
                compare(dialog.handlers.map(app => app.id), ["writer.desktop", "vim.desktop"]);
                compare(dialog.matches.map(app => app.id), ["writer.desktop", "vim.desktop"]);
                verify(!dialog.matches.some(app => app.id === "valen.desktop"));
                compare(byName("openWithTypeLabel").text, "Plain text document");
                compare(byName("openWithContentType").text, "text/plain");
                verify(byName("openWithContentType").visible);
                compare(byName("openWithDefaultApp").text, "Default app: Writer");
                compare(byName("openWithScope").text, "Apps that handle this type");

                // The default handler starts selected: its checkbox is checked
                // and locked, and reset is absent because nothing is overridden.
                compare(dialog.activeIndex, 0);
                compare(dialog.activeEligible, true);
                compare(dialog.activeIsDefault, true);
                compare(dialog.alwaysUse, true);
                compare(dialog.alwaysEnabled, false);
                const always = byName("openWithAlways");
                compare(always.ticked, "all");
                compare(always.enabled, false);
                compare(always.text, "Always use Writer for Plain text document");
                compare(byName("openWithAlwaysLabel").text, "Always use Writer for Plain text document");
                compare(byName("openWithDefaultHint").text,
                    "This is the system default app for this file type");
                verify(!byName("openWithResetDefault").visible,
                    "system default must not offer reset");
                verify(byName("openWithShowAll").visible);
                compare(byName("openWithShowAll").text, "Show all apps");

                // Keyboard moves through the handlers; a non-default handler
                // gets an unchecked, enabled checkbox.
                search.forceActiveFocus();
                keyClick(Qt.Key_Down);
                tryCompare(dialog, "activeIndex", 1);
                compare(dialog.activeApp.id, "vim.desktop");
                compare(dialog.activeIsDefault, false);
                compare(dialog.alwaysUse, false);
                compare(dialog.alwaysEnabled, true);
                compare(always.ticked, "none");
                compare(always.enabled, true);
                compare(always.text, "Always use Vim for Plain text document");
                keyClick(Qt.Key_Up);
                tryCompare(dialog, "activeIndex", 0);
                compare(dialog.alwaysUse, true);

                search.text = "Vim";
                compare(dialog.matches.map(app => app.id), ["vim.desktop"]);
                tryCompare(dialog, "activeIndex", 0);
                compare(dialog.activeIsDefault, false);
                compare(dialog.alwaysUse, false);
                compare(dialog.alwaysEnabled, true);

                // Show all apps is an explicit second step that reveals the full
                // installed catalog, including apps that do not handle the type.
                clickButton(byName("openWithShowAll"));
                tryCompare(dialog, "showingAll", true);
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                const catalog = ["broken.desktop", "editor.desktop", "gwenview.desktop",
                    "mkvplayer.desktop", "mpv.desktop", "valen.desktop", "vim.desktop",
                    "vlc.desktop", "writer.desktop", "zeta.desktop"];
                compare(dialog.matches.map(app => app.id), catalog);
                compare(byName("openWithScope").text, "All installed apps");
                compare(byName("openWithShowAll").text, "Show apps for this type");
                verify(dialog.apps.every(app => app.mediaPlayer === undefined),
                    "the catalog no longer carries media-player heuristic fields");
                const valen = dialog.apps.find(app => app.id === "valen.desktop");
                compare(valen.name, "Valen");
                compare(valen.genericName, "Music Player");
                compare(valen.keywords, ["music", "songs"]);
                compare(valen.command, "valen %U");

                // Search in the full catalog matches name, generic name, keywords
                // and command.
                search.text = "notes";
                compare(dialog.matches.map(app => app.id), ["editor.desktop"]);
                search.text = "arch";
                compare(dialog.matches.map(app => app.id), ["zeta.desktop"]);
                search.text = "editor --new";
                compare(dialog.matches.map(app => app.id), ["editor.desktop"]);
                search.text = "no-such-app";
                compare(dialog.matches.length, 0);
                verify(byName("openWithEmpty").visible);
                compare(byName("openWithEmpty").text,
                    "No installed app matches \u201cno-such-app\u201d");

                // An app that does not handle this type can be opened once but
                // never made the default, even when it declares Player categories.
                search.text = "Valen";
                compare(dialog.matches.map(app => app.id), ["valen.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.activeIsDefault, false);
                compare(dialog.alwaysUse, false);
                compare(dialog.alwaysEnabled, false);
                compare(always.ticked, "none");
                compare(always.enabled, false);
                compare(always.text, "Always use Valen for Plain text document");
                compare(byName("openWithDefaultHint").text,
                    "This app doesn't list this file type. You can still open it once.");
                verify(!byName("openWithResetDefault").visible);
                clickButton(always);
                wait(50);
                compare(dialog.alwaysUse, false, "ineligible app must not accept the checkbox");

                // Returning to the type list drops ineligible apps again.
                clickButton(byName("openWithShowAll"));
                tryCompare(dialog, "showingAll", false);
                compare(dialog.matches.map(app => app.id), ["writer.desktop", "vim.desktop"]);
                compare(dialog.activeIndex, 0);

                // Open one non-video file through the explicit Show all apps list
                // with the Open action and run the chosen app, not a media player.
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                search.text = "Editor";
                compare(dialog.matches.map(app => app.id), ["editor.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.alwaysEnabled, false);
                let before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/editor.desktop|" + docs + "/notes.txt");
                tryCompare(main, "notice", "Opened notes.txt");
                verify(!main.noticeIsError);

                // Reopening resets to the handler list and lazy catalog state.
                main.pickFile(docs + "/notes.txt", Qt.NoModifier);
                openPicker("notes.txt");
                compare(dialog.showingAll, false);
                compare(dialog.appsLoaded, false);
                compare(dialog.matches.map(app => app.id), ["writer.desktop", "vim.desktop"]);

                // Enter accepts the highlighted handler with the checkbox
                // unchecked, launching once without saving a default.
                search.text = "Vim";
                tryVerify(() => dialog.activeApp && dialog.activeApp.id === "vim.desktop");
                verify(!dialog.alwaysUse);
                search.forceActiveFocus();
                before = launches().length;
                keyClick(Qt.Key_Return);
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/vim.desktop|" + docs + "/notes.txt");
                verify(!configText().includes("text/plain="),
                    "a one-off open must not save a default");

                // A video dialog starts with video handlers only: Valen is absent
                // from the main list and appears disabled behind Show all apps.
                main.pickFile(docs + "/video.mp4", Qt.NoModifier);
                openPicker("video.mp4");
                compare(dialog.contentType, "video/mp4");
                compare(dialog.typeLabel, "MP4 video");
                compare(dialog.defaultId, "mpv.desktop");
                compare(dialog.handlers.map(app => app.id), ["mpv.desktop", "vlc.desktop"]);
                compare(dialog.matches.map(app => app.id), ["mpv.desktop", "vlc.desktop"]);
                verify(!dialog.matches.some(app => app.id === "valen.desktop"),
                    "music-only Valen must not appear in the video handler list");
                verify(!dialog.matches.some(app => app.id === "umpv.desktop"));
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                verify(dialog.apps.some(app => app.id === "valen.desktop"));
                search.text = "Valen";
                compare(dialog.matches.map(app => app.id), ["valen.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.alwaysEnabled, false);
                compare(byName("openWithDefaultHint").text,
                    "This app doesn't list this file type. You can still open it once.");

                // Switching back and double-clicking a handler launches it as a
                // one-off open too.
                clickButton(byName("openWithShowAll"));
                tryCompare(dialog, "showingAll", false);
                tryVerify(() => list.count === 2 && list.itemAtIndex(1) !== null);
                const vlcRow = list.itemAtIndex(1);
                before = launches().length;
                mouseDoubleClickSequence(vlcRow, vlcRow.width / 2, vlcRow.height / 2);
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/vlc.desktop|" + docs + "/video.mp4");
                tryCompare(main, "notice", "Opened video.mp4");
                verify(!main.noticeIsError);
                verify(!configText().includes("video/mp4="),
                    "double-clicking without the checkbox must not save a default");
            }

            function checkAudioHandlers() {
                const docs = main.currentPath;
                main.pickFile(docs + "/song.mp3", Qt.NoModifier);
                openPicker("song.mp3");
                compare(dialog.contentType, "audio/mpeg");
                compare(dialog.matches.map(app => app.id), ["valen.desktop"]);
                verify(!dialog.appsLoaded);
                closePicker();

                main.pickFile(docs + "/video.mkv", Qt.NoModifier);
                openPicker("video.mkv");
                compare(dialog.matches.map(app => app.id), ["mkvplayer.desktop"]);
                verify(!dialog.appsLoaded);
                closePicker();
            }

            function checkDefaults() {
                const docs = main.currentPath;
                let config;

                // Tick the single checkbox before opening: the chosen handler
                // is saved for this MIME type and then the file is opened.
                main.pickFile(docs + "/notes.txt", Qt.NoModifier);
                openPicker("notes.txt");
                search.text = "Vim";
                tryVerify(() => dialog.activeApp && dialog.activeApp.id === "vim.desktop");
                verify(dialog.alwaysEnabled && !dialog.alwaysUse);
                const always = byName("openWithAlways");
                clickButton(always);
                tryCompare(dialog, "alwaysUse", true);
                compare(always.ticked, "all");
                let before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/vim.desktop|" + docs + "/notes.txt");
                tryCompare(main, "notice", "Opened notes.txt");
                verify(!main.noticeIsError);
                config = configText();
                verify(config.includes("# seeded comment\n"), "comment must survive");
                verify(config.includes("application/pdf=evince.desktop\n"), "other type must survive");
                verify(config.includes("text/plain=vim.desktop\n"), "new default must be saved");
                verify(!config.includes("video/mp4="), "unrelated type must not be added");

                // Reopening shows this type's saved default selected, checked
                // and locked, with reset now available because it is overridden.
                openPicker("notes.txt");
                compare(dialog.contentType, "text/plain");
                compare(dialog.defaultId, "vim.desktop");
                compare(dialog.defaultOverridden, true);
                compare(dialog.defaultName, "Vim");
                compare(dialog.handlers.map(app => app.id), ["vim.desktop", "writer.desktop"]);
                compare(dialog.matches.map(app => app.id), ["vim.desktop", "writer.desktop"]);
                compare(dialog.activeApp.id, "vim.desktop");
                compare(dialog.activeIsDefault, true);
                compare(dialog.alwaysUse, true);
                compare(dialog.alwaysEnabled, false);
                compare(byName("openWithDefaultHint").text,
                    "This is the default app you chose for this file type");
                verify(byName("openWithResetDefault").visible);
                compare(byName("openWithResetDefault").text, "Reset to system default");
                closePicker();

                // A save failure keeps the dialog open with the cause and
                // launches nothing; retrying after the obstacle clears works.
                main.pickFile(docs + "/video.mp4", Qt.NoModifier);
                openPicker("video.mp4");
                compare(dialog.contentType, "video/mp4");
                compare(dialog.typeLabel, "MP4 video");
                compare(dialog.defaultId, "mpv.desktop");
                compare(dialog.defaultOverridden, false);
                search.text = "VLC";
                tryVerify(() => dialog.activeApp && dialog.activeApp.id === "vlc.desktop");
                verify(dialog.alwaysEnabled && !dialog.alwaysUse);
                clickButton(always);
                tryCompare(dialog, "alwaysUse", true);
                before = launches().length;
                setConfigWritable(false);
                clickAction("Open");
                tryVerify(() => !dialog.saving && dialog.actionError.length > 0);
                compare(dialog.actionError, "Could not save the default app");
                verify(dialog.visible, "a failed default save must keep the dialog open");
                compare(dialog.alwaysUse, true);
                compare(dialog.activeApp.id, "vlc.desktop");
                compare(launches().length, before, "a failed default save must not launch");
                verify(byName("openWithActionError").visible);
                setConfigWritable(true);
                clickAction("Open");
                tryVerify(() => !dialog.saving);
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/vlc.desktop|" + docs + "/video.mp4");
                tryCompare(main, "notice", "Opened video.mp4");
                verify(!main.noticeIsError);
                config = configText();
                verify(config.includes("video/mp4=vlc.desktop\n"), "video default must be saved");
                verify(config.includes("text/plain=vim.desktop\n"), "text default must be kept");
                verify(config.includes("[Added Associations]\ntext/html=firefox.desktop;\n"),
                    "unrelated sections must survive");
                verify(!config.includes("video/x-matroska="), "mkv default must be untouched");

                // The .mkv dialog keeps its own handlers and default while the
                // .mp4 default is overridden.
                main.pickFile(docs + "/video.mkv", Qt.NoModifier);
                openPicker("video.mkv");
                compare(dialog.contentType, "video/x-matroska");
                compare(dialog.typeLabel, "Matroska video");
                compare(dialog.defaultId, "mkvplayer.desktop");
                compare(dialog.defaultOverridden, false);
                compare(dialog.defaultName, "MKV Player");
                compare(dialog.handlers.map(app => app.id), ["mkvplayer.desktop"]);
                compare(dialog.activeApp.id, "mkvplayer.desktop");
                compare(dialog.activeIsDefault, true);
                compare(dialog.alwaysUse, true);
                compare(dialog.alwaysEnabled, false);
                verify(!byName("openWithResetDefault").visible);
                verify(!dialog.matches.some(app => app.id === "mpv.desktop"
                    || app.id === "vlc.desktop" || app.id === "valen.desktop"));
                closePicker();

                // Reset removes only this type's override and restores the
                // system default without touching the text override.
                main.pickFile(docs + "/video.mp4", Qt.NoModifier);
                openPicker("video.mp4");
                compare(dialog.defaultId, "vlc.desktop");
                compare(dialog.defaultOverridden, true);
                compare(dialog.activeApp.id, "vlc.desktop");
                compare(dialog.activeIsDefault, true);
                const reset = byName("openWithResetDefault");
                verify(reset.visible);
                clickButton(reset);
                tryVerify(() => !dialog.saving && dialog.defaultId === "mpv.desktop");
                compare(dialog.defaultOverridden, false);
                compare(dialog.defaultName, "mpv Media Player");
                verify(!reset.visible);
                compare(dialog.handlers.map(app => app.id), ["mpv.desktop", "vlc.desktop"]);
                compare(dialog.activeApp.id, "vlc.desktop");
                compare(dialog.activeIsDefault, false);
                compare(dialog.alwaysUse, false);
                compare(dialog.alwaysEnabled, true);
                config = configText();
                verify(!config.includes("video/mp4="), "reset must remove this type's override");
                verify(config.includes("text/plain=vim.desktop\n"),
                    "reset must keep another type's override");
                verify(config.includes("[Added Associations]\ntext/html=firefox.desktop;\n"),
                    "reset must keep unrelated sections");
                closePicker();

                openPicker("notes.txt");
                compare(dialog.defaultId, "vim.desktop");
                compare(dialog.defaultOverridden, true);
                verify(byName("openWithResetDefault").visible);
                closePicker();
            }

            function checkOtherAppsAndFailures() {
                const docs = main.currentPath;
                let config;

                // GIO recommends Writer here, but its desktop entry declares
                // only text. Both views must keep that choice one-off.
                main.pickFile(docs + "/shot.png", Qt.NoModifier);
                openPicker("shot.png");
                compare(dialog.contentType, "image/png");
                compare(dialog.typeLabel, "PNG image");
                compare(dialog.defaultId, "gwenview.desktop");
                compare(dialog.defaultName, "Gwenview");
                compare(dialog.handlers.map(app => app.id), ["gwenview.desktop", "writer.desktop"]);
                compare(dialog.matches.map(app => app.id), ["gwenview.desktop", "writer.desktop"]);
                verify(!dialog.matches.some(app => app.id === "editor.desktop"));
                search.text = "Writer";
                compare(dialog.activeApp.id, "writer.desktop");
                verify(!dialog.activeEligible && !dialog.alwaysEnabled && !dialog.alwaysUse);
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                search.text = "Writer";
                compare(dialog.activeApp.id, "writer.desktop");
                verify(!dialog.activeEligible && !dialog.alwaysEnabled && !dialog.alwaysUse);
                search.text = "Editor";
                compare(dialog.matches.map(app => app.id), ["editor.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.alwaysEnabled, false);
                compare(byName("openWithDefaultHint").text,
                    "This app doesn't list this file type. You can still open it once.");
                let before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/editor.desktop|" + docs + "/shot.png");
                tryCompare(main, "notice", "Opened shot.png");
                verify(!main.noticeIsError);
                const pictureLaunches = launches().filter(line => line.endsWith("|" + docs + "/shot.png"));
                compare(pictureLaunches, [appsDir + "/editor.desktop|" + docs + "/shot.png"]);
                config = configText();
                verify(!config.includes("image/png="), "previewing another type must not write its default");
                verify(config.includes("text/plain=vim.desktop\n"), "text override must still be the only change");

                // A failing launch surfaces the backend's pinned notice.
                main.pickFile(docs + "/notes.txt", Qt.NoModifier);
                openPicker("notes.txt");
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                search.text = "Broken";
                compare(dialog.matches.map(app => app.id), ["broken.desktop"]);
                before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/broken.desktop|" + docs + "/notes.txt");
                tryVerify(() => main.noticeIsError && main.notice.length > 0);
                verify(main.notice.indexOf("Could not start the app") >= 0, main.notice);

                // Generic types have no default to set, and Show all apps still
                // lets another app open the file once.
                main.pickFile(docs + "/blob.bin", Qt.NoModifier);
                openPicker("blob.bin");
                compare(dialog.contentType, "application/octet-stream");
                compare(dialog.typeLabel, "application/octet-stream");
                compare(dialog.canSetDefault, false);
                compare(dialog.defaultId, "");
                compare(dialog.defaultName, "No default app");
                compare(dialog.handlers.length, 0);
                compare(dialog.matches.length, 0);
                compare(dialog.showingAll, false);
                verify(byName("openWithEmpty").visible);
                compare(byName("openWithEmpty").text, "No apps handle this file type");
                verify(!byName("openWithResetDefault").visible);
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                search.text = "Editor";
                compare(dialog.matches.map(app => app.id), ["editor.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.alwaysEnabled, false);
                compare(dialog.alwaysUse, false);
                compare(byName("openWithDefaultHint").text,
                    "A default app cannot be set for this file type");
                before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/editor.desktop|" + docs + "/blob.bin");
                tryCompare(main, "notice", "Opened blob.bin");
                verify(!main.noticeIsError);

                // When handler lookup fails, the dialog reports why and still
                // allows Open once through Show all apps without a default.
                openPicker("failmime.txt");
                compare(dialog.typeError, "No app is set to open this file");
                compare(dialog.contentType, "");
                compare(dialog.canSetDefault, false);
                compare(dialog.handlers.length, 0);
                compare(dialog.matches.length, 0);
                verify(byName("openWithTypeError").visible);
                verify(byName("openWithShowAll").visible);
                clickButton(byName("openWithShowAll"));
                tryVerify(() => dialog.appsLoaded && !dialog.appsLoading);
                search.text = "Zeta";
                compare(dialog.matches.map(app => app.id), ["zeta.desktop"]);
                compare(dialog.activeEligible, false);
                compare(dialog.alwaysEnabled, false);
                compare(byName("openWithDefaultHint").text,
                    "The file type could not be checked, so this app cannot be made the default");
                before = launches().length;
                clickAction("Open");
                tryCompare(dialog, "visible", false);
                tryVerify(() => launches().length === before + 1);
                compare(launches()[before], appsDir + "/zeta.desktop|" + docs + "/failmime.txt");
                tryCompare(main, "notice", "Opened failmime.txt");
                verify(!main.noticeIsError);
                config = configText();
                verify(!config.includes("application/x-broken="), "failed lookup must not write a default");
                verify(config.includes("text/plain=vim.desktop\n"), "text default must remain the only change");
            }

            // These checks share a launch log and successive changes to the
            // same defaults. Only report success if the entire sequence ran.
            function test_openWith() {
                try {
                    checkMenuHandlers();
                    checkPickerAndLaunch();
                    checkAudioHandlers();
                    checkDefaults();
                    checkOtherAppsAndFailures();
                } catch (error) {
                    console.error("Open with failed", error.stack || error);
                    throw error;
                }
                console.log("Open with passed");
            }
        }
    }
}

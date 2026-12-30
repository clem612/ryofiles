// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Real folders in the disposable profile made by tabs.sh.
import QtQuick
import QtTest
import Quickshell
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/tabs.js" as Tabs

ShellRoot {
    FloatingWindow {
        implicitWidth: 1200
        implicitHeight: 700
        MainWindow { id: main; anchors.fill: parent }

        Case {
            when: main.usingBackend && main.files.length >= 2
            property var bar
            property var stage
            function part(id) { return findChild(bar, "tab-" + id); }
            function order() { return bar.ids.join(); }
            function chosen(path) {
                tryCompare(main, "currentPath", path);
                tryVerify(() => !stage.turning && main.usingBackend);
            }
            function open(path) {
                const id = main.newTab(path);
                chosen(path);
                return id;
            }
            function clickTab(id) {
                const leaf = part(id);
                verify(leaf && leaf.visible, "visible tab " + id);
                mouseClick(leaf, leaf.width / 2, leaf.height / 2);
                tryCompare(main, "activeTabId", id);
            }
            function focusTab(id) {
                const leaf = part(id);
                leaf.forceActiveFocus(Qt.TabFocusReason);
                tryVerify(() => leaf.activeFocus);
            }
            function checkDrop(path, x, y, destination) {
                const drag = bar.transfer;
                const menu = findChild(main, "fileDropMenu");
                const point = { x: x, y: y, modifiers: Qt.AltModifier, buttons: Qt.LeftButton };
                drag.begin(bar, { path: path, kind: "file" }, [path]);
                drag.track(bar, point);
                drag.finish(bar, point);
                tryVerify(() => menu.opened);
                compare(menu.destination, destination);
                compare(menu.sources.join(), path);
                menu.close();
                tryVerify(() => !menu.visible);
            }
            function picker() {
                mouseClick(findChild(main, "tabPicker"));
                const popup = findChild(main, "openTabs");
                tryVerify(() => popup.opened);
                const field = findChild(popup, "tabQuery");
                tryVerify(() => field.activeFocus);
                return popup;
            }
            function test_row() {
                main.Window.window.requestActivate();
                tryCompare(main.Window.window, "active", true);
                bar = findChild(main, "tabBar");
                stage = findChild(main, "stage");
                const docs = main.currentPath, alpha = docs + "/alpha", beta = docs + "/beta";
                const other = main.homePath + "/extra/alpha";
                compare(bar.height, 0);
                verify(!bar.visible);
                compare(stage.front.filesTop, main.lid);
                mouseClick(findChild(main, "newFolderTab"));
                tryCompare(main, "activeTabId", 2);
                tryCompare(bar, "height", FrameMetrics.tabRow);
                compare(bar.y, 0);
                compare(bar.height, stage.front.header.y);
                compare(bar.height + main.lid, stage.front.filesTop);
                verify(part(1).width <= FrameMetrics.tabMaximum);
                compare(bar.labels[1].name, "Documents · 1");
                compare(bar.labels[2].name, "Documents · 2");
                main.navigate(alpha);
                chosen(alpha);
                const third = open(beta);
                const fourth = open(main.homePath + "/pics");
                const fifth = open(other);
                compare(order(), "4,3,2,1");
                compare(bar.labels[2].parent, "Documents");
                compare(bar.labels[fifth].parent, "extra");
                // At the same x the sloping edge exposes the next tab above
                // and the nearer tab below. Both clicks must match the drawing.
                const seam = part(third).x + 9;
                checkDrop(docs + "/alpha.txt", seam, 11, beta);
                checkDrop(docs + "/alpha.txt", seam, bar.height - 4, main.homePath + "/pics");
                mouseClick(bar, seam, 11);
                tryCompare(main, "activeTabId", third);
                mouseClick(bar, seam, 11);
                tryCompare(main, "activeTabId", fifth);
                mouseClick(bar, seam, bar.height - 4);
                tryCompare(main, "activeTabId", fourth);
                mouseClick(bar, seam, bar.height - 4);
                chosen(other);
                const at = part(2).x;
                clickTab(2);
                chosen(alpha);
                compare(order(), "4,3,5,1");
                compare(part(fifth).x, at);
                clickTab(fifth);
                chosen(other);
                compare(order(), "4,3,2,1");
                // Trading places cannot trap keyboard cycling in two tabs.
                keyClick(Qt.Key_Tab, Qt.ControlModifier);
                tryCompare(main, "activeTabId", 1);
                keyClick(Qt.Key_Tab, Qt.ControlModifier);
                tryCompare(main, "activeTabId", 2);
                keyClick(Qt.Key_Tab, Qt.ControlModifier | Qt.ShiftModifier);
                tryCompare(main, "activeTabId", 1);
                chosen(docs);

                const popup = picker();
                const field = findChild(popup, "tabQuery");
                const matches = findChild(popup, "tabMatches");
                field.text = "EXTRA/ALPHA";
                tryCompare(matches, "count", 1);
                keyClick(Qt.Key_Return);
                tryVerify(() => !popup.visible);
                chosen(other);
                compare(main.activeTabId, fifth);
                picker();
                field.text = "no match anywhere";
                tryCompare(matches, "count", 0);
                keyClick(Qt.Key_Escape);
                tryVerify(() => !popup.visible);
                compare(main.activeTabId, fifth);
                compare(main.tabs.length, 5);

                // Horizontal navigation and a reorder move the keyboard with the tab.
                focusTab(fourth);
                const beforeMove = order();
                keyClick(Qt.Key_Home, Qt.ShiftModifier);
                compare(order(), beforeMove);
                keyClick(Qt.Key_End);
                keyClick(Qt.Key_End, Qt.ShiftModifier);
                compare(order(), beforeMove);
                focusTab(fourth);
                keyClick(Qt.Key_Right, Qt.ShiftModifier);
                compare(order(), "3,4,2,1");
                verify(part(fourth).activeFocus);
                keyClick(Qt.Key_Down);
                tryVerify(() => main.headerHasKeys);
                keyClick(Qt.Key_Up);
                tryVerify(() => part(third).activeFocus);
                keyClick(Qt.Key_End);
                tryVerify(() => part(1).activeFocus);
                keyClick(Qt.Key_Return);
                chosen(docs);
                tryVerify(() => main.headerHasKeys);
                keyClick(Qt.Key_Escape);
                main.pickFile(docs + "/alpha.txt", Qt.NoModifier);
                const original = main.selectedPath;
                focusTab(fourth);
                keyClick(Qt.Key_Delete);
                tryVerify(() => main.tabs.length === 4);
                compare(main.selectedPath, original);
                verify(!main.dialogVisible && main.findEntry(original) !== null);
                keyClick(Qt.Key_T, Qt.ControlModifier | Qt.ShiftModifier);
                tryVerify(() => main.tabs.length === 5);
                compare(main.activeTabId, 1);
                verify(bar.ids[1] !== fourth, "a restored tab has a fresh request owner");
                const restored = bar.ids[1];
                compare(part(restored).path, main.homePath + "/pics");
                clickTab(restored);
                tryVerify(() => main.files.some(file => file.name === "p0.png"));
                chosen(main.homePath + "/pics");
                mouseClick(stage.front.header, 60, 20, Qt.MiddleButton);
                chosen(docs);
                compare(main.activeTabId, 1);
                const undo = findChild(main, "noticeUndo");
                tryVerify(() => undo.visible);
                mouseClick(undo);
                chosen(main.homePath + "/pics");
                verify(main.activeTabId !== restored);
                tryVerify(() => main.files.some(file => file.name === "p0.png"));

                // Even at the minimum window width the stack can be searched.
                const stack = findChild(main, "tabPicker");
                const after = findChild(bar, "tabsNext");
                main.Window.window.width = 480;
                tryVerify(() => main.width === 480 && stack.visible && bar.plan.visible === 1
                    && stack.mapToItem(bar, 0, 0).y >= 0);
                verify(after.mapToItem(bar, after.width, 0).x <= stack.mapToItem(bar, 0, 0).x);
                picker().close();
                tryVerify(() => !popup.visible);
                main.Window.window.width = 760;
                const pane = findChild(main, "sidePane");
                tryVerify(() => !pane.visible && stage.front.settled && bar.width === stage.place.width
                    && bar.plan.visible === 3 && bar.plan.limit === 1 && bar.first === 0);
                verify(stack.mapToItem(bar, 0, 0).y >= 0);
                mouseClick(after);
                tryCompare(bar, "first", 1);
                const last = bar.ids[bar.wanted - 1], before = main.activeTabId;
                const x = part(last).x;
                clickTab(last);
                compare(part(before).x, x);
                compare(bar.first, 1);
                clickTab(before);
                mouseWheel(bar, 54, 24, 0, 120);
                tryCompare(bar, "first", 0);
                // A little sideways drift must not swallow a vertical scroll.
                mouseWheel(bar, 54, 24, 0, -120);
                tryCompare(bar, "first", 1);
                mouseWheel(bar, 54, 24, 12, 120);
                tryCompare(bar, "first", 0);
                mouseWheel(bar, 54, 24, -12, -120);
                tryCompare(bar, "first", 1);
                mouseWheel(bar, 54, 24, 120, 12);
                tryCompare(bar, "first", 0);
                // Qt on Wayland pairs a 120-unit wheel notch with 15 pixels.
                compare(Tabs.wheel(0, 15, 0, 120, Qt.NoScrollPhase).delta, 1);
                compare(Tabs.wheel(0, 24, 0, 288, Qt.ScrollUpdate).delta, 0.5);

                // Escape can stop a reorder without changing the saved order.
                const was = order(), y = bar.height / 2;
                const from = part(bar.ids[0]).x + 45, to = from + bar.plan.step;
                mousePress(bar, from, y, Qt.LeftButton);
                for (let n = 1; n <= 8; ++n) mouseMove(bar, from + (to - from) * n / 8, y, 12, Qt.LeftButton);
                verify(bar.dragging);
                keyClick(Qt.Key_Escape);
                mouseRelease(bar, to, y, Qt.LeftButton);
                wait(80);
                compare(order(), was);
                verify(!bar.dragging);
                verify(!part(bar.ids[0]).pressed && !part(bar.ids[0]).down);

                // Keep holding past the edge to reach a tab out of sight.
                const moved = bar.ids[0], far = bar.width - 35;
                mousePress(bar, from, y, Qt.LeftButton);
                for (let n = 1; n <= 12; ++n) mouseMove(bar, from + (far - from) * n / 12, y, 10, Qt.LeftButton);
                tryVerify(() => bar.dragging && bar.first === bar.plan.limit);
                mouseRelease(bar, far, y, Qt.LeftButton);
                tryVerify(() => !bar.dragging && bar.ids[bar.wanted - 1] === moved);
                compare(main.activeTabId, before);

                // The slot under a held close button can change identity.
                // Releasing the old press must never close its replacement.
                const close = findChild(bar, "close-" + moved);
                mousePress(close, close.width / 2, close.height / 2, Qt.LeftButton);
                main.selectTab(moved);
                mouseRelease(close, close.width / 2, close.height / 2, Qt.LeftButton);
                compare(main.tabs.length, 5);
                compare(main.activeTabId, moved);
                main.selectTab(before);
                tryVerify(() => !stage.turning);
                let undone = false;
                main.setNotice("File operation", false, () => undone = true);
                mouseClick(findChild(bar, "close-" + moved));
                tryVerify(() => main.tabs.length === 4);
                compare(main.activeTabId, before);
                compare(main.notice, "File operation");
                mouseClick(undo);
                verify(undone);
                const restore = findChild(picker(), "reopenTab");
                mouseClick(restore);
                tryVerify(() => main.tabs.length === 5 && !popup.visible);
                compare(main.activeTabId, before);

                main.chooseLayout(Config.detailsLayout);
                tryVerify(() => main.detailsView);
                compare(main.activeListing.mapToItem(main, 0, 0).y, bar.mapToItem(main, 0, bar.height + main.lid).y);
                I18n.configLang = "ar";
                tryVerify(() => main.LayoutMirroring.enabled);
                verify(part(bar.ids[0]).x > part(bar.ids[1]).x);
                focusTab(bar.ids[0]);
                keyClick(Qt.Key_Left);
                tryVerify(() => part(bar.ids[1]).activeFocus);
                I18n.configLang = "en";
                const away = main.activeTabId;
                const longTab = open(main.homePath + "/long");
                tryVerify(() => main.files.length === 120);
                for (const layout of [Config.tilesLayout, Config.detailsLayout]) {
                    main.chooseLayout(layout);
                    const rows = () => main.detailsView ? main.activeListing.rows : stage.board;
                    tryVerify(() => rows().contentHeight > rows().height + 500);
                    rows().contentY = rows().originY + 421;
                    const top = () => Math.round(rows().contentY - rows().originY);
                    tryCompare(rows(), "contentY", rows().originY + 421);
                    main.selectTab(away);
                    tryVerify(() => !stage.turning);
                    main.selectTab(longTab);
                    chosen(main.homePath + "/long");
                    compare(top(), 421, "return to the same part of a long folder");
                }
                main.navigate(main.homePath);
                chosen(main.homePath);
                main.chooseView("overview");
                tryVerify(() => main.overview);
                verify(bar.visible && main.tabHeader === null);
                verify(!findChild(main, "tabDivider").visible);
                verify(stage.home.y >= bar.y + bar.height);
                for (const id of bar.ids.slice()) main.closeTab(id);
                tryCompare(bar, "height", 0);
                compare(stage.home.y, 0);
                const oneUp = findChild(main, "one-up");
                verify(oneUp !== null && oneUp.visible && oneUp.parent !== bar);
                main.navigate(alpha);
                chosen(alpha);
                compare(oneUp.up.path, docs);
                mouseClick(oneUp, oneUp.width / 2, oneUp.height / 2, Qt.MiddleButton);
                tryVerify(() => main.tabs.length === 2 && main.currentPath === docs);
                main.closeTab(main.activeTabId);
                chosen(alpha);
                mouseClick(oneUp, oneUp.width / 2, oneUp.height / 2);
                chosen(docs);
                console.log("TabRow passed");
            }
        }
    }
}

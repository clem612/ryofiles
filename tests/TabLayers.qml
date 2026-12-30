// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The tab pocket, title and files must stay together, including between frames.
import QtQuick
import QtTest
import Quickshell
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 1200
        implicitHeight: 700
        MainWindow { id: main; anchors.fill: parent }

        Case {
            when: main.usingBackend && main.files.length >= 2
            property var bar
            property var stage
            property var tools
            property var picker
            property var side
            property var divider
            function checkFrame() {
                const header = stage.front.header;
                const from = item => item.mapToItem(bar, 0, 0);
                compare(bar.y, 0);
                compare(header.y, bar.height);
                compare(divider.visible, bar.visible);
                if (divider.visible) {
                    const edge = from(divider);
                    compare(edge.y, bar.height);
                    fuzzyCompare(I18n.rtl ? edge.x : edge.x + divider.width, I18n.rtl ? 0 : bar.width, 0.1);
                    const overlap = divider.width - (bar.width - header.width);
                    verify(overlap >= 0 && overlap <= bar.sheetCorner, "divider meets the shoulder");
                    if (bar.height === FrameMetrics.tabRow) compare(divider.opacity, 1);
                }
                compare(from(main.activeListing).y, main.filesTop);
                compare(stage.front.filesTop, main.filesTop);
                compare(from(tools).y + tools.height / 2, main.filesTop - main.lid / 2);
                if (side.visible && !main.drawerOver) compare(side.y, 0);
                if (picker.visible && main.stacked) {
                    verify(from(picker).y >= 0);
                    verify(from(picker).y + picker.height <= from(tools).y);
                }
            }
            function within(item) {
                const pos = item.mapToItem(bar, 0, 0);
                verify(pos.x >= 0 && pos.x + item.width <= bar.width + 0.5, item.objectName + " outside sheet");
            }
            function test_layers() {
                compare(Lithic.design, Quickshell.env("LITHIC_DESIGN"));
                compare(Lithic.dark, Quickshell.env("LITHIC_MODE") === "dark");
                bar = findChild(main, "tabBar");
                stage = findChild(main, "stage");
                tools = findChild(main, "viewTools");
                picker = findChild(main, "tabPicker");
                side = findChild(main, "sidePane");
                divider = findChild(main, "tabDivider");
                const docs = main.currentPath;
                tryVerify(() => !stage.turning && stage.front.settled);
                compare(bar.height, 0);
                checkFrame();

                // Interrupt an opening, then change the motion policy mid-slide.
                Lithic.motionScale = 3;
                const copy = main.newTab();
                tryVerify(() => bar.height > 0 && bar.height < FrameMetrics.tabRow);
                checkFrame();
                const folding = findChild(bar, "tab-1");
                const name = folding.title, width = folding.width;
                main.closeTab(copy);
                compare(bar.wanted, 0);
                verify(folding.visible && !folding.enabled);
                compare(folding.tab, 0);
                compare(folding.path, "");
                compare(folding.title, name);
                compare(folding.width, width);
                tryCompare(bar, "height", 0);
                compare(bar.drawn, 0);
                checkFrame();
                const other = main.newTab();
                tryVerify(() => bar.height > 0 && bar.height < FrameMetrics.tabRow);
                Lithic.reduceMotion = true;
                compare(bar.height, FrameMetrics.tabRow);
                checkFrame();
                main.navigate(docs + "/alpha");
                tryCompare(main, "currentPath", docs + "/alpha");
                tryVerify(() => !stage.turning);

                // The active sheet comes forward without moving its rim or
                // resetting the other slot. A second press can interrupt it.
                Lithic.reduceMotion = false;
                const slot = findChild(bar, "tab-1"), x = slot.x;
                mouseClick(slot);
                compare(main.activeTabId, 1);
                tryVerify(() => stage.front.arrival > 0 && stage.front.arrival < 1);
                checkFrame();
                compare(stage.front.y, 0);
                compare(slot.x, x);
                compare(slot.tab, other);
                mouseClick(slot);
                compare(main.activeTabId, other);
                Lithic.reduceMotion = true;
                compare(stage.front.arrival, 1);
                verify(!stage.turning);
                compare(stage.front.opacity, 1);
                compare(stage.back.opacity, 0);
                // Closing a tab moves its neighbour from the painted position.
                // A motion change halfway through leaves no offset behind.
                main.newTab();
                const right = findChild(bar, "tab-1").x;
                verify(right > bar.lead);
                Lithic.reduceMotion = false;
                main.closeTab(other);
                const left = findChild(bar, "tab-1");
                compare(left.x, right);
                tryVerify(() => left.x < right && left.x > bar.lead);
                Lithic.reduceMotion = true;
                compare(left.x, bar.lead);
                compare(left.arrival, 1);
                Lithic.motionScale = 1;

                // Even the narrowest second-folder divider keeps the actions,
                // title and a working picker. The file pane starts below them.
                main.toggleBeside();
                Config.setDrawerShare(0.8);
                tryVerify(() => side.visible && bar.width === stage.place.width && bar.width < 300);
                for (const lang of ["en", "ar"]) {
                    I18n.configLang = lang;
                    tryVerify(() => main.LayoutMirroring.enabled === (lang === "ar"));
                    tryVerify(() => bar.x === stage.place.x && stage.front.header.width > 120);
                    checkFrame();
                    within(tools);
                    within(picker);
                    within(slot);
                    verify(tools.under && tools.y >= stage.front.header.y + main.lid);
                    const a = slot.mapToItem(bar, 0, 0).x, b = picker.mapToItem(bar, 0, 0).x;
                    verify(a + slot.width <= b || b + picker.width <= a);
                }
                I18n.configLang = "en";
                main.searchText = "inside";
                main.runSearch("inside", main.emptySearchFilters(), false);
                const keep = findChild(main, "keepResults");
                tryVerify(() => keep.visible && !main.searchPending);
                checkFrame();
                within(keep);
                verify(keep.x >= bar.x + stage.front.header.width + main.lid);
                main.clearSearch();
                main.toggleBeside();
                tryVerify(() => !tools.under && bar.width === stage.place.width);

                // Reopen while the last flap is being covered. The live tab
                // gets a fresh identity and its own drop destination back.
                Lithic.motionScale = 2;
                for (const active of [false, true]) {
                    const closing = active ? main.activeTabId : bar.ids[0];
                    const front = main.currentPath, behind = findChild(bar, "tab-" + bar.ids[0]).path;
                    Lithic.reduceMotion = false;
                    compare(bar.height, FrameMetrics.tabRow);
                    main.closeTab(closing);
                    tryVerify(() => bar.height > 0 && bar.height < FrameMetrics.tabRow);
                    main.reopenTab();
                    tryCompare(main, "currentPath", front);
                    tryCompare(bar, "wanted", 1);
                    verify(main.activeTabId !== closing && bar.ids[0] !== closing);
                    const live = findChild(bar, "tab-" + bar.ids[0]);
                    verify(live.visible && live.enabled);
                    compare(live.path, behind);
                    Lithic.reduceMotion = true;
                    compare(bar.height, FrameMetrics.tabRow);
                    compare(live.arrival, 1);
                    checkFrame();
                }
                main.closeTab(bar.ids[0]);
                compare(bar.height, 0);
                compare(main.filesTop, main.lid);
                console.log("TabLayers passed");
            }
        }
    }
}

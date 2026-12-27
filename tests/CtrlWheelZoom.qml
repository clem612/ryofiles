// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by ctrl-wheel-zoom.sh.
import QtQuick
import QtTest
import Quickshell
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 1000
        implicitHeight: 700
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.usingBackend && main.files.length >= 1

            function view() {
                return main.detailsView ? main.activeListing.rows : main.activeListing;
            }

            function wheel(viewport, delta, modifiers) {
                const x = viewport.width / 2;
                const y = viewport.height / 2;
                mouseWheel(viewport, x, y, 0, delta, Qt.NoButton, modifiers);
            }

            function toTop(viewport) {
                viewport.positionViewAtBeginning();
            }

            function toBottom(viewport) {
                if (typeof viewport.positionViewAtEnd === "function")
                    viewport.positionViewAtEnd();
                else
                    viewport.contentY = Math.max(viewport.originY,
                        viewport.originY + viewport.contentHeight - viewport.height);
            }

            function scrollWheel(viewport, delta, label) {
                const x = viewport.width / 2;
                const y = viewport.height / 2;
                const beforeY = viewport.contentY;
                mouseWheel(viewport, x, y, 0, delta);
                if (delta < 0)
                    tryVerify(() => viewport.contentY > beforeY, 2000, label + " scroll down");
                else
                    tryVerify(() => viewport.contentY < beforeY, 2000, label + " scroll up");
                tryVerify(() => !viewport.moving, 3000, label + " settle");
                viewport.cancelFlick();
                compare(Config.sizeStep, 4, label + " keeps size");
            }

            function checkZoom(label) {
                const viewport = view();
                verify(viewport.contentHeight > viewport.height,
                    label + " viewport must overflow");
                Config.setSizeStep(4);
                wait(300);

                for (const position of ["top", "middle", "bottom"]) {
                    if (position === "top") toTop(viewport);
                    else if (position === "bottom") toBottom(viewport);
                    else viewport.contentY = viewport.originY
                        + (viewport.contentHeight - viewport.height) / 2;
                    wait(250);
                    if (position === "middle") {
                        verify(!viewport.atYBeginning && !viewport.atYEnd,
                            label + " middle must be scrollable");
                    }

                    const beforeY = viewport.contentY;
                    wheel(viewport, 120, Qt.ControlModifier);
                    compare(Config.sizeStep, 5, label + " " + position + " zoom in");
                    wait(300);
                    wheel(viewport, -120, Qt.ControlModifier);
                    compare(Config.sizeStep, 4, label + " " + position + " zoom out");
                    wait(300);
                    fuzzyCompare(viewport.contentY, beforeY, 0.5,
                        label + " " + position + " zoom does not scroll");

                    // Ordinary wheel still scrolls and leaves the size alone.
                    if (position !== "bottom") {
                        scrollWheel(viewport, -120, label + " " + position + " ordinary down");
                        scrollWheel(viewport, 120, label + " " + position + " ordinary up");
                    } else {
                        scrollWheel(viewport, 120, label + " " + position + " ordinary up");
                    }
                }

                // Size limits hold in both directions.
                toTop(viewport);
                wait(250);
                Config.setSizeStep(1);
                wait(300);
                wheel(viewport, -120, Qt.ControlModifier);
                wait(100);
                compare(Config.sizeStep, 1, label + " minimum size limit");
                Config.setSizeStep(Config.sizeCount);
                wait(300);
                wheel(viewport, 120, Qt.ControlModifier);
                wait(100);
                compare(Config.sizeStep, Config.sizeCount, label + " maximum size limit");
            }

            function test_ctrl_wheel_zoom() {
                tryVerify(() => main.currentPath === main.homePath + "/many"
                    && main.files.length === 64);
                for (const layout of [Config.listLayout, Config.tilesLayout,
                                      Config.daysLayout, Config.detailsLayout]) {
                    main.chooseLayout(layout);
                    wait(400);
                    Config.setSizeStep(4);
                    toTop(view());
                    wait(250);
                    checkZoom("long layout " + layout);
                }

                main.navigate(main.homePath + "/one");
                tryVerify(() => main.currentPath === main.homePath + "/one"
                    && main.files.length === 1);
                for (const layout of [Config.listLayout, Config.tilesLayout,
                                      Config.daysLayout, Config.detailsLayout]) {
                    main.chooseLayout(layout);
                    wait(400);
                    Config.setSizeStep(4);
                    wait(300);
                    const viewport = view();
                    const beforeY = viewport.contentY;
                    wheel(viewport, 120, Qt.ControlModifier);
                    compare(Config.sizeStep, 5, "one item layout " + layout + " zoom in");
                    wait(300);
                    wheel(viewport, -120, Qt.ControlModifier);
                    compare(Config.sizeStep, 4, "one item layout " + layout + " zoom out");
                    wait(300);
                    fuzzyCompare(viewport.contentY, beforeY, 0.5,
                        "one item layout " + layout + " stays put");
                }

                console.log("Ctrl wheel zoom passed");
                Qt.quit();
            }
        }
    }
}

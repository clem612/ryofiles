// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Loaded only in the disposable checkout made by session.sh.
import QtQuick
import QtTest
import Quickshell
import "Singletons"

ShellRoot {
    FloatingWindow {
        implicitWidth: 900
        implicitHeight: 650
        MainWindow {
            id: main
            anchors.fill: parent
        }

        TestCase {
            when: main.usingBackend
                && (Quickshell.env("SESSION_PHASE") !== "cold" || main.files.length >= 2)

            function test_session() {
                const phase = Quickshell.env("SESSION_PHASE");
                const home = Quickshell.env("HOME");
                const docs = home + "/Documents";
                const projects = home + "/Projects";

                if (phase === "closed") {
                    // The restore launch closed its window on tab 2 after
                    // going back, so the close-time save is what this reads.
                    compare(main.tabs.length, 2);
                    compare(main.activeTabId, 2);
                    tryCompare(main, "currentPath", docs);
                    main.goForward();
                    tryCompare(main, "currentPath", projects);
                    console.log("Session closed passed");
                    Qt.quit();
                    return;
                }

                if (phase === "history_save") {
                    for (let i = 1; i <= 100; i++) {
                        main.navigate(home + "/v" + i);
                        tryCompare(main, "currentPath", home + "/v" + i);
                    }
                    compare(main.history.length, 101);
                    compare(main.historyIndex, 100);
                    main.saveSession();
                    console.log("Session history_save passed");
                    Qt.quit();
                    return;
                }

                if (phase === "history_restore") {
                    compare(main.history.length, 100);
                    compare(main.historyIndex, 99);
                    tryCompare(main, "currentPath", home + "/v100");
                    main.goBack();
                    tryCompare(main, "currentPath", home + "/v99");
                    console.log("Session history_restore passed");
                    Qt.quit();
                    return;
                }

                if (phase === "tabs65_save") {
                    for (let i = 2; i <= 65; i++) {
                        main.newTab(home + "/v" + i);
                        tryCompare(main, "activeTabId", i);
                        tryCompare(main, "currentPath", home + "/v" + i);
                    }
                    compare(main.tabs.length, 65);
                    compare(main.activeTabId, 65);
                    main.saveSession();
                    console.log("Session tabs65_save passed");
                    Qt.quit();
                    return;
                }

                if (phase === "tabs65_restore") {
                    compare(main.tabs.length, 64);
                    compare(main.activeTabId, 65);
                    compare(main.tabs[0].id, 2);
                    compare(main.tabs[63].id, 65);
                    tryCompare(main, "currentPath", home + "/v65");
                    console.log("Session tabs65_restore passed");
                    Qt.quit();
                    return;
                }

                if (phase === "unicode_save") {
                    main.navigate(home + "/u0");
                    tryCompare(main, "currentPath", home + "/u0");
                    tryCompare(main.files, "length", 461);
                    main.selectAll();
                    compare(main.selectedPaths.length, 461);
                    for (let t = 1; t < 5; t++) {
                        main.newTab(home + "/u" + t);
                        tryCompare(main, "activeTabId", t + 1);
                        tryCompare(main, "currentPath", home + "/u" + t);
                        tryCompare(main.files, "length", 461);
                        main.selectAll();
                        compare(main.selectedPaths.length, 461);
                    }
                    compare(main.tabs.length, 5);
                    compare(main.activeTabId, 5);
                    main.saveSession();
                    console.log("Session unicode_save passed");
                    Qt.quit();
                    return;
                }

                if (phase === "unicode_restore") {
                    compare(main.tabs.length, 5);
                    compare(main.activeTabId, 5);
                    tryCompare(main, "currentPath", home + "/u4");
                    compare(main.tabs.map(t => t.path).join(","),
                        [0, 1, 2, 3, 4].map(i => home + "/u" + i).join(","));
                    compare(main.history.join(","), home + "/u4");
                    console.log("Session unicode_restore passed");
                    Qt.quit();
                    return;
                }

                if (phase === "restore") {
                    // 1. Both tabs come back in the saved order, tab 1 active.
                    compare(main.tabs.length, 2);
                    compare(main.tabs.map(tab => tab.id).join(","), "2,1");
                    compare(main.activeTabId, 1);
                    tryCompare(main, "currentPath", docs);
                    // 2. The active tab keeps its history, search and selection.
                    compare(main.history.join(","), [home, docs].join(","));
                    compare(main.historyIndex, 1);
                    verify(main.searchBarOpen);
                    compare(main.searchText, "needle");
                    tryVerify(() => main.searchActive && !main.searchPending
                        && main.searchResults.length === 1
                        && main.searchResults[0].name === "needle.txt");
                    tryCompare(main, "selectedPath", docs + "/needle.txt");
                    // 3. The other tab keeps its folder, selection and history.
                    main.selectTab(2);
                    tryCompare(main, "currentPath", projects);
                    tryCompare(main, "selectedPath", projects + "/alpha.txt");
                    compare(main.history.join(","), [docs, projects].join(","));
                    compare(main.historyIndex, 1);
                    main.goBack();
                    tryCompare(main, "currentPath", docs);
                    compare(main.historyIndex, 0);
                    console.log("Session restore passed");
                    // Closing the window is the save path real sessions use.
                    main.Window.window.close();
                    wait(100);
                    Qt.quit();
                    return;
                }

                // Cold boot: no saved session, so the app opens home.
                compare(main.currentPath, home);
                compare(main.tabs.length, 1);
                compare(main.activeTabId, 1);
                // Build the state the restore phase checks: a searched and
                // selected tab 1 on Documents, tab 2 on Projects, reordered.
                main.navigate(docs);
                tryCompare(main, "currentPath", docs);
                main.openSearchBar();
                main.searchText = "needle";
                main.commitSearch();
                tryVerify(() => main.searchActive && !main.searchPending
                    && main.searchResults.length === 1
                    && main.searchResults[0].name === "needle.txt");
                main.pickFile(docs + "/needle.txt", Qt.NoModifier);
                tryCompare(main, "selectedPath", docs + "/needle.txt");
                main.newTab(docs);
                tryCompare(main, "activeTabId", 2);
                main.navigate(projects);
                tryCompare(main, "currentPath", projects);
                main.pickFile(projects + "/alpha.txt", Qt.NoModifier);
                tryCompare(main, "selectedPath", projects + "/alpha.txt");
                main.moveTab(2, 0);
                compare(main.tabs.map(tab => tab.id).join(","), "2,1");
                main.selectTab(1);
                tryCompare(main, "currentPath", docs);
                main.saveSession();
                console.log("Session cold passed");
                Qt.quit();
            }
        }
    }
}

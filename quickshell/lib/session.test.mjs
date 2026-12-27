// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const Session = require("./session.js");
const Search = require("./search.js");

{
    assert.equal(Session.parse(""), null);
    assert.equal(Session.parse("not json"), null);
    assert.equal(Session.parse("{}"), null);
    assert.equal(Session.parse('{"version":99,"tabs":[]}'), null);
    assert.equal(Session.parse('{"version":1,"tabs":[]}'), null);
    assert.equal(Session.parse('{"version":1,"tabs":[{"id":1,"path":"relative"}]}'), null);
}

{
    const state = {
        activeTabId: 2,
        tabs: [
            {
                id: 1,
                path: "/home/clem/Documents",
                history: ["/home/clem", "/home/clem/Documents"],
                historyIndex: 1,
                searchText: "keep",
                searchBarOpen: true,
                selectedPaths: ["/home/clem/Documents/keep.txt"],
                selectionAnchor: "/home/clem/Documents/keep.txt",
                searchActive: true,
                searchFilters: { type: "text", minSize: "1", maxSize: "2", date: "7d", content: "needle" }
            },
            {
                id: 2,
                path: "/home/clem/Projects/beta",
                history: ["/home/clem/Projects/alpha", "/home/clem/Projects/beta"],
                historyIndex: 1,
                selectedPaths: ["/home/clem/Projects/beta/deep.txt"],
                searchFilters: { type: "any", minSize: "", maxSize: "", date: "any", content: "" }
            }
        ]
    };
    const restored = Session.parse(Session.serialize(state));
    assert.equal(restored.activeTabId, 2);
    assert.equal(restored.tabs.length, 2);
    assert.deepEqual(restored.tabs[0].history, state.tabs[0].history);
    assert.equal(restored.tabs[0].historyIndex, 1);
    assert.equal(restored.tabs[0].searchActive, true);
    assert.deepEqual(restored.tabs[0].searchFilters, state.tabs[0].searchFilters);
    assert.deepEqual(restored.tabs[0].selectedPaths, state.tabs[0].selectedPaths);
    assert.equal(restored.tabs[0].selectionAnchor, state.tabs[0].selectionAnchor);
    assert.equal(restored.tabs[1].searchActive, false);
    assert.equal(restored.tabs[1].searchBarOpen, false);
}

// Saved filters keep an explicit zero maximum and still count as a search.
{
    const restored = Session.parse(JSON.stringify({
        version: 1,
        activeTabId: 1,
        tabs: [{
            id: 1,
            path: "/a",
            searchText: "",
            searchBarOpen: true,
            searchActive: true,
            searchFilters: { type: "any", minSize: "", maxSize: "0", date: "any", content: "" }
        }]
    }));
    assert.equal(restored.tabs[0].searchActive, true);
    assert.equal(restored.tabs[0].searchFilters.maxSize, "0");
    const fields = Search.request(restored.tabs[0].searchText,
        restored.tabs[0].searchFilters, false, 0);
    assert.equal(fields.maxSize, 0);
    assert.equal(fields.maxSizeSet, true);
}

{
    const restored = Session.parse(JSON.stringify({
        version: 1,
        activeTabId: 99,
        tabs: [
            { id: 1, path: "/a", history: ["/a", "/b"], historyIndex: 1 },
            { id: 1, path: "/c" },
            { id: 0, path: "/d" },
            { id: 4, path: "relative" },
            { id: 5, path: "/e", history: ["/e"], historyIndex: 99,
              searchText: "q", searchActive: true, searchBarOpen: false,
              searchFilters: { type: "bogus", date: "bogus", content: 7 },
              selectedPaths: ["/e", "/e", "relative", 3] }
        ]
    }));
    assert.equal(restored.activeTabId, 1);
    assert.deepEqual(restored.tabs.map(tab => tab.path), ["/a", "/c", "/d", "/e"]);
    assert.deepEqual(restored.tabs.map(tab => tab.id), [1, 2, 3, 5]);
    assert.equal(restored.tabs[0].historyIndex, 0);
    assert.deepEqual(restored.tabs[0].history, ["/a", "/b"]);
    assert.equal(restored.tabs[3].searchActive, true);
    assert.equal(restored.tabs[3].searchBarOpen, true);
    assert.equal(restored.tabs[3].searchFilters.type, "any");
    assert.equal(restored.tabs[3].searchFilters.date, "any");
    assert.equal(restored.tabs[3].searchFilters.content, "");
    assert.deepEqual(restored.tabs[3].selectedPaths, ["/e"]);
}

{
    const restored = Session.parse(JSON.stringify({
        version: 1,
        tabs: [
            { id: 1, path: "/a", searchText: "", searchActive: true,
              searchFilters: { type: "any", minSize: "", maxSize: "", date: "any", content: "" } },
            { id: 2, path: "trash:", history: ["trash:"], historyIndex: 0 },
            { id: 3, path: "~/Pictures", history: ["~/Pictures"], historyIndex: 0 }
        ]
    }));
    assert.equal(restored.tabs[0].searchActive, false);
    assert.equal(restored.tabs[1].path, "trash:");
    assert.equal(restored.tabs[2].path, "~/Pictures");
}

{
    const restored = Session.parse(JSON.stringify({
        version: 1,
        activeTabId: 1,
        tabs: [{
            id: 1,
            path: "/home/clem/Documents",
            history: ["~", "~/Documents"],
            historyIndex: 1,
            selectedPaths: ["~/Documents/a.txt"],
            selectionAnchor: "~/Documents/a.txt"
        }]
    }), "/home/clem");
    assert.equal(restored.tabs[0].path, "/home/clem/Documents");
    assert.deepEqual(restored.tabs[0].history, ["/home/clem", "/home/clem/Documents"]);
    assert.equal(restored.tabs[0].historyIndex, 1);
    assert.deepEqual(restored.tabs[0].selectedPaths, ["/home/clem/Documents/a.txt"]);
    assert.equal(restored.tabs[0].selectionAnchor, "/home/clem/Documents/a.txt");

    const saved = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: [{
            id: 1,
            path: "/home/clem/Documents",
            history: ["~", "~/Documents"],
            historyIndex: 1
        }]
    }, "/home/clem"), "/home/clem");
    assert.deepEqual(saved.tabs[0].history, ["/home/clem", "/home/clem/Documents"]);
    assert.equal(saved.tabs[0].historyIndex, 1);
}

{
    // a long session keeps the newest folders, not the first hundred
    const history = Array.from({ length: 150 }, (_, i) => "/d" + i);
    const saved = Session.parse(Session.serialize({
        activeTabId: 1, tabs: [{ id: 1, path: "/d149", history, historyIndex: 149 }]
    }, "/home/clem"), "/home/clem").tabs[0];
    assert.equal(saved.history[saved.historyIndex], "/d149");
    assert.equal(saved.history[saved.historyIndex - 1], "/d148");
}

console.log("ok session");

{
    // a kept search looks in a place of its own, for as long as the search lasts
    const tab = (extra) => Object.assign({ id: 1, path: "/home/a", searchText: "cats", searchActive: true }, extra);
    const placed = Session.parse(Session.serialize({ activeTabId: 1, tabs: [tab({ searchPlace: { scope: "everywhere", root: "/home/a/Pictures" } })] }));
    assert.deepEqual(placed.tabs[0].searchPlace, { scope: "everywhere", root: "/home/a/Pictures" });
    assert.equal(Session.parse(Session.serialize({ tabs: [tab({ searchPlace: { scope: "here", root: "~/Pictures" } })] }, "/home/a"), "/home/a").tabs[0].searchPlace.root, "/home/a/Pictures");
    for (const broken of [undefined, null, "x", { root: "relative" }, { scope: "here" }, { root: 4 }, []])
        assert.equal(Session.parse(Session.serialize({ tabs: [tab({ searchPlace: broken })] })).tabs[0].searchPlace, null);
    // with the search gone there is no place
    assert.equal(Session.parse(Session.serialize({ tabs: [tab({ searchActive: false, searchPlace: { scope: "here", root: "/home/a" } })] })).tabs[0].searchPlace, null);
    assert.equal(Session.parse(Session.serialize({ tabs: [tab({ searchPlace: { scope: "mars", root: "/x" } })] })).tabs[0].searchPlace.scope, "here");
}

{
    // the workspace that is open is remembered, and a wrong id is none
    const tabs = [{ id: 1, path: "/home/a" }];
    for (const good of [7, 1798000000]) assert.equal(Session.parse(Session.serialize({ tabs: tabs, workspace: good })).workspace, good);
    for (const bad of [0, -1, 1.5, "7", null, undefined, 3e9]) assert.equal(Session.parse(Session.serialize({ tabs: tabs, workspace: bad })).workspace, 0);
    assert.equal(Session.parse(JSON.stringify({ version: 1, tabs: tabs })).workspace, 0);
}

{
    // a workspace keeps the tabs and not what was chosen in them
    const history = Array.from({ length: 40 }, (_, i) => "/home/a/d" + i);
    const state = { activeTabId: 2, tabs: [
        { id: 1, path: "/home/a/d39", history: history, historyIndex: 39, selectedPaths: ["/home/a/d39/x"], selectionAnchor: "/home/a/d39/x", searchText: "cats", searchActive: true, searchResults: [{ path: "/big" }], files: [{ name: "big" }] },
        { id: 2, path: "/home/a/Pictures", history: ["/home/a", "/home/a/Pictures"], historyIndex: 1 }] };
    const data = Session.workspace(state, "/home/a/Music", ["/home/a/x.txt", "/home/a/x.txt", "relative", 5], "/home/a");
    assert.deepEqual(Object.keys(data), ["session", "beside", "shelf"]);
    assert.equal(data.session.activeTabId, 2);
    assert.equal(data.session.workspace, undefined);
    assert.deepEqual(data.session.tabs.map(tab => tab.path), ["/home/a/d39", "/home/a/Pictures"]);
    assert.deepEqual(data.session.tabs[0].selectedPaths, []);
    assert.equal(data.session.tabs[0].searchText, "cats");
    assert.equal(data.session.tabs[0].history.length, 12);
    assert.equal(data.session.tabs[0].history[data.session.tabs[0].historyIndex], "/home/a/d39");
    assert.equal(JSON.stringify(data).includes("/big"), false);
    assert.equal(data.beside, "/home/a/Music");
    assert.deepEqual(data.shelf, ["/home/a/x.txt"]);
    // a way back from the middle keeps a little of what lies ahead
    const middle = Session.workspace({ tabs: [{ id: 1, path: history[20], history: history, historyIndex: 20 }] }, "", [], "/home/a").session.tabs[0];
    assert.equal(middle.history[middle.historyIndex], history[20]);
    assert.ok(middle.history.length === 12 && middle.historyIndex < 11);

    // it comes back through the checks of a session
    const back = Session.readWorkspace(JSON.parse(JSON.stringify(data)), "/home/a");
    assert.deepEqual(back.session.tabs.map(tab => tab.path), ["/home/a/d39", "/home/a/Pictures"]);
    assert.equal(back.session.activeTabId, 2);
    assert.equal(back.beside, "/home/a/Music");
    assert.equal(Session.sameWorkspace(data, JSON.parse(JSON.stringify(data)), "/home/a"), true);

    // a file somebody else wrote: what is wrong is left out, and nothing breaks
    for (const raw of [undefined, null, 4, "x", [], {}, { session: 4 }, { session: { version: 2, tabs: [] } }, { session: { version: 1, tabs: [{ path: "relative" }] } }, { session: { version: 1, tabs: [] } }]) {
        const read = Session.readWorkspace(raw);
        assert.equal(read.session, null);
        assert.equal(read.beside, "");
        assert.deepEqual(read.shelf, []);
    }
    const mixed = Session.readWorkspace({ session: { version: 1, tabs: [{ id: 1, path: "/a" }, { path: 9 }, null, { id: 1, path: "/b" }] }, beside: "nope", shelf: ["/x", "y", { a: 1 }, "/x"] });
    assert.deepEqual(mixed.session.tabs.map(tab => tab.path), ["/a", "/b"]);
    assert.notEqual(mixed.session.tabs[0].id, mixed.session.tabs[1].id);
    assert.equal(mixed.beside, "");
    assert.deepEqual(mixed.shelf, ["/x"]);
    assert.equal(Session.readWorkspace({ shelf: new Array(900).fill(0).map((_, i) => "/f" + i) }).shelf.length, 500);

    // the same tabs in the same order, the same second folder and the same shelf: no difference
    const open = tabs => Session.workspace({ activeTabId: 1, tabs: tabs }, "/home/a/Music", ["/home/a/x.txt"], "/home/a");
    const two = [{ id: 1, path: "/home/a" }, { id: 2, path: "/home/a/Pictures" }];
    assert.equal(Session.sameWorkspace(open(two), open(two.map(tab => Object.assign({ selectedPaths: ["/home/a/f"], searchText: "x" }, tab, { id: tab.id + 5 }))), "/home/a"), true);
    assert.equal(Session.sameWorkspace(open(two), open(two.slice().reverse()), "/home/a"), false);
    assert.equal(Session.sameWorkspace(open(two), open(two.slice(0, 1)), "/home/a"), false);
    assert.equal(Session.sameWorkspace(open(two), Session.workspace({ tabs: two }, "", ["/home/a/x.txt"], "/home/a"), "/home/a"), false);
    assert.equal(Session.sameWorkspace(open(two), Session.workspace({ tabs: two }, "/home/a/Music", [], "/home/a"), "/home/a"), false);
    assert.equal(Session.sameWorkspace(open(two), Session.workspace({ tabs: two }, "/home/a/Music", ["/home/a/x.txt", "/home/a/y"], "/home/a"), "/home/a"), false);
    // a broken one differs from any real window
    assert.equal(Session.sameWorkspace({}, open(two), "/home/a"), false);
    console.log("ok workspaces");
}

// 101+ history visits keep a window around historyIndex (end, middle, duplicates).
{
    const h101 = Array.from({ length: 101 }, (_, i) => "/h" + i);
    const s101 = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: [{ id: 1, path: "/h100", history: h101, historyIndex: 100 }]
    }, "/home/clem"), "/home/clem").tabs[0];
    assert.equal(s101.history.length, 100);
    assert.equal(s101.history[0], "/h1");
    assert.equal(s101.history[s101.historyIndex], "/h100");
    assert.equal(s101.historyIndex, 99);

    const h150 = Array.from({ length: 150 }, (_, i) => "/d" + i);
    const tail = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: [{ id: 1, path: "/d149", history: h150, historyIndex: 149 }]
    }, "/home/clem"), "/home/clem").tabs[0];
    assert.equal(tail.history[tail.historyIndex], "/d149");
    assert.equal(tail.history[tail.historyIndex - 1], "/d148");

    const mid = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: [{ id: 1, path: "/d20", history: h150, historyIndex: 20 }]
    }, "/home/clem"), "/home/clem").tabs[0];
    assert.equal(mid.history.length, 100);
    assert.equal(mid.history[mid.historyIndex], "/d20");
    assert.equal(mid.history[0], "/d0");
    assert.equal(mid.history[mid.historyIndex + 1], "/d21");

    const dupes = ["/same", ...Array.from({ length: 100 }, (_, i) => "/m" + i), "/same"];
    const d0 = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: [{ id: 1, path: "/same", history: dupes, historyIndex: 0 }]
    }, "/home/clem"), "/home/clem").tabs[0];
    assert.equal(d0.history[d0.historyIndex], "/same");
    assert.equal(d0.history[d0.historyIndex + 1], "/m0");
}

// 65 tabs keep the active tab (at the end, start, or middle) in tab order.
{
    const tabs65 = Array.from({ length: 65 }, (_, i) => ({
        id: i + 1,
        path: "/tab/" + (i + 1),
        history: ["/tab/" + (i + 1)],
        historyIndex: 0
    }));
    const endActive = Session.parse(Session.serialize({
        activeTabId: 65,
        tabs: tabs65
    }, "/home/clem"), "/home/clem");
    assert.equal(endActive.tabs.length, 64);
    assert.equal(endActive.activeTabId, 65);
    assert.equal(endActive.tabs[0].id, 2);
    assert.equal(endActive.tabs[63].id, 65);

    const startActive = Session.parse(Session.serialize({
        activeTabId: 1,
        tabs: tabs65
    }, "/home/clem"), "/home/clem");
    assert.equal(startActive.tabs.length, 64);
    assert.equal(startActive.activeTabId, 1);
    assert.equal(startActive.tabs[0].id, 1);
    assert.equal(startActive.tabs[63].id, 64);

    const tabs80 = Array.from({ length: 80 }, (_, i) => ({
        id: i + 1,
        path: "/tab/" + (i + 1),
        history: ["/tab/" + (i + 1)],
        historyIndex: 0
    }));
    const midActive = Session.parse(Session.serialize({
        activeTabId: 40,
        tabs: tabs80
    }, "/home/clem"), "/home/clem");
    assert.equal(midActive.tabs.length, 64);
    assert.equal(midActive.activeTabId, 40);
    assert.ok(midActive.tabs.some(t => t.id === 40));
}

// Large multi-tab selections shed selections before dropping folders and stay <= 256 KiB UTF-8.
{
    const longPart = "äöü_".repeat(30);
    const largeTabs = Array.from({ length: 5 }, (_, t) => {
        const dir = "/home/clem/dir" + t;
        const selected = Array.from({ length: 461 }, (_, i) => dir + "/" + longPart + i + ".txt");
        return {
            id: t + 1,
            path: dir,
            history: ["/home/clem", dir],
            historyIndex: 1,
            selectedPaths: selected,
            selectionAnchor: selected[0]
        };
    });
    const encoded = Session.serialize({ activeTabId: 5, tabs: largeTabs }, "/home/clem");
    assert.ok(Buffer.byteLength(encoded, "utf8") <= 256 * 1024);
    const restored = Session.parse(encoded, "/home/clem");
    assert.ok(restored !== null);
    assert.equal(restored.activeTabId, 5);
    assert.deepEqual(restored.tabs.map(t => t.path), largeTabs.map(t => t.path));
    assert.deepEqual(restored.tabs[4].history, ["/home/clem", "/home/clem/dir4"]);
}

// UTF-8 byte count is used consistently on both save and load.
{
    // 100,000 BMP CJK/kana characters: < 262,144 UTF-16 code units, > 262,144 UTF-8 bytes.
    const wide = "あ".repeat(120);
    const tabs = Array.from({ length: 3 }, (_, t) => ({
        id: t + 1,
        path: "/home/clem/u" + t,
        history: ["/home/clem/u" + t],
        historyIndex: 0,
        selectedPaths: Array.from({ length: 300 }, (_, i) => "/home/clem/u" + t + "/" + wide + i)
    }));
    const encoded = Session.serialize({ activeTabId: 2, tabs }, "/home/clem");
    assert.ok(Buffer.byteLength(encoded, "utf8") <= 256 * 1024);
    const restored = Session.parse(encoded, "/home/clem");
    assert.ok(restored !== null);
    assert.equal(restored.activeTabId, 2);
    assert.equal(restored.tabs.length, 3);

    // An externally oversized UTF-8 payload under 262,144 UTF-16 units is rejected by parse().
    const oversizedUtf8 = JSON.stringify({
        version: 1,
        activeTabId: 1,
        tabs: [{ id: 1, path: "/home/clem", searchText: "あ".repeat(1000) }]
    }).replace("あ".repeat(1000), "あ".repeat(90000));
    assert.ok(oversizedUtf8.length < 256 * 1024);
    assert.ok(Buffer.byteLength(oversizedUtf8, "utf8") > 256 * 1024);
    assert.equal(Session.parse(oversizedUtf8, "/home/clem"), null);
}

// Active tab survives even when 64 tabs have long histories/search content exceeding 256 KiB,
// while preserving the workspace id and clearing searchPlace on trimmed tabs.
{
    const longSeg = "x".repeat(3500);
    const heavyTabs = Array.from({ length: 64 }, (_, t) => ({
        id: t + 1,
        path: "/tab/" + t,
        history: Array.from({ length: 40 }, (_, h) => "/tab/" + t + "/" + longSeg + "/" + h),
        historyIndex: 0,
        searchText: "q".repeat(3000),
        searchActive: true,
        searchFilters: { type: "any", minSize: "", maxSize: "", date: "any", content: "c".repeat(3000) },
        searchPlace: { scope: "everywhere", root: "/tab/" + t + "/" + longSeg }
    }));
    const encoded = Session.serialize({ activeTabId: 64, tabs: heavyTabs, workspace: 42 }, "/home/clem");
    assert.ok(Buffer.byteLength(encoded, "utf8") <= 256 * 1024);
    const restored = Session.parse(encoded, "/home/clem");
    assert.ok(restored !== null);
    assert.equal(restored.activeTabId, 64);
    assert.equal(restored.workspace, 42);
    assert.ok(restored.tabs.some(t => t.id === 64 && t.path === "/tab/63"));
    // Farthest inactive tab (index 0) had its search state and searchPlace cleared.
    assert.equal(restored.tabs[0].searchActive, false);
    assert.equal(restored.tabs[0].searchPlace, null);

    // When active tab itself exceeds 256 KiB due to search + history, clearSearch drops searchPlace.
    const bigSeg = "s".repeat(3600);
    const activeTrimmed = Session.parse(Session.serialize({
        activeTabId: 1,
        workspace: 7,
        tabs: [{
            id: 1,
            path: "/t",
            history: ["/t", ...Array.from({ length: 70 }, (_, h) => "/" + bigSeg + "/" + h)],
            historyIndex: 0,
            searchText: "q".repeat(4000),
            searchActive: true,
            searchFilters: { type: "any", minSize: "", maxSize: "", date: "any", content: "c".repeat(4000) },
            searchPlace: { scope: "everywhere", root: "/" + bigSeg }
        }]
    }, "/home/clem"), "/home/clem");
    assert.equal(activeTrimmed.workspace, 7);
    assert.equal(activeTrimmed.tabs[0].searchActive, false);
    assert.equal(activeTrimmed.tabs[0].searchPlace, null);
    assert.equal(activeTrimmed.tabs[0].history.length, 71);
}

console.log("ok session");

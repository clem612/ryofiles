// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Pure saved-session state for restoring folder tabs across launches. Paths
// are only navigation hints: the backend validates every path again when it
// reads or acts on it. Malformed or oversized state yields null so the app
// falls back to opening Home.

var VERSION = 1;
var MAX_TABS = 64;
var MAX_HISTORY = 100;
var MAX_SELECTION = 500;
var MAX_TEXT = 4096;
var MAX_STATE = 256 * 1024;

var searchTypes = ["any", "file", "dir", "link", "text", "image", "audio", "video", "archive", "document"];
var dateFilters = ["any", "today", "7d", "30d", "year"];

// Measure UTF-8 bytes without TextEncoder or Buffer so save and load enforce
// the exact same on-disk byte cap in both QML's JS engine and Node.js.
function utf8Bytes(text) {
    var bytes = 0;
    for (var i = 0; i < text.length; i++) {
        var code = text.charCodeAt(i);
        if (code < 0x80) {
            bytes += 1;
        } else if (code < 0x800) {
            bytes += 2;
        } else if (code >= 0xd800 && code <= 0xdbff) {
            if (i + 1 < text.length) {
                var next = text.charCodeAt(i + 1);
                if (next >= 0xdc00 && next <= 0xdfff) {
                    bytes += 4;
                    i++;
                    continue;
                }
            }
            bytes += 3;
        } else {
            bytes += 3;
        }
    }
    return bytes;
}

// Keep a contiguous window of at most limit entries centered around anchor.
function windowSlice(list, anchor, limit) {
    if (list.length <= limit)
        return { items: list.slice(), anchor: anchor };
    var clamped = Math.max(0, Math.min(anchor, list.length - 1));
    var start = Math.max(0, Math.min(list.length - limit, clamped - Math.floor(limit / 2)));
    return { items: list.slice(start, start + limit), anchor: clamped - start };
}

function validPath(value) {
    if (typeof value !== "string" || value.length === 0 || value.length > MAX_TEXT)
        return false;
    if (value.indexOf("\u0000") >= 0) return false;
    return value.charAt(0) === "/" || value === "~" || value.indexOf("~/") === 0
        || value === "trash:";
}

// Expand the home shorthand when the caller knows HOME, so history entries
// and the tab's own path compare equal even after a backend listing resolves
// ~/Documents to its absolute path.
function normalizePath(value, home) {
    if (!validPath(value)) return "";
    if (typeof home !== "string" || home.length === 0) return value;
    if (value === "~") return home;
    if (value.indexOf("~/") === 0) {
        var base = home.length > 1 && home.charAt(home.length - 1) === "/"
            ? home.slice(0, -1) : home;
        return base + value.slice(1);
    }
    return value;
}

function emptyFilters() {
    return { type: "any", minSize: "", maxSize: "", date: "any", content: "" };
}

function normalizeFilters(raw) {
    var filters = emptyFilters();
    if (!raw || typeof raw !== "object") return filters;
    if (typeof raw.type === "string" && searchTypes.indexOf(raw.type) >= 0)
        filters.type = raw.type;
    if (typeof raw.date === "string" && dateFilters.indexOf(raw.date) >= 0)
        filters.date = raw.date;
    if (typeof raw.minSize === "string" && raw.minSize.length <= 64)
        filters.minSize = raw.minSize;
    if (typeof raw.maxSize === "string" && raw.maxSize.length <= 64)
        filters.maxSize = raw.maxSize;
    if (typeof raw.content === "string" && raw.content.length <= MAX_TEXT)
        filters.content = raw.content;
    return filters;
}

function hasFilters(filters) {
    return String(filters.content || "").trim() !== ""
        || String(filters.type || "any") !== "any"
        || String(filters.minSize || "").trim() !== ""
        || String(filters.maxSize || "").trim() !== ""
        || String(filters.date || "any") !== "any";
}

function normalizeHistory(raw, path, rawIndex, home) {
    var history = [];
    var mappedIndex = -1;
    if (Array.isArray(raw)) {
        for (var i = 0; i < raw.length; i++) {
            var entry = normalizePath(raw[i], home);
            if (!entry) continue;
            if (i === rawIndex) mappedIndex = history.length;
            history.push(entry);
        }
    }
    var index = mappedIndex >= 0 ? mappedIndex : history.length - 1;
    if (history.length === 0 || history[index] !== path) {
        var at = history.lastIndexOf(path);
        if (at >= 0) index = at;
        else return { history: [path], historyIndex: 0 };
    }
    var win = windowSlice(history, index, MAX_HISTORY);
    return { history: win.items, historyIndex: win.anchor };
}

function normalizeSelection(raw, home) {
    var selected = [];
    if (!Array.isArray(raw)) return selected;
    for (var i = 0; i < raw.length && selected.length < MAX_SELECTION; i++) {
        var entry = normalizePath(raw[i], home);
        if (entry && selected.indexOf(entry) < 0)
            selected.push(entry);
    }
    return selected;
}

// A kept search looks in a place of its own, which lives and ends with the
// search it belongs to: { scope: "here"|"everywhere", root }.
function normalizePlace(raw, home) {
    if (!raw || typeof raw !== "object") return null;
    var root = normalizePath(raw.root, home);
    if (root.charAt(0) !== "/") return null;
    return { scope: raw.scope === "everywhere" ? "everywhere" : "here", root: root };
}

function normalizeTab(raw, id, home) {
    var path = normalizePath(raw.path, home);
    var hist = normalizeHistory(raw.history, path, raw.historyIndex, home);
    var searchText = typeof raw.searchText === "string" && raw.searchText.length <= MAX_TEXT
        ? raw.searchText : "";
    var filters = normalizeFilters(raw.searchFilters);
    var searchActive = raw.searchActive === true
        && (searchText.trim() !== "" || hasFilters(filters));
    return {
        id: id,
        path: path,
        history: hist.history,
        historyIndex: hist.historyIndex,
        searchText: searchText,
        searchBarOpen: raw.searchBarOpen === true || searchActive,
        selectedPaths: normalizeSelection(raw.selectedPaths, home),
        selectionAnchor: normalizePath(raw.selectionAnchor, home),
        searchActive: searchActive,
        searchFilters: filters,
        searchPlace: searchActive ? normalizePlace(raw.searchPlace, home) : null
    };
}

// The id of the workspace that is open, or 0. It is the second it was kept in.
function normalizeWorkspace(value) {
    return Number.isInteger(value) && value > 0 && value <= 2147483647 ? value : 0;
}

function collectTabs(source, requestedActiveId, home) {
    var tabs = [];
    var used = {};
    var nextId = 1;
    var activePos = -1;
    for (var i = 0; i < source.length; i++) {
        var raw = source[i];
        if (!raw || typeof raw !== "object" || !validPath(raw.path)) continue;
        var id = raw.id;
        if (!Number.isInteger(id) || id <= 0 || id > 1000000000 || used[id])
            id = 0;
        if (id === 0) {
            while (used[nextId]) nextId++;
            id = nextId;
        }
        used[id] = true;
        var clean = normalizeTab(raw, id, home);
        if (!clean.path) continue;
        if (Number.isInteger(requestedActiveId) && id === requestedActiveId)
            activePos = tabs.length;
        tabs.push(clean);
    }
    if (!tabs.length) return { tabs: [], activeTabId: 1, activePos: -1 };
    if (activePos < 0) activePos = 0;
    var win = windowSlice(tabs, activePos, MAX_TABS);
    return {
        tabs: win.items,
        activeTabId: win.items[win.anchor].id,
        activePos: win.anchor
    };
}

function nonActiveOrder(length, activePos) {
    var indices = [];
    for (var i = 0; i < length; i++) {
        if (i !== activePos) indices.push(i);
    }
    indices.sort(function (a, b) {
        var dist = Math.abs(b - activePos) - Math.abs(a - activePos);
        return dist !== 0 ? dist : a - b;
    });
    return indices;
}

function clearSelection(tab) {
    tab.selectedPaths = [];
    tab.selectionAnchor = "";
}

function clearSearch(tab) {
    tab.searchText = "";
    tab.searchBarOpen = false;
    tab.searchActive = false;
    tab.searchFilters = emptyFilters();
    tab.searchPlace = null;
}

function shrinkHistory(tab, cap) {
    var win = windowSlice(tab.history, tab.historyIndex, cap);
    tab.history = win.items;
    tab.historyIndex = win.anchor;
}

function fitToBudget(tabs, activePos, activeTabId, workspaceId) {
    function encode(list) {
        return JSON.stringify({
            version: VERSION,
            activeTabId: activeTabId,
            tabs: list,
            workspace: workspaceId
        });
    }
    var encoded = encode(tabs);
    if (utf8Bytes(encoded) <= MAX_STATE) return encoded;

    var order = nonActiveOrder(tabs.length, activePos);
    var active = tabs[activePos];

    // 1. Shed incidental selections before touching search, history, or tabs.
    for (var i = 0; i < order.length; i++) {
        clearSelection(tabs[order[i]]);
        encoded = encode(tabs);
        if (utf8Bytes(encoded) <= MAX_STATE) return encoded;
    }
    clearSelection(active);
    encoded = encode(tabs);
    if (utf8Bytes(encoded) <= MAX_STATE) return encoded;

    // 2. Shed search state on inactive tabs, then the active tab.
    for (var j = 0; j < order.length; j++) {
        clearSearch(tabs[order[j]]);
        encoded = encode(tabs);
        if (utf8Bytes(encoded) <= MAX_STATE) return encoded;
    }
    clearSearch(active);
    encoded = encode(tabs);
    if (utf8Bytes(encoded) <= MAX_STATE) return encoded;

    // 3. Shrink history windows around historyIndex while keeping current folders.
    var caps = [32, 8, 1];
    for (var c = 0; c < caps.length; c++) {
        for (var k = 0; k < order.length; k++) {
            shrinkHistory(tabs[order[k]], caps[c]);
            encoded = encode(tabs);
            if (utf8Bytes(encoded) <= MAX_STATE) return encoded;
        }
        shrinkHistory(active, caps[c]);
        encoded = encode(tabs);
        if (utf8Bytes(encoded) <= MAX_STATE) return encoded;
    }

    // 4. Last resort: drop distant inactive tabs so the active tab still loads.
    var dropSet = {};
    for (var d = 0; d < order.length; d++) {
        dropSet[order[d]] = true;
        var kept = [];
        for (var t = 0; t < tabs.length; t++) {
            if (!dropSet[t]) kept.push(tabs[t]);
        }
        encoded = encode(kept);
        if (utf8Bytes(encoded) <= MAX_STATE) return encoded;
    }
    return encode([active]);
}

function parse(text, home) {
    if (typeof text !== "string" || text.length === 0 || utf8Bytes(text) > MAX_STATE)
        return null;
    var doc;
    try {
        doc = JSON.parse(text);
    } catch (e) {
        return null;
    }
    return fromDoc(doc, home);
}

// The same from what was read already, so that a workspace has the checks of a
// session: { activeTabId, tabs, workspace } or null.
function fromDoc(doc, home) {
    if (!doc || typeof doc !== "object" || doc.version !== VERSION
        || !Array.isArray(doc.tabs))
        return null;
    var collected = collectTabs(doc.tabs, doc.activeTabId, home);
    if (!collected.tabs.length) return null;
    return {
        activeTabId: collected.activeTabId,
        tabs: collected.tabs,
        workspace: normalizeWorkspace(doc.workspace)
    };
}

function snapshot(state, home) {
    var source = state && Array.isArray(state.tabs) ? state.tabs : [];
    var requestedActive = state ? state.activeTabId : 0;
    var collected = collectTabs(source, requestedActive, home);
    return {
        version: VERSION,
        activeTabId: collected.activeTabId,
        tabs: collected.tabs,
        workspace: normalizeWorkspace(state && state.workspace)
    };
}

function serialize(state, home) {
    var source = state && Array.isArray(state.tabs) ? state.tabs : [];
    var requestedActive = state ? state.activeTabId : 0;
    var workspaceId = normalizeWorkspace(state && state.workspace);
    var collected = collectTabs(source, requestedActive, home);
    if (!collected.tabs.length)
        return JSON.stringify({ version: VERSION, activeTabId: 1, tabs: [], workspace: workspaceId });
    return fitToBudget(collected.tabs, collected.activePos, collected.activeTabId, workspaceId);
}

// ── a workspace: all the tabs, the second folder and the shelf ──
// { session, beside, shelf }. The session is what a saved one would hold, with
// no chosen files and a short way back, so that many of them stay small.
var MAX_SHELF = 500;
var WORKSPACE_HISTORY = 12;

function absolute(value, home) {
    var path = normalizePath(value, home);
    return path.charAt(0) === "/" ? path : "";
}

function cleanShelf(raw, home) {
    var out = [];
    if (!Array.isArray(raw)) return out;
    for (var i = 0; i < raw.length && out.length < MAX_SHELF; i++) {
        var path = absolute(raw[i], home);
        if (path && out.indexOf(path) < 0) out.push(path);
    }
    return out;
}

function shortWay(tab) {
    var way = Array.isArray(tab.history) ? tab.history : [], at = Number.isInteger(tab.historyIndex) ? tab.historyIndex : way.length - 1;
    var from = Math.max(0, Math.min(at - WORKSPACE_HISTORY + 4, way.length - WORKSPACE_HISTORY));
    return { history: way.slice(from, from + WORKSPACE_HISTORY), historyIndex: at - from };
}

function workspace(state, beside, shelf, home) {
    var tabs = (state && Array.isArray(state.tabs) ? state.tabs : []).map(function (tab) {
        return Object.assign({}, tab, shortWay(tab), { selectedPaths: [], selectionAnchor: "" });
    });
    var doc = snapshot({ activeTabId: state && state.activeTabId, tabs: tabs }, home);
    delete doc.workspace;
    return { session: doc, beside: absolute(beside, home), shelf: cleanShelf(shelf, home) };
}

// What a kept workspace holds, or what is left of it: session is null when no
// tab could be read, beside is "" and shelf [] when they are not there.
function readWorkspace(raw, home) {
    var data = raw && typeof raw === "object" && !Array.isArray(raw) ? raw : {};
    return {
        session: fromDoc(data.session, home),
        beside: absolute(data.beside, home),
        shelf: cleanShelf(data.shelf, home)
    };
}

// The same tabs in the same order, the same second folder and the same shelf.
function sameWorkspace(a, b, home) {
    var x = readWorkspace(a, home), y = readWorkspace(b, home);
    var ways = function (w) { return JSON.stringify([w.session ? w.session.tabs.map(function (tab) { return tab.path; }) : [], w.beside, w.shelf]); };
    return ways(x) === ways(y);
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        VERSION: VERSION,
        parse: parse,
        fromDoc: fromDoc,
        serialize: serialize,
        snapshot: snapshot,
        workspace: workspace,
        readWorkspace: readWorkspace,
        sameWorkspace: sameWorkspace,
        validPath: validPath,
        emptyFilters: emptyFilters,
        utf8Bytes: utf8Bytes
    };
}

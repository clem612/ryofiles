// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The row is a view of the tabs. A switch trades places with the previous
// folder without changing the order used by Ctrl+Tab or the saved session.
function row(tabs, active, preferred) {
    const left = new Map(tabs.filter(tab => tab.id !== active).map(tab => [tab.id, tab]));
    const result = [];
    for (const id of preferred) {
        if (!left.has(id)) continue;
        result.push(left.get(id));
        left.delete(id);
    }
    return result.concat(Array.from(left.values()));
}

// Only a deliberate reorder writes the visible order back. Keep the open
// folder at its old index, even when moving a tab across that index.
function reorder(tabs, active, ids, from, to) {
    const shown = row(tabs, active, ids);
    const at = shown.findIndex(tab => tab.id === from);
    if (at < 0 || to < 0 || to >= shown.length || at === to) return tabs;
    shown.splice(to, 0, shown.splice(at, 1)[0]);
    let i = 0;
    return tabs.map(tab => tab.id === active ? tab : shown[i++]);
}

// Namesakes show their parent. Two views of the very same folder have
// numbers based on creation order, so switching or dragging never renames them.
function labels(tabs) {
    const names = new Map(), paths = new Map();
    for (const tab of tabs) {
        if (!names.has(tab.title)) names.set(tab.title, new Set());
        names.get(tab.title).add(tab.path);
        if (!paths.has(tab.path)) paths.set(tab.path, []);
        paths.get(tab.path).push(tab.id);
    }
    for (const ids of paths.values()) ids.sort((a, b) => a - b);
    const parents = new Map();
    for (const group of names.values()) {
        if (group.size < 2) continue;
        // Show the nearest distinct part of the path, even for two
        // directories such as Projects/A/src/icons and Projects/B/src/icons.
        const dirs = Array.from(group, path => path.slice(0, Math.max(0, path.lastIndexOf("/"))) || "/");
        let i = 0;
        for (const path of group) {
            const dir = dirs[i++];
            let from = dir.lastIndexOf("/");
            while (from > 0 && dirs.some(other => other !== dir && other.endsWith(dir.slice(from))))
                from = dir.lastIndexOf("/", from - 1);
            parents.set(path, dir.slice(from + 1) || "/");
        }
    }
    const out = {};
    for (const tab of tabs) {
        const same = paths.get(tab.path);
        const number = same.length > 1 ? " · " + (same.indexOf(tab.id) + 1) : "";
        out[tab.id] = {
            name: tab.title + number, suffix: number,
            parent: parents.get(tab.path) || ""
        };
    }
    return out;
}

// A cap keeps a single tab short. When the row fills, reserve both arrows
// together at its end and show whole tabs even at the last scroll position.
function layout(width, count, minimum, maximum, shoulder, arrows) {
    const room = Math.max(0, width - shoulder);
    const overflow = count > 1 && room < minimum * count;
    const available = Math.max(0, room - (overflow ? arrows : 0));
    const visible = Math.min(count, Math.max(1, Math.floor(available / minimum)));
    return {
        visible: visible, limit: count - visible,
        step: visible ? Math.min(Math.max(0, maximum - shoulder), available / visible) : 0
    };
}

function reveal(first, index, layout) {
    const wanted = index < 0 ? first : Math.min(index, Math.max(first, index - layout.visible + 1));
    return Math.max(0, Math.min(layout.limit, wanted));
}

if (typeof module !== "undefined" && module.exports)
    module.exports = { row: row, reorder: reorder, labels: labels, layout: layout, reveal: reveal };

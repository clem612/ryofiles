// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Pure icon lookup helpers shared by the Icons singleton and Node tests.
// Theme indexes map icon names to absolute paths; when neither the requested
// name nor its fallback resolves, these neutral built-in glyphs stand in.

var builtinByIcon = {
    "folder": "folder",
    "folder-open": "folder",
    "user-home": "folder",
    "inode-directory": "folder",
    "emblem-symbolic-link": "link",
    "insert-link": "link"
};

var iconPrefix = "image://icon/";

function iconName(value) {
    return (value === undefined || value === null) ? "" : String(value);
}

function indexKey(name) {
    return name.indexOf(iconPrefix) === 0 ? name.substring(iconPrefix.length) : name;
}

// Only an explicit path or file URL bypasses the theme. A plugin icon URL
// supplies an index key, never a path. The index holds absolute paths.
function themePath(index, value) {
    var name = iconName(value);
    if (name.indexOf("file://") === 0)
        return name;
    if (name.charAt(0) === "/")
        return "file://" + name;
    var key = indexKey(name);
    if (!key || !index || !Object.prototype.hasOwnProperty.call(index, key))
        return "";
    var hit = index[key];
    return typeof hit === "string" && hit.charAt(0) === "/" ? "file://" + hit : "";
}

function builtinFor(name) {
    var n = indexKey(iconName(name));
    if (n.length === 0)
        return "";
    return Object.prototype.hasOwnProperty.call(builtinByIcon, n)
        ? builtinByIcon[n] : "file";
}

// Resolution order matches Quickshell.iconPath: an explicit path, the index,
// then the named fallback in the index. Only after both theme lookups fail does
// a built-in glyph stand in. fallback === true keeps the old "no fallback"
// contract and returns "" when the name is unresolved.
function resolve(index, name, fallback, builtinUrl) {
    var hit = themePath(index, name);
    if (hit !== "")
        return hit;
    if (fallback === true)
        return "";
    if (typeof fallback === "string" && fallback.length > 0) {
        hit = themePath(index, fallback);
        if (hit !== "")
            return hit;
    }
    var glyph = builtinFor(name);
    if (glyph === "" && typeof fallback === "string")
        glyph = builtinFor(fallback);
    return glyph === "" ? "" : builtinUrl(glyph);
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = { builtinFor, resolve, themePath };
}

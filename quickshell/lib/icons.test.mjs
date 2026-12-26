// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { builtinFor, resolve, themePath } = require("./icons.js");

const builtin = glyph => "/builtin/" + glyph + ".svg";
const index = {
    folder: "/icons/folder.svg",
    "text-x-generic": "/icons/text.svg"
};

assert.equal(themePath(index, "folder"), "file:///icons/folder.svg");
assert.equal(themePath(index, "image://icon/folder"), "file:///icons/folder.svg");
assert.equal(themePath(index, "/abs/icon.svg"), "file:///abs/icon.svg");
assert.equal(themePath(index, "file:///abs/icon.svg"), "file:///abs/icon.svg");
assert.equal(themePath(index, new URL("file:///abs/icon.svg")), "file:///abs/icon.svg");
assert.equal(themePath(index, "missing"), "");
assert.equal(themePath({}, "folder"), "");
assert.equal(themePath({}, "constructor"), "");
assert.equal(themePath({}, "image://icon//abs/icon.svg"), "");
assert.equal(themePath({}, "image://icon/file:///abs/icon.svg"), "");
assert.equal(themePath({ folder: "relative.svg" }, "folder"), "");
assert.equal(themePath({ folder: 23 }, "folder"), "");

assert.equal(builtinFor("folder"), "folder");
assert.equal(builtinFor("folder-open"), "folder");
assert.equal(builtinFor("user-home"), "folder");
assert.equal(builtinFor("emblem-symbolic-link"), "link");
assert.equal(builtinFor("text-x-generic"), "file");
assert.equal(builtinFor("image-x-generic"), "file");
assert.equal(builtinFor("anything-else"), "file");
assert.equal(builtinFor(""), "");

// A theme icon wins over both fallback names and the built-in glyph.
assert.equal(resolve(index, "folder", "folder", builtin), "file:///icons/folder.svg");
// The named fallback resolves in the theme before a built-in glyph is used.
assert.equal(resolve(index, "missing", "text-x-generic", builtin), "file:///icons/text.svg");
assert.equal(resolve({}, "missing", "/abs/other.svg", builtin), "file:///abs/other.svg");
// Minimal themes resolve nothing: neutral built-ins stand in.
assert.equal(resolve({}, "folder", "folder", builtin), "/builtin/folder.svg");
assert.equal(resolve({}, "text-x-generic", "folder", builtin), "/builtin/file.svg");
assert.equal(resolve({}, "image-x-generic", "text-x-generic", builtin), "/builtin/file.svg");
assert.equal(resolve({}, "emblem-symbolic-link", "", builtin), "/builtin/link.svg");
assert.equal(resolve({}, "", "folder", builtin), "/builtin/folder.svg");
assert.equal(resolve({}, "missing", "", builtin), "/builtin/file.svg");
assert.equal(resolve({}, "image://icon/folder", "", builtin), "/builtin/folder.svg");
assert.equal(resolve(null, "insert-link", "", builtin), "/builtin/link.svg");
assert.equal(resolve({}, null, undefined, builtin), "");
assert.equal(resolve(index, "constructor", "folder", builtin), "file:///icons/folder.svg");
// The explicit no-fallback contract still returns nothing.
assert.equal(resolve({}, "folder", true, builtin), "");
assert.equal(resolve(index, "folder", true, builtin), "file:///icons/folder.svg");

console.log("ok icons");

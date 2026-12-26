// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { accepts, oneDisk, localPaths, displayPath } = require("./drop.js");

const paths = ["/a/x", "/a/y"];
function arrayLike(items) {
    const value = { length: items.length };
    for (let i = 0; i < items.length; i++) value[i] = items[i];
    return value;
}
assert.equal(accepts(paths, "/b", "/a"), true);
// QML signal and property lists arrive array-like rather than as JS Arrays.
assert.equal(accepts(arrayLike(paths), "/b", "/a"), true);
assert.equal(accepts(arrayLike(["/a/x", "/a/y", null]), "/b", "/a"), false);
assert.equal(accepts(arrayLike(["/a/x", "/a/x/child"]), "/a/x/inside", "/a"), false);
assert.equal(accepts(paths, "/", "/a"), true);
assert.equal(accepts(paths, "/a/xy", "/a"), true);
for (const folder of ["", "trash:", "/a", "/a/y", "/a/x", "/a/x/child"])
    assert.equal(accepts(paths, folder, "/a"), false);
for (const bad of [null, [], [""], ["trash:"], ["/a/x", null]])
    assert.equal(accepts(bad, "/b", "/a"), false);

const { fileUrl } = require("./urls.js");
const names = ["/a/space #?.txt", "/a/100% 力", "/a/%20", "/a/line\nbreak"];
assert.deepEqual(localPaths(names.map(fileUrl).join("\r\n") + "\r\n").paths, names);
assert.deepEqual(localPaths("# comment\nfile://localhost/home/me/\nfile:/tmp/x\nfile:///tmp/x").paths, ["/home/me", "/tmp/x"]);
for (const bad of ["", "# no paths", null, "file:///", "file:relative", "file://host/a",
    "file:////host/share", "file:///a%00", "file:///a%2Fb", "file:///a#fragment",
    "file:///a?query", "file:///../a", "file:///a/%2e%2E/b", "file:///a/%ff",
    "file:///a\nhttps://example.org/x", "/a", "file:///a%"])
    assert.ok(localPaths(bad).error, bad);
assert.equal(localPaths(Array.from({ length: 1025 }, (_, i) => "file:///" + i).join("\n")).error, "limit");
assert.equal(localPaths("file:///a" + "a".repeat(4096)).error, "long");
assert.equal(localPaths("a".repeat(1024 * 1024 + 1)).error, "limit");
assert.equal(displayPath("/a/力\nb\u202ec"), "/a/力\\u000ab\\u202ec");
assert.equal(displayPath("/a/literal\\u202e.txt"), "/a/literal\\\\u202e.txt");
assert.notEqual(displayPath("/a/literal\\u202e.txt"), displayPath("/a/literal\u202e.txt"));
assert.equal(displayPath("/a/\t\u061c\u200b\u2067<name>.txt"), "/a/\\u0009\\u061c\\u200b\\u2067<name>.txt");

// a move inside one disk needs no question; anything unsure does
{
    const on = (disk, error = "") => ({ disk, error });
    assert.equal(oneDisk([on(7), on(7)]), true);
    for (const stats of [[on(7), on(8)], [on(0), on(0)], [on(7), on(7, "gone")], [on(7)], []]) assert.equal(oneDisk(stats), false);
}

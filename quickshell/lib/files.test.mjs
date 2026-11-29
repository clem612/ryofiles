import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { iconFor, detailFor, decorate, basename, formatSize, formatDate } = require("./files.js");

assert.equal(iconFor("dir"), "folder");
assert.equal(iconFor("image"), "image-x-generic");
assert.equal(iconFor("unknown"), "text-x-generic");
assert.equal(detailFor("dir"), "Folder");
assert.equal(detailFor("video"), "Video");

const rows = decorate([
    { name: "Notes", path: "/home/clem/Notes", kind: "dir" },
    { name: "clip.mp4", path: "/home/clem/clip.mp4", kind: "video" }
]);
assert.equal(rows.length, 2);
assert.equal(rows[0].icon, "folder");
assert.equal(rows[1].detail, "Video");
assert.deepEqual(decorate(null), []);
assert.equal(basename("/home/clem/Notes"), "Notes");
assert.equal(basename("/home/clem/Notes/"), "");
assert.equal(formatSize(512), "512 B");
assert.equal(formatSize(2048), "2.0 KB");
assert.equal(formatSize(5 * 1024 * 1024), "5.0 MB");
assert.equal(formatSize(-1), "");
const date = new Date(2026, 0, 5, 12);
assert.equal(formatDate(date.getTime() / 1000), "2026-01-05");
assert.equal(formatDate(0), "");
console.log("ok files");

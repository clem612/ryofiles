import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { matches } = require("./search.js");

const files = [
    { name: "Documents", kind: "dir" },
    { name: "notes.txt", kind: "text" },
    { name: "photo.PNG", kind: "image" }
];

assert.equal(matches(files, "").length, 3);
assert.equal(matches(files, "doc").length, 1);
assert.equal(matches(files, "DOC")[0].name, "Documents");
assert.equal(matches(files, "png")[0].name, "photo.PNG");
assert.equal(matches(files, "   ").length, 3);
assert.equal(matches(files, "zzz").length, 0);
assert.deepEqual(matches(null, "x"), []);
console.log("ok search");

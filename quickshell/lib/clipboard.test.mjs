import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { make, commandFor } = require("./clipboard.js");

assert.deepEqual(make("copy", "/home/clem/Notes"),
    { mode: "copy", paths: ["/home/clem/Notes"] });
assert.deepEqual(make("cut", ["/a", "/b"]),
    { mode: "cut", paths: ["/a", "/b"] });
assert.deepEqual(make("copy", []), null);
assert.equal(make("wat", "/home/clem/Notes"), null);
assert.equal(make("copy", ""), null);
assert.equal(commandFor(make("copy", "/a")), "copy");
assert.equal(commandFor(make("cut", ["/a"])), "move");
assert.equal(commandFor(null), "copy");
console.log("ok clipboard");

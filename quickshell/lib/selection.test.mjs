import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { toggle, range, pick, all } = require("./selection.js");

const visible = ["a", "b", "c", "d"];

assert.deepEqual(pick([], "a", false, false, visible, ""), ["a"]);
assert.deepEqual(pick(["a"], "b", false, false, visible, "a"), ["b"]);
assert.deepEqual(pick(["a"], "b", true, false, visible, "a"), ["a", "b"]);
assert.deepEqual(pick(["a", "b"], "a", true, false, visible, "a"), ["b"]);
assert.deepEqual(pick([], "c", false, true, visible, "b"), ["b", "c"]);
assert.deepEqual(toggle(["a", "b"], "c"), ["a", "b", "c"]);
assert.deepEqual(range(visible, "b", "d"), ["b", "c", "d"]);
assert.deepEqual(all(visible), visible);
assert.deepEqual(all(null), []);
console.log("ok selection");

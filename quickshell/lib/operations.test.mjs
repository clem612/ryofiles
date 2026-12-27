// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { runBatched, concurrencyFor } = require("./operations.js");

function fakeSend(state) {
    return function (item, cb) {
        state.active++;
        state.max = Math.max(state.max, state.active);
        state.seen.push(item);
        setTimeout(function () {
            state.active--;
            cb(item !== "bad", "code", item === "bad" ? "bad item" : "");
        }, 0);
    };
}

await new Promise(function (resolve) {
    const state = { active: 0, max: 0, seen: [] };
    runBatched(["a", "b", "c", "d", "e"], 2, fakeSend(state), null,
        function (ok, failed) {
            assert.equal(ok, true);
            assert.equal(failed, "");
            assert.equal(state.max, 2);
            assert.equal(state.seen.length, 5);
            resolve();
        });
});

await new Promise(function (resolve) {
    const state = { active: 0, max: 0, seen: [] };
    const errors = [];
    runBatched(["a", "bad", "c"], 2, fakeSend(state), function (text) {
        errors.push(text);
    }, function (ok, failed) {
        assert.equal(ok, false);
        assert.equal(failed, "bad item");
        assert.deepEqual(errors, ["bad item"]);
        assert.equal(state.max, 2);
        resolve();
    });
});

// QML passes list values across boundaries as array-like objects.
await new Promise(function (resolve) {
    const state = { active: 0, max: 0, seen: [] };
    const items = { length: 3, 0: "a", 1: "b", 2: "c" };
    runBatched(items, 2, fakeSend(state), null, function (ok, failed) {
        assert.equal(ok, true);
        assert.equal(failed, "");
        assert.deepEqual(state.seen, ["a", "b", "c"]);
        assert.equal(state.max, 2);
        resolve();
    });
});

// Phone storage has one MTP session, so its deletes and transfers run one at a
// time.
assert.equal(concurrencyFor("deletePhoneItem"), 1);
assert.equal(concurrencyFor("copy", true), 1);
assert.equal(concurrencyFor("move", true), 1);
assert.equal(concurrencyFor("copy", false), 4);
assert.equal(concurrencyFor("trash"), 4);

await new Promise(function (resolve) {
    const state = { active: 0, max: 0, seen: [] };
    runBatched(["a", "b", "c", "d"], concurrencyFor("deletePhoneItem"),
        fakeSend(state), null, function (ok, failed) {
            assert.equal(ok, true);
            assert.equal(failed, "");
            assert.equal(state.max, 1);
            assert.deepEqual(state.seen, ["a", "b", "c", "d"]);
            resolve();
        });
});

await new Promise(function (resolve) {
    let completeItem;
    const sent = [];
    const stopQueued = runBatched(["one", "two"], 1, function (item, callback) {
        sent.push(item);
        completeItem = callback;
    }, null, function (ok) {
        assert.equal(ok, true);
        assert.deepEqual(sent, ["one"]);
        resolve();
    });
    stopQueued();
    completeItem(true, "", "");
});

console.log("ok operations");

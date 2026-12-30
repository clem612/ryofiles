// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only
import assert from "node:assert/strict";
import { createRequire } from "node:module";
const tabs = createRequire(import.meta.url)("./tabs.js");

const list = ["/Downloads/Cairo", "/Pictures/Cairo", "/Videos", "/Videos", "/Pictures"]
    .map((path, i) => ({ id: i + 1, title: path.split("/").pop(), path }));
const ids = rows => rows.map(tab => tab.id);
const row = (id, order = []) => ids(tabs.row(list, id, order));
assert.deepEqual(row(1), [2, 3, 4, 5]);
const swapped = row(1).map(id => id === 4 ? 1 : id);
assert.deepEqual(row(4, swapped), [2, 3, 1, 5]);
assert.deepEqual(row(1, swapped.map(id => id === 1 ? 4 : id)), row(1));
assert.deepEqual(row(4, [2, 3, 1, 1, 4, 87]), [2, 3, 1, 5], "ignore closed and repeated ids");
assert.deepEqual(ids(tabs.reorder(list, 4, swapped, 5, 0)), [5, 2, 3, 4, 1]);
assert.deepEqual(ids(tabs.reorder(list, 4, swapped, 2, 3)), [3, 1, 5, 4, 2]);
for (const [from, to] of [[2, 0], [2, -1], [2, 4], [4, 1], [82, 1]])
    assert.equal(tabs.reorder(list, 4, swapped, from, to), list);
assert.deepEqual(ids(list), [1, 2, 3, 4, 5], "the live tab snapshots are untouched");

const titles = tabs.labels(list);
assert.equal(titles[1].parent, "Downloads");
assert.equal(titles[2].parent, "Pictures");
assert.equal(titles[3].name, "Videos · 1");
assert.equal(titles[4].name, "Videos · 2");
assert.equal(titles[5].parent, "");
assert.deepEqual(tabs.labels(list.slice().reverse()), titles);

const nested = tabs.labels(["/projects/A/src/icons", "/projects/B/src/icons", "/other/icons"]
    .map((path, i) => ({ id: i + 1, title: "icons", path })));
assert.equal(nested[1].parent, "A/src");
assert.equal(nested[2].parent, "B/src");
assert.equal(nested[3].parent, "other");

assert.deepEqual(tabs.wheel(0, 0, 0, 120), { delta: 1, horizontal: false });
assert.deepEqual(tabs.wheel(0, 0, 0, -120), { delta: -1, horizontal: false });
assert.deepEqual(tabs.wheel(0, 0, 120, 12), { delta: 1, horizontal: true });
assert.deepEqual(tabs.wheel(0, 0, 12, 120), { delta: 1, horizontal: false }, "sideways drift keeps the vertical scroll");
assert.deepEqual(tabs.wheel(60, 0, 0, 0), { delta: 1.25, horizontal: true });
assert.deepEqual(tabs.wheel(6, 48, 72, 576), { delta: 1, horizontal: false }, "the stronger pixel axis wins");
assert.deepEqual(tabs.wheel(0, 24, 0, 0), { delta: 0.5, horizontal: false });
assert.equal(tabs.wheel(0, 0, 0, 60).delta, 0.5);
assert.deepEqual(tabs.wheel(0, 15, 0, 120, 0), { delta: 1, horizontal: false }, "one clicky wheel notch is one tab");
assert.deepEqual(tabs.wheel(15, 0, 120, 0, 0), { delta: 1, horizontal: true });
assert.deepEqual(tabs.wheel(1, 15, 12, 120, 0), { delta: 1, horizontal: false });
assert.deepEqual(tabs.wheel(0, 24, 0, 288, 2), { delta: 0.5, horizontal: false }, "touchpad pixels stay proportional");
assert.equal(tabs.wheel(0, 24, 0, 300, 2).delta, 0.5);
assert.equal(tabs.wheel(0, 15, 0, 120, 1).delta, 15 / 48, "a scroll phase marks a touchpad");

const layout = (width, n) => tabs.layout(width, n, 144, 272, 18, 64);
assert.deepEqual(layout(900, 0), {visible: 0, limit: 0, step: 0});
assert.equal(layout(900, 1).step + 18, 272);
assert.equal(layout(4 * 144 + 18, 4).visible, 4);
for (let n = 1; n <= 64; n++) {
    for (let width = 180; width < 2000; width += 19) {
        const plan = layout(width, n);
        assert.ok(plan.visible >= 1 && plan.visible <= n);
        assert.ok(plan.step > 0 && plan.step + 18 <= 272);
        assert.ok(plan.step * plan.visible + 18 + (plan.limit ? 64 : 0) <= width + 0.01);
        assert.equal(tabs.reveal(0, n - 1, plan), plan.limit);
        assert.equal(tabs.reveal(plan.limit, 0, plan), 0);
        assert.equal(tabs.reveal(200, -1, plan), plan.limit);
        assert.equal(tabs.reveal(plan.limit, plan.limit, plan), plan.limit);
    }
}
console.log("folder tabs ok");

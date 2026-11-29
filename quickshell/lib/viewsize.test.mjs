import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const ViewSize = require("./viewsize.js");

const base = {
    padding: 10, gap: 8, label: 15, caption: 12,
    labelLine: 20, captionLine: 16
};

{
    assert.equal(ViewSize.modes.length, 7);
    assert.equal(ViewSize.modes[6], "maximum");
    assert.equal(ViewSize.next("compact"), "normal");
    assert.equal(ViewSize.next("large"), "xlarge");
    assert.equal(ViewSize.next("xlarge"), "huge");
    assert.equal(ViewSize.next("huge"), "jumbo");
    assert.equal(ViewSize.next("jumbo"), "maximum");
    assert.equal(ViewSize.next("maximum"), "compact");
}

{
    const compact = ViewSize.metrics("compact", base);
    assert.equal(compact.columns, 9);
    assert.equal(compact.imageSize, 32);
    assert.equal(compact.inset, 10);

    const normal = ViewSize.metrics("normal", base);
    assert.equal(normal.columns, 8);
    assert.equal(normal.imageSize, 40);

    const maximum = ViewSize.metrics("maximum", base);
    assert.equal(maximum.columns, 3);
    assert.equal(maximum.imageSize, 80);
    assert.equal(maximum.labelSize, 21);
    assert.equal(maximum.captionSize, 15);
    assert.equal(maximum.rowHeight, 100);

    for (const mode of ViewSize.modes) {
        const m = ViewSize.metrics(mode, base);
        assert.ok(m.imageSize > 0);
        assert.ok(m.imageSize <= m.rowHeight);
        assert.ok(m.columns >= 3);
        assert.ok(m.labelSize >= base.label);
    }

    const counts = ViewSize.modes.map(mode => ViewSize.metrics(mode, base).columns);
    for (let i = 1; i < counts.length; i++)
        assert.ok(counts[i] < counts[i - 1], "each size step adds a column of room");
}

{
    const pane = 927;
    const small = ViewSize.gridMetrics(pane, "compact", base);
    const large = ViewSize.gridMetrics(pane, "maximum", base);
    assert.equal(small.columns, 9);
    assert.equal(large.columns, 3);
    assert.ok(Math.abs(pane - base.gap - large.columns * large.cellWidth) < 0.001);
    assert.equal(Math.round(small.cellWidth - small.previewSize), base.padding * 2);
    assert.equal(Math.round(large.cellWidth - large.previewSize), base.padding * 2);
    assert.ok(large.previewSize > small.previewSize * 3, "the preview grows with the tile");
    assert.equal(ViewSize.previewSize(300, base, 80), 280);
    assert.equal(ViewSize.previewSize(40, base, 80), 80);
}

{
    const pane = 927;
    for (const mode of ViewSize.modes) {
        const list = ViewSize.listMetrics(pane, mode, base);
        const m = ViewSize.metrics(mode, base);
        assert.equal(list.columns, 2, "a normal pane lists two across");
        assert.ok(Math.abs(pane - base.gap - list.columns * list.cellWidth) < 0.001);
        assert.equal(list.cellHeight, m.rowHeight, "a row is its icon plus the inset");
        assert.equal(list.imageSize, m.imageSize);
    }
    const maximum = ViewSize.listMetrics(pane, "maximum", base);
    const grid = ViewSize.gridMetrics(pane, "maximum", base);
    assert.ok(maximum.cellHeight < grid.cellWidth, "list rows no longer take the tile size");

    const narrow = ViewSize.listMetrics(400, "normal", base);
    assert.equal(narrow.columns, 1, "a narrow pane falls back to one column");
    assert.equal(narrow.cellWidth, 400 - base.gap);
    assert.equal(ViewSize.listMetrics(0, "normal", base).columns, 1);
}

console.log("ok viewsize");

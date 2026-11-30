// Pure view sizing. QML owns the token-derived base; this module owns one
// shared icon ladder for both views, the grid column ladder and the two-across
// list. Everything else is derived here so a new size never needs duplicated
// numbers in QML.
var modes = ["compact", "normal", "large", "xlarge", "huge", "jumbo", "maximum"];
var icons = [32, 75, 117, 160, 203, 245, 288];
var columns = [9, 8, 7, 6, 5, 4, 3];

function next(mode) {
    return modes[(indexOf(mode) + 1) % modes.length];
}

function indexOf(mode) {
    var at = modes.indexOf(mode);
    return at < 0 ? 1 : at;
}

function metrics(mode, base) {
    var index = indexOf(mode);
    // One icon size drives both the list row and the grid preview.
    var icon = icons[index];
    var labelLine = base.labelLine + index;
    var captionLine = base.captionLine + Math.floor(index / 2);
    // Keep content a small fixed inset from its border at every size.
    var inset = base.padding;
    var rowHeight = icon + inset * 2;
    return {
        rowHeight: rowHeight,
        columns: columns[index],
        imageSize: icon,
        padding: base.padding,
        gap: base.gap,
        inset: inset,
        labelSize: base.label + index,
        captionSize: base.caption + Math.floor(index / 2),
        labelLine: labelLine,
        captionLine: captionLine
    };
}

// A cell must hold the shared icon plus its inset on both sides. Give up a
// column rather than let a preview spill into its neighbour; the icon ladder
// stays intact either way.
function fittedColumns(width, wanted, minimumCell, gap) {
    var usable = Math.max(1, width - gap);
    return Math.max(1, Math.min(wanted, Math.floor(usable / minimumCell)));
}

function gridMetrics(width, mode, base) {
    var m = metrics(mode, base);
    var minimumCell = m.imageSize + base.padding * 2;
    var columns = fittedColumns(width, m.columns, minimumCell, base.gap);
    var cellWidth = Math.max(1, (width - base.gap) / columns);
    return {
        columns: columns,
        cellWidth: cellWidth,
        cellHeight: cellWidth + base.gap + m.labelLine + m.captionLine
    };
}

// The list lays its rows out two across when each cell still fits the shared
// icon, a readable name and the type column; a narrow pane falls back to one.
// Rows use that same icon as the grid, so a row is only as tall as its content
// plus the fixed inset.
var listColumns = 2;
var listMinCell = 240;

function listMetrics(width, mode, base) {
    var m = metrics(mode, base);
    var usable = Math.max(1, width - base.gap);
    var minimumCell = m.imageSize + m.padding * 2;
    var columns = usable >= listColumns * listMinCell ? listColumns : 1;
    columns = Math.min(columns, fittedColumns(width, columns, minimumCell, base.gap));
    return {
        columns: columns,
        cellWidth: usable / columns,
        cellHeight: m.rowHeight,
        imageSize: m.imageSize
    };
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        modes: modes, next: next, metrics: metrics, gridMetrics: gridMetrics,
        listMetrics: listMetrics
    };
}

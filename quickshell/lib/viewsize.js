// Pure view sizing. QML owns the token-derived base; this module owns the
// icon ladder, the grid column ladder and the two-across list. Everything else is derived here so
// a new size never needs duplicated numbers in QML.
var modes = ["compact", "normal", "large", "xlarge", "huge", "jumbo", "maximum"];
var icons = [32, 40, 48, 56, 64, 72, 80];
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
    // The icon is the floor for a preview and the size for a plain icon.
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

// The preview follows the cell so the band around it stays fixed as the item
// grows. Both views call this with the grid cell width, so a file keeps its
// preview size when switching views.
function previewSize(cellWidth, base, minimum) {
    return Math.max(minimum, cellWidth - base.padding * 2);
}

function gridMetrics(width, mode, base) {
    var m = metrics(mode, base);
    var cellWidth = Math.max(1, (width - base.gap) / m.columns);
    return {
        columns: m.columns,
        cellWidth: cellWidth,
        previewSize: previewSize(cellWidth, base, m.imageSize),
        cellHeight: cellWidth + base.gap + m.labelLine + m.captionLine
    };
}

// The list lays its rows out two across when each cell still fits a preview,
// a readable name and the type column; a narrow pane falls back to one. Rows
// use the size ladder's icon, not the grid tile's preview, so a row is only
// as tall as its content plus the fixed inset.
var listColumns = 2;
var listMinCell = 240;

function listMetrics(width, mode, base) {
    var m = metrics(mode, base);
    var usable = Math.max(1, width - base.gap);
    var columns = usable >= listColumns * listMinCell ? listColumns : 1;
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
        previewSize: previewSize, listMetrics: listMetrics
    };
}

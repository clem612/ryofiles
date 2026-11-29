pragma Singleton
import QtQuick
import Lithic
import "../lib/viewsize.js" as ViewSize

QtObject {
    readonly property string appName: "ryofiles"
    readonly property string version: "0.13.0"

    property string viewSize: "normal"

    // One owner for the token-derived base. The size module owns the ladder
    // and derives every dimension from these values.
    readonly property var viewBase: ({
        padding: 10,
        gap: LithicTokens.space.s2,
        label: LithicTokens.type.row.size,
        caption: LithicTokens.type.caption.size,
        labelLine: LithicTokens.type.row.line,
        captionLine: LithicTokens.type.caption.line
    })

    readonly property var viewMetrics: ViewSize.metrics(viewSize, viewBase)

    function gridMetrics(width) {
        return ViewSize.gridMetrics(width, viewSize, viewBase);
    }

    function listMetrics(width) {
        return ViewSize.listMetrics(width, viewSize, viewBase);
    }

    function previewSize(cellWidth) {
        return ViewSize.previewSize(cellWidth, viewBase, viewMetrics.imageSize);
    }

    function cycleViewSize() {
        viewSize = ViewSize.next(viewSize);
    }
}

// One tile in the file grid: preview over name over type, on the live design.
import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/files.js" as Files
import "lib/viewport.js" as Viewport

Item {
    id: tile

    required property var modelData
    property bool isSelected: false
    signal opened(string path)
    signal picked(string path, int modifiers)
    signal contextRequested(string path, var source, real x, real y)

    readonly property string fileName: Files.fileName(modelData)
    readonly property string fileType: Files.fileType(modelData)
    readonly property string iconName: Files.iconName(modelData)
    readonly property real contentOpacity: Files.contentOpacity(modelData.hidden)

    width: GridView.view ? GridView.view.cellWidth : 0
    height: GridView.view ? GridView.view.cellHeight : 0

    // Thumbnails are requested for the visible area plus one row, not the
    // whole cacheBuffer; scrolling pulls the rest.
    readonly property var attachedView: GridView.view
    readonly property bool nearViewport: Viewport.nearViewport(
        tile.attachedView, tile.y, tile.height)
    // On screen without the margin. The backend serves these before prefetch.
    readonly property bool onScreen: Viewport.onScreen(
        tile.attachedView, tile.y, tile.height)

    readonly property int iconTop: Config.viewMetrics.inset
    readonly property int iconSize: Config.viewMetrics.imageSize
    readonly property int labelTop: iconTop + iconSize + Config.viewMetrics.gap
    readonly property int captionTop: labelTop + Config.viewMetrics.labelLine

    // The state wash spans the tile but ends below the type line. A small size
    // leaves a tall cell around a short preview, and the empty band below the
    // text should not be washed.
    readonly property int washHeight: Math.min(
        tile.height - Config.viewMetrics.padding * 2,
        tile.iconSize + Config.viewMetrics.gap + Config.viewMetrics.labelLine
            + Config.viewMetrics.captionLine + Config.viewMetrics.padding)

    StateWash {
        anchors.left: tile.left
        anchors.right: tile.right
        anchors.leftMargin: Config.viewMetrics.padding
        anchors.rightMargin: Config.viewMetrics.padding
        anchors.top: tile.top
        anchors.topMargin: Config.viewMetrics.padding
        height: tile.washHeight
        selected: tile.isSelected
        hovered: hover.containsMouse
    }

    FilePreview {
        anchors.horizontalCenter: parent.horizontalCenter
        y: iconTop
        modelData: tile.modelData
        iconName: tile.iconName
        imageSize: iconSize
        nearViewport: tile.nearViewport
        priority: tile.onScreen ? 0 : 1
        opacity: tile.contentOpacity
    }

    Label {
        anchors.horizontalCenter: parent.horizontalCenter
        y: labelTop
        width: parent.width - Config.viewMetrics.padding * 2
        horizontalAlignment: Text.AlignHCenter
        text: tile.fileName
        typeRole: "row"
        font.pixelSize: Config.viewMetrics.labelSize
        elide: Text.ElideRight
        opacity: tile.contentOpacity
    }

    Label {
        anchors.horizontalCenter: parent.horizontalCenter
        y: captionTop
        width: parent.width - Config.viewMetrics.padding * 2
        horizontalAlignment: Text.AlignHCenter
        text: I18n.tr(tile.fileType)
        typeRole: "caption"
        font.pixelSize: Config.viewMetrics.captionSize
        elide: Text.ElideRight
        opacity: tile.contentOpacity
    }

    MouseArea {
        id: hover
        anchors.fill: parent
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        cursorShape: Qt.PointingHandCursor
        onClicked: mouse => {
            if (mouse.button === Qt.RightButton)
                tile.contextRequested(tile.modelData.path, tile, mouse.x, mouse.y);
            else
                tile.picked(tile.modelData.path, mouse.modifiers);
        }
        onDoubleClicked: {
            if (tile.modelData.kind === "dir")
                tile.opened(tile.modelData.path);
        }
    }
}

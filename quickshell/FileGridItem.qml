// One tile in the file grid: preview over name over type, on the live design.
import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/files.js" as Files

Item {
    id: tile

    required property var modelData
    property bool isSelected: false
    signal opened(string path)
    signal picked(string path, int modifiers)
    signal contextRequested(string path, var source, real x, real y)

    readonly property string fileName: modelData.name || ""
    readonly property string fileType: modelData.detail || ""
    readonly property string iconName: modelData.icon || "folder"
    readonly property real contentOpacity: Files.contentOpacity(modelData.hidden)

    width: GridView.view ? GridView.view.cellWidth : 0
    height: GridView.view ? GridView.view.cellHeight : 0

    readonly property int iconTop: Config.viewMetrics.inset
    readonly property int iconSize: Config.previewSize(GridView.view ? GridView.view.cellWidth : 0)
    readonly property int labelTop: iconTop + iconSize + Config.viewMetrics.gap
    readonly property int captionTop: labelTop + Config.viewMetrics.labelLine

    // Dolphin draws the icon-view selection over the whole item. The name is
    // capped at the cell width and elided, so it cannot widen the highlight.
    CutRect {
        anchors.fill: parent
        anchors.margins: Config.viewMetrics.padding
        cut: Tone.cardCut
        fill: tile.isSelected ? Tone.select : Tone.hover
        opacity: tile.isSelected || hover.containsMouse ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: Tone.quick } }
    }

    FilePreview {
        anchors.horizontalCenter: parent.horizontalCenter
        y: iconTop
        modelData: tile.modelData
        iconName: tile.iconName
        imageSize: iconSize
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

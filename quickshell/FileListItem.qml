// One cell in the two-across file list: icon + name + type
// ("Documents  Folder", etc).

import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/files.js" as Files
import "lib/viewport.js" as Viewport

Item {
    id: fileRow

    required property var modelData
    property bool isSelected: false
    property int rowHeight: Config.viewMetrics.rowHeight
    property int imageSize: Config.viewMetrics.imageSize
    signal opened(string path)
    signal picked(string path, int modifiers)
    signal contextRequested(string path, var source, real x, real y)
    readonly property string fileName: Files.fileName(modelData)
    readonly property string fileType: Files.fileType(modelData)
    readonly property string iconName: Files.iconName(modelData)
    readonly property real contentOpacity: Files.contentOpacity(modelData.hidden)

    width: GridView.view ? GridView.view.cellWidth : 0
    height: fileRow.rowHeight

    // Thumbnails are requested for the visible area plus one row, not the
    // whole cacheBuffer; scrolling pulls the rest.
    readonly property var attachedView: GridView.view
    readonly property bool nearViewport: Viewport.nearViewport(
        fileRow.attachedView, fileRow.y, fileRow.height)
    // On screen without the margin. The backend serves these before prefetch.
    readonly property bool onScreen: Viewport.onScreen(
        fileRow.attachedView, fileRow.y, fileRow.height)

    // The state wash spans the row edge to edge, the way Dolphin's details
    // view highlights a whole row.
    StateWash {
        anchors.left: fileRow.left
        anchors.right: fileRow.right
        anchors.leftMargin: Tone.treeInset
        anchors.rightMargin: Tone.treeInset
        anchors.verticalCenter: fileRow.verticalCenter
        height: fileRow.height - LithicTokens.space.s1
        selected: fileRow.isSelected
        hovered: rowHover.containsMouse
    }

    FilePreview {
        id: filePreview
        anchors.left: parent.left
        anchors.leftMargin: Tone.treeInset + Config.viewMetrics.inset
        anchors.verticalCenter: parent.verticalCenter
        modelData: fileRow.modelData
        iconName: fileRow.iconName
        imageSize: fileRow.imageSize
        nearViewport: fileRow.nearViewport
        priority: fileRow.onScreen ? 0 : 1
        opacity: fileRow.contentOpacity
    }

    Label {  // file name
        anchors.left: filePreview.right
        anchors.leftMargin: LithicTokens.space.s2
        anchors.right: typeLabel.left
        anchors.rightMargin: LithicTokens.space.s2
        anchors.verticalCenter: parent.verticalCenter
        text: fileRow.fileName
        typeRole: "row"
        font.pixelSize: Config.viewMetrics.labelSize
        elide: Text.ElideRight
        opacity: fileRow.contentOpacity
    }

    Label {  // file type, right aligned
        id: typeLabel
        anchors.right: parent.right
        anchors.rightMargin: Tone.treeInset + Config.viewMetrics.inset
        anchors.verticalCenter: parent.verticalCenter
        text: I18n.tr(fileRow.fileType)
        typeRole: "detail"
        font.pixelSize: Config.viewMetrics.captionSize
        opacity: fileRow.contentOpacity
    }

    MouseArea {
        id: rowHover
        anchors.fill: parent
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        cursorShape: Qt.PointingHandCursor
        onClicked: mouse => {
            if (mouse.button === Qt.RightButton)
                fileRow.contextRequested(fileRow.modelData.path, fileRow, mouse.x, mouse.y);
            else
                fileRow.picked(fileRow.modelData.path, mouse.modifiers);
        }
        onDoubleClicked: {
            if (fileRow.modelData.kind === "dir")
                fileRow.opened(fileRow.modelData.path);
        }
    }
}

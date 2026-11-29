// One cell in the two-across file list: icon + name + type
// ("Documents  Folder", etc).

import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/files.js" as Files

Item {
    id: fileRow

    required property var modelData
    property bool isSelected: false
    property int rowHeight: Config.viewMetrics.rowHeight
    property int imageSize: Config.viewMetrics.imageSize
    signal opened(string path)
    signal picked(string path, int modifiers)
    signal contextRequested(string path, var source, real x, real y)
    readonly property string fileName: modelData.name || ""
    readonly property string fileType: modelData.detail || ""
    readonly property string iconName: modelData.icon || "folder"
    readonly property real contentOpacity: Files.contentOpacity(modelData.hidden)

    width: GridView.view ? GridView.view.cellWidth : 0
    height: fileRow.rowHeight

    // The wash spans the pane like the nav tree mark, with the same small
    // inset so it never touches the border. CutRect follows the live design.
    CutRect {
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.leftMargin: Tone.treeInset
        anchors.rightMargin: Tone.treeInset
        anchors.verticalCenter: parent.verticalCenter
        height: parent.height - LithicTokens.space.s1
        cut: Tone.rowCut
        fill: fileRow.isSelected ? Tone.select : Tone.hover
        opacity: fileRow.isSelected || rowHover.containsMouse ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: Tone.quick } }
    }

    FilePreview {
        id: filePreview
        anchors.left: parent.left
        anchors.leftMargin: Tone.treeInset + Config.viewMetrics.inset
        anchors.verticalCenter: parent.verticalCenter
        modelData: fileRow.modelData
        iconName: fileRow.iconName
        imageSize: fileRow.imageSize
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

// The one thumbnail surface for both list rows and grid tiles. Qt never
// decodes a file directly; only the backend's sandboxed PNG is loaded here.
import QtQuick
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/urls.js" as Urls

Item {
    id: preview

    required property var modelData
    property string iconName: "folder"
    property int imageSize: 0

    readonly property bool needsGenerated: modelData && (
        modelData.kind === "image" || modelData.kind === "video"
        || modelData.kind === "document")
    readonly property string previewFile: modelData && Backend.thumbnails[modelData.path]
        ? Backend.thumbnails[modelData.path] : ""

    width: preview.imageSize
    height: preview.imageSize

    // Fast scrolling creates and destroys many delegates. A short debounce
    // means tiles that flash past never queue a decoder request at all.
    Timer {
        id: thumbRequest
        interval: 120
        onTriggered: {
            if (preview.modelData && preview.needsGenerated && preview.previewFile === "")
                Backend.thumbnail(preview.modelData.path, function () {});
        }
    }

    Component.onCompleted: thumbRequest.restart()
    onModelDataChanged: thumbRequest.restart()

    Image {
        id: generated
        anchors.fill: parent
        source: preview.needsGenerated ? Urls.fileUrl(preview.previewFile) : ""
        sourceSize.width: width * 2
        sourceSize.height: height * 2
        fillMode: Image.PreserveAspectFit
        visible: status === Image.Ready
        cache: true

        onStatusChanged: {
            if (status === Image.Error && preview.modelData && preview.previewFile !== "") {
                Backend.forgetThumbnail(preview.modelData.path);
                thumbRequest.restart();
            }
        }
    }

    Image {
        anchors.fill: parent
        source: Icons.path(preview.iconName, "folder")
        sourceSize.width: width * 2
        sourceSize.height: height * 2
        fillMode: Image.PreserveAspectFit
        visible: !generated.visible
    }
}

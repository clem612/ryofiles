// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Only the paper extends under its neighbour. The hit area stays still when
// the shoulder rises on hover, and the close button never changes places.
import QtQuick
import QtQuick.Shapes
import QtQuick.Templates as T
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/folio.js" as Folio
import "lib/urls.js" as Urls

T.AbstractButton {
    id: leaf

    required property FileDrag transfer
    required property Item stage
    required property bool overview
    required property var entry
    required property var label
    required property int depth
    required property bool held
    required property bool dragging
    readonly property int tab: entry ? entry.id : 0
    readonly property bool unavailable: !!entry && !!entry.unavailable
    readonly property string path: entry ? entry.path : ""
    readonly property string title: label ? label.name : ""
    readonly property string parentName: label ? label.parent : ""
    readonly property bool lit: held || hovered || visualFocus || drop.containsDrag
    readonly property string mine: tab + "/" + path
    property string aim: ""
    signal chosen()
    signal closed()

    // The paper rises behind the front sheet. Its button, close target
    // and file-drop shape stay in place when two folders trade places.
    required property real arrival
    readonly property real lift: (1 - arrival) * FrameMetrics.tabRow / 4
    readonly property real body: width - FrameMetrics.tabOverlap
    containmentMask: QtObject {
        function contains(point: point): bool {
            const x = I18n.rtl ? leaf.width - point.x : point.x;
            return Folio.onFlap(x, point.y, leaf.width, leaf.height, FrameMetrics.tabOverlap, flap.look.cut);
        }
    }
    objectName: tab ? "tab-" + tab : ""
    Accessible.ignored: !tab
    focusPolicy: Qt.TabFocus
    hoverEnabled: true
    Accessible.role: Accessible.PageTab
    Accessible.name: unavailable ? I18n.tr("%1 (Unavailable)").arg(title) : title
    Accessible.description: path
    onPressed: aim = mine
    onClicked: if (aim === mine && !dragging) chosen()

    // Use only thumbnails the backend has already made, just as on the sheet.
    readonly property string cover: {
        if (!visible || unavailable || !entry) return "";
        const files = entry.files || [];
        for (let i = 0; i < Math.min(40, files.length); ++i) {
            if (files[i].kind !== "image") continue;
            const made = Backend.thumbnails[Backend.thumbnailKey(files[i].path, Math.round(Config.viewMetrics.imageSize * 1.6))];
            if (made) return made;
        }
        return "";
    }

    background: Item {
        containmentMask: leaf.containmentMask
        Item {
            anchors.fill: parent
            anchors.bottomMargin: leaf.overview ? 0.5 : 1
            clip: true
            Shape {
                id: flap
                // A small stagger leaves a little of each shoulder visible.
                // The overlap and the target stay the same as a folder lifts.
                property real rise: leaf.lit ? 1 : 3 + leaf.depth
                readonly property real corner: Lithic.partCorner("card", width, height)
                readonly property var look: ({ cut: Lithic.style.shape !== "round", corner: corner })
                property color base: Lithic.stateFill(leaf.held ? Tone.card : Lithic.mix(Tone.side, Tone.pane, 0.64),
                    Lithic.fg, leaf.lit, leaf.down, leaf.visualFocus)
                readonly property color edge: Tone.paneStroke.a > 0 ? Tone.paneStroke : Tone.line
                readonly property color rim: leaf.held || leaf.visualFocus || drop.containsDrag ? Tone.accent
                    : leaf.lit ? Lithic.mix(flap.edge, Tone.accent, 0.35) : flap.edge
                y: rise + leaf.lift
                width: leaf.width
                height: leaf.height - y
                preferredRendererType: Shape.CurveRenderer
                transform: Scale { origin.x: flap.width / 2; xScale: I18n.rtl ? -1 : 1 }
                ChiselNumberBehavior on rise { mark: true }
                ChiselColorBehavior on base { duration: Tone.quick }
                ShapePath {
                    strokeWidth: leaf.visualFocus || drop.containsDrag ? 2 : 1
                    strokeColor: flap.rim
                    joinStyle: ShapePath.RoundJoin
                    fillColor: flap.base
                    PathSvg { path: Folio.flap(flap.width, flap.height, FrameMetrics.tabOverlap, flap.look) }
                }
            }
        }
    }

    contentItem: Item {
        clip: leaf.lift > 0
        Item {
            id: face
            visible: leaf.body >= 122
            width: 18
            height: 18
            anchors.left: parent.left
            anchors.leftMargin: leaf.body < 185 ? 13 : 16
            anchors.verticalCenter: parent.verticalCenter
            anchors.verticalCenterOffset: 2 + leaf.lift
            opacity: leaf.arrival
            CutClip {
                anchors.fill: parent
                visible: leaf.cover !== ""
                cut: Lithic.partCorner("row", width, height)
                Image {
                    anchors.fill: parent
                    source: leaf.cover ? Urls.fileUrl(leaf.cover) : ""
                    fillMode: Image.PreserveAspectCrop
                    sourceSize.width: 40
                }
            }
            Glyph {
                anchors.centerIn: parent
                visible: leaf.cover === ""
                name: leaf.unavailable ? "error" : "folder"
                size: 18
                ink: leaf.unavailable ? Lithic.fg3 : leaf.lit ? Lithic.fg : Lithic.fg2
            }
        }
        Column {
            anchors.left: parent.left
            anchors.leftMargin: !face.visible ? 14 : leaf.body < 185 ? 36 : 42
            anchors.right: shut.left
            anchors.rightMargin: 3
            anchors.verticalCenter: parent.verticalCenter
            anchors.verticalCenterOffset: 2 + leaf.lift
            opacity: leaf.arrival
            Label {
                width: parent.width
                text: leaf.title
                textFormat: Text.PlainText
                typeRole: "row"
                font.pixelSize: leaf.body < 185 ? 13 : 15
                font.weight: Font.DemiBold
                ink: leaf.unavailable ? Lithic.fg3 : leaf.lit ? Lithic.fg : Lithic.fg2
                elide: Text.ElideMiddle
            }
            Label {
                visible: text.length > 0
                width: parent.width
                text: leaf.parentName
                textFormat: Text.PlainText
                typeRole: "monoSm"
                font.pixelSize: 11
                inkRole: "fg3"
                elide: Text.ElideMiddle
            }
        }
        Plaque {
            id: shut
            objectName: "close-" + leaf.tab
            anchors.right: parent.right
            anchors.rightMargin: FrameMetrics.tabOverlap + (Lithic.style.shape === "round" ? 3 : 11)
            anchors.verticalCenter: parent.verticalCenter
            anchors.verticalCenterOffset: 2
            part: "iconButton"
            kind: "quiet"
            width: 26
            height: 26
            glyph: "close"
            focusPolicy: Qt.NoFocus
            accessibleName: I18n.tr("Close tab")
            opacity: leaf.lit ? 1 : 0.55
            property string aim: ""
            onPressed: aim = leaf.mine
            onClicked: if (aim === leaf.mine && !leaf.dragging) leaf.closed()
        }
    }

    Tooltip {
        parent: leaf.stage
        anchorItem: leaf
        text: leaf.path
        visible: leaf.hovered && leaf.transfer.enabled && !leaf.dragging && !leaf.transfer.active
    }
    FileDropArea {
        id: drop
        anchors.fill: parent
        containmentMask: leaf.containmentMask
        transfer: leaf.transfer
        folder: leaf.path.startsWith("/") && !leaf.unavailable ? leaf.path : ""
        bare: true
    }
    TapHandler {
        acceptedButtons: Qt.MiddleButton
        property string aim: ""
        onPressedChanged: if (pressed) aim = leaf.mine
        onTapped: if (aim === leaf.mine && !leaf.dragging) leaf.closed()
    }
}

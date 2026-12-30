// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The vertical tab beside the open sheet that steps back up to the folder
// above it. Never holds other tabs.
import QtQuick
import QtQuick.Templates as T
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

T.AbstractButton {
    id: root
    objectName: "one-up"

    required property FileDrag transfer
    required property Item stage
    property var up: ({ path: "", title: "" })
    property var count: undefined

    signal climbed(string path)
    signal opened(string path)

    hoverEnabled: true
    focusPolicy: Qt.TabFocus
    Accessible.role: Accessible.Button
    Accessible.name: root.up && root.up.title ? I18n.tr("Go to %1").arg(root.up.title) : ""
    onClicked: if (root.up && root.up.path) root.climbed(root.up.path)
    Keys.onReturnPressed: event => {
        event.accepted = true;
        if (!event.isAutoRepeat && root.up && root.up.path) root.climbed(root.up.path);
    }
    Keys.onEnterPressed: event => {
        event.accepted = true;
        if (!event.isAutoRepeat && root.up && root.up.path) root.climbed(root.up.path);
    }

    readonly property color ink: hovered || visualFocus ? Lithic.fg : Lithic.fg2

    background: Item {
        CutRect {
            anchors.fill: parent
            readonly property real full: Lithic.partCorner("card", width, height)
            cut: full
            fill: Lithic.stateFill(Lithic.mix(Tone.side, Tone.pane, 0.55), Lithic.fg,
                root.hovered || root.visualFocus, root.down, root.visualFocus)
            strokeWidth: 1
            strokeColor: Tone.paneStroke
            ChiselColorBehavior on fill { duration: root.hovered ? Lithic.style.motion.hoverIn : Lithic.style.motion.hoverOut }
        }
        FocusRing { anchors.fill: parent; anchors.margins: -outset; keyboardFocusVisible: root.visualFocus; part: "card" }
    }

    contentItem: Item {
        clip: true
        // the name reads upwards and ends at the top
        Item {
            id: words
            readonly property real from: 14
            readonly property real room: Math.max(0, parent.height - from - 10)
            visible: room > 24
            width: room
            height: parent.width
            x: (parent.width - width) / 2
            y: from + (room - height) / 2
            rotation: -90
            Label {
                id: name
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                width: Math.min(implicitWidth, words.width)
                LayoutMirroring.enabled: false
                text: root.up ? root.up.title : ""
                typeRole: "row"
                font.weight: Font.DemiBold
                ink: root.ink
                elide: Text.ElideRight
            }
            Label {
                anchors.right: name.left
                anchors.rightMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                LayoutMirroring.enabled: false
                visible: text !== "" && words.width - name.width > implicitWidth + 12
                text: root.count !== undefined ? root.count : ""
                typeRole: "monoSm"
                numeric: true
                inkRole: "fg3"
            }
        }
    }

    Tooltip {
        parent: root.stage
        anchorItem: root
        text: root.up ? root.up.path : ""
        visible: root.hovered && root.transfer.enabled && !root.transfer.active
        function calculatePlacement() {
            const at = root.mapToItem(parent, 0, 0);
            return { x: I18n.rtl ? at.x - width - 8 : at.x + root.width + 8, y: at.y + 8, above: false };
        }
    }
    FileDropArea {
        anchors.fill: parent
        transfer: root.transfer
        folder: root.up && root.up.path.startsWith("/") ? root.up.path : ""
    }
    TapHandler {
        acceptedButtons: Qt.MiddleButton
        onTapped: if (root.up && root.up.path) root.opened(root.up.path)
    }
}

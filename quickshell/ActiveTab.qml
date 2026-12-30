// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The open folder is identified by its own outline, name and open-folder icon.
import QtQuick
import Lithic
import "Singletons"

Item {
    id: root

    required property string title
    required property string count
    required property bool closable
    required property string closeLabel
    required property int tabId
    property real pull: 0
    signal closed()
    signal middleClosed()

    Accessible.role: Accessible.PageTab
    Accessible.selected: true
    Accessible.name: title
    FocusRing {
        anchors.fill: parent
        anchors.margins: 4
        keyboardFocusVisible: root.activeFocus
        part: "card"
    }

    // Leave a little more of a long name by giving up the count first.
    readonly property bool icon: width >= 170
    readonly property bool compact: width < 210
    readonly property real inset: icon ? (compact ? 40 : 48) : 14
    readonly property real room: Math.max(0, width - inset - (closable ? 44 : 16))
    readonly property real spare: room - name.implicitWidth - 12
    readonly property string told: whole.advanceWidth <= spare ? count : first.advanceWidth <= spare ? first.text : ""

    Item {
        anchors.fill: parent
        transform: Translate { y: -root.pull }
        Glyph {
            visible: root.icon
            anchors.left: parent.left
            anchors.leftMargin: root.compact ? 14 : 18
            anchors.verticalCenter: parent.verticalCenter
            name: "folder_open"
            size: 20
            ink: Tone.accent
        }
        Label {
            id: name
            objectName: "folderName"
            anchors.left: parent.left
            anchors.leftMargin: root.inset
            anchors.verticalCenter: parent.verticalCenter
            width: Math.min(implicitWidth, Math.max(0, root.room - (number.visible ? 12 + number.implicitWidth : 0)))
            text: root.title
            textFormat: Text.PlainText
            typeRole: "section"
            font.pixelSize: root.compact ? 17 : 19
            font.weight: Font.Bold
            elide: Text.ElideMiddle
        }
        TextMetrics { id: whole; font: number.font; text: root.count }
        TextMetrics { id: first; font: number.font; text: root.count.split("    ")[0] }
        Label {
            id: number
            objectName: "folderCount"
            visible: root.told !== ""
            anchors.left: name.right
            anchors.leftMargin: 12
            anchors.verticalCenter: parent.verticalCenter
            anchors.verticalCenterOffset: 1
            text: root.told
            typeRole: "monoSm"
            font.pixelSize: 11
            inkRole: "fg3"
        }
    }
    Plaque {
        objectName: "leaveFolder"
        visible: root.closable
        anchors.right: parent.right
        anchors.rightMargin: 12
        anchors.verticalCenter: parent.verticalCenter
        part: "iconButton"
        kind: "quiet"
        width: 28
        height: 28
        glyph: "close"
        focusPolicy: Qt.NoFocus
        accessibleName: root.closeLabel
        property int aim: 0
        onPressed: aim = root.tabId
        onClicked: if (aim === root.tabId) root.closed()
    }
    TapHandler {
        acceptedButtons: Qt.MiddleButton
        property int aim: 0
        onPressedChanged: if (pressed) aim = root.tabId
        onTapped: if (aim === root.tabId) root.middleClosed()
    }
}

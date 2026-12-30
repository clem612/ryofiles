// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Find an open tab by its name or any part of its path, including tabs
// outside the visible row. No disk search is involved.
pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Controls as Controls
import QtQuick.Templates as T
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

T.AbstractButton {
    id: root
    objectName: "tabPicker"
    required property var tabs
    required property var labels
    required property Item stage
    required property string home
    required property int activeTabId
    required property bool canReopen
    property bool compact: false
    readonly property bool showing: popup.visible
    signal opening()
    signal chosen(int id)
    signal reopen()

    width: compact ? 36 : tools.width + 14
    height: 32
    hoverEnabled: true
    focusPolicy: Qt.TabFocus
    Accessible.name: I18n.tr("Search open tabs")
    Accessible.description: I18n.tr("%1 tabs").arg(tabs.length)
    onClicked: {
        if (popup.visible) return popup.close();
        root.opening();
        field.text = "";
        popup.open();
    }
    onVisibleChanged: if (!visible) root.close()
    function close() { popup.close(); }
    function location(path) {
        return path === home ? "~" : path.startsWith(home + "/") ? "~" + path.slice(home.length) : path;
    }
    function choose(index) {
        const tab = popup.matches[index];
        if (!tab) return;
        popup.close();
        root.chosen(tab.id);
    }
    Tooltip {
        parent: root.stage
        anchorItem: root
        visible: root.hovered && !root.showing
        text: I18n.tr("Search open tabs")
    }
    background: CutRect {
        part: "iconButton"
        fill: root.showing ? Tone.chosenFill : root.down ? Tone.press : root.hovered ? Tone.hover : "transparent"
        FocusRing { anchors.fill: parent; anchors.margins: -outset; keyboardFocusVisible: root.visualFocus; part: "iconButton" }
    }
    contentItem: Item {
        Row {
            id: tools
            anchors.centerIn: parent
            spacing: root.compact ? 2 : 4
            Glyph { anchors.verticalCenter: parent.verticalCenter; name: "layers"; size: root.compact ? 16 : 18; ink: root.showing ? Tone.accent : Lithic.fg2 }
            Label {
                visible: !root.compact || root.tabs.length > 1
                font.pixelSize: root.compact ? 12 : 14
                anchors.verticalCenter: parent.verticalCenter
                text: String(root.tabs.length)
                numeric: true
                typeRole: "detail"
                inkRole: "fg2"
            }
            Glyph { visible: !root.compact; anchors.verticalCenter: parent.verticalCenter; name: "keyboard_arrow_down"; size: 14; ink: Lithic.fg2 }
        }
    }

    Controls.Popup {
        id: popup
        objectName: "openTabs"
        readonly property string query: field.text.trim().toLowerCase()
        readonly property var matches: !visible ? [] : root.tabs.filter(tab => !query
            || tab.path.toLowerCase().includes(query) || root.location(tab.path).toLowerCase().includes(query)
            || root.labels[tab.id]?.name.toLowerCase().includes(query))
        width: Math.min(360, root.stage.width - 24)
        height: Math.min(root.stage.height - 90, 64 + Math.max(1, matches.length) * 48 + (root.canReopen ? 44 : 0))
        x: I18n.rtl ? 0 : root.width - width
        y: root.height + 6
        padding: 8
        margins: 8
        focus: true
        dim: false
        closePolicy: Controls.Popup.CloseOnEscape | Controls.Popup.CloseOnPressOutsideParent
        onOpened: {
            list.currentIndex = Math.max(0, matches.findIndex(tab => tab.id === root.activeTabId));
            field.forceActiveFocus(Qt.PopupFocusReason);
        }
        background: CutRect {
            part: "menu"
            fill: Tone.menuFill
            strokeColor: Tone.menuStroke
            strokeWidth: 1
        }
        contentItem: Item {
            LayoutMirroring.enabled: I18n.rtl
            LayoutMirroring.childrenInherit: true
            CutRect {
                id: search
                part: "field"
                width: parent.width
                height: 38
                fill: Lithic.paint("field")
                strokeColor: field.activeFocus ? Lithic.paint("fieldFocus") : Tone.menuStroke
                strokeWidth: field.activeFocus ? 1.5 : 1
                Glyph {
                    anchors.left: parent.left
                    anchors.leftMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    name: "search"
                    size: 17
                    ink: Lithic.fg2
                }
                TextInput {
                    id: field
                    objectName: "tabQuery"
                    anchors.fill: parent
                    anchors.leftMargin: 38
                    anchors.rightMargin: 12
                    verticalAlignment: TextInput.AlignVCenter
                    clip: true
                    selectByMouse: true
                    maximumLength: 4096
                    color: Lithic.fg
                    selectionColor: Lithic.sel
                    selectedTextColor: Lithic.onSel
                    font.family: Lithic.font.sans
                    font.pixelSize: 14
                    Accessible.name: root.Accessible.name
                    onTextChanged: list.currentIndex = 0
                    Keys.onDownPressed: list.incrementCurrentIndex()
                    Keys.onUpPressed: list.decrementCurrentIndex()
                    Keys.onReturnPressed: root.choose(list.currentIndex)
                    Keys.onEnterPressed: root.choose(list.currentIndex)
                    Keys.onEscapePressed: popup.close()
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        visible: field.text === "" && field.preeditText === ""
                        text: I18n.tr("Search open tabs")
                        typeRole: "detail"
                        inkRole: "fg3"
                    }
                }
            }
            ListView {
                id: list
                objectName: "tabMatches"
                anchors.top: search.bottom
                anchors.topMargin: 6
                anchors.bottom: parent.bottom
                anchors.bottomMargin: restore.visible ? 44 : 0
                width: parent.width
                clip: true
                model: popup.matches
                boundsBehavior: Flickable.StopAtBounds
                keyNavigationWraps: true
                highlightMoveDuration: Tone.quick
                PadScroll {}
                delegate: T.AbstractButton {
                    id: row
                    required property int index
                    required property var modelData
                    readonly property bool here: modelData.id === root.activeTabId
                    width: list.width
                    height: 48
                    hoverEnabled: true
                    focusPolicy: Qt.NoFocus
                    Accessible.name: name.text
                    Accessible.description: modelData.path
                    property int aim: 0
                    onPressed: aim = modelData.id
                    onClicked: if (aim === modelData.id) root.choose(index)
                    background: CutRect {
                        part: "row"
                        fill: row.down ? Tone.menuPress : row.hovered ? Tone.menuHover
                            : list.currentIndex === row.index ? Tone.chosenFill : "transparent"
                    }
                    contentItem: Item {
                        Glyph {
                            anchors.left: parent.left
                            anchors.leftMargin: 12
                            anchors.verticalCenter: parent.verticalCenter
                            name: row.here ? "check" : row.modelData.unavailable ? "error" : "folder"
                            size: 17
                            ink: row.here ? Tone.accent : Lithic.fg2
                        }
                        Column {
                            anchors.left: parent.left
                            anchors.leftMargin: 38
                            anchors.right: parent.right
                            anchors.rightMargin: 12
                            anchors.verticalCenter: parent.verticalCenter
                            Label {
                                id: name
                                width: parent.width
                                text: root.labels[row.modelData.id]?.name || row.modelData.title
                                textFormat: Text.PlainText
                                typeRole: "row"
                                elide: Text.ElideMiddle
                                font.weight: row.here ? Font.Bold : Font.Medium
                            }
                            Label {
                                width: parent.width
                                text: root.location(row.modelData.path)
                                textFormat: Text.PlainText
                                typeRole: "detail"
                                inkRole: "fg2"
                                elide: Text.ElideMiddle
                            }
                        }
                    }
                }
                Label {
                    anchors.centerIn: parent
                    visible: !list.count
                    typeRole: "detail"
                    inkRole: "fg2"
                    text: I18n.tr("No matches")
                }
            }
            Plaque {
                id: restore
                objectName: "reopenTab"
                visible: root.canReopen
                anchors.bottom: parent.bottom
                width: parent.width
                height: 36
                focusPolicy: Qt.TabFocus
                kind: "quiet"
                glyph: "undo"
                text: I18n.tr("Reopen closed tab")
                onClicked: { popup.close(); root.reopen(); }
            }
        }
    }
}

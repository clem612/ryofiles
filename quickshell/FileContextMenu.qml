// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The right-click menu over the file list. It follows the documented Lithic
// menu pattern: per-item hover fills with 160 ms in and 100 ms out, applied
// correctly in both directions. Only Ryofiles owns this copy.
import QtQuick
import QtQuick.Templates as T
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

FocusScope {
    id: fileMenu

    property string filePath: ""
    property int focusedIndex: -1
    property bool focusOnShow: true
    property bool canPaste: false
    property bool canCreate: false
    property bool canUndo: false
    property bool canRedo: false
    property string undoLabel: I18n.tr("Undo")
    property string redoLabel: I18n.tr("Redo")
    // Submenus by the key their row names. A menu can hold more than one.
    property var submenus: ({})
    property int selectionCount: 0
    property bool atTrash: false
    property bool phoneStorage: false
    property bool canEmptyTrash: false
    property bool canRestore: false
    // The target is a real folder that can be pinned, and whether the tree
    // already shows it.
    property bool isFolder: false
    property bool isArchive: false
    // a picture the desktop can show
    property bool isWallpaper: false
    // git has something to say about it
    property bool differs: false
    property bool alreadyPlaced: false
    // Blank space can pin the open folder unless it is Trash or already pinned.
    property bool canPinCurrent: false
    // One file can be handed to a chosen app. Folders and Trash cannot.
    property bool canOpenWith: false

    // A search hit can be shown in the folder that holds it.
    property bool inSearch: false

    signal action(string name, string path)
    // The menu closed while it still had the keyboard, so someone must take it.
    signal released()
    signal panelShown()
    signal panelHidden()

    function submenuFor(entry) {
        if (!entry || !entry.submenu || !entry.submenuKey) return null;
        const menu = submenus[entry.submenuKey];
        return menu || null;
    }

    function visibleSubmenu() {
        for (const key of Object.keys(submenus)) {
            const menu = submenus[key];
            if (menu && menu.visible) return menu;
        }
        return null;
    }

    function hideSubmenus() {
        for (const key of Object.keys(submenus)) {
            const menu = submenus[key];
            if (menu) menu.visible = false;
        }
    }

    // Qt can replay a stationary pointer as the child disappears. Keep
    // Escape effective until the pointer actually moves. A click or a key
    // can still reopen the submenu at the same position.
    HoverHandler { id: pointer }
    readonly property point pointerPosition: pointer.point.scenePosition
    property bool dismissedByKey: false
    onPointerPositionChanged: dismissedByKey = false

    function hoverSubmenu(row, position) {
        if (dismissedByKey && position.x === pointerPosition.x && position.y === pointerPosition.y) return;
        dismissedByKey = false;
        const target = submenuFor(row.modelData);
        if (target) {
            for (const key of Object.keys(submenus)) {
                const menu = submenus[key];
                if (menu && menu !== target && menu.visible) menu.visible = false;
            }
            target.hoverRow(row);
        } else {
            const open = visibleSubmenu();
            if (open) open.hoverRow(row);
        }
    }

    function buildItems() {
        var list = [];
        const create = { label: I18n.tr("Create New"), action: "createNew", submenu: true, submenuKey: "create" };
        if (!fileMenu.filePath) {
            if (fileMenu.canCreate) {
                list.push(create);
                if (fileMenu.canPaste) list.push({ divider: true });
            }
            if (fileMenu.canPaste)
                list.push({ label: I18n.tr("Paste"), action: "paste" });
            if (list.length) list.push({ divider: true });
            list.push(
                { label: fileMenu.undoLabel, action: "undo", disabled: !fileMenu.canUndo },
                { label: fileMenu.redoLabel, action: "redo", disabled: !fileMenu.canRedo }
            );
            list.push({ divider: true }, { label: I18n.tr("Select All"), action: "selectAll" });
            if (fileMenu.canPinCurrent) {
                list.push({ divider: true });
                list.push({
                    label: I18n.tr("Add Folder to Places"), action: "pinCurrent"
                });
            }
            if (fileMenu.atTrash) {
                list.push({ divider: true });
                // OB-024: blank space in Trash offers Empty Trash, not a second trash action.
                list.push({
                    label: I18n.tr("Empty Trash"), action: "emptyTrash", danger: true,
                    disabled: !fileMenu.canEmptyTrash
                });
            }
            return list;
        }

        // OB-025: an item already in Trash cannot be trashed again. Phone
        // storage has no desktop Trash, so it uses explicit permanent delete.
        var removal = fileMenu.atTrash
            ? { label: I18n.tr("Delete permanently"), action: "deleteTrashItem", danger: true }
            : fileMenu.phoneStorage
                ? { label: I18n.tr("Delete permanently"), action: "deletePhoneItem", danger: true }
                : { label: I18n.tr("Move to Trash"), action: "trash", danger: true };

        if (fileMenu.selectionCount > 1) {
            if (fileMenu.atTrash) {
                list.push({
                    label: I18n.tr("Restore"), action: "restore",
                    disabled: !fileMenu.canRestore
                });
                list.push({ divider: true });
            }
            list.push(
                { label: I18n.tr("Copy"), action: "copy" },
                { label: I18n.tr("Cut"), action: "cut" }
            );
            if (!fileMenu.atTrash)
                list.push({ label: I18n.tr("Keep on the Shelf"), action: "shelve" }, { label: I18n.tr("Compress"), action: "compress" }, { label: I18n.tr("Recipes"), action: "recipes" });
            list.push(
                { divider: true },
                { label: fileMenu.undoLabel, action: "undo", disabled: !fileMenu.canUndo },
                { label: fileMenu.redoLabel, action: "redo", disabled: !fileMenu.canRedo },
                { divider: true },
                removal,
                { divider: true },
                { label: I18n.tr("Properties"), action: "properties" }
            );
            return list;
        }

        if (fileMenu.atTrash) {
            list.push({
                label: I18n.tr("Restore"), action: "restore",
                disabled: !fileMenu.canRestore
            });
            list.push({ divider: true });
        }
        list.push({ label: I18n.tr("Open"), action: "open" });
        if (fileMenu.canOpenWith && !fileMenu.atTrash)
            list.push({ label: I18n.tr("Open with"), action: "openWith", submenu: true, submenuKey: "openWith" });
        if (fileMenu.isFolder)
            list.push({ label: I18n.tr("Open in New Tab"), action: "openInNewTab" }, { label: I18n.tr("Open Beside"), action: "openBeside" }, { label: I18n.tr("What Fills It"), action: "space" });
        if (fileMenu.isArchive && !fileMenu.atTrash)
            list.push({ label: I18n.tr("Extract"), action: "extract" });
        if (fileMenu.isWallpaper && !fileMenu.atTrash)
            list.push({ label: I18n.tr("Set as Wallpaper"), action: "wallpaper" });
        if (fileMenu.differs)
            list.push({ label: I18n.tr("Show Changes"), action: "changes" });
        if (fileMenu.inSearch)
            list.push({ label: I18n.tr("Show in Folder"), action: "reveal" });
        list.push({ divider: true });
        if (fileMenu.canCreate && fileMenu.isFolder) {
            list.push(create);
            list.push({ divider: true });
        }
        list.push(
            { label: I18n.tr("Rename"), action: "rename" },
            { label: I18n.tr("Copy"), action: "copy" },
            { label: I18n.tr("Cut"), action: "cut" }
        );
        if (!fileMenu.atTrash)
            list.push({ label: I18n.tr("Keep on the Shelf"), action: "shelve" }, { label: I18n.tr("Compress"), action: "compress" }, { label: I18n.tr("Recipes"), action: "recipes" });
        if (fileMenu.canPaste)
            list.push({ label: I18n.tr("Paste"), action: "paste" });
        if (fileMenu.isFolder)
            list.push({
                label: I18n.tr("Add to Places"), action: "pin",
                disabled: fileMenu.alreadyPlaced
            });
        list.push(
            { divider: true },
            { label: fileMenu.undoLabel, action: "undo", disabled: !fileMenu.canUndo },
            { label: fileMenu.redoLabel, action: "redo", disabled: !fileMenu.canRedo },
            { divider: true },
            { label: I18n.tr("Properties"), action: "properties" },
            { divider: true },
            removal
        );
        return list;
    }

    property var items: buildItems()

    implicitWidth: Math.max(Lithic.style.size.menuWidthMin,
                            Math.min(Lithic.style.size.menuWidthMax, 200))
    width: implicitWidth
    implicitHeight: Tone.menuPad * 2
                    + items.reduce((sum, entry) => sum + (entry.divider
                        ? LithicTokens.size.hairline : Tone.menuItem), 0)
                    + Math.max(0, items.length - 1) * Tone.menuItemGap
    height: implicitHeight
    activeFocusOnTab: true
    Accessible.role: Accessible.PopupMenu

    function containsPress(source, x, y) {
        if (!visible) return false;
        if (contains(mapFromItem(source, x, y))) return true;
        for (const key of Object.keys(submenus)) {
            const menu = submenus[key];
            if (menu && menu.containsPress(source, x, y)) return true;
        }
        return false;
    }

    function focusRow(index) {
        focusedIndex = index;
        const row = menuRows.itemAt(index);
        if (row) {
            if (viewport.interactive) {
                rows.forceLayout();
                if (row.y < viewport.contentY) viewport.contentY = row.y;
                else if (row.y + row.height > viewport.contentY + viewport.height)
                    viewport.contentY = row.y + row.height - viewport.height;
            }
            row.keyboardFocus = true;
            row.forceActiveFocus(Qt.TabFocusReason);
        }
    }

    function moveFocus(step) {
        if (!items.length)
            return;
        let next = focusedIndex;
        for (let attempt = 0; attempt < items.length; ++attempt) {
            next = (next + step + items.length) % items.length;
            if (!items[next].divider && !items[next].disabled) {
                focusRow(next);
                return;
            }
        }
    }

    function activateFocused() {
        if (items[focusedIndex] && !items[focusedIndex].divider
                && !items[focusedIndex].disabled)
            trigger(focusedIndex);
    }

    function trigger(index) {
        const entry = items[index];
        if (entry?.toggle) {
            entry.toggle(index);
            return;
        }
        const child = submenuFor(entry);
        if (entry?.submenu && child) {
            hideSubmenus();
            child.openFor(menuRows.itemAt(index), true);
            return;
        }
        if (entry && entry.action && !entry.disabled)
            fileMenu.action(entry.action, fileMenu.filePath);
        fileMenu.visible = false;
    }

    function resetRows() {
        for (let i = 0; i < menuRows.count; ++i) {
            const row = menuRows.itemAt(i);
            if (!row)
                continue;
            row.hovered = false;
            row.pressed = false;
            row.keyboardFocus = false;
        }
    }

    Keys.onUpPressed: moveFocus(-1)
    Keys.onDownPressed: moveFocus(1)
    Keys.onPressed: event => {
        const child = submenuFor(items[focusedIndex]);
        if (child && items[focusedIndex]?.submenu
                && event.key === (child.opensLeft ? Qt.Key_Left : Qt.Key_Right)) {
            trigger(focusedIndex);
            event.accepted = true;
        } else if (event.key === Qt.Key_Home) {
            focusedIndex = -1;
            moveFocus(1);
            event.accepted = true;
        } else if (event.key === Qt.Key_End) {
            focusedIndex = 0;
            moveFocus(-1);
            event.accepted = true;
        }
    }
    Keys.onReturnPressed: activateFocused()
    Keys.onEnterPressed: activateFocused()
    Keys.onSpacePressed: activateFocused()
    Keys.onEscapePressed: event => {
        // A submenu opened by pointer leaves focus here; Escape closes it first.
        const open = visibleSubmenu();
        if (!open) {
            // No submenu: let a host popup's CloseOnEscape handle the key.
            event.accepted = false;
            return;
        }
        open.back();
        event.accepted = true;
    }

    onVisibleChanged: {
        if (!visible) {
            hideSubmenus();
            dismissedByKey = false;
            viewport.contentY = 0;
            // A hidden child scope must not take the next menu's keystrokes.
            focusedIndex = -1;
            const held = activeFocus;
            focus = false;
            panelHidden();
            if (held) released();
            return;
        }
        focusedIndex = -1;
        resetRows();
        panelShown();
        if (focusOnShow) fileMenu.forceActiveFocus(Qt.OtherFocusReason);
    }

    CutRect {
        anchors.fill: parent
        z: -1
        part: "menu"
        shadow: "menu"
        fill: Tone.menuFill
        strokeColor: Tone.menuStroke
        strokeWidth: LithicTokens.size.hairline
    }

    Item {
        id: track
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.margins: Tone.menuPad
        width: visible ? Math.max(LithicTokens.space.s2, Tone.scrollThumb) : 0
        visible: viewport.interactive
    }
    Flickable {
        id: viewport
        objectName: "menuViewport"
        anchors.fill: parent
        anchors.margins: Tone.menuPad
        anchors.rightMargin: Tone.menuPad + track.width
        contentHeight: rows.implicitHeight
        contentWidth: width
        clip: interactive
        interactive: contentHeight > height
        boundsBehavior: Flickable.StopAtBounds
        T.ScrollBar.vertical: FileScrollBar {
            parent: track
            view: viewport
            padding: 0
            Accessible.name: I18n.tr("Scroll menu")
        }
    }
    Column {
        id: rows
        parent: viewport.contentItem
        width: viewport.width
        spacing: Tone.menuItemGap

        Repeater {
            id: menuRows
            model: fileMenu.items

            Item {
                id: row
                required property var modelData
                required property int index

                readonly property bool divider: !!modelData.divider
                readonly property bool danger: !!modelData.danger
                readonly property bool disabled: !!modelData.disabled
                readonly property var childMenu: fileMenu.submenuFor(modelData)
                readonly property bool expanded: !!childMenu && childMenu.visible
                property bool hovered: false
                property bool pressed: false
                property bool keyboardFocus: false

                function applyFill() {
                    // Set the duration before changing fill so the animation
                    // starts with the new state's timing, not the old one's.
                    const hover = hovered || expanded;
                    const ink = row.danger ? Lithic.jasper : Lithic.fg;
                    fillBehavior.duration = Lithic.duration(hover
                        ? Lithic.style.motion.hoverIn : Lithic.style.motion.hoverOut);
                    if (pressed) {
                        plane.fill = Tone.menuPress;
                        return;
                    }
                    if (keyboardFocus && Lithic.style.alpha.focusFill > 0) {
                        plane.fill = Lithic.stateFill(Tone.menuFill, ink, hover, false, true);
                        return;
                    }
                    if (hover) {
                        plane.fill = Tone.menuHover;
                        return;
                    }
                    plane.fill = "transparent";
                }

                width: parent.width
                height: divider ? LithicTokens.size.hairline : Tone.menuItem
                focus: fileMenu.focusedIndex === index && !divider
                activeFocusOnTab: !divider && !disabled
                Accessible.name: divider ? "" : modelData.label + (modelData.extension ? " " + modelData.extension : "")

                onExpandedChanged: applyFill()
                onHoveredChanged: applyFill()
                onPressedChanged: applyFill()
                onKeyboardFocusChanged: applyFill()
                onActiveFocusChanged: {
                    if (activeFocus)
                        fileMenu.focusedIndex = index;
                    else
                        keyboardFocus = false;
                }
                Component.onCompleted: applyFill()

                CutRect {
                    id: plane
                    anchors.fill: parent
                    anchors.leftMargin: Tone.menuItemInset
                    anchors.rightMargin: Tone.menuItemInset
                    visible: !row.divider
                    part: "menuItem"
                    fill: "transparent"

                    ChiselColorBehavior on fill {
                        id: fillBehavior
                        duration: Lithic.duration(Lithic.style.motion.hoverOut)
                    }
                }

                Rectangle {
                    anchors.left: parent.left
                    anchors.leftMargin: Tone.menuDividerInset
                    anchors.right: parent.right
                    anchors.rightMargin: Tone.menuDividerInset
                    anchors.verticalCenter: parent.verticalCenter
                    visible: row.divider
                    height: LithicTokens.size.hairline
                    color: Tone.divider
                }

                Item {
                    anchors.fill: parent
                    anchors.leftMargin: Tone.menuInset
                    anchors.rightMargin: Tone.menuInset
                    visible: !row.divider

                    Glyph {
                        id: icon
                        anchors.left: parent.left
                        anchors.verticalCenter: parent.verticalCenter
                        name: row.modelData.glyph || ""
                        visible: name !== ""
                        size: Tone.menuIcon
                        ink: row.disabled ? Lithic.fg3
                            : row.danger ? Lithic.jasper : Lithic.fg2
                    }
                    Label {
                        anchors.left: parent.left
                        anchors.leftMargin: icon.visible ? icon.width + Tone.menuGap : 0
                        anchors.right: parent.right
                        anchors.rightMargin: arrow.visible ? arrow.width + Tone.menuGap
                            : suffix.visible ? suffix.width + Tone.menuGap : 0
                        anchors.verticalCenter: parent.verticalCenter
                        text: row.modelData.label || ""
                        typeRole: "label"
                        ink: row.disabled ? Lithic.fg3
                            : row.danger ? Lithic.jasper : Lithic.fg
                        elide: Text.ElideRight
                    }
                    Glyph {
                        id: arrow
                        visible: !!row.modelData.submenu
                        anchors.right: parent.right
                        anchors.verticalCenter: parent.verticalCenter
                        name: row.childMenu && row.childMenu.opensLeft ? "chevron_left" : "chevron_right"
                        size: Tone.menuIcon
                        ink: Lithic.fg2
                    }
                    Label {
                        id: suffix
                        anchors.right: parent.right
                        anchors.verticalCenter: parent.verticalCenter
                        text: row.modelData.extension || ""
                        visible: text.length > 0
                        typeRole: "monoSm"
                        inkRole: "fg2"
                    }
                }

                FocusRing {
                    anchors.fill: plane
                    keyboardFocusVisible: row.keyboardFocus
                    part: "menuItem"
                }

                MouseArea {
                    anchors.fill: parent
                    enabled: !row.divider && !row.disabled
                    hoverEnabled: !row.divider && !row.disabled
                    onContainsMouseChanged: row.hovered = containsMouse
                    // Opening a menu under a stationary cursor must not
                    // dismiss a submenu the keyboard just entered.
                    onPositionChanged: mouse => {
                        if (containsMouse) fileMenu.hoverSubmenu(row, mapToItem(null, mouse.x, mouse.y));
                    }
                    onPressedChanged: {
                        row.pressed = pressed;
                        if (pressed)
                            row.keyboardFocus = false;
                    }
                    onClicked: fileMenu.trigger(row.index)
                }
            }
        }
    }
}

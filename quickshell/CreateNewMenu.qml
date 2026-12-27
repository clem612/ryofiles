// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Keep the whole cascade on one side. On small panes the two longer
// menus share the space left by the short Folder / File panel.
import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

FileSubmenu {
    id: create
    objectName: "createNewMenu"
    signal chosen(string command, string extension)

    width: Math.min(implicitWidth, Math.max(120, 3 * Tone.menuItem))
    readonly property real outerWidth: Math.min(host.implicitWidth,
        Math.floor((host.parent.width - width) / 2))
    readonly property real sideWidth: width + outerWidth
    // The host takes outerWidth while this cascade is available. Reading
    // host.width back during layout can restart the opensLeft binding.
    opensLeft: I18n.rtl ? host.x >= sideWidth
        : host.x + outerWidth + sideWidth > host.parent.width

    function positionHost(preferredX) {
        const last = host.parent.width - outerWidth;
        const x = Math.max(0, Math.min(preferredX, last));
        if (x >= sideWidth || last - x >= sideWidth) return x;
        return x > last / 2 ? sideWidth : last - sideWidth;
    }

    items: [
        { label: I18n.tr("Folder"), action: "createFolder" },
        { label: I18n.tr("File"), action: "createFile", submenu: true, submenuKey: "file" }
    ]
    onAction: command => chosen(command, "")
    submenus: ({ file: fileTypes })
    NewFileMenu {
        id: fileTypes
        host: create
        hostTop: create.hostTop + create.y
        paneHeight: create.paneHeight
        width: create.outerWidth
        opensLeft: create.opensLeft
        onAction: type => create.chosen("createFile", type === "empty" ? "" : type)
    }
}

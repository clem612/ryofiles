// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import QtQuick
import QtQuick.Controls as Controls
import Lithic
import Ryoku.Ui.Singletons

Dialog {
    id: dialog
    objectName: "phoneCopyDialog"
    property string source: ""
    property string destination: ""
    property bool _confirmed: false
    signal resolved(bool confirmed)

    function openFor(path, folder) {
        source = path;
        destination = folder;
        _confirmed = false;
        open();
    }

    title: I18n.tr("Copy file contents")
    dialogWidth: 460
    closePolicy: Controls.Popup.CloseOnEscape | Controls.Popup.CloseOnPressOutside
    actions: [
        { text: I18n.tr("Cancel"), kind: "quiet", closeOnTrigger: false },
        { text: I18n.tr("Copy File Contents"), kind: "gold", closeOnTrigger: false }
    ]
    onActionTriggered: index => {
        dialog._confirmed = index === 1;
        dialog.close();
    }
    onClosed: {
        const confirmed = _confirmed;
        _confirmed = false;
        source = "";
        destination = "";
        resolved(confirmed);
    }

    Column {
        width: parent ? parent.width : 0
        spacing: LithicTokens.space.s2
        Label {
            width: parent.width
            text: I18n.tr("Phone storage will use its own permissions and dates. Extra file attributes may be lost. The original stays where it is.")
            wrapMode: Text.Wrap
            elide: Text.ElideNone
            typeRole: "body"
        }
        ConfirmationPaths {
            model: dialog.source ? [dialog.source] : []
        }
        Label {
            text: I18n.tr("Destination")
            typeRole: "label"
        }
        ConfirmationPaths {
            model: dialog.destination ? [dialog.destination] : []
        }
    }
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import QtQuick
import QtQuick.Controls as Controls
import Lithic
import "Singletons"
import "lib/drop.js" as Drop

ListView {
    id: pathList
    objectName: "confirmationPaths"

    width: parent ? parent.width : 0
    height: Math.min(contentHeight, FrameMetrics.fieldHeight * 4)
    clip: true
    Controls.ScrollBar.vertical: Controls.ScrollBar {}

    delegate: Label {
        required property string modelData

        width: pathList.width - LithicTokens.space.s3
        text: Drop.displayPath(modelData)
        textFormat: Text.PlainText
        typeRole: "body"
        wrapMode: Text.Wrap
        elide: Text.ElideNone
    }
}

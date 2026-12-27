// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Choose an app for one file. The first list holds only the apps that handle
// the file's type. Any other installed app is behind an explicit Show all
// apps button. One checkbox can make the chosen app the default for this
// exact MIME type before the file opens. A failing save keeps the dialog open
// and launches nothing.
import QtQuick
import QtQuick.Controls as Controls
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/drop.js" as Drop

Dialog {
    id: dialog
    objectName: "openWithDialog"

    property string path: ""
    property string contentType: ""
    property string typeLabel: ""
    property bool canSetDefault: false
    property string defaultId: ""
    property bool defaultOverridden: false
    property var handlers: []
    property var apps: []
    property bool appsLoaded: false
    property bool appsLoading: false
    property string appsError: ""
    property bool showingAll: false
    property bool alwaysUse: false
    property string typeError: ""
    property string actionError: ""
    property bool saving: false
    property bool loading: false
    property string query: ""
    property int activeIndex: 0
    property int request: 0
    property int appsRequest: 0
    property string pendingSelectionId: ""
    property bool _syncing: false

    readonly property var sourceApps: {
        if (!dialog.showingAll) {
            const out = [];
            for (let i = 0; i < dialog.handlers.length; ++i) {
                const item = dialog.handlers[i];
                out.push({
                    id: item.id,
                    name: item.name,
                    eligible: item.eligible === true,
                    isDefault: item.isDefault === true || item.id === dialog.defaultId,
                    genericName: "",
                    keywords: [],
                    command: ""
                });
            }
            return out;
        }
        if (!dialog.appsLoaded) return [];
        const handlerIds = {};
        for (let i = 0; i < dialog.handlers.length; ++i)
            handlerIds[dialog.handlers[i].id] = dialog.handlers[i].eligible;
        const out = [];
        const seen = {};
        for (let i = 0; i < dialog.apps.length; ++i) {
            const item = dialog.apps[i];
            if (seen[item.id]) continue;
            seen[item.id] = true;
            out.push({
                id: item.id,
                name: item.name,
                eligible: handlerIds[item.id] === true,
                isDefault: item.id === dialog.defaultId,
                genericName: item.genericName || "",
                keywords: item.keywords || [],
                command: item.command || ""
            });
        }
        for (let i = 0; i < dialog.handlers.length; ++i) {
            const item = dialog.handlers[i];
            if (seen[item.id]) continue;
            seen[item.id] = true;
            out.push({
                id: item.id,
                name: item.name,
                eligible: item.eligible === true,
                isDefault: item.isDefault === true || item.id === dialog.defaultId,
                genericName: "",
                keywords: [],
                command: ""
            });
        }
        return out;
    }
    readonly property var matches: {
        const q = dialog.query.trim().toLowerCase();
        const source = dialog.sourceApps;
        if (q === "") return source;
        const first = [];
        const rest = [];
        for (let i = 0; i < source.length; ++i) {
            const app = source[i];
            if (app.name.toLowerCase().indexOf(q) === 0) {
                first.push(app);
                continue;
            }
            const words = [app.name, app.genericName, app.keywords.join(" "), app.command]
                .join(" ").toLowerCase();
            if (words.indexOf(q) >= 0) rest.push(app);
        }
        return first.concat(rest);
    }
    readonly property var activeApp: {
        if (dialog.activeIndex < 0 || dialog.activeIndex >= dialog.matches.length) return null;
        return dialog.matches[dialog.activeIndex];
    }
    readonly property bool activeEligible: dialog.activeApp !== null && dialog.activeApp.eligible
    readonly property bool activeIsDefault: dialog.activeApp !== null
        && (dialog.activeApp.isDefault === true
            || (dialog.defaultId !== "" && dialog.activeApp.id === dialog.defaultId))
    readonly property bool alwaysEnabled: !dialog.saving && !dialog.loading
        && dialog.activeApp !== null && dialog.canSetDefault
        && dialog.activeEligible && !dialog.activeIsDefault
    readonly property string typeName: dialog.typeLabel.length > 0 ? dialog.typeLabel
        : (dialog.contentType.length > 0 ? dialog.contentType : I18n.tr("this type"))
    readonly property string alwaysText: dialog.activeApp
        ? I18n.tr("Always use %1 for %2").arg(dialog.activeApp.name).arg(dialog.typeName)
        : I18n.tr("Always use this app for this type")
    readonly property string defaultHint: {
        if (dialog.loading || dialog.activeApp === null) return "";
        if (dialog.typeError.length > 0)
            return I18n.tr("The file type could not be checked, so this app cannot be made the default");
        if (!dialog.canSetDefault) return I18n.tr("A default app cannot be set for this file type");
        if (dialog.activeIsDefault) return dialog.defaultOverridden
            ? I18n.tr("This is the default app you chose for this file type")
            : I18n.tr("This is the system default app for this file type");
        if (!dialog.activeEligible) return I18n.tr("This app doesn't list this file type. You can still open it once.");
        return "";
    }
    readonly property string defaultName: {
        if (dialog.loading) return I18n.tr("Checking...");
        if (dialog.defaultId !== "") {
            for (let i = 0; i < dialog.handlers.length; ++i)
                if (dialog.handlers[i].id === dialog.defaultId) return dialog.handlers[i].name;
            for (let i = 0; i < dialog.apps.length; ++i)
                if (dialog.apps[i].id === dialog.defaultId) return dialog.apps[i].name;
            return dialog.defaultId;
        }
        for (let i = 0; i < dialog.handlers.length; ++i)
            if (dialog.handlers[i].isDefault) return dialog.handlers[i].name;
        return I18n.tr("No default app");
    }
    // Keep the list, file-type controls and actions inside a short window.
    readonly property int listMaxRows: {
        const host = dialog.parent && dialog.parent.height > 0 ? dialog.parent.height : 0;
        if (host <= 0) return 6;
        return Math.max(2, Math.min(6, Math.floor((host - 480) / 48)));
    }
    readonly property bool listVisible: !dialog.loading && dialog.matches.length > 0
        && !(dialog.showingAll && (dialog.appsLoading || dialog.appsError.length > 0))

    signal chosen(string path, string desktopId)

    function openFor(pathText) {
        if (dialog.visible) return;
        dialog.path = pathText;
        dialog.contentType = "";
        dialog.typeLabel = "";
        dialog.canSetDefault = false;
        dialog.defaultId = "";
        dialog.defaultOverridden = false;
        dialog.handlers = [];
        dialog.apps = [];
        dialog.appsLoaded = false;
        dialog.appsLoading = false;
        dialog.appsError = "";
        dialog.showingAll = false;
        dialog.alwaysUse = false;
        dialog.typeError = "";
        dialog.actionError = "";
        dialog.saving = false;
        dialog.loading = true;
        dialog.activeIndex = -1;
        dialog.pendingSelectionId = "";
        dialog.resetSearch();
        dialog.appsRequest++;
        const seq = ++dialog.request;
        dialog.open();
        Backend.openWith(dialog.path, result => {
            if (seq !== dialog.request) return;
            dialog.loading = false;
            dialog.applyResult(result, true);
        }, (message, code) => {
            if (seq !== dialog.request) return;
            dialog.loading = false;
            dialog.typeError = message || I18n.tr("Could not check this file's type");
            dialog.handlers = [];
            dialog.activeIndex = -1;
            dialog.alwaysUse = false;
        });
    }

    function isDefaultApp(app) {
        if (!app) return false;
        return app.isDefault === true
            || (dialog.defaultId !== "" && app.id === dialog.defaultId);
    }

    function indexForId(id) {
        if (!id) return -1;
        for (let i = 0; i < dialog.matches.length; ++i)
            if (dialog.matches[i].id === id) return i;
        return -1;
    }

    function initialIndex() {
        if (dialog.defaultId !== "") {
            const index = dialog.indexForId(dialog.defaultId);
            if (index >= 0) return index;
        }
        for (let i = 0; i < dialog.matches.length; ++i)
            if (dialog.matches[i].isDefault) return i;
        return dialog.matches.length > 0 ? 0 : -1;
    }

    function selectIndex(index) {
        const previous = dialog.activeApp;
        const previousId = previous ? previous.id : "";
        if (index < 0 || index >= dialog.matches.length) {
            dialog.activeIndex = -1;
            dialog.alwaysUse = false;
            return;
        }
        const app = dialog.matches[index];
        dialog.activeIndex = index;
        if (app.id !== previousId) {
            dialog.alwaysUse = dialog.canSetDefault && dialog.isDefaultApp(app);
        } else if (!dialog.canSetDefault || !app.eligible || dialog.isDefaultApp(app)) {
            dialog.alwaysUse = dialog.canSetDefault && dialog.isDefaultApp(app);
        }
    }

    function selectForList(preferredId) {
        let index = preferredId ? dialog.indexForId(preferredId) : -1;
        if (index < 0) index = dialog.initialIndex();
        dialog.selectIndex(index);
        if (index >= 0) list.positionViewAtIndex(index, ListView.Contain);
    }

    function applyResult(result, keepSelection) {
        const selected = keepSelection && dialog.activeApp ? dialog.activeApp.id : "";
        dialog.contentType = result.contentType || "";
        dialog.typeLabel = result.typeLabel || dialog.contentType;
        dialog.canSetDefault = result.canSetDefault === true;
        dialog.defaultId = result.defaultId || "";
        dialog.defaultOverridden = result.defaultOverridden === true;
        dialog.handlers = result.handlers || [];
        dialog.typeError = "";
        if (keepSelection) {
            let index = dialog.indexForId(selected);
            if (index < 0) index = dialog.initialIndex();
            dialog.activeIndex = index;
            const app = index >= 0 && index < dialog.matches.length ? dialog.matches[index] : null;
            dialog.alwaysUse = app !== null && dialog.canSetDefault && dialog.isDefaultApp(app);
            if (index >= 0) list.positionViewAtIndex(index, ListView.Contain);
        }
    }

    function resetSearch() {
        dialog._syncing = true;
        field.text = "";
        dialog.query = "";
        dialog._syncing = false;
    }

    function loadCatalog() {
        if (dialog.appsLoading) return;
        dialog.appsLoading = true;
        dialog.appsError = "";
        dialog.activeIndex = -1;
        dialog.alwaysUse = false;
        const seq = ++dialog.appsRequest;
        Backend.openWithApps(result => {
            if (seq !== dialog.appsRequest) return;
            dialog.appsLoading = false;
            dialog.apps = result.apps;
            dialog.appsLoaded = true;
            dialog.appsError = "";
            if (dialog.showingAll) dialog.selectForList(dialog.pendingSelectionId);
        }, (message, code) => {
            if (seq !== dialog.appsRequest) return;
            dialog.appsLoading = false;
            dialog.appsError = message || I18n.tr("Could not find installed apps");
            if (dialog.showingAll) {
                dialog.activeIndex = -1;
                dialog.alwaysUse = false;
            }
        });
    }

    function toggleAllApps() {
        if (dialog.saving) return;
        const selected = dialog.activeApp ? dialog.activeApp.id : "";
        if (dialog.showingAll) {
            dialog.showingAll = false;
            dialog.resetSearch();
            dialog.selectForList(selected);
            return;
        }
        dialog.showingAll = true;
        dialog.pendingSelectionId = selected;
        dialog.resetSearch();
        if (dialog.appsLoaded) {
            dialog.selectForList(selected);
        } else {
            dialog.activeIndex = -1;
            dialog.alwaysUse = false;
            dialog.loadCatalog();
        }
    }

    function toggleAlwaysUse() {
        if (!dialog.alwaysEnabled) return;
        dialog.alwaysUse = !dialog.alwaysUse;
    }

    function resetDefault() {
        if (dialog.saving || !dialog.defaultOverridden) return;
        dialog.saving = true;
        dialog.actionError = "";
        const seq = dialog.request;
        Backend.clearOpenWithDefault(dialog.path, dialog.contentType, result => {
            if (seq !== dialog.request) return;
            dialog.saving = false;
            dialog.applyResult(result, true);
        }, (message, code) => {
            if (seq !== dialog.request) return;
            dialog.saving = false;
            dialog.actionError = message || I18n.tr("Could not reset the default app");
        });
    }

    function moveSelection(step) {
        if (dialog.saving || dialog.loading || dialog.matches.length === 0) return;
        const next = Math.max(0, Math.min(dialog.matches.length - 1, dialog.activeIndex + step));
        dialog.selectIndex(next);
        list.positionViewAtIndex(next, ListView.Contain);
    }

    function finishChoose(app) {
        const target = dialog.path;
        dialog.chosen(target, app.id);
        dialog.close();
    }

    function accept() {
        if (dialog.saving || dialog.loading || (dialog.showingAll && dialog.appsLoading)) return;
        const app = dialog.activeApp;
        if (!app) return;
        if (dialog.alwaysUse && dialog.canSetDefault && app.eligible && !dialog.isDefaultApp(app)) {
            dialog.saving = true;
            dialog.actionError = "";
            const seq = dialog.request;
            Backend.setOpenWithDefault(dialog.path, app.id, dialog.contentType, result => {
                if (seq !== dialog.request) return;
                dialog.saving = false;
                dialog.applyResult(result, true);
                dialog.finishChoose(app);
            }, (message, code) => {
                if (seq !== dialog.request) return;
                dialog.saving = false;
                dialog.actionError = message || I18n.tr("Could not save the default app");
            });
            return;
        }
        dialog.finishChoose(app);
    }

    title: I18n.tr("Open with")
    compact: true
    dialogWidth: 460
    closePolicy: dialog.saving ? Controls.Popup.NoAutoClose
        : Controls.Popup.CloseOnEscape | Controls.Popup.CloseOnPressOutside
    actions: [
        { text: I18n.tr("Cancel"), kind: "quiet", enabled: !dialog.saving },
        { text: I18n.tr("Open"), kind: "gold", busy: dialog.saving,
            enabled: !dialog.saving && !dialog.loading
                && !(dialog.showingAll && dialog.appsLoading) && dialog.activeApp !== null,
            closeOnTrigger: false }
    ]
    onActionTriggered: index => {
        if (index === 1) dialog.accept();
    }
    onOpened: field.forceActiveFocus()
    onClosed: {
        dialog.request++;
        dialog.appsRequest++;
    }

    Column {
        width: parent ? parent.width : 0
        spacing: LithicTokens.space.s2

        Label {
            width: parent.width
            text: Drop.displayPath(dialog.path)
            textFormat: Text.PlainText
            typeRole: "body"
            elide: Text.ElideMiddle
        }
        Item {
            width: parent.width
            height: Math.max(typeNameLabel.implicitHeight, mimeLabel.implicitHeight)
            Label {
                id: typeNameLabel
                objectName: "openWithTypeLabel"
                anchors.left: parent.left
                anchors.right: mimeLabel.visible ? mimeLabel.left : parent.right
                anchors.rightMargin: LithicTokens.space.s2
                anchors.verticalCenter: parent.verticalCenter
                text: dialog.loading ? I18n.tr("Checking file type...")
                    : dialog.typeLabel || I18n.tr("Unknown file type")
                textFormat: Text.PlainText
                typeRole: "body"
                inkRole: "fg2"
                elide: Text.ElideRight
            }
            Label {
                id: mimeLabel
                objectName: "openWithContentType"
                visible: !dialog.loading && dialog.contentType.length > 0
                    && dialog.contentType !== dialog.typeLabel
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                width: Math.min(implicitWidth, parent.width / 2)
                text: dialog.contentType
                textFormat: Text.PlainText
                typeRole: "caption"
                inkRole: "fg2"
                elide: Text.ElideRight
            }
        }
        Item {
            width: parent.width
            height: Math.max(defaultLabel.implicitHeight, reset.visible ? reset.height : 0)
            Label {
                id: defaultLabel
                objectName: "openWithDefaultApp"
                anchors.left: parent.left
                anchors.right: reset.visible ? reset.left : parent.right
                anchors.rightMargin: LithicTokens.space.s2
                anchors.verticalCenter: parent.verticalCenter
                text: I18n.tr("Default app: %1").arg(dialog.defaultName)
                textFormat: Text.PlainText
                typeRole: "caption"
                inkRole: "fg2"
                elide: Text.ElideRight
            }
            PaneButton {
                id: reset
                objectName: "openWithResetDefault"
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                visible: dialog.defaultOverridden && !dialog.loading
                enabled: !dialog.saving
                tall: 28
                text: I18n.tr("Reset to system default")
                onClicked: dialog.resetDefault()
            }
        }
        Label {
            objectName: "openWithTypeError"
            visible: dialog.typeError.length > 0 && !dialog.loading
            width: parent.width
            text: dialog.typeError
            textFormat: Text.PlainText
            typeRole: "caption"
            inkRole: "jasper"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }
        Label {
            objectName: "openWithActionError"
            visible: dialog.actionError.length > 0
            width: parent.width
            text: dialog.actionError
            textFormat: Text.PlainText
            typeRole: "caption"
            inkRole: "jasper"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }

        Search {
            id: field
            objectName: "openWithSearch"
            width: parent.width
            enabled: !dialog.saving
            placeholderText: I18n.tr("Find an app")
            accessibleName: I18n.tr("Find an app")
            onTextChanged: {
                if (dialog._syncing) return;
                dialog.query = text;
                dialog.activeIndex = dialog.matches.length > 0 ? 0 : -1;
                dialog.alwaysUse = dialog.activeIndex >= 0
                    && dialog.canSetDefault && dialog.isDefaultApp(dialog.matches[0]);
                list.positionViewAtBeginning();
            }
            Keys.onDownPressed: dialog.moveSelection(1)
            Keys.onUpPressed: dialog.moveSelection(-1)
            Keys.onReturnPressed: dialog.accept()
            Keys.onEnterPressed: dialog.accept()
        }

        Item {
            visible: !dialog.loading
            width: parent.width
            height: Math.max(scopeLabel.implicitHeight, showAll.height)
            Label {
                id: scopeLabel
                objectName: "openWithScope"
                anchors.left: parent.left
                anchors.right: showAll.left
                anchors.rightMargin: LithicTokens.space.s2
                anchors.verticalCenter: parent.verticalCenter
                text: dialog.showingAll ? I18n.tr("All installed apps") : I18n.tr("Apps that handle this type")
                typeRole: "caption"
                inkRole: "fg2"
                wrapMode: Text.Wrap
            }
            PaneButton {
                id: showAll
                objectName: "openWithShowAll"
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                enabled: !dialog.saving
                tall: 28
                text: dialog.showingAll
                    ? I18n.tr("Show apps for this type")
                    : I18n.tr("Show all apps")
                onClicked: dialog.toggleAllApps()
            }
        }
        Label {
            objectName: "openWithLoading"
            visible: dialog.loading
            width: parent.width
            text: I18n.tr("Checking which apps can open this file...")
            typeRole: "body"
            inkRole: "fg2"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }
        Label {
            objectName: "openWithAppsLoading"
            visible: dialog.showingAll && dialog.appsLoading
            width: parent.width
            text: I18n.tr("Looking for installed apps...")
            typeRole: "body"
            inkRole: "fg2"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }
        Label {
            objectName: "openWithError"
            visible: dialog.showingAll && !dialog.appsLoading && dialog.appsError.length > 0
            width: parent.width
            text: dialog.appsError
            textFormat: Text.PlainText
            typeRole: "body"
            inkRole: "jasper"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }
        PaneButton {
            objectName: "openWithReloadApps"
            visible: dialog.showingAll && !dialog.appsLoading && dialog.appsError.length > 0
            enabled: !dialog.saving
            tall: 28
            text: I18n.tr("Try again")
            onClicked: dialog.loadCatalog()
        }
        Label {
            objectName: "openWithEmpty"
            textFormat: Text.PlainText
            visible: !dialog.loading && !(dialog.showingAll && dialog.appsLoading)
                && !(dialog.showingAll && dialog.appsError.length > 0)
                && dialog.typeError.length === 0 && dialog.matches.length === 0
            width: parent.width
            text: dialog.showingAll
                ? (dialog.query.trim().length > 0
                    ? I18n.tr("No installed app matches \u201c%1\u201d").arg(dialog.query.trim())
                    : I18n.tr("No installed apps were found"))
                : (dialog.query.trim().length > 0
                    ? I18n.tr("No app for this type matches \u201c%1\u201d").arg(dialog.query.trim())
                    : I18n.tr("No apps handle this file type"))
            typeRole: "body"
            inkRole: "fg2"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }

        ListView {
            id: list
            objectName: "openWithApps"
            visible: dialog.listVisible
            width: parent.width
            height: visible ? Math.min(dialog.matches.length, dialog.listMaxRows) * 48 : 0
            clip: true
            model: dialog.matches
            boundsBehavior: Flickable.StopAtBounds
            reuseItems: true

            delegate: Item {
                id: appRow
                required property var modelData
                required property int index
                objectName: "openWithApp-" + modelData.id
                width: list.width
                height: 48
                readonly property bool active: dialog.activeIndex === index
                readonly property bool described: modelData.genericName.length > 0
                    && modelData.genericName !== modelData.name

                CutRect {
                    anchors.fill: parent
                    anchors.leftMargin: 4
                    anchors.rightMargin: 4
                    anchors.topMargin: 2
                    anchors.bottomMargin: 2
                    part: "row"
                    fill: appRow.active ? Tone.hover : mouse.containsMouse ? Tone.warmed : "transparent"
                }
                Label {
                    id: defaultBadge
                    objectName: "openWithDefaultMarker-" + appRow.modelData.id
                    anchors.right: parent.right
                    anchors.rightMargin: 14
                    anchors.verticalCenter: parent.verticalCenter
                    visible: dialog.isDefaultApp(appRow.modelData)
                    text: I18n.tr("Default")
                    typeRole: "caption"
                    inkRole: "fg2"
                }
                Label {
                    anchors.left: parent.left
                    anchors.leftMargin: 14
                    anchors.right: defaultBadge.visible ? defaultBadge.left : parent.right
                    anchors.rightMargin: defaultBadge.visible ? 8 : 14
                    anchors.verticalCenter: parent.verticalCenter
                    anchors.verticalCenterOffset: appRow.described ? -9 : 0
                    text: appRow.modelData.name
                    textFormat: Text.PlainText
                    typeRole: "detail"
                    font.pixelSize: 13
                    ink: Lithic.fg
                    elide: Text.ElideRight
                }
                Label {
                    anchors.left: parent.left
                    anchors.leftMargin: 14
                    anchors.right: parent.right
                    anchors.rightMargin: 14
                    anchors.top: parent.top
                    anchors.topMargin: 25
                    visible: appRow.described
                    text: appRow.modelData.genericName
                    textFormat: Text.PlainText
                    typeRole: "caption"
                    inkRole: "fg3"
                    elide: Text.ElideRight
                }
                MouseArea {
                    id: mouse
                    anchors.fill: parent
                    enabled: !dialog.saving
                    hoverEnabled: true
                    acceptedButtons: Qt.LeftButton
                    onClicked: dialog.selectIndex(appRow.index)
                    onDoubleClicked: {
                        dialog.selectIndex(appRow.index);
                        dialog.accept();
                    }
                }
            }
        }

        Item {
            objectName: "openWithAlwaysRow"
            visible: !dialog.loading && dialog.activeApp !== null
            width: parent.width
            height: visible ? Math.max(30, alwaysLabel.implicitHeight + 8) : 0

            TickBox {
                id: alwaysBox
                objectName: "openWithAlways"
                anchors.left: parent.left
                anchors.leftMargin: -6
                anchors.top: parent.top
                ticked: dialog.alwaysUse && dialog.canSetDefault ? "all" : "none"
                enabled: dialog.alwaysEnabled
                text: dialog.alwaysText
                onClicked: dialog.toggleAlwaysUse()
            }
            Label {
                id: alwaysLabel
                objectName: "openWithAlwaysLabel"
                anchors.left: alwaysBox.right
                anchors.leftMargin: 4
                anchors.right: parent.right
                anchors.top: parent.top
                anchors.topMargin: 5
                horizontalAlignment: Text.AlignLeft
                text: dialog.alwaysText
                textFormat: Text.PlainText
                typeRole: "body"
                inkRole: dialog.alwaysEnabled || dialog.activeIsDefault ? "fg" : "fg2"
                wrapMode: Text.Wrap
                elide: Text.ElideNone
                TapHandler {
                    enabled: dialog.alwaysEnabled
                    onTapped: dialog.toggleAlwaysUse()
                }
                HoverHandler {
                    enabled: dialog.alwaysEnabled
                    cursorShape: Qt.PointingHandCursor
                }
            }
        }
        Label {
            objectName: "openWithDefaultHint"
            visible: dialog.defaultHint.length > 0 && !dialog.loading
            width: parent.width
            text: dialog.defaultHint
            textFormat: Text.PlainText
            typeRole: "caption"
            inkRole: "fg2"
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }
    }
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// The apps the desktop offers for one file, then a way to find any other
// installed app. The list always comes from the backend, never from guesses.
import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"

FileSubmenu {
    id: openWith
    objectName: "openWithMenu"
    opensLeft: I18n.rtl ? host.x >= width
        : host.x + host.width + width > host.parent.width

    property var handlers: []
    property string failure: ""
    property bool loading: false
    property int request: 0

    readonly property string path: host ? host.filePath : ""

    signal chosen(string desktopId)
    signal otherApps(string path)

    function load() {
        const wanted = path;
        if (wanted === "") return;
        loading = true;
        handlers = [];
        failure = "";
        const seq = ++request;
        Backend.openWith(wanted, result => {
            if (seq !== request) return;
            loading = false;
            handlers = result.handlers;
            focusAfterLookup(seq);
        }, (message, code) => {
            if (seq !== request) return;
            loading = false;
            failure = message || I18n.tr("Could not find apps for this file");
            focusAfterLookup(seq);
        });
    }

    function reset() {
        request++;
        loading = false;
        handlers = [];
        failure = "";
    }

    function focusAfterLookup(seq) {
        Qt.callLater(() => {
            if (seq === request && visible && activeFocus) focusFirstChoice();
        });
    }

    function focusFirstChoice() {
        for (let i = 0; i < items.length; ++i) {
            if (!items[i].divider && !items[i].disabled) {
                focusRow(i);
                return;
            }
        }
    }

    onPanelShown: load()
    onPanelHidden: reset()

    height: Math.min(implicitHeight, paneHeight)
    items: {
        if (loading) return [{ label: I18n.tr("Looking for apps..."), disabled: true }];
        if (failure) return [
            { label: failure, disabled: true },
            { divider: true },
            { label: I18n.tr("Other Apps..."), action: "__other" }
        ];
        const list = [];
        for (let i = 0; i < handlers.length; ++i) {
            const app = handlers[i];
            list.push({
                label: app.name,
                extension: app.isDefault ? I18n.tr("Default") : "",
                action: app.id
            });
        }
        if (list.length) list.push({ divider: true });
        list.push({ label: I18n.tr("Other Apps..."), action: "__other" });
        return list;
    }
    onAction: (action, pathText) => {
        const target = host.filePath;
        host.visible = false;
        if (action === "__other") otherApps(target);
        else chosen(action);
    }
}

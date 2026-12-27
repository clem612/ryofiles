// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import "../lib/icons.js" as IconsLib

// Icons: the shell's icon resolver. The shell used to load every app and theme
// icon as an image://icon/<name> URL, which routed through Qt's icon engine
// (libqsvgicon under QIcon) and re-rasterised on a fractional-scale change --
// a path that raced the dock's icon warm-up and segfaulted the surface when a
// monitor's DPR arrived after the surfaces first mapped. This singleton loads a
// flat name -> absolute-path index once from `ryoku-shell icons` (icons.go, which
// walks the theme inheritance chain), and path() hands QML a plain file:// URL so
// the ordinary image plugin decodes the SVG/PNG, size-stable across DPR changes.
Singleton {
    id: root

    // The loaded index: { "<name>": "/abs/path", ... }. Empty until the first
    // `ryoku-shell icons` run lands.
    property var index: ({})
    // Bumped on every (re)load. A binding that calls path()/has() reads rev inside
    // the function, so it re-evaluates the moment a fresh index arrives.
    property int rev: 0

    // Resolve the binary the way the shell does elsewhere: a checkout runs it out
    // of RYOKU_SHELL_DIR/ipc, a deployed box finds it on PATH.
    readonly property string _shellDir: Quickshell.env("RYOKU_SHELL_DIR")
    readonly property string _bin: (root._shellDir && root._shellDir.length > 0)
        ? root._shellDir + "/ipc/ryoku-shell"
        : "ryoku-shell"

    // Bundled neutral glyphs live beside the QML tree so a minimal theme with
    // no matching icons still draws files, folders and shortcut badges.
    readonly property string _builtinBase: String(Qt.resolvedUrl("../icons/"))

    // path(name, fallback): Quickshell.iconPath's semantics, resolved against the
    // index instead of Qt's icon engine.
    //   - name an absolute path or file:// URL -> returned as a file:// URL
    //   - image://icon/x (a tray/plugin-supplied value) -> resolve x
    //   - found in the index -> "file://" + path
    //   - not found and fallback === true -> ""
    //   - fallback a string -> resolve that name the same way
    //   - neither resolves -> a bundled neutral file, folder or link glyph
    function path(name, fallback) {
        void root.rev; // re-resolve when the index (re)loads
        return IconsLib.resolve(root.index, name, fallback, function (glyph) {
            return root._builtinBase + glyph + ".svg";
        });
    }

    // has(name): true when the name resolves to a real file (an absolute path, a
    // file:// URL, or an indexed name). Mirrors Quickshell.hasThemeIcon.
    function has(name) {
        void root.rev;
        return IconsLib.themePath(root.index, name) !== "";
    }

    // Rebuild the index. Coalesced: a run in flight is left to finish.
    function reload() {
        if (!loader.running)
            loader.running = true;
    }

    Process {
        id: loader
        command: [root._bin, "icons"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    var obj = JSON.parse(this.text);
                    root.index = (obj && obj.icons) ? obj.icons : ({});
                } catch (e) {
                    // Keep the last good index on a parse/exec error.
                }
                root.rev++;
            }
        }
    }

    Component.onCompleted: root.reload()

    // A desktop-DB change (an app installed, updated, or removed) can add or fix
    // an icon; re-index, debounced so a burst of changes costs one rebuild.
    Timer {
        id: appsDebounce
        interval: 2000
        onTriggered: root.reload()
    }
    Connections {
        target: DesktopEntries
        function onApplicationsChanged() { appsDebounce.restart(); }
    }

    // The active icon theme is read from the GTK settings; re-index when it
    // changes so an icon-theme switch retunes the whole shell live.
    FileView {
        path: (Quickshell.env("XDG_CONFIG_HOME") || (Quickshell.env("HOME") + "/.config")) + "/gtk-3.0/settings.ini"
        watchChanges: true
        printErrors: false
        onFileChanged: root.reload()
    }
}

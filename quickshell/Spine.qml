// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Folders standing behind the open sheet. The slot the reader chose takes
// the previous sheet, so another click in the same place goes straight back.
pragma ComponentBehavior: Bound
import QtQuick
import Lithic
import Ryoku.Ui.Singletons
import "Singletons"
import "lib/tabs.js" as Tabs

FocusScope {
    id: root
    objectName: "tabBar"

    required property FileDrag transfer
    required property Item surface
    required property bool overview
    property var tabs: []
    property int activeTabId: 0
    property var preferred: []
    readonly property var others: Tabs.row(tabs, activeTabId, preferred)
    readonly property var ids: others.map(tab => tab.id)
    readonly property var labels: Tabs.labels(tabs)
    readonly property int gap: FrameMetrics.gap
    readonly property real lead: Math.max(gap, Math.ceil(sheetCorner))
    property real endRoom: 0
    property real sheetCorner: 0
    clip: height < FrameMetrics.tabRow
    readonly property var plan: Tabs.layout(width - 2 * lead - endRoom, others.length, FrameMetrics.tabMinimum,
        FrameMetrics.tabMaximum, FrameMetrics.tabOverlap, arrows.width)
    property int first: 0
    readonly property int wanted: others.length
    readonly property bool dragging: draggedId !== 0
    signal focusActive()
    signal tabSelected(int id)
    signal tabClosed(int id)
    signal tabMoved(int id, int toIndex)

    // Slots stay under the pointer when a listing changes or two folders
    // trade places. A drag can keep its grab even past both scroll arrows.
    ListModel { id: parts }
    // The last flap disappears under the rising sheet. Retain only its
    // lettering and width. The live tab and drop destination go at once.
    property var _fold: null
    readonly property int drawn: root.wanted || (root._fold ? 1 : 0)
    onVisibleChanged: if (!visible) root._fold = null
    onWantedChanged: if (wanted) root._fold = null
    onDrawnChanged: _count()
    Component.onCompleted: _count()
    function _count() {
        while (parts.count < root.drawn) parts.append({ n: parts.count });
        if (parts.count > root.drawn) parts.remove(root.drawn, parts.count - root.drawn);
    }
    function withdraw() {
        if (root.wanted !== 1) return root.arrange();
        const last = leaves.itemAt(0);
        if (last && root.visible && !Clock.still)
            root._fold = { label: root.labels[root.ids[0]], width: last.width };
        Clock.finish(root._move);
    }
    // Save only the positions on screen. A new arrangement can interrupt
    // the last one, including before the neighbours have finished sliding.
    readonly property string _move: Clock.name()
    property var _seats: null
    property real _progress: 1
    function _offset(leaf) {
        return I18n.rtl ? root.width - leaf.width - leaf.x : leaf.x;
    }
    function arrange(chosen = 0) {
        if (!root.visible || Clock.still || root.dragging) return;
        const seats = new Map();
        for (let i = root.first; i < root.first + root.plan.visible; i++) {
            const leaf = leaves.itemAt(i);
            if (!leaf) continue;
            const id = root.ids[i], back = id === chosen;
            seats.set(back ? root.activeTabId : id, { x: root._offset(leaf), w: leaf.width, back: back });
        }
        root._seats = seats;
        Clock.run(root._move, Clock.big, v => root._progress = Math.max(0, Math.min(1, v)),
            () => root._seats = null);
    }
    Component.onDestruction: Clock.stop(_move)
    onFirstChanged: Clock.finish(_move)
    function reset() {
        Clock.finish(_move);
        root._fold = null;
        root.cancel();
        root.preferred = [];
        root.first = 0;
    }
    function reveal(index) {
        root.first = Tabs.reveal(root.first, index, root.plan);
    }
    function focusSlot(index) {
        if (root.wanted < 1) return;
        const to = Math.max(0, Math.min(root.wanted - 1, index));
        root.reveal(to);
        const slot = leaves.itemAt(to);
        if (slot) slot.forceActiveFocus(Qt.TabFocusReason);
    }
    function scroll(direction) {
        const at = root.first + direction;
        root.first = Math.min(root.plan.limit, Math.max(0, at));
    }
    onPlanChanged: root.reveal(-1)
    onWidthChanged: { Clock.finish(_move); root.cancel(); }
    onIdsChanged: if (dragging && root.ids.join(",") !== root.original) root.cancel()

    property int draggedId: 0
    property string original: ""
    property int origin: 0
    property real start: 0
    property real delta: 0
    readonly property real position: start + delta
    readonly property int dropIndex: Math.max(0, Math.min(wanted - 1,
        first + Math.round(position / Math.max(1, plan.step))))
    function begin(index) {
        root.original = root.ids.join(",");
        root.origin = index;
        root.start = root._offset(leaves.itemAt(index)) - root.lead;
        Clock.finish(root._move);
        root.delta = 0;
        root.draggedId = root.ids[index];
    }
    function cancel() {
        root.draggedId = 0;
        root.delta = 0;
    }
    function finish(id) {
        if (!id || id !== root.draggedId) return;
        const to = root.dropIndex;
        root.cancel();
        if (to !== root.origin) root.tabMoved(id, to);
    }
    Timer {
        // Dwell at an edge to carry a folder past the last visible one.
        readonly property int direction: root.position < -8 && root.first > 0 ? -1
            : root.position > (root.plan.visible - 1) * root.plan.step + 8 && root.first < root.plan.limit ? 1 : 0
        running: root.dragging && direction !== 0
        interval: 320
        repeat: true
        onTriggered: root.scroll(direction)
    }

    Repeater {
        id: leaves
        model: parts
        FolderTab {
            id: leaf
            required property int index
            transfer: root.transfer
            stage: root.surface
            overview: root.overview
            entry: root.others[index] || null
            label: root.labels[tab] || root._fold?.label || null
            dragging: root.dragging
            held: dragging && root.draggedId === tab
            readonly property int shift: !dragging || held ? 0
                : index > root.origin && index <= root.dropIndex ? -1
                : index < root.origin && index >= root.dropIndex ? 1 : 0
            readonly property int slot: index - root.first
            depth: Math.min(3, Math.max(0, slot + shift))
            readonly property var before: root._seats && root._seats.get(tab)
            readonly property real home: root.lead + slot * root.plan.step
            readonly property real span: root._fold ? root._fold.width : root.plan.step + FrameMetrics.tabOverlap
            readonly property real offset: held
                ? root.lead + Math.max(0, Math.min(root.position, (root.plan.visible - 1) * root.plan.step))
                : before ? home + (before.x - home) * (1 - root._progress)
                : home + (dragging ? nudge.value : 0)
            arrival: root._seats && (!before || before.back) ? root._progress : 1
            visible: !!root._fold || held || (slot + shift >= 0 && slot + shift < root.plan.visible)
            x: I18n.rtl ? root.width - width - offset : offset
            width: before ? span + (before.w - span) * (1 - root._progress) : span
            height: FrameMetrics.tabRow
            z: held ? 2 : 1 / (index + 1)
            Spring { id: nudge; kind: "move"; target: leaf.shift * root.plan.step; epsilon: 0.3; duration: 160 }
            onChosen: root.tabSelected(tab)
            onClosed: root.tabClosed(tab)
            Keys.onPressed: event => {
                const shift = event.modifiers === Qt.ShiftModifier;
                if (root.dragging || (!shift && event.modifiers !== Qt.NoModifier)) return;
                let to = leaf.index;
                if (event.key === Qt.Key_Right) to += I18n.rtl ? -1 : 1;
                else if (event.key === Qt.Key_Left) to += I18n.rtl ? 1 : -1;
                else if (event.key === Qt.Key_Home) to = shift ? 0 : -1;
                else if (!shift && (event.key === Qt.Key_Down || event.key === Qt.Key_Up)) to = -1;
                else if (event.key === Qt.Key_End) to = root.wanted - 1;
                else if (!shift && event.key === Qt.Key_Delete) {
                    event.accepted = true;
                    if (!event.isAutoRepeat) {
                        root.tabClosed(leaf.tab);
                        root.focusSlot(to);
                    }
                    return;
                } else if (!shift && (event.key === Qt.Key_Return || event.key === Qt.Key_Enter)) {
                    event.accepted = true;
                    if (!event.isAutoRepeat) root.tabSelected(leaf.tab);
                    return;
                } else return;
                event.accepted = true;
                if (!shift && (to < 0 || to >= root.wanted)) return root.focusActive();
                if (shift && to !== leaf.index && to >= 0 && to < root.wanted) {
                    root.arrange();
                    root.tabMoved(leaf.tab, to);
                }
                root.focusSlot(to);
            }

            DragHandler {
                // A separate grab on the background cancels the button press
                // before this slot is reused by another folder.
                parent: leaf.background
                target: null
                enabled: root.wanted > 1
                yAxis.enabled: false
                cursorShape: Qt.ClosedHandCursor
                onActiveChanged: {
                    if (active) {
                        if (leaf.aim === leaf.mine) root.begin(leaf.index);
                    } else if (leaf.held) {
                        // A cancelled grab also goes inactive. Let cancellation
                        // clear the id before committing the new order.
                        Qt.callLater(root.finish, leaf.tab);
                    }
                }
                onCanceled: if (leaf.held) root.cancel()
                onCentroidChanged: if (active && leaf.held)
                    root.delta = (centroid.scenePosition.x - centroid.scenePressPosition.x) * (I18n.rtl ? -1 : 1)
            }
        }
    }

    Row {
        id: arrows
        z: 3
        anchors.right: parent.right
        anchors.rightMargin: root.lead + root.endRoom
        anchors.verticalCenter: parent.verticalCenter
        visible: root.plan.limit > 0
        component Arrow: Plaque {
            required property int step
            part: "iconButton"
            kind: "quiet"
            width: root.endRoom ? 28 : 32
            height: 32
            focusPolicy: Qt.TabFocus
            glyph: (step > 0) !== I18n.rtl ? "chevron_right" : "chevron_left"
            enabled: !root.dragging && (step < 0 ? root.first > 0 : root.first < root.plan.limit)
            onClicked: root.scroll(step)
        }
        Arrow { objectName: "tabsPrevious"; step: -1; accessibleName: I18n.tr("Previous tabs") }
        Arrow { objectName: "tabsNext"; step: 1; accessibleName: I18n.tr("Next tabs") }
    }

    MouseArea {
        z: 4
        anchors.fill: parent
        acceptedButtons: Qt.NoButton
        enabled: root.plan.limit > 0 && !root.dragging
        property real pending: 0
        onWheel: event => {
            const turn = Tabs.wheel(event.pixelDelta.x, event.pixelDelta.y,
                event.angleDelta.x, event.angleDelta.y, event.phase);
            const step = turn.delta * (I18n.rtl && turn.horizontal ? -1 : 1);
            if (step && pending && Math.sign(step) !== Math.sign(pending)) pending = 0;
            pending += step;
            if (Math.abs(pending) >= 1) {
                root.scroll(-Math.trunc(pending));
                pending -= Math.trunc(pending);
            }
            event.accepted = true;
        }
    }
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Session-only undo/redo history for file operations. Holds paths in memory
// only; the backend remains responsible for validating every path when an
// undo or redo command runs.
var MAX_ENTRIES = 50;

var KINDS = ["rename", "move", "trash", "restore", "copy", "link", "create", "permissions", "extract", "compress", "commit", "branch", "shrink", "recipe", "job"];

// what these made says how in its fields
var MADE = ["extract", "compress", "commit", "branch", "shrink"];
var MADE_FILES = ["extract", "compress", "shrink"];

// A recipe is the parts of its steps, each one the entry that step would have made
// by itself. Git is no part of one, nor is a recipe.
function inRecipe(kind) { return kind !== "recipe" && kind !== "commit" && kind !== "branch" && kind !== "job"; }

function recordsCommand(command) {
    return command === "rename" || command === "move" || command === "trash"
        || command === "restoreTrashItem" || command === "copy" || command === "link"
        || command === "setPermissions" || command === "renameAll"
        || command === "extract" || command === "compress" || command === "shrink"
        || validCreateCommand(command);
}

function make() {
    return { undo: [], redo: [] };
}

function isPath(value) {
    return typeof value === "string" && value !== "";
}

function isMode(value) {
    return typeof value === "number" && Number.isInteger(value)
        && value >= 0 && value <= 0o777;
}

function validCreateCommand(command) {
    return command === "createFile" || command === "createFolder"
        || command === "createDocument";
}

function validId(value) {
    return typeof value === "string" && value.length <= 160
        && /^[a-f0-9]+(?::[a-f0-9]+)*$/.test(value);
}

function validItem(kind, item, direction) {
    if (!item) return false;
    if (kind === "commit" || kind === "branch")
        return isPath(item.from) && isPath(item.to) && !!item.fields && typeof item.fields === "object";
    var fresh = MADE_FILES.indexOf(kind) >= 0;
    if (direction === "redo" && (kind === "copy" || kind === "link")) {
        if (!validId(item.historySourceId)) return false;
    } else if (!(direction === "redo" && (kind === "create" || fresh)) && !validId(item.historyId)) {
        return false;
    }
    if (kind === "create")
        return isPath(item.path) && validCreateCommand(item.command);
    if (kind === "permissions")
        return isPath(item.path) && isMode(item.from) && isMode(item.to)
            && item.from !== item.to;
    if (fresh && (!item.fields || typeof item.fields !== "object")) return false;
    return isPath(item.from) && isPath(item.to) && item.from !== item.to;
}

function normalizeItem(kind, item) {
    if (kind === "commit" || kind === "branch")
        return { from: item.from, to: item.to, fields: Object.assign({}, item.fields) };
    var historyId = validId(item.historyId) ? item.historyId : "";
    if (kind === "create")
        return { path: item.path, command: item.command, historyId: historyId };
    if (kind === "permissions")
        return { path: item.path, from: item.from, to: item.to, historyId: historyId };
    if (MADE_FILES.indexOf(kind) >= 0)
        return { from: item.from, to: item.to, historyId: historyId, fields: Object.assign({}, item.fields) };
    var clean = { from: item.from, to: item.to, historyId: historyId };
    if (kind === "copy" || kind === "link")
        clean.historySourceId = validId(item.historySourceId) ? item.historySourceId : "";
    return clean;
}

function normalizeEntry(entry, direction) {
    if (!entry || KINDS.indexOf(entry.kind) < 0) return null;
    // a file job keeps its own record: its number, and what it did for the words
    if (entry.kind === "job")
        return isPath(entry.id) && isPath(entry.what) ? { kind: "job", id: entry.id, what: entry.what } : null;
    if (!entry.items || typeof entry.items.length !== "number") return null;
    if (entry.kind === "recipe") {
        var made = [];
        for (var p = 0; p < entry.items.length; p++) {
            var part = entry.items[p] && inRecipe(entry.items[p].kind) ? normalizeEntry(entry.items[p], direction || "undo") : null;
            if (part) made.push(part);
        }
        return made.length ? { kind: "recipe", name: typeof entry.name === "string" ? entry.name : "", items: made } : null;
    }
    var clean = [];
    for (var i = 0; i < entry.items.length; i++) {
        if (validItem(entry.kind, entry.items[i], direction))
            clean.push(normalizeItem(entry.kind, entry.items[i]));
    }
    if (!clean.length) return null;
    if (entry.kind === "create" && clean.length !== 1) return null;
    return { kind: entry.kind, items: clean };
}

function push(state, entry) {
    var base = state || make();
    var normalized = normalizeEntry(entry, "undo");
    if (!normalized) return { undo: base.undo, redo: [] };
    // one job stands there once and keeps its place, however often it is told of
    if (normalized.kind === "job" && base.undo.some(function (other) { return other.id === normalized.id; })) return base;
    var nextUndo = base.undo.slice();
    nextUndo.push(normalized);
    if (nextUndo.length > MAX_ENTRIES)
        nextUndo = nextUndo.slice(nextUndo.length - MAX_ENTRIES);
    return { undo: nextUndo, redo: [] };
}

function canUndo(state) {
    return !!(state && state.undo && state.undo.length > 0);
}

function canRedo(state) {
    return !!(state && state.redo && state.redo.length > 0);
}

function peekUndo(state) {
    return canUndo(state) ? state.undo[state.undo.length - 1] : null;
}

function peekRedo(state) {
    return canRedo(state) ? state.redo[state.redo.length - 1] : null;
}

function basename(path) {
    return String(path).split("/").pop();
}

function dirname(path) {
    var text = String(path);
    var cut = text.lastIndexOf("/");
    if (cut <= 0) return "/";
    return text.slice(0, cut);
}

// The request that puts source where dest was. A name taken there gave it another
// one on the way, and it gets its own back.
function placing(kind, source, dest, more) {
    var fields = Object.assign({ path: source, target: dirname(dest) }, more);
    if (basename(source) !== basename(dest)) {
        fields.historyCmd = kind + "Named";
        fields.historyName = basename(dest);
    }
    return fields;
}

// Build the backend command and per-item fields for undoing or redoing entry.
// Only the guarded history command goes onto the wire. An older backend will
// reject it rather than silently ignoring the identity check.
function stepsFor(entry, direction) {
    var normalized = normalizeEntry(entry, direction);
    if (!normalized) return null;
    var isUndo = direction === "undo";
    if (!isUndo && direction !== "redo") return null;

    var kind = normalized.kind;
    // git does and undoes these, not a file operation
    if (kind === "commit" || kind === "branch" || kind === "job") return null;
    // the last thing done is the first to be taken back
    if (kind === "recipe") {
        var order = isUndo ? normalized.items.slice().reverse() : normalized.items;
        return { kind: kind, command: "recipe", name: normalized.name, parts: order.map(function (part) {
            return { part: part, plan: stepsFor(part, direction) };
        }) };
    }
    var steps = [];
    var command = kind;

    if (kind === "create") {
        var created = normalized.items[0];
        command = isUndo ? "trash" : created.command;
        steps.push({
            source: created.path,
            dest: created.path,
            fields: isUndo
                ? { path: created.path, historyCmd: "trash", historyId: created.historyId }
                : { path: dirname(created.path), name: basename(created.path), historyCmd: created.command },
            record: created,
            prune: isUndo ? created.path : null
        });
        return { kind: kind, command: command, steps: steps };
    }

    if (kind === "copy" || kind === "link") {
        command = isUndo ? "trash" : kind;
        for (var c = 0; c < normalized.items.length; c++) {
            var copyItem = normalized.items[c];
            steps.push({
                from: copyItem.from,
                to: copyItem.to,
                source: isUndo ? copyItem.to : copyItem.from,
                dest: isUndo ? copyItem.from : copyItem.to,
                fields: isUndo
                    ? { path: copyItem.to, historyCmd: "trash", historyId: copyItem.historyId }
                    : kind === "copy"
                        ? placing("copy", copyItem.from, copyItem.to, { historyCmd: kind, historyId: copyItem.historySourceId })
                        : { path: copyItem.from, target: dirname(copyItem.to), historyCmd: kind, historyId: copyItem.historySourceId },
                record: copyItem,
                prune: isUndo ? copyItem.to : null
            });
        }
        return { kind: kind, command: command, steps: steps };
    }

    if (MADE_FILES.indexOf(kind) >= 0) {
        command = isUndo ? "trash" : kind;
        for (var m = 0; m < normalized.items.length; m++) {
            var made = normalized.items[m];
            steps.push({
                from: made.from,
                to: made.to,
                source: isUndo ? made.to : made.from,
                dest: isUndo ? made.from : made.to,
                fields: isUndo
                    ? { path: made.to, historyCmd: "trash", historyId: made.historyId }
                    : Object.assign({}, made.fields, { historyCmd: kind }),
                record: made,
                prune: isUndo ? made.to : null
            });
        }
        return { kind: kind, command: command, steps: steps };
    }

    if (kind === "permissions") {
        command = "setPermissions";
        for (var p = 0; p < normalized.items.length; p++) {
            var permItem = normalized.items[p];
            steps.push({
                source: permItem.path,
                dest: permItem.path,
                fields: {
                    path: permItem.path,
                    perm: isUndo ? permItem.from : permItem.to,
                    historyCmd: "setPermissions",
                    historyId: permItem.historyId
                },
                record: permItem,
                prune: null
            });
        }
        return { kind: kind, command: command, steps: steps };
    }

    // many new names are one request: all of them or none
    if (kind === "rename" && normalized.items.length > 1) {
        var renamed = normalized.items.map(function (item) {
            return isUndo ? { from: item.to, to: item.from } : item;
        });
        steps.push({
            source: renamed[0].from,
            dest: renamed[0].to,
            fields: {
                paths: renamed.map(function (item) { return item.from; }),
                names: renamed.map(function (item) { return basename(item.to); }),
                historyCmd: "renameAll",
                historyIds: normalized.items.map(function (item) { return item.historyId; })
            },
            renamed: renamed,
            items: normalized.items
        });
        return { kind: kind, command: "renameAll", steps: steps };
    }

    for (var i = 0; i < normalized.items.length; i++) {
        var item = normalized.items[i];
        var source = isUndo ? item.to : item.from;
        var dest = isUndo ? item.from : item.to;
        var fields = { path: source, historyCmd: command, historyId: item.historyId };
        if (kind === "rename") {
            command = "rename";
            fields.historyCmd = command;
            fields.name = basename(dest);
        } else if (kind === "move") {
            command = "move";
            fields = placing("move", source, dest, { noCrossDevice: true, historyCmd: command, historyId: item.historyId });
        } else {
            // Trash entries store from = original path and to = trash path;
            // restore entries store the reverse. Restoring always acts on
            // the trash path, trashing always acts on the original path.
            var trashPath = kind === "trash" ? item.to : item.from;
            var originalPath = kind === "trash" ? item.from : item.to;
            var restoring = (kind === "trash") === isUndo;
            command = restoring ? "restoreTrashItem" : "trash";
            fields = { path: restoring ? trashPath : originalPath, historyCmd: command, historyId: item.historyId };
            if (restoring) fields.historyDestination = originalPath;
        }
        steps.push({
            from: item.from,
            to: item.to,
            source: source,
            dest: dest,
            fields: fields,
            record: item,
            prune: source
        });
    }
    return { kind: kind, command: command, steps: steps };
}

function nextItem(plan, step, direction, result, reply) {
    var answer = reply || {};
    var item = Object.assign({}, step.record, { historyId: answer.historyId || "" });
    var undo = direction === "undo";
    var kind = plan.kind;
    if (kind === "trash" || kind === "restore") {
        if (!isPath(result)) return null;
        if (plan.command === "trash") {
            if (kind === "trash") item.to = result;
            else item.from = result;
        } else if (result !== step.dest) {
            return null;
        }
    }
    if (!undo && (kind === "copy" || kind === "link")) {
        if (!isPath(result)) return null;
        item.to = result;
        item.historySourceId = answer.historySourceId || "";
    }
    if (!undo && MADE_FILES.indexOf(kind) >= 0) {
        if (!isPath(result)) return null;
        item.to = result;
    }
    if (kind === "move" && !isPath(result)) return null;
    if (step.fields.historyName && result !== step.dest) return null;
    var nextDirection = undo ? "redo" : "undo";
    return validItem(kind, item, nextDirection) ? normalizeItem(kind, item) : null;
}

function nextItems(plan, step, direction, result, reply) {
    if (plan.command === "renameAll" && step.items) {
        var answer = reply || {};
        var ids = answer.historyIds;
        if (!step.items.length || !Array.isArray(ids) || ids.length !== step.items.length) return [];
        var out = [];
        var nextDirection = direction === "undo" ? "redo" : "undo";
        for (var i = 0; i < step.items.length; i++) {
            var item = Object.assign({}, step.items[i], { historyId: ids[i] });
            if (!validItem("rename", item, nextDirection)) return [];
            out.push(normalizeItem("rename", item));
        }
        return out;
    }
    var one = nextItem(plan, step, direction, result, reply);
    return one ? [one] : [];
}

function applyResult(state, direction, succeededItems) {
    var base = state || make();
    var isUndo = direction === "undo";
    if (!isUndo && direction !== "redo") return base;
    var source = isUndo ? base.undo : base.redo;
    var target = isUndo ? base.redo : base.undo;
    if (!source || !source.length) return base;

    var entry = source[source.length - 1];
    var nextSource = source.slice(0, source.length - 1);
    var nextTarget = target ? target.slice() : [];

    var clean = [];
    if (succeededItems && typeof succeededItems.length === "number") {
        for (var i = 0; i < succeededItems.length; i++) {
            if (validItem(entry.kind, succeededItems[i], isUndo ? "redo" : "undo"))
                clean.push(normalizeItem(entry.kind, succeededItems[i]));
        }
    }
    var single = entry.kind === "create";
    if (clean.length > 0 && (!single || clean.length === 1)) {
        nextTarget.push({ kind: entry.kind, items: clean });
        if (nextTarget.length > MAX_ENTRIES)
            nextTarget = nextTarget.slice(nextTarget.length - MAX_ENTRIES);
    }

    return isUndo
        ? { undo: nextSource, redo: nextTarget }
        : { undo: nextTarget, redo: nextSource };
}

// A recipe that was taken back or done again as far as it got. done and left are
// parts as they stand in the entry, oldest first: what went through, and what is
// still to go. Taking back leaves the earlier parts where they were, doing again
// the later ones.
function applyRecipe(state, direction, done, left) {
    var base = state || make();
    var isUndo = direction === "undo";
    if (!isUndo && direction !== "redo") return base;
    var source = isUndo ? base.undo : base.redo;
    var target = isUndo ? base.redo : base.undo;
    if (!source || !source.length) return base;

    var entry = source[source.length - 1];
    var nextSource = source.slice(0, source.length - 1);
    var nextTarget = target ? target.slice() : [];
    var rest = normalizeEntry({ kind: "recipe", name: entry.name, items: left }, direction);
    var went = normalizeEntry({ kind: "recipe", name: entry.name, items: done }, isUndo ? "redo" : "undo");
    if (rest) nextSource.push(rest);
    if (went) nextTarget.push(went);
    if (nextTarget.length > MAX_ENTRIES) nextTarget = nextTarget.slice(nextTarget.length - MAX_ENTRIES);
    return isUndo
        ? { undo: nextSource, redo: nextTarget }
        : { undo: nextTarget, redo: nextSource };
}

// A job of one side was taken back or done again: entry goes to the
// other side, a new one for a job that was made anew, none for one that is lost.
// By its id: the bubble may have put another one on top meanwhile.
function moveJob(state, direction, id, entry) {
    var base = state || make();
    var isUndo = direction === "undo";
    var from = isUndo ? base.undo : base.redo;
    var target = (isUndo ? base.redo : base.undo).slice();
    var source = from.filter(function (one) { return one.kind !== "job" || one.id !== id; });
    if (source.length === from.length) return base;
    var next = normalizeEntry(entry);
    if (next) target.push(next);
    return isUndo ? { undo: source, redo: target } : { undo: target, redo: source };
}

// Somebody else put a job back: it is one to do again, wherever it stood.
function putBack(state, id) {
    var base = state || make();
    var gone = base.undo.filter(function (entry) { return entry.id === id; });
    if (!gone.length) return base;
    return { undo: base.undo.filter(function (entry) { return entry.id !== id; }), redo: base.redo.concat(gone) };
}

function matchesDeletedTrashPath(direction, kind, item, paths) {
    for (var i = 0; i < paths.length; i++) {
        if (direction === "undo" && kind === "trash" && item.to === paths[i])
            return true;
        if (direction === "redo" && kind === "restore" && item.from === paths[i])
            return true;
    }
    return false;
}

// Permanent deletion from Trash removes history whose current or future
// command needs the deleted item. Other entries and surviving group members
// stay in order, including surviving parts inside a recipe.
function pruneDeleted(state, deletedPaths) {
    if (!state) return make();
    var paths = [];
    if (deletedPaths && typeof deletedPaths.length === "number") {
        for (var p = 0; p < deletedPaths.length; p++) {
            if (isPath(deletedPaths[p]) && paths.indexOf(deletedPaths[p]) < 0)
                paths.push(deletedPaths[p]);
        }
    }
    if (!paths.length) return state;

    var undo = state.undo || [];
    var redo = state.redo || [];
    var ids = [];
    function collectEntry(direction, entry, kind) {
        if (!entry || !entry.items) return;
        if (entry.kind === "recipe") {
            for (var r = 0; r < entry.items.length; r++)
                collectEntry(direction, entry.items[r], kind);
            return;
        }
        if (entry.kind !== kind) return;
        for (var j = 0; j < entry.items.length; j++) {
            var item = entry.items[j];
            if (!item || !matchesDeletedTrashPath(direction, kind, item, paths)) continue;
            if (validId(item.historyId) && ids.indexOf(item.historyId) < 0)
                ids.push(item.historyId);
        }
    }
    function collect(direction, stack, kind) {
        for (var i = 0; i < stack.length; i++)
            collectEntry(direction, stack[i], kind);
    }
    collect("undo", undo, "trash");
    collect("redo", redo, "restore");

    function keepItem(direction, kind, item) {
        if (!item) return false;
        if (matchesDeletedTrashPath(direction, kind, item, paths)) return false;
        if (kind === "commit" || kind === "branch") return true;
        if (direction === "undo")
            return ids.indexOf(item.historyId) < 0;
        if (kind === "create" || MADE_FILES.indexOf(kind) >= 0) return true;
        if (kind === "copy" || kind === "link")
            return ids.indexOf(item.historySourceId) < 0;
        return ids.indexOf(item.historyId) < 0;
    }

    function pruneEntry(entry, direction) {
        if (!entry || !entry.items || typeof entry.items.length !== "number")
            return entry;
        if (entry.kind === "recipe") {
            var keptParts = [];
            var changed = false;
            for (var r = 0; r < entry.items.length; r++) {
                var part = entry.items[r];
                var nextPart = pruneEntry(part, direction);
                if (nextPart !== part) changed = true;
                if (nextPart) keptParts.push(nextPart);
            }
            if (!keptParts.length) return null;
            return changed
                ? { kind: "recipe", name: typeof entry.name === "string" ? entry.name : "", items: keptParts }
                : entry;
        }
        var kept = [];
        for (var j = 0; j < entry.items.length; j++) {
            if (keepItem(direction, entry.kind, entry.items[j]))
                kept.push(entry.items[j]);
        }
        if (kept.length === entry.items.length) return entry;
        return kept.length ? { kind: entry.kind, items: kept } : null;
    }

    function pruneStack(stack, direction) {
        var next = [];
        for (var i = 0; i < stack.length; i++) {
            var keptEntry = pruneEntry(stack[i], direction);
            if (keptEntry) next.push(keptEntry);
        }
        return next;
    }

    return { undo: pruneStack(undo, "undo"), redo: pruneStack(redo, "redo") };
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        MAX_ENTRIES: MAX_ENTRIES,
        recordsCommand: recordsCommand,
        validId: validId,
        make: make,
        push: push,
        canUndo: canUndo,
        canRedo: canRedo,
        peekUndo: peekUndo,
        peekRedo: peekRedo,
        stepsFor: stepsFor,
        nextItem: nextItem,
        nextItems: nextItems,
        applyResult: applyResult,
        applyRecipe: applyRecipe,
        moveJob: moveJob,
        putBack: putBack,
        pruneDeleted: pruneDeleted
    };
}

// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const History = require("./history.js");

const withId = (fields, id = "a:1") => ({ ...fields, historyId: id });
const reply = (historyId, historySourceId) => ({ historyId, historySourceId });
const record = (kind, ...items) => History.push(History.make(), { kind, items });
const plan = (state, direction) => History.stepsFor(
    direction === "undo" ? History.peekUndo(state) : History.peekRedo(state), direction);

let state = History.make();
assert.equal(History.canUndo(state), false);
assert.equal(History.canRedo(state), false);
assert.equal(History.peekUndo(state), null);
assert.equal(History.peekRedo(state), null);

// Unsupported or empty entries are ignored.
for (const bad of [
    null,
    { kind: "deleteTrashItem", items: [{ from: "/a", to: "/b" }] },
    { kind: "emptyTrash", items: [{ from: "/a", to: "/b" }] },
    { kind: "rename", items: [] },
    { kind: "rename", items: [{ from: "/a", to: "/a" }] },
    { kind: "move", items: [{ from: "", to: "/b" }] },
    { kind: "copy", items: [{ from: "/a", to: "/a" }] },
    { kind: "link", items: [{ from: "/a", to: "" }] },
    { kind: "create", items: [{ path: "/docs/a", command: "delete" }] },
    { kind: "create", items: [{ path: "", command: "createFile" }] },
    { kind: "create", items: [
        { path: "/docs/a", command: "createFile" },
        { path: "/docs/b", command: "createFile" }
    ] },
    { kind: "permissions", items: [{ path: "/a", from: 0o644, to: 0o644 }] },
    { kind: "permissions", items: [{ path: "/a", from: 0o644, to: 0o1000 }] }
]) {
    if (bad && bad.items)
        bad.items = bad.items.map(item => ({ ...item, historyId: "a:1" }));
    state = History.push(state, bad);
    assert.equal(History.canUndo(state), false);
}

// Older, malformed or oversized identities never produce replay requests.
const oldEntry = { kind: "rename", items: [{ from: "/dir/a.txt", to: "/dir/b.txt" }] };
for (const identity of [undefined, "", 12, ":a", "a::b", "A:2", "a:1\n", "a".repeat(161)]) {
    const entry = { kind: oldEntry.kind, items: [{ ...oldEntry.items[0], historyId: identity }] };
    assert.equal(History.canUndo(History.push(History.make(), entry)), false);
    assert.equal(History.stepsFor(entry, "undo"), null);
}

// Rename keeps its identity through Undo and Redo.
state = record("rename", withId(oldEntry.items[0]));
const undoRename = plan(state, "undo");
assert.equal(undoRename.command, "rename");
assert.deepEqual(undoRename.steps[0].fields, {
    path: "/dir/b.txt", name: "a.txt", historyCmd: "rename", historyId: "a:1"
});
assert.equal(History.nextItem(undoRename, undoRename.steps[0], "undo", "/dir/a.txt", reply()), null);
state = History.applyResult(state, "undo", [
    History.nextItem(undoRename, undoRename.steps[0], "undo", "/dir/a.txt", reply("a:2"))
]);
assert.equal(History.canUndo(state), false);
assert.equal(History.canRedo(state), true);
const redoRename = plan(state, "redo");
assert.deepEqual(redoRename.steps[0].fields, {
    path: "/dir/a.txt", name: "b.txt", historyCmd: "rename", historyId: "a:2"
});
assert.equal(History.canRedo(History.push(state, oldEntry)), false);
state = History.applyResult(state, "redo", [
    History.nextItem(redoRename, redoRename.steps[0], "redo", "/dir/b.txt", reply("a:3"))
]);
assert.equal(plan(state, "undo").steps[0].fields.historyId, "a:3");
assert.equal(History.canRedo(state), false);

// Many new names go back in one request, keeping one identity per item.
{
    const items = [
        withId({ from: "/d/a", to: "/d/b" }, "a:1"),
        withId({ from: "/d/b", to: "/d/c" }, "b:1")
    ];
    let many = record("rename", ...items);
    const undo = plan(many, "undo");
    assert.equal(undo.command, "renameAll");
    assert.equal(undo.steps.length, 1);
    assert.deepEqual(undo.steps[0].fields, {
        paths: ["/d/b", "/d/c"], names: ["a", "b"],
        historyCmd: "renameAll", historyIds: ["a:1", "b:1"]
    });
    assert.deepEqual(undo.steps[0].renamed, [
        { from: "/d/b", to: "/d/a" }, { from: "/d/c", to: "/d/b" }
    ]);
    const retired = History.nextItems(undo, undo.steps[0], "undo", ["/d/a", "/d/b"],
        { historyIds: ["a:2", "b:2"] });
    assert.deepEqual(retired, [
        withId({ from: "/d/a", to: "/d/b" }, "a:2"),
        withId({ from: "/d/b", to: "/d/c" }, "b:2")
    ]);
    many = History.applyResult(many, "undo", retired);
    const redo = plan(many, "redo");
    assert.equal(redo.command, "renameAll");
    assert.deepEqual(redo.steps[0].fields, {
        paths: ["/d/a", "/d/b"], names: ["b", "c"],
        historyCmd: "renameAll", historyIds: ["a:2", "b:2"]
    });
    many = History.applyResult(many, "redo", History.nextItems(redo, redo.steps[0], "redo",
        ["/d/b", "/d/c"], { historyIds: ["a:3", "b:3"] }));
    assert.deepEqual(plan(many, "undo").steps[0].fields.historyIds, ["a:3", "b:3"]);
    assert.deepEqual(History.nextItems(undo, undo.steps[0], "undo", ["/d/a", "/d/b"], null), []);
}

// A group keeps each identity and only places successful siblings on Redo.
state = History.push(state, { kind: "move", items: [
    withId({ from: "/a.txt", to: "/sub/a.txt" }, "b:1"),
    withId({ from: "/b.txt", to: "/sub/b.txt" }, "c:1")
] });
const undoMove = plan(state, "undo");
assert.deepEqual(undoMove.steps.map(step => step.fields), [
    { path: "/sub/a.txt", target: "/", noCrossDevice: true, historyCmd: "move", historyId: "b:1" },
    { path: "/sub/b.txt", target: "/", noCrossDevice: true, historyCmd: "move", historyId: "c:1" }
]);
state = History.applyResult(state, "undo", [
    History.nextItem(undoMove, undoMove.steps[0], "undo", "/a.txt", reply("b:2"))
]);
assert.deepEqual(History.peekRedo(state).items, [withId({ from: "/a.txt", to: "/sub/a.txt" }, "b:2")]);
assert.equal(History.peekUndo(state).kind, "rename");
assert.equal(History.canRedo(History.applyResult(state, "redo", [])), false);

// A name that was taken gave the file another one on its way: undo and redo
// keep the chosen names and identities.
{
    const crowded = withId({ from: "/a/x.txt", to: "/b/x (1).txt" });
    let crowdedMove = record("move", crowded);
    const crowdedUndo = plan(crowdedMove, "undo");
    assert.deepEqual(crowdedUndo.steps[0].fields, {
        path: "/b/x (1).txt", target: "/a", historyName: "x.txt",
        noCrossDevice: true, historyCmd: "moveNamed", historyId: "a:1"
    });
    crowdedMove = History.applyResult(crowdedMove, "undo", [
        History.nextItem(crowdedUndo, crowdedUndo.steps[0], "undo", "/a/x.txt", reply("a:2"))
    ]);
    assert.deepEqual(plan(crowdedMove, "redo").steps[0].fields, {
        path: "/a/x.txt", target: "/b", historyName: "x (1).txt",
        noCrossDevice: true, historyCmd: "moveNamed", historyId: "a:2"
    });
    let crowdedCopy = record("copy", withId({ from: "/a/x.txt", to: "/b/x (1).txt", historySourceId: "f:1" }));
    const copyUndo = plan(crowdedCopy, "undo");
    crowdedCopy = History.applyResult(crowdedCopy, "undo", [
        History.nextItem(copyUndo, copyUndo.steps[0], "undo", "", reply("a:2"))
    ]);
    assert.deepEqual(plan(crowdedCopy, "redo").steps[0].fields, {
        path: "/a/x.txt", target: "/b", historyName: "x (1).txt",
        historyCmd: "copyNamed", historyId: "f:1"
    });
    assert.equal(History.nextItem(plan(crowdedCopy, "redo"), plan(crowdedCopy, "redo").steps[0],
        "redo", "/b/x (2).txt", reply("a:3", "f:1")), null);
    assert.equal(History.nextItem(plan(crowdedMove, "redo"), plan(crowdedMove, "redo").steps[0],
        "redo", "/b/x (2).txt", reply("a:3")), null);
}

// Trash and restore entries swap endpoints and only accept the exact path
// they expect back from the backend.
const original = "/docs/a.txt";
const trashPath = "/home/user/.local/share/Trash/files/a.txt";
const newTrashPath = trashPath + ".2";
for (const kind of ["trash", "restore"]) {
    let trashState = record(kind, withId(kind === "trash"
        ? { from: original, to: trashPath } : { from: trashPath, to: original }));
    const restoringDirection = kind === "trash" ? "undo" : "redo";
    for (const direction of ["undo", "redo"]) {
        const current = plan(trashState, direction);
        const step = current.steps[0];
        const restoring = direction === restoringDirection;
        const source = restoring ? (kind === "trash" ? trashPath : newTrashPath) : original;
        const expected = {
            path: source,
            historyCmd: restoring ? "restoreTrashItem" : "trash",
            historyId: direction === "undo" ? "a:1" : "a:2"
        };
        if (restoring) expected.historyDestination = original;
        assert.deepEqual(step.fields, expected);
        const mapped = restoring ? original : newTrashPath;
        assert.equal(History.nextItem(current, step, direction, "", reply("a:2")), null);
        assert.equal(History.nextItem(current, step, direction, mapped, reply()), null);
        if (restoring)
            assert.equal(History.nextItem(current, step, direction, original + ".2", reply("a:2")), null);
        trashState = History.applyResult(trashState, direction, [
            History.nextItem(current, step, direction, mapped, reply("a:2"))
        ]);
    }
}

for (const command of ["createFile", "createFolder", "createDocument"]) {
    let createState = record("create", withId({ path: original, command }));
    const undo = plan(createState, "undo");
    assert.equal(undo.command, "trash");
    assert.deepEqual(undo.steps[0].fields, { path: original, historyCmd: "trash", historyId: "a:1" });
    assert.equal(undo.steps[0].prune, original);
    createState = History.applyResult(createState, "undo", [
        History.nextItem(undo, undo.steps[0], "undo", "", reply())
    ]);
    const redo = plan(createState, "redo");
    assert.equal(redo.command, command);
    assert.deepEqual(redo.steps[0].fields, { path: "/docs", name: "a.txt", historyCmd: command });
    assert.equal(redo.steps[0].prune, null);
    createState = History.applyResult(createState, "redo", [
        History.nextItem(redo, redo.steps[0], "redo", original, reply("a:3"))
    ]);
    assert.equal(plan(createState, "undo").steps[0].fields.historyId, "a:3");
}

for (const kind of ["copy", "link"]) {
    const to = "/docs/sub/a.txt";
    let copyState = record(kind, withId({ from: original, to, historySourceId: "c:1" }));
    const undo = plan(copyState, "undo");
    assert.equal(undo.command, "trash");
    assert.deepEqual(undo.steps[0].fields, { path: to, historyCmd: "trash", historyId: "a:1" });
    assert.equal(undo.steps[0].prune, to);
    copyState = History.applyResult(copyState, "undo", [
        History.nextItem(undo, undo.steps[0], "undo", "", reply())
    ]);
    const redo = plan(copyState, "redo");
    assert.equal(redo.command, kind);
    assert.deepEqual(redo.steps[0].fields, kind === "copy"
        ? { path: original, target: "/docs/sub", historyCmd: kind, historyId: "c:1" }
        : { path: original, target: "/docs/sub", historyCmd: kind, historyId: "c:1" });
    assert.equal(redo.steps[0].prune, null);
    copyState = History.applyResult(copyState, "redo", [
        History.nextItem(redo, redo.steps[0], "redo", to, reply("a:3", "c:2"))
    ]);
    assert.equal(plan(copyState, "undo").steps[0].fields.historyId, "a:3");
    const noSource = plan(record(kind, withId({ from: original, to })), "undo");
    assert.equal(History.nextItem(noSource, noSource.steps[0], "undo", trashPath, reply("a:2")), null);
}

// Archives and shrunk pictures are made files: replaying them is a new creation,
// while taking them back trashes the recorded result by identity.
for (const kind of ["extract", "compress", "shrink"]) {
    const fields = kind === "extract"
        ? { path: "/p/a.zip", target: "/p" }
        : kind === "compress"
            ? { paths: ["/p/a.txt"], name: "a.zip", target: "/p" }
            : { path: "/p/a.jpg", longest: 1920, quality: 82 };
    const from = fields.path || fields.paths[0];
    const to = kind === "shrink" ? "/p/a 1920.jpg" : "/p/a-out";
    let madeState = record(kind, withId({ from, to, fields }));
    const undo = plan(madeState, "undo");
    assert.equal(undo.command, "trash");
    assert.deepEqual(undo.steps[0].fields, { path: to, historyCmd: "trash", historyId: "a:1" });
    assert.equal(undo.steps[0].prune, to);
    madeState = History.applyResult(madeState, "undo", [
        History.nextItem(undo, undo.steps[0], "undo", "", reply())
    ]);
    const redo = plan(madeState, "redo");
    assert.equal(redo.command, kind);
    assert.deepEqual(redo.steps[0].fields, { ...fields, historyCmd: kind });
    assert.equal(redo.steps[0].prune, null);
    madeState = History.applyResult(madeState, "redo", [
        History.nextItem(redo, redo.steps[0], "redo", to, reply("a:3"))
    ]);
    assert.equal(plan(madeState, "undo").steps[0].fields.historyId, "a:3");
}
assert.equal(History.canUndo(record("compress", { from: "/a", to: "/a.zip" })), false);

let permState = record("permissions",
    withId({ path: original, from: 0o644, to: 0o744 }),
    withId({ path: "/docs/b.txt", from: 0o644, to: 0o744 }, "b:1")
);
for (const direction of ["undo", "redo"]) {
    const permissions = plan(permState, direction);
    assert.equal(permissions.command, "setPermissions");
    assert.deepEqual(permissions.steps.map(step => step.fields.perm),
        direction === "undo" ? [0o644, 0o644] : [0o744, 0o744]);
    assert.deepEqual(permissions.steps.map(step => step.fields.historyId),
        direction === "undo" ? ["a:1", "b:1"] : ["a:2", "b:2"]);
    assert.deepEqual(permissions.steps.map(step => step.prune), [null, null]);
    permState = History.applyResult(permState, direction, permissions.steps.map((step, i) =>
        History.nextItem(permissions, step, direction, null, reply(i ? "b:2" : "a:2"))));
}

// History stack is bounded at MAX_ENTRIES.
let full = History.make();
for (let i = 0; i < History.MAX_ENTRIES + 10; i++) {
    full = History.push(full, { kind: "rename", items: [withId({ from: `/d/${i}`, to: `/d/${i}b` })] });
}
assert.equal(full.undo.length, History.MAX_ENTRIES);
assert.equal(full.undo[0].items[0].from, "/d/10");

// A commit is remembered with its words, and never becomes a file operation.
{
    const entry = { kind: "commit", items: [{ from: "/repo", to: "abc", fields: { text: "words" } }] };
    const committed = History.push(History.make(), entry);
    assert.deepEqual(History.peekUndo(committed), entry);
    assert.equal(History.stepsFor(entry, "undo"), null);
    assert.equal(History.stepsFor(entry, "redo"), null);
    assert.equal(History.canUndo(History.push(History.make(),
        { kind: "commit", items: [{ from: "/repo", to: "abc" }] })), false);
    assert.deepEqual(History.applyResult(committed, "undo", entry.items).redo, [entry]);
}

// A recipe is one entry that holds the entries of its steps. Taking it back runs them
// the other way round, the last first.
{
    const parts = [
        { kind: "create", items: [withId({ path: "/q/2026-12", command: "createFolder" }, "c1:1")] },
        { kind: "shrink", items: [withId({
            from: "/p/a.jpg", to: "/p/a 1920.jpg",
            fields: { path: "/p/a.jpg", longest: 1920, quality: 82 }
        }, "1a:1")] },
        { kind: "move", items: [withId({ from: "/p/a 1920.jpg", to: "/q/2026-12/a 1920.jpg" }, "2b:1")] },
        { kind: "trash", items: [withId({ from: "/p/a.jpg", to: "/trash/a.jpg" }, "3c:1")] }
    ];
    const entry = { kind: "recipe", name: "Web", items: parts };
    let recipeState = History.push(History.make(), entry);
    assert.deepEqual(History.peekUndo(recipeState), entry);
    const undo = History.stepsFor(entry, "undo");
    assert.equal(undo.command, "recipe");
    assert.deepEqual(undo.parts.map(one => [one.part.kind, one.plan.command]), [
        ["trash", "restoreTrashItem"], ["move", "move"], ["shrink", "trash"], ["create", "trash"]
    ]);
    assert.deepEqual(undo.parts[0].plan.steps[0].fields,
        { path: "/trash/a.jpg", historyCmd: "restoreTrashItem", historyId: "3c:1", historyDestination: "/p/a.jpg" });
    assert.deepEqual(undo.parts[1].plan.steps[0].fields, {
        path: "/q/2026-12/a 1920.jpg", target: "/p", noCrossDevice: true,
        historyCmd: "move", historyId: "2b:1"
    });
    assert.deepEqual(undo.parts[2].plan.steps[0].fields,
        { path: "/p/a 1920.jpg", historyCmd: "trash", historyId: "1a:1" });
    const redo = History.stepsFor(entry, "redo");
    assert.deepEqual(redo.parts.map(one => [one.part.kind, one.plan.command]), [
        ["create", "createFolder"], ["shrink", "shrink"], ["move", "move"], ["trash", "trash"]
    ]);
    assert.deepEqual(redo.parts[0].plan.steps[0].fields,
        { path: "/q", name: "2026-12", historyCmd: "createFolder" });
    assert.deepEqual(redo.parts[1].plan.steps[0].fields,
        { path: "/p/a.jpg", longest: 1920, quality: 82, historyCmd: "shrink" });

    // all of it taken back: it moves to the other side whole
    let after = History.applyRecipe(recipeState, "undo", parts, []);
    assert.equal(after.undo.length, 0);
    assert.deepEqual(History.peekRedo(after), entry);
    assert.deepEqual(History.peekUndo(History.applyRecipe(after, "redo", parts, [])), entry);

    // it stopped after two: the first two stay to be taken back, the others can be done again
    after = History.applyRecipe(recipeState, "undo", parts.slice(2), parts.slice(0, 2));
    assert.deepEqual(History.peekUndo(after).items.map(part => part.kind), ["create", "shrink"]);
    assert.deepEqual(History.peekRedo(after).items.map(part => part.kind), ["move", "trash"]);
    assert.equal(History.peekUndo(after).name, "Web");
    // nothing went through: it stays where it was
    after = History.applyRecipe(recipeState, "undo", [], parts);
    assert.deepEqual(History.peekUndo(after), entry);
    assert.equal(History.canRedo(after), false);

    // a recipe is no part of a recipe, nor is git, and a part that is nothing is dropped
    assert.equal(History.push(History.make(),
        { kind: "recipe", items: [{ kind: "recipe", items: parts }] }).undo.length, 0);
    assert.equal(History.push(History.make(), { kind: "recipe", items: [
        { kind: "commit", items: [{ from: "/r", to: "a", fields: {} }] },
        { kind: "move", items: [] }
    ] }).undo.length, 0);
    assert.deepEqual(History.peekUndo(History.push(History.make(),
        { kind: "recipe", items: [{ kind: "move", items: [] }, parts[2]] })).items, [parts[2]]);
    assert.equal(History.peekUndo(History.push(History.make(),
        { kind: "recipe", items: [parts[2]] })).name, "");
    // an invalid recipe item is dropped and leaves no replayable entry
    assert.equal(History.push(History.make(), { kind: "recipe", items: [
        { kind: "rename", items: [{ from: "/a", to: "/b" }] }
    ] }).undo.length, 0);
}

// Permanent deletion removes impossible undo/redo entries and keeps unrelated
// entries, surviving group members, recipe parts, git entries, and redo actions
// that do not need the deleted item.
{
    const trashA = "/home/user/.local/share/Trash/files/a.txt";
    const trashB = "/home/user/.local/share/Trash/files/b.txt";
    let pruneState = History.make();
    pruneState = History.push(pruneState, { kind: "rename",
        items: [withId({ from: "/docs/x.txt", to: "/docs/y.txt" }, "ab:1")] });
    pruneState = History.push(pruneState, { kind: "create",
        items: [withId({ path: "/docs/a.txt", command: "createFile" }, "a:1")] });
    pruneState = History.push(pruneState, { kind: "trash",
        items: [withId({ from: "/docs/a.txt", to: trashA }, "a:1")] });
    assert.equal(History.pruneDeleted(pruneState, []), pruneState);
    const pruned = History.pruneDeleted(pruneState, [trashA]);
    assert.deepEqual(pruned.undo.map(entry => entry.kind), ["rename"]);
    assert.equal(pruned.undo[0].items[0].historyId, "ab:1");
    assert.deepEqual(pruned.redo, []);

    const trashGroup = History.push(History.make(), { kind: "trash", items: [
        withId({ from: "/docs/a.txt", to: trashA }, "a:1"),
        withId({ from: "/docs/b.txt", to: trashB }, "b:1")
    ] });
    const groupPruned = History.pruneDeleted(trashGroup, [trashA, "/trash/unrelated"]);
    assert.equal(groupPruned.undo.length, 1);
    assert.deepEqual(groupPruned.undo[0].items.map(item => item.historyId), ["b:1"]);
    assert.equal(groupPruned.undo[0].items[0].to, trashB);
    assert.equal(History.canUndo(History.pruneDeleted(trashGroup, [trashA, trashB])), false);

    const redoState = { undo: [], redo: [
        { kind: "trash", items: [withId({ from: "/docs/c.txt", to: trashA }, "c:2")] },
        { kind: "shrink", items: [withId({ from: "/p/a.jpg", to: "/p/a 1920.jpg", fields: { path: "/p/a.jpg", longest: 1920, quality: 82 } }, "a:2")] },
        { kind: "restore", items: [
            withId({ from: trashA, to: "/docs/a.txt" }, "a:2"),
            withId({ from: trashB, to: "/docs/b.txt" }, "b:2")
        ] }
    ] };
    const redoPruned = History.pruneDeleted(redoState, [trashA]);
    assert.deepEqual(redoPruned.redo.map(entry => entry.kind), ["trash", "shrink", "restore"]);
    assert.deepEqual(redoPruned.redo[0].items[0].historyId, "c:2");
    assert.deepEqual(redoPruned.redo[2].items.map(item => item.historyId), ["b:2"]);
    assert.equal(History.canRedo(History.pruneDeleted({ undo: [], redo: [redoState.redo[2]] }, [trashA, trashB])), false);

    // Fork-only recipe and git entries preserve surviving parts/metadata.
    const recipeAndGit = {
        undo: [
            { kind: "commit", items: [{ from: "/repo", to: "abc", fields: { text: "words" } }] },
            { kind: "recipe", name: "Web", items: [
                { kind: "create", items: [withId({ path: "/q/2026-12", command: "createFolder" }, "c1:1")] },
                { kind: "trash", items: [withId({ from: "/p/a.jpg", to: trashA }, "3c:1")] }
            ] }
        ],
        redo: [
            { kind: "recipe", name: "Web", items: [
                { kind: "restore", items: [withId({ from: trashA, to: "/p/a.jpg" }, "3c:2")] }
            ] }
        ]
    };
    const recipePruned = History.pruneDeleted(recipeAndGit, [trashA]);
    assert.deepEqual(recipePruned.undo.map(e => e.kind), ["commit", "recipe"]);
    assert.equal(recipePruned.undo[1].name, "Web");
    assert.deepEqual(recipePruned.undo[1].items.map(p => p.kind), ["create"]);
    assert.deepEqual(recipePruned.redo, []);
}

console.log("ok history");

// a file job stands once, moves between the sides, and another may put it back
{
    const History = createRequire(import.meta.url)("./history.js");
    const job = { kind: "job", id: "AAAAAAAAAAAA", what: "rename" };
    let state = History.push(History.push(History.make(), job), job);
    assert.equal(state.undo.length, 1);
    // told of again, it keeps its place: Undo goes from the newest to the oldest
    const three = ["A", "B", "C"].reduce((sum, id) => History.push(sum, { ...job, id }), History.make());
    assert.deepEqual(History.push(History.push(three, { ...job, id: "A" }), { ...job, id: "B" }).undo.map(one => one.id), ["A", "B", "C"]);
    assert.equal(History.push(History.make(), { kind: "job", id: "" }).undo.length, 0);
    assert.equal(History.stepsFor(job, "undo"), null);
    state = History.moveJob(state, "undo", job.id, job);
    assert.deepEqual([state.undo.length, state.redo[0].id], [0, job.id]);
    state = History.moveJob({ ...state, redo: [...state.redo, { ...job, id: "CCCCCCCCCCCC" }] }, "redo", job.id, { ...job, id: "BBBBBBBBBBBB" });
    assert.equal(state.redo.pop().id, "CCCCCCCCCCCC");
    assert.deepEqual([state.undo[0].id, state.redo.length], ["BBBBBBBBBBBB", 0]);
    state = History.putBack(state, "BBBBBBBBBBBB");
    assert.deepEqual([state.undo.length, state.redo.length], [0, 1]);
    assert.equal(History.putBack(state, "BBBBBBBBBBBB"), state);
    console.log("ok a file job in the history");
}

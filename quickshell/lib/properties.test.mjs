// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const Properties = require("./properties.js");

function labels(sections) {
    return sections.map(section => section.title);
}

{
    const paths = ["/home/clem/notes.txt"];
    const stats = [{
        path: "/home/clem/notes.txt", kind: "file", size: 12, modified: 100,
        owner: "clem", group: "clem", permissions: "-rw-r--r--"
    }];
    const result = Properties.summarize(paths, stats);
    assert.equal(result.kind, "item");
    assert.equal(result.title, "notes.txt");
    assert.equal(result.hero.note, "on disk");
    assert.deepEqual(labels(result.sections), ["Identity", "Ownership"]);
    assert.equal(result.sections[0].rows[0].label, "Location");
    assert.equal(result.sections[0].rows[0].value, "/home/clem");
    assert.equal(result.sections[0].rows[2].kind, "date");
}

{
    const paths = ["/home/clem/Documents"];
    const stats = [{
        path: "/home/clem/Documents", kind: "dir", size: 94456, modified: 200,
        owner: "clem", group: "clem", permissions: "drwxr-xr-x",
        files: 3, folders: 5
    }];
    const result = Properties.summarize(paths, stats, {}, [
        { path: paths[0], size: 94456, files: 42, folders: 7, valid: true }
    ]);
    assert.equal(result.kind, "folder");
    assert.equal(result.hero.note, "recursive");
    assert.deepEqual(labels(result.sections), ["Identity", "Ownership", "Contents"]);
    const contents = result.sections[2].rows;
    assert.deepEqual(contents.map(r => r.label),
        ["Files inside (all levels)", "Folders inside (all levels)"]);
    assert.equal(contents[0].value, 42);
    assert.equal(contents[1].value, 7);
}

{
    const paths = ["/home/clem/a.txt", "/home/clem/Documents", "/home/clem/Pictures/c.png"];
    const stats = [
        { path: paths[0], kind: "file", size: 10, owner: "clem", group: "clem", permissions: "-rw-r--r--" },
        { path: "/home/clem/Documents", kind: "dir", size: 40, owner: "root", group: "root", permissions: "drwxr-xr-x" },
        { path: paths[2], kind: "file", size: 30, owner: "root", group: "root", permissions: "-rw-r--r--" }
    ];
    const result = Properties.summarize(paths, stats, {}, [
        { path: paths[1], size: 40, files: 12, folders: 3, valid: true }
    ]);
    assert.equal(result.kind, "group");
    assert.equal(result.hero.value, 80);
    assert.deepEqual(labels(result.sections),
        ["Identity", "Selection", "Ownership", "Contents"]);
    assert.equal(result.sections[0].rows[0].label, "Shared parent");
    assert.equal(result.sections[1].rows[0].value, 2);
    assert.equal(result.sections[1].rows[1].value, 1);
    assert.equal(result.sections[3].rows[0].value, "12 · 3");
    assert.equal(result.sections[2].rows[0].value, "Mixed");
}

{
    const paths = ["/home/clem/shortcut"];
    const stats = [{
        path: "/home/clem/shortcut", kind: "link", size: 9, modified: 300,
        owner: "clem", group: "clem", permissions: "lrwxrwxrwx",
        target: "/home/clem/notes.txt", targetKind: "file"
    }];
    const result = Properties.summarize(paths, stats);
    assert.equal(result.kind, "item");
    assert.equal(result.hero.note, "on disk");
    const rows = result.sections[0].rows;
    assert.deepEqual(rows.map(r => r.label), ["Location", "Type", "Target", "Modified"]);
    assert.equal(rows[2].value, "/home/clem/notes.txt");
    assert.equal(rows[2].kind, "mono");
}

{
    const stats = [
        { path: "/home/clem/a.txt", kind: "file", size: 10 },
        { path: "/home/clem/shortcut", kind: "link", size: 4, target: "/home/clem/a.txt" }
    ];
    const result = Properties.summarize(["/home/clem/a.txt", "/home/clem/shortcut"], stats);
    assert.equal(result.sections[1].rows[0].value, 2);
    assert.equal(result.sections[1].rows[1].value, 0);
}

{
    const path = "/home/clem/empty";
    const stats = [{ path, kind: "dir", size: 4096 }];
    const sizes = [{ path, size: 0, files: 0, folders: 0, valid: true }];
    const summary = Properties.summarize([path], stats, {}, sizes);
    assert.equal(summary.hero.state, "exact");
    assert.equal(summary.hero.value, 0);
    const contents = summary.sections.find(section => section.title === "Contents");
    assert.equal(contents.partial, false);
    assert.deepEqual(contents.rows.map(row => row.value), [0, 0]);
}

{
    const cause = "Some folder contents could not be read";
    const path = "/home/clem/partial";
    const stats = [{ path, kind: "dir", size: 4096, files: 2 }];
    const sizes = [{ path, size: 3, files: 1, folders: 0, valid: false, error: cause }];
    const summary = Properties.summarize([path], stats, {}, sizes);
    assert.equal(summary.kind, "folder");
    assert.equal(summary.hero.state, "partial");
    assert.equal(summary.hero.value, 3);
    assert.equal(summary.hero.error, cause);
    const contents = summary.sections.find(section => section.title === "Contents");
    assert.equal(contents.partial, true);
    assert.deepEqual(contents.rows.map(row => row.value), [1, 0]);
}

{
    // A fully unreadable folder shows no invented total or Contents rows.
    const summary = Properties.summarize(["/home/clem/blocked"], [{
        path: "/home/clem/blocked", kind: "dir", size: 4096, modified: 100,
        owner: "clem", group: "clem", permissions: "d---------", mode: -1,
        error: "This folder cannot be opened"
    }]);
    assert.equal(summary.kind, "folder");
    assert.equal(summary.hero.state, "unavailable");
    assert.equal(summary.hero.value, null);
    assert.equal(summary.hero.error, "This folder cannot be opened");
    assert.equal(labels(summary.sections).includes("Contents"), false);
    assert.equal(summary.permissions.editable, false);
    assert.equal(summary.sections[0].rows[0].value, "/home/clem");
}

{
    // Missing items are unavailable, not zero-byte files.
    const summary = Properties.summarize(["/home/clem/missing"], [{
        path: "/home/clem/missing", mode: -1, error: "Could not read that file"
    }]);
    assert.equal(summary.kind, "item");
    assert.equal(summary.hero.state, "unavailable");
    assert.equal(summary.hero.value, null);
    assert.equal(summary.hero.error, "Could not read that file");
    assert.equal(summary.sections[0].rows[1].value, "");
    assert.equal(summary.sections[0].rows[2].kind, "unavailable");
    assert.equal(summary.sections[1].rows[0].kind, "unavailable");
    assert.equal(summary.sections[1].rows[1].kind, "unavailable");
    assert.equal(summary.sections[1].rows[2].kind, "unavailable");
}

{
    // Group total: partial folder plus a readable file stays a lower bound.
    const cause = "Some folder contents could not be read";
    const stats = [
        {
            path: "/home/clem/partial", kind: "dir", size: 4096,
            owner: "clem", group: "clem", permissions: "drwxr-xr-x"
        },
        {
            path: "/home/clem/loose.txt", kind: "file", size: 3,
            owner: "clem", group: "clem", permissions: "-rw-r--r--"
        }
    ];
    const sizes = [{ path: stats[0].path, size: 3, files: 1, folders: 0, valid: false, error: cause }];
    const result = Properties.summarize(stats.map(stat => stat.path), stats, {}, sizes);
    assert.equal(result.hero.state, "partial");
    assert.equal(result.hero.value, 6);
    assert.equal(result.hero.error, cause);
    assert.equal(result.sections[1].rows[0].value, 1);
    assert.equal(result.sections[1].rows[1].value, 1);
    const contents = result.sections.find(section => section.title === "Contents");
    assert.equal(contents.partial, true);
    assert.equal(contents.rows[0].value, "1 · 0");
}

{
    // Failed stat rows do not collapse back into a zero-byte total.
    const stats = [
        {
            path: "/home/clem/blocked", kind: "dir", size: 4096, mode: -1,
            error: "This folder cannot be opened"
        },
        { path: "/home/clem/loose.txt", kind: "file", size: 3 }
    ];
    const result = Properties.summarize(["/home/clem/blocked", "/home/clem/loose.txt"], stats);
    assert.equal(result.hero.state, "partial");
    assert.equal(result.hero.value, 3);
    assert.equal(result.hero.error, "This folder cannot be opened");
    assert.equal(result.sections[1].rows[2].label, "Unavailable items");
    assert.equal(result.sections[1].rows[2].value, 1);
    assert.equal(labels(result.sections).includes("Contents"), false);

    const allFailed = Properties.summarize(["/home/clem/blocked", "/home/clem/missing"], [
        { path: "/home/clem/blocked", kind: "dir", error: "This folder cannot be opened" },
        { path: "/home/clem/missing", error: "Could not read that file" }
    ]);
    assert.equal(allFailed.hero.state, "unavailable");
    assert.equal(allFailed.hero.value, null);
    assert.equal(allFailed.hero.error, "This folder cannot be opened");
    assert.equal(allFailed.sections[1].rows[2].value, 2);
    assert.equal(allFailed.sections[2].rows[0].kind, "unavailable");
    assert.equal(allFailed.permissions.reason, "unavailable");
}

{
    const path = "/home/clem/unknown";
    const stat = { path, kind: "dir", size: 4096 };
    const cause = "Could not calculate folder size";
    const result = Properties.summarize([path], [stat], {}, [], cause);
    assert.equal(result.hero.state, "unavailable");
    assert.equal(result.hero.value, null);
    assert.equal(result.hero.error, cause);

    const withoutKnownContents = Properties.itemTotal(stat,
        { path, size: 0, files: 0, folders: 0, valid: false, error: cause });
    assert.equal(withoutKnownContents.state, "unavailable");
    assert.equal(withoutKnownContents.value, null);
}

{
    assert.equal(Properties.dirname("/home/clem/a.txt"), "/home/clem");
    assert.equal(Properties.sharedParent(["/home/clem/a", "/home/clem/b/c"]), "/home/clem");
    assert.equal(Properties.summarize([], []).kind, "none");
}

{
    const single = Properties.summarize(["/home/clem/a.sh"], [{
        path: "/home/clem/a.sh", kind: "file", size: 10, modified: 100,
        owner: "clem", group: "clem", permissions: "-rw-r--r--", mode: 0o644
    }]);
    assert.equal(single.permissions.editable, true);
    assert.equal(single.permissions.mode, 0o644);
    assert.equal(single.permissions.octal, "0644");
    assert.equal(Properties.hasPermBit(single.permissions.mode, 0o400), true);
    assert.equal(Properties.hasPermBit(single.permissions.mode, 0o100), false);
    assert.equal(Properties.togglePermBit(0o644, 0o100), 0o744);

    const updated = Properties.applyPermissionUpdate(single, 0o744, "-rwxr--r--");
    assert.equal(updated.permissions.mode, 0o744);
    assert.equal(updated.permissions.octal, "0744");
    assert.equal(updated.sections[1].rows[2].value, "-rwxr--r--");

    const link = Properties.summarize(["/home/clem/link"], [{
        path: "/home/clem/link", kind: "link", size: 4, permissions: "lrwxrwxrwx", mode: 0o777
    }]);
    assert.equal(link.permissions.editable, false);
    assert.equal(link.permissions.reason, "link");

    const trashed = Properties.summarize(["/home/clem/.local/share/Trash/files/a"], [{
        path: "/home/clem/.local/share/Trash/files/a", kind: "file", size: 4,
        permissions: "-rw-r--r--", mode: 0o644
    }], { atTrash: true, originalPath: "/home/clem/Documents/a" });
    assert.equal(trashed.permissions.editable, false);
    assert.equal(trashed.permissions.reason, "trash");
    assert.deepEqual(trashed.sections[0].rows.map(r => r.label),
        ["Location", "Type", "Original location", "Modified"]);
    assert.equal(trashed.sections[0].rows[2].value, "/home/clem/Documents/a");

    const mixed = Properties.summarize(["/a", "/b"], [
        { path: "/a", kind: "file", size: 1, permissions: "-rw-r--r--", mode: 0o644 },
        { path: "/b", kind: "file", size: 1, permissions: "-rwxr-xr-x", mode: 0o755 }
    ]);
    assert.equal(mixed.permissions.editable, false);
    assert.equal(mixed.permissions.reason, "mixed");

    const uniform = Properties.summarize(["/a", "/b"], [
        { path: "/a", kind: "file", size: 1, permissions: "-rw-r--r--", mode: 0o644 },
        { path: "/b", kind: "file", size: 1, permissions: "-rw-r--r--", mode: 0o644 }
    ]);
    assert.equal(uniform.permissions.editable, true);
    assert.equal(uniform.permissions.mode, 0o644);
}

{
    const regular = { path: "/a", kind: "file", permissions: "-rw-r--r--", mode: 0o644 };
    for (const reason of ["acl", "aclUnknown"]) {
        const flags = reason === "acl" ? { hasACL: true } : { aclUnknown: true };
        const restricted = Object.assign({ ...regular, path: "/b" }, flags);
        const folder = { ...restricted, kind: "dir", mode: 0o755 };
        for (const stats of [[restricted], [regular, restricted], [regular, folder]]) {
            const result = Properties.summarize(stats.map(stat => stat.path), stats);
            assert.equal(result.permissions.editable, false);
            assert.equal(result.permissions.reason, reason);
        }
    }
}

console.log("ok properties");

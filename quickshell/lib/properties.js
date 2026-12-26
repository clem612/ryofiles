// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Pure summary shape for the properties dialog. QML owns translation and
// formatting; this module only turns one batched stat reply into sections.
function basename(path) {
    const cut = String(path || "").lastIndexOf("/");
    return cut >= 0 ? path.slice(cut + 1) : (path || "");
}

function dirname(path) {
    const cut = String(path || "").lastIndexOf("/");
    if (cut <= 0) return "/";
    return path.slice(0, cut);
}

function unique(values) {
    const seen = [];
    for (const value of values) {
        if (value && seen.indexOf(value) < 0) seen.push(value);
    }
    return seen;
}

function sharedParent(paths) {
    let parts = dirname(paths[0]).split("/");
    for (const path of paths.slice(1)) {
        const next = dirname(path).split("/");
        let same = 0;
        while (same < parts.length && same < next.length && parts[same] === next[same])
            same++;
        parts = parts.slice(0, same);
    }
    return parts.join("/") || "/";
}

function row(label, value, kind) {
    return { label: label, value: value, kind: kind || "text" };
}

function section(title, gloss, rows, partial) {
    return { title: title, gloss: gloss, rows: rows, partial: !!partial };
}

// Stat rows and recursive replies describe different measurements. Only a
// recursive reply can provide a folder total.
function folderTotals(size, error) {
    if (!size)
        return { state: "unavailable", value: null, error: error || "" };
    const valid = size.valid !== false && !size.error;
    const partial = size.size > 0 || size.files > 0 || size.folders > 0;
    return {
        state: valid ? "exact" : partial ? "partial" : "unavailable",
        value: valid || partial ? size.size : null,
        files: size.files,
        folders: size.folders,
        error: size.error || ""
    };
}

function itemTotal(stat, size, sizeError) {
    if (!stat || stat.error)
        return { state: "unavailable", value: null, error: stat ? stat.error : "" };
    if (stat.kind === "dir") return folderTotals(size, sizeError);
    return { state: "exact", value: stat.size, error: "" };
}

function formatOctal(mode) {
    if (typeof mode !== "number" || mode < 0 || mode > 0o777) return "";
    return "0" + (mode & 0o777).toString(8).padStart(3, "0");
}

function hasPermBit(mode, bit) {
    return typeof mode === "number" && mode >= 0 && ((mode & bit) === bit);
}

function togglePermBit(mode, bit) {
    if (typeof mode !== "number" || mode < 0) return -1;
    return (mode & 0o777) ^ bit;
}

function permissionsInfo(paths, good, options) {
    if (!paths.length || !good.length || good.length !== paths.length) {
        return { editable: false, paths: [], mode: -1, text: "", octal: "", reason: "unavailable" };
    }
    if (options && options.atTrash) {
        return { editable: false, paths: paths.slice(), mode: -1, text: "", octal: "", reason: "trash" };
    }
    const aclReason = good.some(stat => stat.hasACL) ? "acl"
        : good.some(stat => stat.aclUnknown) ? "aclUnknown" : "";
    if (aclReason) {
        const same = good.every(stat => stat.permissions === good[0].permissions);
        return { editable: false, paths: paths.slice(), mode: -1,
            text: same ? (good[0].permissions || "") : "Mixed", octal: "", reason: aclReason };
    }
    if (good.some(stat => stat.kind === "link")) {
        return {
            editable: false, paths: paths.slice(), mode: -1,
            text: good.length === 1 ? (good[0].permissions || "") : "Mixed",
            octal: "", reason: "link"
        };
    }
    if (good.some(stat => typeof stat.mode !== "number" || stat.mode < 0 || stat.mode > 0o777)) {
        return {
            editable: false, paths: paths.slice(), mode: -1,
            text: good.length === 1 ? (good[0].permissions || "") : "",
            octal: "", reason: "unavailable"
        };
    }
    const firstMode = good[0].mode;
    const sameMode = good.every(stat => stat.mode === firstMode);
    if (!sameMode) {
        return {
            editable: false, paths: paths.slice(), mode: -1,
            text: "Mixed", octal: "", reason: "mixed"
        };
    }
    return {
        editable: true,
        paths: paths.slice(),
        mode: firstMode,
        text: good[0].permissions || "",
        octal: formatOctal(firstMode),
        reason: ""
    };
}

function applyPermissionUpdate(summary, mode, permissions) {
    if (!summary) return summary;
    const nextSections = (summary.sections || []).map(sec => {
        if (sec.title !== "Ownership") return sec;
        return Object.assign({}, sec, {
            rows: (sec.rows || []).map(r => r.label === "Permissions"
                ? Object.assign({}, r, { value: permissions })
                : r)
        });
    });
    const prevPerms = summary.permissions || {};
    return Object.assign({}, summary, {
        sections: nextSections,
        permissions: Object.assign({}, prevPerms, {
            mode: mode,
            text: permissions,
            octal: formatOctal(mode)
        })
    });
}

function summarize(paths, stats, options, sizes, sizeError) {
    const list = (paths || []).filter(path => !!path);
    const byPath = new Map((stats || []).filter(Boolean).map(stat => [stat.path, stat]));
    const rawStats = list.map(path => byPath.get(path));
    const bySizePath = new Map((sizes || []).map(size => [size.path, size]));
    const good = rawStats.filter(stat => stat && !stat.error);
    if (!list.length) return { kind: "none", title: "", count: 0, hero: null, sections: [], permissions: permissionsInfo([], [], options) };
    const perms = permissionsInfo(list, good, options);

    if (list.length === 1) {
        const raw = rawStats[0] || { path: list[0] };
        const failed = !rawStats[0] || !!raw.error;
        const folder = raw.kind === "dir";
        const hasMeta = !failed || raw.kind === "dir";
        const total = itemTotal(rawStats[0], bySizePath.get(raw.path), sizeError);
        const hero = Object.assign({ note: folder ? "recursive" : "on disk" }, total);
        const identity = [
            row("Location", dirname(list[0]), "mono"),
            row("Type", raw.kind || "", "kind")
        ];
        if (options && options.originalPath)
            identity.push(row("Original location", options.originalPath, "mono"));
        // A link shows where it points without resolving the target's contents.
        if (raw.kind === "link")
            identity.push(row("Target", raw.target || "", "mono"));
        identity.push({
            label: "Modified",
            value: hasMeta ? (raw.modified || 0) : "",
            kind: hasMeta ? "date" : "unavailable"
        });
        const contents = folder && total.value !== null ? section("Contents", "内", [
            row("Files inside (all levels)", total.files, "mono"),
            row("Folders inside (all levels)", total.folders, "mono")
        ], total.state === "partial") : null;
        return {
            kind: folder ? "folder" : "item",
            title: basename(list[0]),
            count: 1,
            hero: hero,
            permissions: perms,
            sections: [
                section("Identity", "同", identity),
                section("Ownership", "権", [
                    { label: "Owner", value: hasMeta ? (raw.owner || "") : "", kind: hasMeta ? "text" : "unavailable" },
                    { label: "Group", value: hasMeta ? (raw.group || "") : "", kind: hasMeta ? "text" : "unavailable" },
                    { label: "Permissions", value: hasMeta ? (raw.permissions || "") : "", kind: hasMeta ? "mono" : "unavailable" }
                ]),
                contents
            ].filter(Boolean)
        };
    }

    const owners = unique(good.map(stat => stat.owner));
    const permissions = unique(good.map(stat => stat.permissions));
    let total = 0;
    let incomplete = false;
    let cause = "";
    let known = 0;
    let insideFiles = 0;
    let insideFolders = 0;
    let knownFolders = 0;
    let contentsIncomplete = false;
    for (const stat of rawStats) {
        const folder = stat && stat.kind === "dir";
        const item = itemTotal(stat, stat && bySizePath.get(stat.path), sizeError);
        if (item.value !== null) {
            total += item.value;
            known++;
            if (folder) {
                insideFiles += item.files;
                insideFolders += item.folders;
                knownFolders++;
            }
        }
        if (item.state !== "exact") {
            incomplete = true;
            if (!cause) cause = item.error;
            if (folder || !stat || stat.error) contentsIncomplete = true;
        }
    }
    const failedCount = rawStats.length - good.length;
    const hero = {
        value: known ? total : null,
        note: "selected",
        state: !known ? "unavailable" : incomplete ? "partial" : "exact",
        error: cause
    };

    const folders = good.filter(stat => stat.kind === "dir");
    const selection = [
        row("Selected files", good.length - folders.length, "mono"),
        row("Selected folders", folders.length, "mono")
    ];
    if (failedCount > 0) selection.push(row("Unavailable items", failedCount, "mono"));
    const ownershipRows = good.length ? [
        row("Owner", owners.length === 1 ? owners[0] : "Mixed"),
        row("Group", unique(good.map(stat => stat.group)).length === 1
            ? good[0].group : "Mixed"),
        row("Permissions", permissions.length === 1 ? permissions[0] : "Mixed", "mono")
    ] : [
        { label: "Owner", value: "", kind: "unavailable" },
        { label: "Group", value: "", kind: "unavailable" },
        { label: "Permissions", value: "", kind: "unavailable" }
    ];
    const sections = [
        section("Identity", "同", [
            row("Shared parent", sharedParent(list), "mono"),
            row("Type", "mixed", "kind")
        ]),
        section("Selection", "選", selection),
        section("Ownership", "権", ownershipRows)
    ];
    if (knownFolders > 0)
        sections.push(section("Contents", "内", [
            row("Inside chosen folders", insideFiles + " · " + insideFolders, "mono")
        ], contentsIncomplete));

    return {
        kind: "group",
        title: "",
        count: list.length,
        hero: hero,
        permissions: perms,
        sections: sections
    };
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        basename: basename, dirname: dirname, sharedParent: sharedParent,
        summarize: summarize, itemTotal: itemTotal,
        formatOctal: formatOctal, hasPermBit: hasPermBit, togglePermBit: togglePermBit,
        applyPermissionUpdate: applyPermissionUpdate
    };
}

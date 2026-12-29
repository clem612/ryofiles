// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Where the places at the left stand: as bare icons, and as the rows of the open
// side bar. Every place keeps its one item and travels between the two.
var groups = ["places", "remote", "recent", "devices"];

// What tells a drive from the next one under its /dev name, and mounted from not.
// looks: all but what it is known by.
function driveRow(device, looks) {
    return JSON.stringify([device.device, looks ? "" : driveKey(device), device.name, device.label, device.size, device.path, device.mounted]);
}

// What names a drive beyond its /dev name: the filesystem and the drive behind
// it. Empty while none of that is known.
function driveKey(device) {
    const text = value => typeof value === "string" ? value : "";
    const ids = [text(device.uuid), text(device.partUuid), text(device.serial)];
    return ids.every(part => part === "") ? "" : JSON.stringify(ids);
}

// Whether two such texts are one stick, mounted or not. Without an id it has to look the same.
function sameDrive(a, b) {
    if (a[0] !== "[" || b[0] !== "[") return a === b;
    const one = JSON.parse(a), other = JSON.parse(b), upTo = one[1] ? 2 : 5;
    return one.slice(0, upTo).join("\n") === other.slice(0, upTo).join("\n");
}

// Whether a freshly read device is the one a snapshot was taken from before its
// identity was known: the same /dev name and the same look.
function sameLook(device, expected, current) {
    if (!device || !expected || !current || current.device !== device) return false;
    for (const key of ["kind", "label", "size", "model", "fsType"]) {
        const a = typeof expected[key] === "string" ? expected[key] : "";
        const b = typeof current[key] === "string" ? current[key] : "";
        if (a !== b) return false;
    }
    if (!!expected.removable !== !!current.removable) return false;
    if (expected.mounted !== undefined && (expected.mounted !== false) !== (current.mounted !== false)) return false;
    return true;
}

// The groups that are folded, as view.json keeps them.
function shut(text) {
    try {
        const list = JSON.parse(text);
        return Array.isArray(list) ? list.filter((id, i) => groups.indexOf(id) >= 0 && list.indexOf(id) === i) : [];
    } catch (error) {
        return [];
    }
}
function toggled(text, id, fold) {
    const rest = shut(text).filter(other => other !== id);
    return JSON.stringify(fold ? rest.concat(id) : rest);
}

function icons(lists, size, gap, apart) {
    const y = {};
    let at = 0;
    lists.filter(list => list.length).forEach((list, i) => {
        if (i) at += apart;
        for (const id of list) {
            y[id] = at;
            at += size + gap;
        }
    });
    return { y: y, height: Math.max(0, at - gap) };
}

// A folded row waits under its heading. The one that is open stays in sight.
// sizes.row is one height for all rows, or the height of a row by its id: a
// drive carries its free space on a second line and stands higher.
function rows(parts, folded, open, sizes) {
    const y = {}, heads = {}, shown = {};
    const high = id => typeof sizes.row === "function" ? sizes.row(id) : sizes.row;
    let at = 0;
    parts.forEach((part, i) => {
        if (i) at += sizes.apart;
        heads[part.id] = at;
        at += sizes.head + sizes.gap;
        for (const id of part.rows) {
            shown[id] = folded.indexOf(part.id) < 0 || open(id);
            y[id] = shown[id] ? at : heads[part.id];
            if (shown[id]) at += high(id) + sizes.gap;
        }
    });
    return { y: y, heads: heads, shown: shown, height: Math.max(0, at - sizes.gap) };
}

if (typeof module !== "undefined" && module.exports) module.exports = { driveRow, driveKey, sameDrive, sameLook, groups, shut, toggled, icons, rows };

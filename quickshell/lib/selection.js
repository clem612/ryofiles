// Pure selection rules for file rows. No Qt and no filesystem access here, so
// the same rules can be tested with Node.
function toggle(paths, path) {
    const current = Array.isArray(paths) ? paths.slice() : [];
    const at = current.indexOf(path);
    if (at >= 0)
        current.splice(at, 1);
    else
        current.push(path);
    return current;
}

function range(allPaths, anchorPath, path) {
    if (!Array.isArray(allPaths)) return [];
    const a = allPaths.indexOf(anchorPath);
    const b = allPaths.indexOf(path);
    if (a < 0 || b < 0) return [path];
    const lo = Math.min(a, b);
    const hi = Math.max(a, b);
    return allPaths.slice(lo, hi + 1);
}

function pick(paths, path, ctrlHeld, shiftHeld, allPaths, anchorPath) {
    if (shiftHeld && anchorPath)
        return range(allPaths, anchorPath, path);
    if (ctrlHeld)
        return toggle(paths, path);
    return [path];
}

function all(allPaths) {
    return Array.isArray(allPaths) ? allPaths.slice() : [];
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = {
        toggle: toggle,
        range: range,
        pick: pick,
        all: all
    };
}

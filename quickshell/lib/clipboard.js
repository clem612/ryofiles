// The clipboard note for file operations. It holds path strings only;
// the backend stays responsible for validating and using every path.
function normalizePaths(paths) {
    if (Array.isArray(paths))
        return paths.filter(path => typeof path === "string" && path !== "");
    return typeof paths === "string" && paths !== "" ? [paths] : [];
}

function make(mode, paths) {
    if (mode !== "copy" && mode !== "cut") return null;
    const clean = normalizePaths(paths);
    if (!clean.length) return null;
    return { mode: mode, paths: clean };
}

function commandFor(state) {
    return state && state.mode === "cut" ? "move" : "copy";
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = { make: make, commandFor: commandFor };
}

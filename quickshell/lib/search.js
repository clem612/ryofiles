// Pure filtering of the current listing. Backend stays out of it: no IO, no
// per-delegate work, just a name match on entries already in the model.
function matches(entries, query) {
    if (!entries || typeof entries.length !== "number") return [];
    const needle = String(query || "").trim().toLowerCase();
    const out = [];
    for (let i = 0; i < entries.length; i++) {
        const entry = entries[i];
        if (!entry) continue;
        if (needle.length === 0 || String(entry.name).toLowerCase().indexOf(needle) >= 0)
            out.push(entry);
    }
    return out;
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = { matches: matches };
}

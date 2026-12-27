// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Turn a local path into a file:// URL with each segment encoded, so spaces
// and characters like # or ? do not break image loading. Pure, no Qt.
function fileUrl(path) {
    if (typeof path !== "string" || path.length === 0) return "";
    const encoded = path.split("/").map(function (segment) {
        return encodeURIComponent(segment);
    }).join("/");
    return encoded.charAt(0) === "/" ? "file://" + encoded : "file:///" + encoded;
}

// Add a cache-busting query when the backend regenerates a preview at the
// same path, so Qt's URL cache cannot keep serving the previous pixels.
function versionedFileUrl(path, version) {
    const base = fileUrl(path);
    if (base === "" || version === undefined || version === null || version === "")
        return base;
    return base + "?v=" + encodeURIComponent(String(version));
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = { fileUrl: fileUrl, versionedFileUrl: versionedFileUrl };
}

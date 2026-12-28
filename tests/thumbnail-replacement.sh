#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# RF-QA-018: replacing an image with one of identical length and exact mtime
# must replace the preview pixels, on live refresh, F5, individual refresh,
# cache clear, reselection and a fresh process over the same cache.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
printf 'other file\n' > "$docs/other.txt"

python3 - "$docs" <<'PY'
import os, struct, sys

def bmp(rgb):
    width = height = 16
    pixel = bytes((rgb[2], rgb[1], rgb[0]))
    row = pixel * width
    assert len(row) % 4 == 0
    pixels = row * height
    file_header = struct.pack("<2sIHHI", b"BM", 54 + len(pixels), 0, 0, 54)
    dib = struct.pack("<IiiHHIIiiII", 40, width, height, 1, 24, 0, len(pixels), 2835, 2835, 0, 0)
    return file_header + dib + pixels

def png(rgb):
    import zlib
    width = height = 16
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xffffffff)
    raw = b"".join(b"\x00" + bytes(rgb) * width for _ in range(height))
    ihdr = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b"")

fixtures = {
    "orange.bmp": bmp((255, 128, 0)),
    "blue.bmp": bmp((0, 128, 255)),
    "green.bmp": bmp((0, 255, 0)),
}
probe_orange = png((255, 128, 0))
probe_blue = png((0, 128, 255))
with open(os.path.join(sys.argv[1], "probe-orange.png"), "wb") as f:
    f.write(probe_orange)
with open(os.path.join(sys.argv[1], "probe-blue.png"), "wb") as f:
    f.write(probe_blue)
sizes = {len(data) for data in fixtures.values()}
if len(sizes) != 1:
    raise SystemExit("fixtures differ in length")
root = sys.argv[1]
for name, data in fixtures.items():
    with open(os.path.join(root, name), "wb") as f:
        f.write(data)
stamp = 1700000000123456789
swap = os.path.join(root, "swap.bmp")
with open(swap, "wb") as f:
    f.write(fixtures["orange.bmp"])
os.utime(swap, ns=(stamp, stamp))
st = os.stat(swap)
if st.st_size != len(fixtures["blue.bmp"]) or st.st_mtime_ns != stamp:
    raise SystemExit("swap fixture has the wrong size or timestamp")
PY
# Keep the control fixtures outside the watched folder.
mv "$docs/orange.bmp" "$scratch/orange.bmp"
mv "$docs/blue.bmp" "$scratch/blue.bmp"
mv "$docs/green.bmp" "$scratch/green.bmp"
mv "$docs/probe-orange.png" "$scratch/probe-orange.png"
mv "$docs/probe-blue.png" "$scratch/probe-blue.png"
cp "$scratch/probe-orange.png" "$scratch/probe.png"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/ThumbnailReplacement.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

run_phase() {
    local phase=$1
    env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
        XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
        QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
        LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
        RF018_PHASE="$phase" RF018_BLUE="$scratch/blue.bmp" \
        RF018_GREEN="$scratch/green.bmp" RF018_MTIME_NS=1700000000123456789 \
        RF018_PROBE="$scratch/probe.png" RF018_PROBE_BLUE="$scratch/probe-blue.png" \
        timeout 60 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log-$phase"
    if [[ "$phase" == "replace" ]]; then
        grep -q 'Thumbnail replace passed' "$scratch/log-replace"
    else
        grep -q 'Thumbnail restart passed' "$scratch/log-restart"
    fi
}

run_phase replace
run_phase restart

grep -q '"showDetails":true' "$scratch/config/ryofiles/view.json"
[[ $(ls "$scratch/cache/ryofiles/thumbnails/normal/"*.png | wc -l) -ge 1 ]]

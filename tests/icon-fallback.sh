#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# RF-QA-022. Only the theme index is simulated. The app watches a real,
# private GTK settings file and requests real thumbnails from the backend.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config/ryofiles,config/gtk-3.0,cache,runtime,home/Documents/folder,tools}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
printf 'plain note\n' > "$docs/note.txt"
printf 'inside\n' > "$docs/folder/inside.txt"
printf 'unreadable picture\n' > "$docs/broken.png"
ln -s missing "$docs/shortcut"
ln -s folder "$docs/folder-link"

# The solid colour lets the test check both rendered previews across reloads.
python3 - "$docs/photo.bmp" <<'PY'
import struct, sys
pixels = bytes((0, 128, 255)) * 16 * 16
with open(sys.argv[1], "wb") as f:
    f.write(struct.pack("<2sIHHI", b"BM", 54 + len(pixels), 0, 0, 54))
    f.write(struct.pack("<IiiHHIIiiII", 40, 16, 16, 1, 24, 0, len(pixels), 2835, 2835, 0, 0))
    f.write(pixels)
PY

for theme in hicolor Test; do
    printf '[Settings]\ngtk-icon-theme-name=%s\n' "$theme" > "$scratch/$theme.ini"
done
cp "$scratch/hicolor.ini" "$scratch/config/gtk-3.0/settings.ini"
cat > "$scratch/tools/ryoku-shell" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ $1 == icons ]]
if grep -qx 'gtk-icon-theme-name=Test' "$XDG_CONFIG_HOME/gtk-3.0/settings.ini"; then
    cat "$RF022_DIR/Test.json"
else
    printf '{"theme":"hicolor","chain":["hicolor"],"icons":{}}\n'
fi
SH
chmod +x "$scratch/tools/ryoku-shell"
for icon in file folder link; do
    printf '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><rect width="64" height="64" fill="#2962ff"/></svg>\n' > "$scratch/$icon.svg"
done
cat > "$scratch/Test.json" <<JSON
{"theme":"Test","icons":{"folder":"$scratch/folder.svg","text-x-generic":"$scratch/file.svg","image-x-generic":"$scratch/file.svg","emblem-symbolic-link":"$scratch/link.svg"}}
JSON

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/IconFallback.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$scratch/tools:$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    RF022_DIR="$scratch" timeout 60 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"
grep -q 'Icon fallback passed' "$scratch/log"

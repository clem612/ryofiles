#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise folder tabs: menu entry, per-tab folder, history, search, selection,
# shortcuts, closing and the animated layers.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,updater,config,cache,runtime,home/Documents/alpha,home/Documents/beta}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
mkdir -p "$scratch/home/long" "$scratch/home/extra/alpha" "$scratch/home/.local/share/ryoku/i18n"
cat > "$scratch/home/.local/share/ryoku/i18n/langs.json" <<'EOF'
{"languages":[
    {"code":"en","name":"English","locale":"en_US.UTF-8","dir":"ltr"},
    {"code":"ar","name":"Arabic","locale":"ar_EG.UTF-8","dir":"rtl"}
]}
EOF
printf root > "$docs/alpha.txt"
printf inside > "$docs/alpha/inside.txt"
printf beta > "$docs/beta/beta.txt"
for i in {1..120}; do printf line > "$scratch/home/long/item-$i.txt"; done

mkdir -p "$scratch/home/pics"
python3 -I - "$scratch/home/pics" << 'EOF'
import struct, sys, zlib

def chunk(tag, data):
    return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data))

for n in range(6):
    png = chunk(b"IHDR", struct.pack(">IIBBBBB", 64, 48, 8, 2, 0, 0, 0))
    png += chunk(b"IDAT", zlib.compress((b"\x00" + bytes((n * 40, 128, 255)) * 64) * 48)) + chunk(b"IEND", b"")
    with open(f"{sys.argv[1]}/p{n}.png", "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + png)
EOF
cp -R quickshell "$scratch/"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)
(cd updater && go build -o "$scratch/updater/ryofiles-updater" .)

for suite in Tabs TabRow TabLayers; do
    config=$scratch/config/$suite
    mkdir -p "$config/ryofiles"
    printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$config/ryofiles/session.json"
    { grep '^//@ pragma' quickshell/shell.qml; cat "tests/$suite.qml"; } > "$scratch/quickshell/shell.qml"
    env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
        XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$config" XDG_CACHE_HOME="$scratch/cache" \
        QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
        LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
        timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

    grep -q "$suite passed" "$scratch/log"
done

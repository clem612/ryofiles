#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# RF-QA-019: Ctrl+wheel zooms in every layout even when the view can scroll,
# ordinary wheel still scrolls, and the size limits hold.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,home/many,home/one}
chmod 700 "$scratch/runtime"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$scratch/home/many" "$scratch/home/many" > "$scratch/config/ryofiles/session.json"
for i in $(seq 1 64); do
    printf 'file %s\n' "$i" > "$scratch/home/many/file-$(printf '%02d' "$i").txt"
done
printf 'only\n' > "$scratch/home/one/only.txt"
cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/CtrlWheelZoom.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 90 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'Ctrl wheel zoom passed' "$scratch/log"
if grep -qE 'FAIL!|ERROR|Error:|Exception' "$scratch/log"; then
    echo "ctrl-wheel-zoom failed" >&2
    exit 1
fi

grep -q 'Ctrl wheel zoom passed' "$scratch/log"

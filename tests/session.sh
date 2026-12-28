#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Cold boot opens home when no session is saved. A session built in one
# launch (tabs, folders, history, search, selection, order, active tab)
# restores in the next, and closing the window saves it again.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,home/Projects}
chmod 700 "$scratch/runtime"
printf needle > "$scratch/home/Documents/needle.txt"
printf other > "$scratch/home/Documents/other.txt"
printf alpha > "$scratch/home/Projects/alpha.txt"
printf beta > "$scratch/home/Projects/beta.txt"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/Session.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    SESSION_PHASE=cold timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/cold.log"

grep -q 'Session cold passed' "$scratch/cold.log"
# The app wrote the session itself, including the config directory.
[[ -f "$scratch/config/ryofiles/session.json" ]]
grep -q '"activeTabId":1' "$scratch/config/ryofiles/session.json"
grep -q Projects "$scratch/config/ryofiles/session.json"
grep -q needle "$scratch/config/ryofiles/session.json"

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    SESSION_PHASE=restore timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/restore.log"

grep -q 'Session restore passed' "$scratch/restore.log"
! grep -q 'only supports types derived from Item' "$scratch/restore.log"

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    SESSION_PHASE=closed timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/closed.log"

grep -q 'Session closed passed' "$scratch/closed.log"

# RF-QA-012: 101 history visits, 65 tabs (65th active), and oversized Unicode selections.
run_phase() {
    local phase="$1"
    local log="$scratch/$phase.log"
    env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
        XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
        QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
        LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
        SESSION_PHASE="$phase" timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$log"
    grep -q "Session $phase passed" "$log"
}

for i in $(seq 1 100); do
    mkdir -p "$scratch/home/v$i"
done
rm -f "$scratch/config/ryofiles/session.json"
run_phase history_save
run_phase history_restore

rm -f "$scratch/config/ryofiles/session.json"
run_phase tabs65_save
run_phase tabs65_restore

long_prefix=$(printf 'ä%.0s' $(seq 1 60))
for t in 0 1 2 3 4; do
    dir="$scratch/home/u$t"
    mkdir -p "$dir"
    (cd "$dir" && seq 1 461 | xargs -I{} touch "${long_prefix}_{}.txt")
done
rm -f "$scratch/config/ryofiles/session.json"
run_phase unicode_save
session_bytes=$(wc -c < "$scratch/config/ryofiles/session.json")
[[ "$session_bytes" -le $((256 * 1024)) ]]
run_phase unicode_restore

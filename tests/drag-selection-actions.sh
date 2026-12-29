#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise drag-selected groups through Delete, Copy, Cut, Paste, direct
# one-disk drag-drop Move, Live Refresh, Properties, Trash permanent delete
# and group Restore.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/work/{delete,context,copy/dest,cut/dest,move/dest,refresh,props,trashsrc}}
chmod 700 "$scratch/runtime"
work="$scratch/home/work"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$work/delete" "$work/delete" > "$scratch/config/ryofiles/session.json"
for f in d1 d2 d3 d4; do printf "$f" > "$work/delete/$f"; done
for f in c1 c2 c3; do printf "$f" > "$work/context/$f"; done
for f in cp1 cp2 cp3; do printf "$f" > "$work/copy/$f"; done
for f in cu1 cu2; do printf "$f" > "$work/cut/$f"; done
for f in mv1 mv2 mv3; do printf "$f" > "$work/move/$f"; done
for f in r1 r2 r3; do printf "$f" > "$work/refresh/$f"; done
for f in pr1 pr2; do printf "$f" > "$work/props/$f"; done
for f in t1 t2 t3 t4 t5; do printf "$f" > "$work/trashsrc/$f"; done
cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DragSelectionActions.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 60 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'Drag selection actions passed' "$scratch/log"
[[ ! -e "$work/delete/d1" && ! -e "$work/delete/d2" ]]
[[ $(cat "$work/delete/d3") == d3 && $(cat "$work/delete/d4") == d4 ]]
[[ ! -e "$work/context/c1" && ! -e "$work/context/c2" ]]
[[ $(cat "$work/context/c3") == c3 ]]
[[ $(cat "$work/copy/dest/cp1") == cp1 && $(cat "$work/copy/dest/cp2") == cp2 ]]
[[ ! -e "$work/cut/cu1" && ! -e "$work/cut/cu2" ]]
[[ $(cat "$work/cut/dest/cu1") == cu1 && $(cat "$work/cut/dest/cu2") == cu2 ]]
[[ $(cat "$work/move/mv1") == mv1 ]]
[[ ! -e "$work/move/mv2" && ! -e "$work/move/mv3" ]]
[[ $(cat "$work/move/dest/mv2") == mv2 && $(cat "$work/move/dest/mv3") == mv3 ]]
[[ ! -e "$work/move/dest/mv1" ]]
[[ -e "$work/refresh/new1.txt" && ! -e "$work/refresh/r2" ]]
[[ $(cat "$work/refresh/r1") == r1 && $(cat "$work/refresh/r3") == r3 ]]
[[ ! -e "$work/trashsrc/t1" && ! -e "$work/trashsrc/t2" && ! -e "$work/trashsrc/t3" ]]
[[ $(cat "$work/trashsrc/t4") == t4 && $(cat "$work/trashsrc/t5") == t5 ]]
grep -rq '^d1$' "$scratch/home/.local/share/Trash/files"
grep -rq '^c2$' "$scratch/home/.local/share/Trash/files"
grep -rq '^t1$' "$scratch/home/.local/share/Trash/files"
! grep -rq '^t2$' "$scratch/home/.local/share/Trash/files"

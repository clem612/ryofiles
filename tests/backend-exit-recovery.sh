#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise backend restart accounting, backoff, recovery, Retry and the
# mutation replay guard (RF-QA-020).
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
printf alpha > "$docs/alpha.txt"
printf doc > "$docs/doc.txt"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/BackendExitRecovery.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend.real" .)

cat > "$scratch/backend/ryofiles-backend" <<'EOF'
#!/bin/sh
backend_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(dirname -- "$backend_dir")
count_file="$root/launch-count"
count=0
[ -f "$count_file" ] && count=$(cat "$count_file")
count=$((count + 1))
echo "$count" > "$count_file"
date +%s%N >> "$root/launches.log"
fail_count=$(cat "$root/fail-count" 2>/dev/null || echo 0)
if [ "$count" -le "$fail_count" ]; then
    exit 1
fi
echo $$ > "$root/backend.pid"
exec "$backend_dir/ryofiles-backend.real" "$@"
EOF
chmod 755 "$scratch/backend/ryofiles-backend"

run_phase() {
    local phase="$1" fail_count="$2"
    rm -rf "$scratch/config/ryofiles"
    mkdir -p "$scratch/config/ryofiles"
    printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
    rm -f "$docs/ghost.txt" "$docs/live-normal.txt" \
        "$docs/live-recovered.txt" "$scratch/backend.pid"
    echo "$fail_count" > "$scratch/fail-count"
    echo 0 > "$scratch/launch-count"
    : > "$scratch/launches.log"
    env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
        XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
        QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
        LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
        BACKEND_RESTART_PHASE="$phase" BACKEND_RESTART_ROOT="$scratch" \
        timeout 60 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/$phase.log"
    grep -q "BackendExitRecovery $phase passed" "$scratch/$phase.log"
}

# Normal startup still lists the folder and follows live changes.
run_phase normal 0
[[ "$(cat "$scratch/launch-count")" -eq 1 ]]
[[ -f "$docs/live-normal.txt" ]]

# Seven early exits stop after three restarts (four launches), back off
# between attempts, offer Retry, never replay the refused mutation, and
# recover the listing and watch when Retry starts the real backend.
run_phase exhausted 7
[[ "$(cat "$scratch/launch-count")" -eq 5 ]]
[[ ! -e "$docs/ghost.txt" ]]
[[ -f "$docs/live-recovered.txt" ]]
awk 'NR <= 4 { t[NR] = $1 } END {
    if (NR != 5) { print "expected 5 launches, got " NR; exit 1 }
    g2 = (t[2] - t[1]) / 1e9
    g3 = (t[3] - t[2]) / 1e9
    g4 = (t[4] - t[3]) / 1e9
    if (!(g2 >= 0.15 && g3 >= 0.35 && g4 >= 0.75 && g3 > g2 && g4 > g3)) {
        printf "bad backoff %.3f %.3f %.3f\n", g2, g3, g4
        exit 1
    }
}' "$scratch/launches.log"

# After one early exit, the next attempt launches the real backend; a
# successful reply resets the budget so three later crashes each recover.
run_phase reset 1
[[ "$(cat "$scratch/launch-count")" -eq 5 ]]
[[ ! -e "$docs/ghost.txt" ]]
echo "backend-exit-recovery passed"

#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Verify omitted names and destructive confirmations in a disposable profile.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config/ryofiles,cache,runtime,home/Documents/target,home/.local/share/Trash/{files,info}}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
trash="$scratch/home/.local/share/Trash/files"
raw=$'query-\n\u202e.txt'
literal='query-\u000a\u202e.txt'
printf raw > "$docs/$raw"
printf old > "$docs/target/$raw"
printf literal > "$docs/$literal"
printf hidden > "$docs/"$'query-\xff'
printf untouched > "$trash/untouched.txt"
printf hidden > "$trash/"$'inaccessible-\xff'
if command -v setfacl >/dev/null; then
    touch "$docs/acl.txt"
    chmod 644 "$docs/acl.txt"
    if ! setfacl -m u:65534:r-- "$docs/acl.txt" 2>/dev/null; then
        setfacl -m "u:$(id -u):r--" "$docs/acl.txt" 2>/dev/null || rm -f "$docs/acl.txt"
    fi
fi
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/FilePreservation.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'FilePreservation passed' "$scratch/log"
[[ $(cat "$docs/target/$raw") == raw ]]
[[ $(cat "$docs/$literal") == literal ]]
[[ $(cat "$trash/untouched.txt") == untouched ]]
[[ $(cat "$trash/"$'inaccessible-\xff') == hidden ]]
[[ ! -e "$trash/$raw" ]]

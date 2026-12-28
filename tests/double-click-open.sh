#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# RF-QA-028: double-click opens regular and empty files, follows folder and
# file links, and leaves modifier-clicks unchanged.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config/ryofiles,cache,runtime,data/applications,tools,home/Documents/folder}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
printf 'note body\n' > "$docs/note.txt"
printf 'linked body\n' > "$docs/linked.txt"
printf 'inside folder\n' > "$docs/folder/inside.txt"
: > "$docs/empty.txt"
ln -s linked.txt "$docs/file-link"
ln -s folder "$docs/folder-link"
cat > "$scratch/data/applications/test-editor.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Test Editor
Exec=true %f
EOF

cat > "$scratch/tools/gio" <<'EOF'
#!/bin/sh
base="${DOUBLE_CLICK_ROOT:?}"
if [ "$1" = "mount" ] && [ "$2" = "-o" ] && [ "$3" = "-i" ]; then
    exit 0
fi
if [ "$1" = "mount" ] && [ "$2" = "-li" ]; then
    exit 0
fi
if [ "$1" = "info" ] && [ "$2" = "-a" ] && [ "$3" = "standard::content-type" ] && [ "$4" = "--" ]; then
    if [ -s "$5" ]; then
        printf 'standard::content-type: text/plain\n'
    else
        printf 'standard::content-type: application/x-zerosize\n'
    fi
    exit 0
fi
if [ "$1" = "mime" ] && [ "$2" = "application/x-zerosize" ]; then
    printf 'Default application for “application/x-zerosize”: test-editor.desktop\n'
    exit 0
fi
if [ "$1" = "open" ] && [ "$2" = "--" ]; then
    printf 'open %s\n' "$3" >> "$base/opens.log"
    exit 0
fi
if [ "$1" = "launch" ] && [ "$2" = "--" ]; then
    printf 'launch %s %s\n' "$3" "$4" >> "$base/opens.log"
    exit 0
fi
printf 'unexpected %s\n' "$*" >> "$base/gio-unknown.log"
exit 1
EOF
chmod 755 "$scratch/tools/gio"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DoubleClickOpen.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.gioBin=$scratch/tools/gio" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" \
    XDG_DATA_HOME="$scratch/data" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    DOUBLE_CLICK_ROOT="$scratch" \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DoubleClickOpen passed' "$scratch/log"
! grep -q 'TypeError\|ReferenceError' "$scratch/log"
[[ ! -e "$scratch/gio-unknown.log" ]]
cat > "$scratch/expected-opens.log" <<EOF
open $docs/note.txt
open $docs/note.txt
open $docs/note.txt
launch $scratch/data/applications/test-editor.desktop $docs/empty.txt
open $docs/linked.txt
EOF
diff -u "$scratch/expected-opens.log" "$scratch/opens.log"

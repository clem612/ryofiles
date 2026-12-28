#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise loading, empty, unavailable, and stale device inventory states
# against the real QML window and Go backend with a controlled lsblk fixture.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,tools}
chmod 700 "$scratch/runtime"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$scratch/home/Documents" "$scratch/home/Documents" > "$scratch/config/ryofiles/session.json"
echo empty_slow > "$scratch/state"

cat > "$scratch/tools/lsblk" << EOF
#!/bin/sh
state=\$(cat "$scratch/state" 2>/dev/null || echo empty)
case "\$state" in
  empty_slow)
    i=0
    while [ ! -f "$scratch/release_initial" ] && [ "\$i" -lt 200 ]; do
      sleep 0.05
      i=\$((i + 1))
    done
    echo '{"blockdevices":[]}'
    ;;
  empty)
    echo '{"blockdevices":[]}'
    ;;
  fail)
    echo 'lsblk simulated failure' >&2
    exit 1
    ;;
  present)
    cat <<'JSON'
{"blockdevices":[{"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[{"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":null,"size":"8G"}]}]}
JSON
    ;;
esac
EOF
chmod 755 "$scratch/tools/lsblk"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DevicesState.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.lsblkBin=$scratch/tools/lsblk" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    DEVICE_STATE_FILE="$scratch/state" \
    DEVICE_RELEASE_FILE="$scratch/release_initial" \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DevicesState passed' "$scratch/log"
! grep -q 'TypeError\|ReferenceError' "$scratch/log"

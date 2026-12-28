#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise device mount, unmount, and eject overlapping with delayed periodic
# scans, including identity-change refusal (RF-QA-015).
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,media/USB,media/BackupUSB,tools}
chmod 700 "$scratch/runtime"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' \
    "$scratch/home/Documents" "$scratch/home/Documents" > "$scratch/config/ryofiles/session.json"
echo unmounted > "$scratch/state"
echo 0 > "$scratch/delay"

cat > "$scratch/tools/lsblk" << EOF
#!/bin/sh
delay=\$(cat "$scratch/delay" 2>/dev/null || echo 0)
if [ "\$delay" != "0" ] && [ -n "\$delay" ]; then
  sleep "\$delay"
fi
state=\$(cat "$scratch/state" 2>/dev/null || echo unmounted)
case "\$state" in
  mounted)
    cat <<'JSON'
{"blockdevices":[{"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"SER-USB-1","fstype":null,"children":[{"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":"$scratch/media/USB","size":"8G"}]}]}
JSON
    ;;
  swapped_mounted)
    cat <<'JSON'
{"blockdevices":[{"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"SER-BKP-2","fstype":null,"children":[{"name":"sdb1","label":"BackupUSB","type":"part","fstype":"exfat","uuid":"9999-8888","partuuid":"cccc-dddd","mountpoint":"$scratch/media/BackupUSB","size":"32G"}]}]}
JSON
    ;;
  ejected)
    echo '{"blockdevices":[]}'
    ;;
  *)
    cat <<'JSON'
{"blockdevices":[{"name":"sdb","type":"disk","rm":true,"hotplug":true,"serial":"SER-USB-1","fstype":null,"children":[{"name":"sdb1","label":"USB","type":"part","fstype":"vfat","uuid":"1111-2222","partuuid":"aaaa-bbbb","mountpoint":null,"size":"8G"}]}]}
JSON
    ;;
esac
EOF
cat > "$scratch/tools/udisksctl" << EOF
#!/bin/sh
state=\$(cat "$scratch/state" 2>/dev/null || echo unmounted)
echo "\$state|\$@" >> "$scratch/udisks.log"
case "\$1" in
  mount) echo mounted > "$scratch/state" ;;
  unmount)
    if [ "\$state" = "mounted" ]; then
      echo unmounted > "$scratch/state"
    fi
    ;;
  power-off) echo ejected > "$scratch/state" ;;
esac
exit 0
EOF
chmod 755 "$scratch/tools/lsblk" "$scratch/tools/udisksctl"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DevicePollingOverlap.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.lsblkBin=$scratch/tools/lsblk -X main.udisksctlBin=$scratch/tools/udisksctl" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    POLL_TEST_ROOT="$scratch" \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DevicePollingOverlap passed' "$scratch/log"
# Exact udisksctl sequence: Phase 1 mount, Phase 2 unmount, Phase 3 mount,
# Phase 4 unmount+power-off (USB), Phase 7 unmount+power-off (BackupUSB).
# Phase 5 swapped device must NOT appear in udisksctl calls before Phase 7.
mount_count=$(grep -c '^unmounted|mount --block-device /dev/sdb1 --no-user-interaction$' "$scratch/udisks.log")
[ "$mount_count" -eq 2 ]
unmount_usb_count=$(grep -c '^mounted|unmount --block-device /dev/sdb1 --no-user-interaction$' "$scratch/udisks.log")
[ "$unmount_usb_count" -eq 2 ]
eject_usb_count=$(grep -c 'power-off --block-device /dev/sdb --no-user-interaction$' "$scratch/udisks.log")
[ "$eject_usb_count" -eq 2 ]
grep -q '^swapped_mounted|unmount --block-device /dev/sdb1 --no-user-interaction$' "$scratch/udisks.log"

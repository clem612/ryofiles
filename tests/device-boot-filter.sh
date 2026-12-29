#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise RF-QA-024 in the real QML window and Go backend: hide /boot, /efi,
# and dedicated boot partition types in the sidebar while keeping full
# partition safety checks for mount, unmount, and eject.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,media/USB,media/VTOYEFI,media/Data,tools}
chmod 700 "$scratch/runtime"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' \
    "$scratch/home/Documents" "$scratch/home/Documents" > "$scratch/config/ryofiles/session.json"
echo initial > "$scratch/state"

cat > "$scratch/tools/lsblk" << EOF
#!/bin/sh
state=\$(cat "$scratch/state" 2>/dev/null || echo initial)
if [ "\$state" = "sdb_ejected" ]; then
  cat <<'JSON'
{"blockdevices":[
  {"name":"nvme0n1","type":"disk","rm":false,"hotplug":false,"children":[
    {"name":"nvme0n1p1","label":"BOOT","type":"part","fstype":"ext4","mountpoint":"/boot","mountpoints":["/boot"],"parttype":"0x83"},
    {"name":"nvme0n1p2","label":"EFI","type":"part","fstype":"vfat","mountpoint":"/efi","mountpoints":["/efi"],"parttype":"0x83"},
    {"name":"nvme0n1p3","type":"part","fstype":"ext4","mountpoint":"/","mountpoints":["/"]},
    {"name":"nvme0n1p4","type":"part","fstype":"ntfs","mountpoint":null}
  ]},
  {"name":"sdc","type":"disk","rm":true,"hotplug":true,"children":[
    {"name":"sdc1","label":"Data","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Data","mountpoints":["$scratch/media/Data"],"parttype":"0x83"},
    {"name":"sdc2","label":"USBBOOT","type":"part","fstype":"ext4","mountpoint":"/boot","mountpoints":["/boot"],"parttype":"0x83"}
  ]}
]}
JSON
else
  cat <<'JSON'
{"blockdevices":[
  {"name":"nvme0n1","type":"disk","rm":false,"hotplug":false,"children":[
    {"name":"nvme0n1p1","label":"BOOT","type":"part","fstype":"ext4","mountpoint":"/boot","mountpoints":["/boot"],"parttype":"0x83"},
    {"name":"nvme0n1p2","label":"EFI","type":"part","fstype":"vfat","mountpoint":"/efi","mountpoints":["/efi"],"parttype":"0x83"},
    {"name":"nvme0n1p3","type":"part","fstype":"ext4","mountpoint":"/","mountpoints":["/"]},
    {"name":"nvme0n1p4","type":"part","fstype":"ntfs","mountpoint":null}
  ]},
  {"name":"sdb","type":"disk","rm":true,"hotplug":true,"children":[
    {"name":"sdb1","label":"USB","type":"part","fstype":"exfat","mountpoint":"$scratch/media/USB","mountpoints":["$scratch/media/USB"],"parttype":"0x7"},
    {"name":"sdb2","label":"VTOYEFI","type":"part","fstype":"vfat","mountpoint":"$scratch/media/VTOYEFI","mountpoints":["$scratch/media/VTOYEFI"],"parttype":"0xef"}
  ]},
  {"name":"sdc","type":"disk","rm":true,"hotplug":true,"children":[
    {"name":"sdc1","label":"Data","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Data","mountpoints":["$scratch/media/Data"],"parttype":"0x83"},
    {"name":"sdc2","label":"USBBOOT","type":"part","fstype":"ext4","mountpoint":"/boot","mountpoints":["/boot"],"parttype":"0x83"}
  ]}
]}
JSON
fi
EOF
cat > "$scratch/tools/udisksctl" << EOF
#!/bin/sh
echo "\$@" >> "$scratch/udisks.log"
if [ "\$1" = "power-off" ] && [ "\$3" = "/dev/sdb" ]; then
  echo sdb_ejected > "$scratch/state"
fi
exit 0
EOF
chmod 755 "$scratch/tools/lsblk" "$scratch/tools/udisksctl"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DeviceBootFilter.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.lsblkBin=$scratch/tools/lsblk -X main.udisksctlBin=$scratch/tools/udisksctl" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DeviceBootFilter passed' "$scratch/log"
! grep -q 'TypeError\|ReferenceError' "$scratch/log"
grep -q '^unmount --block-device /dev/sdb1 --no-user-interaction$' "$scratch/udisks.log"
grep -q '^unmount --block-device /dev/sdb2 --no-user-interaction$' "$scratch/udisks.log"
grep -q '^power-off --block-device /dev/sdb --no-user-interaction$' "$scratch/udisks.log"
! grep -q 'nvme0n1\|/dev/sdc' "$scratch/udisks.log"

#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise multi-partition drive eject and single-partition unmount against
# active tabs, nested folders, inactive background tabs, and unrelated drives.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,media/USB,media/Other/photos,media/Backup/work,tools}
chmod 700 "$scratch/runtime"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' \
    "$scratch/home/Documents" "$scratch/home/Documents" > "$scratch/config/ryofiles/session.json"
printf 'hello\n' > "$scratch/home/Documents/doc.txt"
printf 'usb\n' > "$scratch/media/USB/usb.txt"
printf 'pic\n' > "$scratch/media/Other/photos/pic.jpg"
printf 'work\n' > "$scratch/media/Backup/work/note.txt"
echo both_mounted > "$scratch/state"

cat > "$scratch/tools/lsblk" << EOF
#!/bin/sh
state=\$(cat "$scratch/state" 2>/dev/null || echo both_mounted)
case "\$state" in
  sdb1_unmounted)
    cat <<'JSON'
{"blockdevices":[{"name":"sda","type":"disk","rm":false,"hotplug":false,"fstype":null,"children":[{"name":"sda1","label":"Backup","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Backup","size":"500G"}]},{"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[{"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":null,"size":"8G"},{"name":"sdb2","label":"Other","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Other","size":"16G"}]}]}
JSON
    ;;
  sdb_ejected)
    cat <<'JSON'
{"blockdevices":[{"name":"sda","type":"disk","rm":false,"hotplug":false,"fstype":null,"children":[{"name":"sda1","label":"Backup","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Backup","size":"500G"}]}]}
JSON
    ;;
  *)
    cat <<'JSON'
{"blockdevices":[{"name":"sda","type":"disk","rm":false,"hotplug":false,"fstype":null,"children":[{"name":"sda1","label":"Backup","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Backup","size":"500G"}]},{"name":"sdb","type":"disk","rm":true,"hotplug":true,"fstype":null,"children":[{"name":"sdb1","label":"USB","type":"part","fstype":"vfat","mountpoint":"$scratch/media/USB","size":"8G"},{"name":"sdb2","label":"Other","type":"part","fstype":"ext4","mountpoint":"$scratch/media/Other","size":"16G"}]}]}
JSON
    ;;
esac
EOF
cat > "$scratch/tools/udisksctl" << EOF
#!/bin/sh
echo "\$@" >> "$scratch/udisks.log"
case "\$1" in
  mount)
    if [ "\$3" = "/dev/sdb1" ]; then
      echo both_mounted > "$scratch/state"
    fi
    ;;
  unmount)
    if [ "\$3" = "/dev/sdb1" ]; then
      echo sdb1_unmounted > "$scratch/state"
    fi
    ;;
  power-off)
    echo sdb_ejected > "$scratch/state"
    ;;
esac
exit 0
EOF
chmod 755 "$scratch/tools/lsblk" "$scratch/tools/udisksctl"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DeviceEject.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.lsblkBin=$scratch/tools/lsblk -X main.udisksctlBin=$scratch/tools/udisksctl" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    EJECT_TEST_ROOT="$scratch" \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DeviceEject passed' "$scratch/log"
grep -q '^unmount --block-device /dev/sdb1 --no-user-interaction$' "$scratch/udisks.log"
grep -q '^unmount --block-device /dev/sdb2 --no-user-interaction$' "$scratch/udisks.log"
grep -q '^power-off --block-device /dev/sdb --no-user-interaction$' "$scratch/udisks.log"

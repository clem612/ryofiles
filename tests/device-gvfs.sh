#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise RF-QA-025 in the real QML window and Go backend: GVfs phone storage
# rows appear beside local devices, open and refresh, offer explicit permanent
# deletion, and disconnect without being treated as block devices.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
cleanup() {
    chmod -R u+rwX -- "$scratch"
    rm -rf -- "$scratch"
}
trap cleanup EXIT
mkdir -p "$scratch"/{backend,config,cache,runtime,home/Documents,tools,gvfs}
chmod 700 "$scratch/runtime" "$scratch/gvfs"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' \
    "$scratch/home/Documents" "$scratch/home/Documents" > "$scratch/config/ryofiles/session.json"

# The fixture starts as a connected but unmounted phone. A fake pinned gio
# reports the volume and creates the storage tree only when the backend asks
# to mount it, proving the unmounted discovery path end to end.
mkdir -p "$scratch/template/mtp:host=Phone 2/Internal shared storage/DCIM" \
    "$scratch/template/mtp:host=Phone 2/Internal shared storage/Old Folder" \
    "$scratch/template/mtp:host=Phone 2/SD card/photos"
printf 'note\n' > "$scratch/template/mtp:host=Phone 2/Internal shared storage/note.txt"
printf 'old\n' > "$scratch/template/mtp:host=Phone 2/Internal shared storage/Old Folder/old.txt"
printf 'photo\n' > "$scratch/template/mtp:host=Phone 2/Internal shared storage/DCIM/photo.jpg"
printf 'card\n' > "$scratch/template/mtp:host=Phone 2/SD card/card.txt"
printf 'pic\n' > "$scratch/template/mtp:host=Phone 2/SD card/photos/pic.jpg"
mkdir -p "$scratch/gvfs/smb:server/share"
touch "$scratch/gio-connected" "$scratch/monitor-events"

cat > "$scratch/tools/lsblk" << 'EOF'
#!/bin/sh
cat <<'JSON'
{"blockdevices":[{"name":"sda","type":"disk","rm":false,"hotplug":false,"children":[{"name":"sda1","label":"Files","type":"part","fstype":"ext4","mountpoint":"/","mountpoints":["/"],"size":"100G"}]}]}
JSON
EOF
cat > "$scratch/tools/udisksctl" << EOF
#!/bin/sh
echo "\$@" >> "$scratch/udisks.log"
exit 0
EOF
cat > "$scratch/tools/gio" << 'EOF'
#!/bin/sh
base="${GVFS_TEST_ROOT:?}"
root="$base/gvfs"
template="$base/template"
phone="$root/mtp:host=Phone 2"
connected="$base/gio-connected"
log="$base/gio-mounts.log"
if [ "$1" = "mount" ] && [ "$2" = "-li" ]; then
    if [ ! -e "$connected" ]; then
        exit 0
    fi
    cat <<'OUT'
Volume(0): Phone 2
  Type: GProxyVolume (GProxyVolumeMonitorMTP)
  activation_root=mtp://Phone%202/
  can_mount=1
OUT
    if [ -d "$phone" ]; then
        cat <<'OUT'
  Mount(0): Phone 2 -> mtp://Phone%202/
    Type: GProxyShadowMount (GProxyVolumeMonitorMTP)
Mount(1): mtp -> mtp://Phone%202/
  Type: GDaemonMount
OUT
    fi
    exit 0
fi
if [ "$1" = "mount" ] && [ "$2" = "--" ]; then
    printf '%s\n' "$3" >> "$log"
    if [ "$3" != "mtp://Phone%202/" ] || [ -d "$phone" ] || [ ! -e "$connected" ]; then
        exit 2
    fi
    mkdir -p "$root"
    cp -R "$template/mtp:host=Phone 2" "$root/"
    exit 0
fi
if [ "$1" = "mount" ] && [ "$2" = "-o" ]; then
    printf 'Monitoring events. Press Ctrl+C to quit.\n'
    state=""
    while :; do
        if [ ! -e "$connected" ]; then
            now="absent"
        elif [ -d "$phone" ]; then
            now="mounted"
        else
            now="connected"
        fi
        if [ "$now" != "$state" ]; then
            state="$now"
            if [ -e "$base/monitor-events" ]; then
                case "$now" in
                    connected) printf '%s\n' "Volume added:       'Phone 2'" "  Volume(0): Phone 2" "    activation_root=mtp://Phone%202/" "    can_mount=1" "" ;;
                    mounted) printf "Mount added:        'Phone 2'\n" ;;
                    absent) printf "Volume removed:     'Phone 2'\n" ;;
                esac
            fi
        fi
        sleep 0.05
    done
fi
exit 1
EOF
chmod 755 "$scratch/tools/lsblk" "$scratch/tools/udisksctl" "$scratch/tools/gio"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/DeviceGvfs.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build \
    -ldflags "${RYOFILES_LDFLAGS:-} -X main.lsblkBin=$scratch/tools/lsblk -X main.udisksctlBin=$scratch/tools/udisksctl -X main.gioBin=$scratch/tools/gio -X main.gvfsRootOverride=$scratch/gvfs" \
    -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    GVFS_TEST_ROOT="$scratch" \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"

grep -q 'DeviceGvfs passed' "$scratch/log"
! grep -q 'TypeError\|ReferenceError' "$scratch/log"
if [ -s "$scratch/udisks.log" ]; then
    echo "udisksctl ran for phone storage:" >&2
    cat "$scratch/udisks.log" >&2
    exit 1
fi

#!/usr/bin/env bash
# Install Ryofiles from this checkout: check tools, build the backend, add a
# desktop entry that points at this folder, and refresh the desktop database.
set -euo pipefail

script="$(readlink -f -- "$0")"
here="$(cd "$(dirname "$script")" && pwd)"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"

# Each required command maps to its Arch package. Only missing ones are shown.
need=()
for pair in "qs:quickshell" "go:go" "gio:glib2" "flock:util-linux"; do
    cmd="${pair%%:*}"
    pkg="${pair##*:}"
    command -v "$cmd" >/dev/null 2>&1 || need+=("$pkg")
done
if [ "${#need[@]}" -gt 0 ]; then
    echo "Install the missing tools, then run ./install.sh again:" >&2
    echo "sudo pacman -S --needed ${need[*]}" >&2
    exit 1
fi

echo "Building the backend..."
(cd "$here/backend" && go build -o ryofiles-backend .)

mkdir -p "$apps" "$HOME/.local/bin"
ln -sfn "$here/ryoku-ryofiles-lock" "$HOME/.local/bin/ryoku-ryofiles-lock"

qs_bin="$(command -v qs)"
if command -v ryoku-summon >/dev/null 2>&1; then
    launch="ryoku-summon \"Ryofiles\" \"$here/ryoku-ryofiles-lock\""
else
    launch="\"$here/ryoku-ryofiles-lock\""
fi

cat > "$apps/ryofiles.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Ryofiles
GenericName=File Manager
Comment=Browse files and places in the Ryoku style
Exec=$launch $qs_bin -p "$here/quickshell"
Terminal=false
Icon=ryofiles
Categories=Utility;FileManager;System;
Keywords=file;manager;browser;files;folders;ryoku;
EOF
chmod 644 "$apps/ryofiles.desktop"

if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$apps" >/dev/null 2>&1 || true
fi

echo "Installed Ryofiles from $here."
echo "Open your app menu and search for Ryofiles."

#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Install Ryofiles from this checkout: check tools, build the backend (or, on
# NixOS, the flake package), add a desktop entry that points at this folder,
# and refresh the desktop database.
set -euo pipefail

script="$(readlink -f -- "$0")"
here="$(cd "$(dirname "$script")" && pwd)"
data="${XDG_DATA_HOME:-}"
[[ $data = /* ]] || data="$HOME/.local/share"
apps="$data/applications"
if [[ $# -gt 1 || ( $# -eq 1 && $1 != --adaptive-icon ) ]]; then
    echo "usage: ./install.sh [--adaptive-icon]" >&2
    exit 2
fi

if [ -e /etc/NIXOS ]; then
    # Keep the user command and desktop entry on the same Nix GC root.
    binary="$here/.nix-ryofiles/bin/ryofiles"
    command_path="$HOME/.local/bin/ryofiles"
    if [[ -e $command_path || -L $command_path ]] && [[ $(readlink -- "$command_path" || :) != "$binary" ]]; then
        echo "A different Ryofiles launcher already exists at $command_path." >&2
        exit 1
    fi
    if [[ -L $apps/ryofiles.desktop ]] || { [[ -e $apps/ryofiles.desktop ]] &&
        ! grep -Fq -- "\"$binary\"" "$apps/ryofiles.desktop"; }; then
        echo "A different Ryofiles desktop entry already exists at $apps/ryofiles.desktop." >&2
        exit 1
    fi
    "$here/nix/build-desktop.sh"
    [[ -x $binary ]] || exit 1
    mkdir -p "$HOME/.local/bin"
    if [[ ! -L $command_path ]]; then ln -sT -- "$binary" "$command_path"; fi
    target="\"$binary\""
else
    # Each required command maps to its Arch package. Only missing ones are
    # shown.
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
    (cd "$here/backend" && go build -buildmode=pie -trimpath -o ryofiles-backend .)

    echo "Building the updater..."
    (cd "$here/updater" && go build -buildmode=pie -trimpath -o ryofiles-updater .)

    mkdir -p "$HOME/.local/bin"
    ln -sfn "$here/ryoku-ryofiles-lock" "$HOME/.local/bin/ryoku-ryofiles-lock"
    target="\"$here/ryoku-ryofiles-lock\" $(command -v qs) -p \"$here/quickshell\" --"
fi

mkdir -p "$apps"
cat > "$apps/ryofiles.desktop" <<EOF
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

[Desktop Entry]
Type=Application
Name=Ryofiles
GenericName=File Manager
Comment=Browse files and places in the Ryoku style
Exec=$target %F
MimeType=inode/directory;
Terminal=false
Icon=ryofiles
Categories=System;FileTools;FileManager;
Keywords=file;manager;browser;files;folders;ryoku;
EOF
chmod 644 "$apps/ryofiles.desktop"

install -Dm644 "$here/assets/ryofiles.png" "$data/icons/hicolor/256x256/apps/ryofiles.png"
"$here/packaging/icons/install.sh" "$here/assets/icons" "$@"

if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$apps" >/dev/null 2>&1 || true
fi

echo "Installed Ryofiles from $here."
echo "Open your app menu and search for Ryofiles."

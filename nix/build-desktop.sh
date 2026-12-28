#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Build only Ryofiles against the installed Ryoku QML modules, using the
# checkout's locked Quickshell. No fallback to rebuilding the desktop, even
# when an input is missing from the local store.
set -euo pipefail
cd "$(dirname "$(readlink -f -- "$0")")/.."
if (( $# > 1 )) || [[ $# == 1 && $1 != --dry-run ]]; then
    echo "usage: nix/build-desktop.sh [--dry-run]" >&2
    exit 2
fi
system=$(readlink -e /run/current-system/sw)
qs=$(readlink -e "$system/bin/qs" || :)
qml=$(readlink -e "$system/lib/qt-6/qml/Lithic/qmldir" || :)
root=${qml%/lib/qt-6/qml/Lithic/qmldir}
if [[ ! $qs =~ ^/nix/store/[^/]+/bin/qs$ || ! -x $qs ||
      ! $root =~ ^/nix/store/[^/]+$ || ! -f $root/lib/qt-6/qml/Ryoku/Ui/qmldir ]]; then
    echo "The current NixOS generation needs Quickshell and the Ryoku QML runtime." >&2
    exit 1
fi

# A Git flake omits new source files until they are staged. Build a path flake
# containing working sources, excluding .git and old Go binaries, with the
# checkout's locked inputs so the build stays on the pinned nixpkgs and Ryoku.
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
src="$scratch/src"
mkdir -p "$src"
cp -a --parents nix/{desktop,package}.nix \
    backend/{*.go,go.mod,go.sum} updater/{*.go,go.mod,CHANNEL} quickshell \
    assets/{icons,ryofiles.png} LICENSE NOTICE VERSION third_party/go/LICENSE \
    ryoku-ryofiles-lock ryofiles.desktop run.sh flake.nix flake.lock "$src"

export NIX_PATH='' LC_ALL=C NO_COLOR=1
nx=(nix --extra-experimental-features 'nix-command flakes' --offline
    --option allow-import-from-derivation false --log-format raw)
export RYOFILES_QML_ROOT="$root"
drv=$("${nx[@]}" eval --impure --file "$src/nix/desktop.nix" \
    --no-write-lock-file --raw)
[[ $drv =~ ^/nix/store/[a-z0-9]{32}-ryofiles-[0-9]+\.[0-9]+\.[0-9]+\.drv$ ]] || exit 1

# Check the exact derivation we will build. Refuse unknown plan formats
# and unrelated builds. Nix's JSON output lists only the final outputs.
build=("${nx[@]}" build "$drv^out" --max-jobs 1 --cores 1)
if ! "${build[@]}" --dry-run --no-link 2>"$scratch/plan"; then
    head -20 "$scratch/plan" >&2
    exit 1
fi
head -10 "$scratch/plan"
mapfile -t plan < "$scratch/plan"
if (( ${#plan[@]} == 0 )); then
    [[ -x $(nix-store -q --outputs "$drv")/bin/ryofiles ]] || exit 1
    echo "Ryofiles is already built."
else
    count=$((${#plan[@]} - 1))
    header="these $count derivations will be built:"
    if (( count == 1 )); then header="this derivation will be built:"; fi
    if (( count < 1 || count > 4 )) || [[ ${plan[0]} != "$header" || ${plan[-1]} != "  $drv" ]]; then
        echo "Stopped before building. Expected only Ryofiles and its helpers. See README.md under NixOS." >&2
        exit 1
    fi
    version=${drv##*-ryofiles-}
    version=${version%.drv}
    for item in "${plan[@]:1}"; do
        if [[ $item =~ ^'  '/nix/store/[a-z0-9]{32}-ryofiles-(.*)\.drv$ ]]; then
            case ${BASH_REMATCH[1]} in
                qs|"$version"|"updater-$version"|"$version-go-modules") continue ;;
            esac
        fi
        echo "Stopped before building an unexpected dependency." >&2
        exit 1
    done
fi
if [[ ${1:-} != --dry-run ]]; then
    "${build[@]}" --out-link "$PWD/.nix-ryofiles"
fi

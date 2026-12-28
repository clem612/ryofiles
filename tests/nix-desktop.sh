#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Simulate Nix's dry-run plans. Never run a real build or touch a user profile.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
if [[ ! -x /run/current-system/sw/bin/qs || ! -f /run/current-system/sw/lib/qt-6/qml/Lithic/qmldir ]]; then
    echo "Skipping the NixOS desktop fixture outside Ryoku."
    exit 0
fi
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/bin"
export PATH="$scratch/bin:$PATH" HOME="$scratch/home" XDG_DATA_HOME="$scratch/data"
export fixture="$scratch"
drv="/nix/store/00000000000000000000000000000000-ryofiles-$(cat VERSION).drv"
export drv
cat > "$scratch/bin/nix" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
[[ " $* " == *" --offline "* ]]
if [[ " $* " == *" eval "* ]]; then
    while [[ $1 != --file ]]; do shift; done
    src=$(dirname "$(dirname "$2")")
    [[ -f $src/backend/transfer.go && -f $src/quickshell/ConfirmationPaths.qml ]]
    cmp updater/CHANNEL "$src/updater/CHANNEL"
    [[ ! -e $src/.git && ! -e $src/backend/ryofiles-backend && ! -e $src/updater/ryofiles-updater ]]
    echo "$drv"
    exit 0
fi
[[ " $* " == *" build $drv^out --max-jobs 1 --cores 1 "* ]]
if [[ " $* " == *" --dry-run "* ]]; then
    cat "$fixture/plan" >&2
else
    touch "$fixture/built"
fi
FAKE
chmod +x "$scratch/bin/nix"
printf 'this derivation will be built:\n  %s\n' "$drv" > "$scratch/plan"
nix/build-desktop.sh --dry-run
[[ ! -e $scratch/built ]]
nix/build-desktop.sh
[[ -f $scratch/built ]]
rm "$scratch/built"
for bad in qtbase ryoku-lithic ryofiles-unknown; do
    printf 'these 2 derivations will be built:\n  /nix/store/00000000000000000000000000000000-%s.drv\n  %s\n' "$bad" "$drv" > "$scratch/plan"
    if nix/build-desktop.sh >"$scratch/log" 2>&1; then exit 1; fi
    grep -q 'Stopped before building' "$scratch/log"
    [[ ! -e $scratch/built ]]
done
echo 'NixOS desktop build guard passed.'

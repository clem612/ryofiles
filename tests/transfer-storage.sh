#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Drive the real backend with a small, disposable second filesystem. No
# desktop, writable host directory or physical removable device is exposed.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
if [[ -n ${RYOFILES_TEST_BACKEND:-} ]]; then
    cp -- "$RYOFILES_TEST_BACKEND" "$scratch/backend"
else
    (cd backend && CGO_ENABLED=0 go build -trimpath -buildmode=pie -o "$scratch/backend" .)
fi

binds=(--ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64)
tools=/usr/bin
shell=/bin/bash
if [[ -e /etc/NIXOS ]]; then
    # Bind only the store closure of the test commands. Keep the actual
    # home, other mounts and the rest of the host outside the namespace.
    binds=()
    roots=()
    tools=
    for name in bash mkdir find jq; do
        path=$(readlink -e "/run/current-system/sw/bin/$name")
        root=${path%/bin/*}
        [[ $root =~ ^/nix/store/[^/]+$ ]]
        roots+=("$root")
        tools=${tools:+$tools:}$root/bin
    done
    shell="${roots[0]}/bin/bash"
    # A PIE backend can use a different glibc from the host's shell.
    loader=$(LC_ALL=C readelf -l "$scratch/backend" | sed -n 's/.*Requesting program interpreter: \(.*\)\]/\1/p')
    if [[ $loader =~ ^(/nix/store/[^/]+)/lib(64)?/[^/]+$ ]]; then
        roots+=("${BASH_REMATCH[1]}")
    fi
    nix-store -qR "${roots[@]}" > "$scratch/paths"
    while read -r path; do
        binds+=(--ro-bind "$path" "$path")
    done < "$scratch/paths"
fi

bwrap --unshare-all --new-session --die-with-parent --clearenv \
    "${binds[@]}" \
    --ro-bind "$scratch/backend" /backend --dev /dev --proc /proc \
    --tmpfs /tmp --tmpfs /home --size 1048576 --tmpfs /small \
    --setenv HOME /home/test --setenv LANG C.UTF-8 --setenv PATH "$tools" \
    -- "$shell" -euo pipefail <<'CHECK'
mkdir -m 700 "$HOME"
[[ $(stat -c %d "$HOME") != "$(stat -c %d /small)" ]]
dd if=/dev/zero of="$HOME/payload" bs=1048576 count=3 status=none
printf 'keep this destination' > /small/payload
sha256sum "$HOME/payload" /small/payload > /tmp/originals
for cmd in copy move; do
    printf '{"id":1,"cmd":"%s","path":"/home/test/payload","target":"/small","conflict":"replace"}\n' "$cmd" |
        /backend | jq -e '.ok == false and .error == "Not enough space on the destination"'
    sha256sum -c /tmp/originals
    [[ $(find /small -mindepth 1 -printf '%f\n') == payload ]]
done
printf 'small enough' > "$HOME/small-file"
printf '{"id":2,"cmd":"move","path":"/home/test/small-file","target":"/small"}\n' |
    /backend | jq -e '.ok and .crossDevice == true and .result == "/small/small-file"'
[[ ! -e "$HOME/small-file" && $(cat /small/small-file) == 'small enough' ]]
sha256sum -c /tmp/originals

# This filesystem can store one payload, but cannot fit two separate copies.
mkdir -p "$HOME/links/nested"
dd if=/dev/zero of="$HOME/links/a" bs=65536 count=10 status=none
ln "$HOME/links/a" "$HOME/links/nested/b"
ln "$HOME/links/a" "$HOME/outside"
printf '{"id":3,"cmd":"move","path":"/home/test/links","target":"/small"}\n' |
    /backend | jq -e '.ok and .crossDevice and .result == "/small/links"'
[[ ! -e "$HOME/links" && /small/links/a -ef /small/links/nested/b ]]
[[ $(stat -c %h /small/links/a) == 2 && $(stat -c %h "$HOME/outside") == 1 ]]
printf updated > /small/links/a
[[ $(cat /small/links/nested/b) == updated && $(stat -c %s "$HOME/outside") == 655360 ]]

# Actual ENOSPC on the first linked file must leave the entire source in place.
mkdir "$HOME/oversize"
ln "$HOME/payload" "$HOME/oversize/a"
ln "$HOME/payload" "$HOME/oversize/b"
printf '{"id":4,"cmd":"move","path":"/home/test/oversize","target":"/small"}\n' |
    /backend | jq -e '.ok == false and .error == "Not enough space on the destination"'
[[ "$HOME/oversize/a" -ef "$HOME/oversize/b" && "$HOME/oversize/a" -ef "$HOME/payload" ]]
[[ ! -e /small/oversize && -z $(find /small -name '.ryofiles-*' -print -quit) ]]
sha256sum -c /tmp/originals
CHECK
echo 'Low-space Copy, Replace, and cross-device Move including hard links passed.'

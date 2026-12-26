#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# The only network-capable step of a release build. Pack exactly one Git tree.
set -euo pipefail
umask 022
here=$(cd -- "$(dirname -- "$0")/.." && pwd -P)
source "$here/packaging/staging.sh"
cd "$here"
commit=$(git rev-parse --verify --end-of-options "${1:-HEAD}^{commit}")
version=$(git show "$commit:VERSION")
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid release VERSION." >&2; exit 1; }
epoch=$(git show -s --format=%ct "$commit")
name="ryofiles-$version"
archive="$name-source.tar.gz"
prepare_dist "$here"
work=$(mktemp -d "$here/dist/.source.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
git archive --prefix="$name/" "$commit" | tar -xC "$work"
printf '%s\n' "$commit" > "$work/$name/REVISION"
printf '%s\n' "$epoch" > "$work/$name/SOURCE_DATE_EPOCH"

export GOTOOLCHAIN=local GOWORK=off GOFLAGS='' GOENV=off
for module in backend updater; do
    (
        cd "$work/$name/$module"
        # Download and verify against the committed module inputs. Refuse any
        # change Go needed to make to those inputs while resolving the graph.
        module_inputs() {
            sha256sum go.mod
            if [[ -f go.sum ]]; then sha256sum go.sum; fi
        }
        before=$(module_inputs)
        go mod download
        go mod vendor
        go mod verify
        if [[ "$(module_inputs)" != "$before" ]]; then
            echo "Vendoring changed the committed $module module inputs." >&2
            exit 1
        fi
    )
done

tar --sort=name --owner=0 --group=0 --numeric-owner --mode='u+rwX,go+rX,go-w' \
    --mtime="@$epoch" -C "$work" -cf - "$name" | gzip -n9 > "$work/$archive"
(cd "$work" && sha256sum "$archive" > "$archive.sha256")
mv -fT -- "$work/$archive" "$here/dist/$archive"
mv -fT -- "$work/$archive.sha256" "$here/dist/$archive.sha256"
echo "Built $here/dist/$archive from $commit."

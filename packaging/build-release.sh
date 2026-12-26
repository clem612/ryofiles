#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Build the binary asset from the same source asset attached to the release.
set -euo pipefail
umask 022
here=$(cd -- "$(dirname -- "$0")/.." && pwd -P)
cd "$here"
commit=$(git rev-parse --verify --end-of-options "${1:-HEAD}^{commit}")
packaging/make-source.sh "$commit"
version=$(git show "$commit:VERSION")
name="ryofiles-$version"
archive="$name-source.tar.gz"
cd dist
sha256sum --check --strict "$archive.sha256"
work=$(mktemp -d "$PWD/.release.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
tar -xzf "$archive" -C "$work"
[[ "$(cat "$work/$name/REVISION")" == "$commit" ]]
SOURCE_DATE_EPOCH=$(git -C "$here" show -s --format=%ct "$commit")
export SOURCE_DATE_EPOCH
[[ "$(cat "$work/$name/SOURCE_DATE_EPOCH")" == "$SOURCE_DATE_EPOCH" ]]
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=-mod=vendor GOENV=off
export GOPROXY=off GOSUMDB=off GOVCS='*:off' CGO_ENABLED=0
export GOMODCACHE="$work/modcache" GOCACHE="$work/buildcache"
"$work/$name/package.sh" --tarball
binary="$name-$(uname -m).tar.gz"
(cd "$work/$name/dist" && sha256sum --check --strict "$binary.sha256")
mv -fT -- "$work/$name/dist/$binary" "$here/dist/$binary"
mv -fT -- "$work/$name/dist/$binary.sha256" "$here/dist/$binary.sha256"

#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Prepare a testing release. Merging the version bump into unstable
# makes .github/workflows/release.yml publish the pre-release tarball.
#
#   ./scripts/release.sh 0.36.2
#   ./scripts/release.sh 0.36.2 --push
#
#   ./scripts/release.sh 2.0.0 --stable
#
# --stable always starts a separate review branch. A merge to main does
# not publish it. Only an explicit --push sends a branch to the remote.
set -euo pipefail

script="$(readlink -f -- "$0")"
root="$(cd "$(dirname "$script")/.." && pwd)"
push=0
stable=0

if [ $# -eq 0 ]; then
    echo "usage: $0 VERSION [--stable] [--push]" >&2
    exit 2
fi
version="$1"
shift
while [ $# -gt 0 ]; do
    case "$1" in
        --push) push=1; shift ;;
        --stable) stable=1; shift ;;
        *) echo "usage: $0 VERSION [--stable] [--push]" >&2; exit 2 ;;
    esac
done

if ! [[ "$version" =~ ^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$ ]]; then
    echo "version must be MAJOR.MINOR.PATCH, got: $version" >&2
    exit 1
fi

branch="$(git -C "$root" branch --show-current)"
if [[ -z "$branch" || "$branch" = main ]]; then
    echo "Start a release from unstable or a reviewed topic branch." >&2
    exit 1
fi

if git -C "$root" show-ref --verify --quiet "refs/tags/v$version"; then
    echo "v$version is already used. Each release needs its own version." >&2
    exit 1
fi

current="$(tr -d '[:space:]' < "$root/VERSION")"
if [ "$version" = "$current" ]; then
    echo "VERSION already reads $version" >&2
    exit 1
fi
if [ "$(printf '%s\n%s\n' "$current" "$version" | sort -V | tail -n 1)" != "$version" ]; then
    echo "refusing to go backwards from $current to $version" >&2
    exit 1
fi

if [ -n "$(git -C "$root" status --porcelain)" ]; then
    echo "the worktree has changes; commit or stash them before a release bump" >&2
    exit 1
fi

files=(VERSION quickshell/Singletons/Config.qml CHANGELOG.md)
if (( stable )); then
    branch="release/stable-v$version"
    git -C "$root" switch -c "$branch"
    printf 'stable\n' > "$root/updater/CHANNEL"
    files+=(updater/CHANNEL)
elif ! cmp -s "$root/updater/CHANNEL" <(printf 'unstable\n'); then
    echo "Testing releases must start from the unstable channel." >&2
    exit 1
elif [[ "$branch" = unstable && "$push" = 1 ]]; then
    branch="release/v$version"
    git -C "$root" switch -c "$branch"
fi

printf '%s\n' "$version" > "$root/VERSION"
sed -i "s/readonly property string version: \"[0-9][0-9.]*\"/readonly property string version: \"$version\"/" \
    "$root/quickshell/Singletons/Config.qml"
node "$root/quickshell/lib/version.test.mjs"

echo "Ryofiles $current -> $version."
echo "On a NixOS install, ./install.sh rebuilds the flake package."
if [ "$push" -eq 1 ]; then
    git -C "$root" add "${files[@]}"
    git -C "$root" commit -m "[release] ryofiles: bump to $version"
    git -C "$root" push --set-upstream origin "HEAD:refs/heads/$branch"
else
    if [[ "$branch" = unstable ]]; then
        echo "  git switch -c release/v$version"
    fi
    echo "  git add ${files[*]}"
    echo "  git commit -m \"[release] ryofiles: bump to $version\""
    echo "  git push --set-upstream origin HEAD"
fi
if (( stable )); then
    echo "Open a pull request into main. After review and merge, manually prepare the stable draft for $version."
else
    echo "Open a pull request into unstable. Merging it publishes v$version as a pre-release once the tests pass."
fi

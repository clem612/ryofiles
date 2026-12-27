#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Build a fork-style experimental source snapshot without bumping VERSION.
#
#   ./scripts/experimental-release.sh
#   ./scripts/experimental-release.sh --revision 232 --push
#
# Without --push, only dist/ryofiles-<VERSION>.r<N>.tar.gz is written and
# nothing in Git or GitHub changes. With --push, the script creates and pushes
# the lightweight tag v<VERSION>.r<N> and publishes a GitHub pre-release with
# gh. The normal updater ignores this tag shape on purpose.
set -euo pipefail

script="$(readlink -f -- "$0")"
root="$(cd "$(dirname "$script")/.." && pwd -P)"
source "$root/packaging/staging.sh"
source "$root/packaging/vendor.sh"
push=0
revision=""
commit_ref="HEAD"
commit_set=0
remote="origin"
repository=""

usage() {
    cat >&2 <<'EOF'
usage: experimental-release.sh [--revision N] [--commit REV] [--remote NAME]
                               [--repository OWNER/REPO] [--push]
EOF
    exit "${1:-2}"
}

while [ $# -gt 0 ]; do
    case "$1" in
        --push) push=1; shift ;;
        --revision)
            [ $# -ge 2 ] || usage
            revision="$2"
            shift 2
            ;;
        --commit)
            [ $# -ge 2 ] || usage
            commit_ref="$2"
            commit_set=1
            shift 2
            ;;
        --remote)
            [ $# -ge 2 ] || usage
            remote="$2"
            shift 2
            ;;
        --repository)
            [ $# -ge 2 ] || usage
            repository="$2"
            shift 2
            ;;
        -h|--help) usage 0 ;;
        *)
            echo "unknown option: $1" >&2
            usage
            ;;
    esac
done

if ! commit="$(git -C "$root" rev-parse --verify --quiet --end-of-options "$commit_ref^{commit}")"; then
    echo "not a commit: $commit_ref" >&2
    exit 1
fi

if [ "$commit_set" -eq 0 ] && [ -n "$(git -C "$root" status --porcelain)" ]; then
    echo "the worktree has changes; commit them or pass --commit COMMIT to release a commit snapshot" >&2
    exit 1
fi

version="$(git -C "$root" show "$commit:VERSION")"
if ! [[ "$version" =~ ^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$ ]]; then
    echo "VERSION must hold MAJOR.MINOR.PATCH, got: $version" >&2
    exit 1
fi

if [ -n "$repository" ] && ! [[ "$repository" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]; then
    echo "repository must be OWNER/REPO, got: $repository" >&2
    exit 1
fi

if [ "$push" -eq 1 ]; then
    if ! push_url="$(git -C "$root" remote get-url --push -- "$remote" 2>/dev/null)"; then
        echo "remote not found: $remote" >&2
        exit 1
    fi
    if [[ "$push_url" =~ ^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)$ ]]; then
        remote_repo="${BASH_REMATCH[2]%.git}"
        if [[ -n "$repository" && "${repository,,}" != "${remote_repo,,}" ]]; then
            echo "The publishing repository does not match remote $remote." >&2
            exit 1
        fi
        repository="$remote_repo"
    elif [ -z "$repository" ]; then
        echo "Use --repository OWNER/REPO for the publishing remote $remote." >&2
        exit 1
    fi
    if ! command -v gh >/dev/null 2>&1; then
        echo "gh is missing from PATH; it is needed for --push" >&2
        exit 1
    fi
fi

require_stage_path "$root/dist"

consider_revision() {
    local number=$1
    if [[ "$number" =~ ^[1-9][0-9]*$ ]] && [ "$number" -gt "$highest" ] 2>/dev/null; then
        highest="$number"
    fi
}

if [ -n "$revision" ]; then
    if ! [[ "$revision" =~ ^[1-9][0-9]*$ ]] || ! [ "$revision" -gt 0 ] 2>/dev/null; then
        echo "revision must be a positive integer, got: $revision" >&2
        exit 1
    fi
else
    highest=0
    while IFS= read -r name; do
        consider_revision "${name##*.r}"
    done < <(git -C "$root" tag -l "v$version.r*")
    for archive in "$root/dist/ryofiles-$version.r"*.tar.gz; do
        number="${archive##*/ryofiles-$version.r}"
        consider_revision "${number%.tar.gz}"
    done

    if [ "$push" -eq 1 ]; then
        if ! remote_tags="$(git -C "$root" ls-remote --tags --refs -- "$push_url" "refs/tags/v$version.r*")"; then
            echo "cannot list tags from remote: $remote" >&2
            exit 1
        fi
        while read -r _ ref; do
            consider_revision "${ref##*.r}"
        done <<< "$remote_tags"
    fi
    revision="$((highest + 1))"
    if [ "$revision" -le 0 ]; then
        echo "No higher snapshot revision fits for version $version." >&2
        exit 1
    fi
fi

tag="v$version.r$revision"
name="ryofiles-$version.r$revision"
archive="$root/dist/$name.tar.gz"
if [[ -e "$archive" || -L "$archive" ]]; then
    echo "Snapshot archive already exists: $archive" >&2
    exit 1
fi
if git -C "$root" rev-parse --verify --quiet "refs/tags/$tag" >/dev/null; then
    echo "tag already exists locally: $tag" >&2
    exit 1
fi
if [ "$push" -eq 1 ]; then
    remote_ref="$(git -C "$root" ls-remote --tags --refs -- "$push_url" "refs/tags/$tag")"
    if [ -n "$remote_ref" ]; then
        echo "tag already exists on $remote: $tag" >&2
        exit 1
    fi
fi

if ! command -v go >/dev/null 2>&1; then
    echo "go is missing from PATH; it is needed to vendor Go modules" >&2
    exit 1
fi

prepare_dist "$root"
build="$(mktemp -d "$root/dist/.experimental.XXXXXXXX")"
trap 'rm -rf -- "$build"' EXIT
git -C "$root" archive --prefix="$name/" "$commit" | tar -xC "$build"
printf '%s\n' "$commit" > "$build/$name/REVISION"
modules=()
for module in backend updater; do
    if [ -f "$build/$name/$module/go.mod" ]; then modules+=("$module"); fi
done
vendor_source_modules "$build/$name" "${modules[@]}"

tar -C "$build" -czf "$build/$name.tar.gz" "$name"
# The archive appears as a whole, and a concurrent run cannot replace it.
ln -T -- "$build/$name.tar.gz" "$archive"
sha="$(sha256sum "$archive" | cut -d' ' -f1)"
title="Ryofiles $version.r$revision (experimental)"

if [ "$push" -eq 0 ]; then
    echo "Prepared $archive"
    echo "  tag: $tag"
    echo "  title: $title"
    echo "  revision: $commit"
    echo "  sha256: $sha"
    echo "Local archive ready to share. Use --push to publish a new revision."
    exit 0
fi

echo "Tagging $commit as $tag and pushing to $remote..."
git -C "$root" tag --no-sign "$tag" "$commit"
git -C "$root" push -- "$push_url" "refs/tags/$tag"

commit_link="[${commit:0:7}](https://github.com/$repository/commit/$commit)"
changelog_link="[changelog](https://github.com/$repository/blob/$commit/CHANGELOG.md)"
body="$(printf 'Ryofiles at %s, packed with its Go modules for Ryoku package builds.\n\nSee the %s for build details.\n\nThis is a pre-alpha experimental build of Ryofiles %s.\n' "$commit_link" "$changelog_link" "$version")"
echo "Publishing experimental pre-release $tag..."
if ! gh release create "$tag" "$archive" --title "$title" --prerelease --latest=false \
    --verify-tag --notes "$body" --repo "$repository"; then
    echo "Tag $tag was pushed to $remote, but publishing the release failed." >&2
    exit 1
fi
echo "Published $title with $name.tar.gz (sha256 $sha)."

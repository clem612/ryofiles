#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# The only step given a release token. Stable ends with a draft for review.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ $GITHUB_EVENT_NAME == push || $GITHUB_EVENT_NAME == workflow_dispatch ]] || exit 1
channel=$(packaging/release-channel.sh)
[[ $(git rev-parse HEAD) == "$GITHUB_SHA" ]] || { echo "The checkout moved." >&2; exit 1; }
git diff --exit-code "$GITHUB_SHA" -- VERSION updater/CHANNEL quickshell/Singletons/Config.qml
version=$(cat VERSION)
tag="v$version"
name="ryofiles-$version"
binary="dist/$name-$(uname -m).tar.gz"
source_archive="dist/$name-source.tar.gz"
assets=("$binary" "$binary.sha256" "$source_archive" "$source_archive.sha256")

# Check the exact files going to GitHub, including both channel markers.
for archive in "$binary" "$source_archive"; do
    (cd dist && sha256sum "${archive#dist/}") | cmp - "$archive.sha256"
done
tar -xOzf "$source_archive" "$name/REVISION" | cmp - <(printf '%s\n' "$GITHUB_SHA")
tar -xOzf "$source_archive" "$name/updater/CHANNEL" | cmp - updater/CHANNEL
tar -xOzf "$binary" "$name/share/ryofiles/CHANNEL" | cmp - updater/CHANNEL
tar -xOzf "$binary" "$name/share/ryofiles/VERSION" | cmp - VERSION

if git rev-parse --verify -q "refs/tags/$tag" >/dev/null &&
   [[ $(git rev-parse "refs/tags/$tag^{commit}") != "$GITHUB_SHA" ]]; then
    echo "The tag already points to a different commit." >&2
    exit 1
fi

prerelease=false
title="Ryofiles $version"
flags=()
if [[ $channel == unstable ]]; then
    prerelease=true
    flags=(--prerelease --latest=false)
    case "$version" in
        0.*) stage=pre-alpha ;;
        1.0.*) stage=alpha ;;
        1.*) stage=beta ;;
        *) stage=testing ;;
    esac
    title+=" ($stage)"
fi

release_info() {
    gh release view "$tag" --json isDraft,isPrerelease,targetCommitish,assets
}
matches_release() {
    jq -e --arg sha "$GITHUB_SHA" --argjson pre "$prerelease" \
        '.targetCommitish == $sha and .isPrerelease == $pre and (.isDraft | type == "boolean")' >/dev/null
}

# A failed lookup must not be treated as permission to create a new draft.
# This job has write access, so GitHub includes unpublished drafts in the list.
tags=$(gh api --paginate 'repos/{owner}/{repo}/releases?per_page=100' --jq '.[].tag_name')
expected=$(
    for file in "${assets[@]}"; do
        digest=$(sha256sum "$file")
        jq -n --arg name "${file##*/}" --arg digest "sha256:${digest%% *}" \
            '{name:$name, state:"uploaded", digest:$digest}'
    done | jq -s .
)
# Only return paths derived from our local manifest. Existing files must
# already match it, including GitHub's reported upload state and digest.
missing_assets() {
    jq -r --argjson expected "$expected" '
        [.assets[] | {name, state, digest}] as $have
        | if ($have - $expected | length) > 0 or ($have | unique | length) != ($have | length)
          then error("Unexpected asset or uploaded SHA-256 mismatch. Kept the draft.")
          else ($expected - $have)[] | "dist/" + .name end'
}

if grep -Fxq "$tag" <<< "$tags"; then
    release=$(release_info)
    if ! matches_release <<< "$release"; then
        echo "The existing release has a different target or channel." >&2
        exit 1
    fi
    if [[ $(jq -r .isDraft <<< "$release") == false ]]; then
        echo "$tag is already published."
        exit 0
    fi
    if [[ $channel == stable ]]; then
        echo "A stable draft already exists. Review it before retrying." >&2
        exit 1
    fi
    # Resume a partial unstable draft without replacing uploaded files.
    missing=$(missing_assets <<< "$release")
    if [[ -n $missing ]]; then
        mapfile -t pending <<< "$missing"
        gh release upload "$tag" "${pending[@]}"
    fi
else
    gh release create "$tag" "${assets[@]}" --target "$GITHUB_SHA" \
        --title "$title" --generate-notes --draft "${flags[@]}"
fi

release=$(release_info)
matches_release <<< "$release"
[[ $(jq -r .isDraft <<< "$release") == true ]]
missing=$(missing_assets <<< "$release")
if [[ -n $missing ]]; then
    echo "The draft is missing one or more verified assets." >&2
    exit 1
fi
if [[ $channel == stable ]]; then
    echo "Prepared stable draft $tag. Verify the assets and approve publication separately."
    exit 0
fi
gh release edit "$tag" --draft=false --prerelease --latest=false

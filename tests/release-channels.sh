#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise the two Actions paths with a local fixture and a recording gh.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -r -- "$scratch"' EXIT
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GH_TOKEN GITHUB_TOKEN
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_ALLOW_PROTOCOL=file
mkdir "$scratch/bin" "$scratch/work"
cp --parents packaging/{release-channel,publish-release}.sh "$scratch/work"
cd "$scratch/work"
git init -q -b unstable
git config user.name "Release test"
git config user.email test@example.invalid

export PATH="$scratch/bin:$PATH"
export RECORD="$scratch/gh.log" DRAFT="$scratch/release.json"
cat > "$scratch/bin/gh" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
echo "$*" >> "$RECORD"
if [[ $1 == api ]]; then
    [[ $* == *"--paginate"* && $* == *"/releases?per_page=100"* ]]
    if [[ ${FAIL_LIST:-} == 1 ]]; then exit 1; fi
    if [[ -s $DRAFT ]]; then echo v2.0.0; fi
    exit 0
fi
test "$1" = release
test "$3" = v2.0.0
record_assets() {
    for file in "$@"; do
        [[ $file == dist/* ]] || continue
        digest=$(sha256sum "$file")
        if [[ ${BAD_DIGEST:-} == 1 && $file == *-source.tar.gz ]]; then digest=wrong; fi
        jq -n --arg name "${file##*/}" --arg digest "sha256:${digest%% *}" \
            '{name:$name, state:"uploaded", digest:$digest}'
    done | jq -s . > "$DRAFT.assets"
    jq --slurpfile a "$DRAFT.assets" '.assets=(.assets // []) + $a[0]' "$DRAFT" > "$DRAFT.tmp"
    mv "$DRAFT.tmp" "$DRAFT"
}
case "$2" in
    view) [[ -s $DRAFT && ${FAIL_READ:-} != 1 ]] || exit 1; cat "$DRAFT" ;;
    create)
        [[ "$*" == *" --draft"* && "$*" == *" --target $GITHUB_SHA"* ]]
        pre=false
        if [[ "$*" == *" --prerelease"* ]]; then pre=true; fi
        jq -n --arg sha "$GITHUB_SHA" --argjson pre "$pre" \
          '{isDraft:true,isPrerelease:$pre,targetCommitish:$sha}' > "$DRAFT"
        record_assets "$@"
        ;;
    upload) [[ "$*" != *" --clobber"* ]]; record_assets "$@" ;;
    edit)
        [[ "$*" == *" --draft=false --prerelease --latest=false" ]]
        jq -e '.isPrerelease and .isDraft' "$DRAFT" >/dev/null
        jq '.isDraft=false' "$DRAFT" > "$DRAFT.tmp"
        mv "$DRAFT.tmp" "$DRAFT"
        ;;
    *) exit 1 ;;
esac
MOCK
chmod 755 "$scratch/bin/gh"
test "$(command -v gh)" = "$scratch/bin/gh"
name=ryofiles-2.0.0
binary="$name-$(uname -m).tar.gz"
mkdir -p updater quickshell/Singletons dist "$name/updater" "$name/share/ryofiles"
echo 2.0.0 > VERSION
cp VERSION "$name/share/ryofiles/VERSION"
echo 2.0.0 > quickshell/Singletons/Config.qml

fixture() {
    printf '%s\n' "$1" > updater/CHANNEL
    git add packaging VERSION updater quickshell
    git commit -qm "Fixture $1"
    GITHUB_SHA=$(git rev-parse HEAD)
    export GITHUB_SHA
    echo "$GITHUB_SHA" > "$name/REVISION"
    cp updater/CHANNEL "$name/updater/CHANNEL"
    cp updater/CHANNEL "$name/share/ryofiles/CHANNEL"
    tar -czf "dist/$name-source.tar.gz" "$name/REVISION" "$name/updater"
    tar -czf "dist/$binary" "$name/share"
    (cd dist && sha256sum "$name-source.tar.gz" > "$name-source.tar.gz.sha256" &&
        sha256sum "$binary" > "$binary.sha256")
    : > "$DRAFT"
    : > "$RECORD"
}
reject() {
    : > "$RECORD"
    if "$@" > "$scratch/rejected" 2>&1; then
        echo "Unexpected success for $*" >&2
        exit 1
    fi
    if grep -Eq '^release (create|upload|edit) ' "$RECORD"; then
        echo "A rejected release changed GitHub." >&2
        exit 1
    fi
}

policy=packaging/release-channel.sh
publish=packaging/publish-release.sh
fixture unstable
export GITHUB_EVENT_NAME=pull_request GITHUB_BASE_REF=unstable GITHUB_REF=refs/pull/1/merge
test "$("$policy")" = unstable
reject "$publish"
GITHUB_BASE_REF=main reject "$policy"
GITHUB_EVENT_NAME=push
GITHUB_REF=refs/heads/main reject "$publish"
GITHUB_REF=refs/heads/unstable
FAIL_LIST=1 reject "$publish"
if BAD_DIGEST=1 "$publish" > "$scratch/bad-upload" 2>&1; then exit 1; fi
grep -q 'uploaded SHA-256' "$scratch/bad-upload"
jq -e '.isDraft' "$DRAFT" >/dev/null
if grep -q '^release edit ' "$RECORD"; then exit 1; fi
FAIL_READ=1 reject "$publish"
reject "$publish"
grep -q 'uploaded SHA-256 mismatch' "$scratch/rejected"
: > "$DRAFT"
: > "$RECORD"
"$publish"
grep -q '^release create .*--draft --prerelease --latest=false$' "$RECORD"
grep -q '^release edit v2.0.0 --draft=false --prerelease --latest=false$' "$RECORD"
jq -e '.isPrerelease and (.isDraft | not)' "$DRAFT" >/dev/null
: > "$RECORD"
"$publish"
if grep -Eq '^release (create|upload|edit) ' "$RECORD"; then exit 1; fi
jq '.isDraft=true | .assets=.assets[1:]' "$DRAFT" > "$scratch/partial"

# A retry can finish its own testing draft but cannot take over another one.
jq -n --arg sha "$GITHUB_SHA" '{targetCommitish:$sha,isDraft:true,isPrerelease:false}' > "$DRAFT"
reject "$publish"
echo '{"targetCommitish":"other","isDraft":true,"isPrerelease":true}' > "$DRAFT"
reject "$publish"
cp "$scratch/partial" "$DRAFT"
: > "$RECORD"
"$publish"
grep -Fxq "release upload v2.0.0 dist/$binary" "$RECORD"
grep -q '^release edit ' "$RECORD"

fixture stable
GITHUB_EVENT_NAME=pull_request
reject "$policy"
GITHUB_BASE_REF=main
test "$("$policy")" = stable
GITHUB_EVENT_NAME=push
reject "$publish"
GITHUB_REF=refs/heads/main
reject "$publish"
GITHUB_EVENT_NAME=workflow_dispatch
export STABLE_VERSION=2.0.1
reject "$publish"
STABLE_VERSION=2.0.0
GITHUB_REF=refs/heads/unstable reject "$publish"
GITHUB_REF=refs/tags/main reject "$publish"
GITHUB_SHA=wrong reject "$publish"
"$publish"
grep -q '^release create .*--draft$' "$RECORD"
if grep -Eq '^release (edit|upload) |--prerelease' "$RECORD"; then exit 1; fi
jq -e '.isDraft and (.isPrerelease | not)' "$DRAFT" >/dev/null
reject "$publish"

# Verify the rejection is local even with checksums for the wrong artifact.
: > "$DRAFT"
git tag v2.0.0 HEAD^
reject "$publish"
test ! -s "$RECORD"
git tag -d v2.0.0 >/dev/null
echo corrupted >> "dist/$binary"
reject "$publish"
test ! -s "$RECORD"
echo unstable > "$name/share/ryofiles/CHANNEL"
tar -czf "dist/$binary" "$name/share"
(cd dist && sha256sum "$binary" > "$binary.sha256")
reject "$publish"
test ! -s "$RECORD"
echo "Release channel and draft checks passed."

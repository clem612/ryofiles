#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise every package entry point in a disposable copy of the build inputs.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/repo"
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git ls-files --cached --others --exclude-standard -z -- \
    package.sh packaging backend updater quickshell assets third_party ryoku-ryofiles-lock \
    VERSION LICENSE NOTICE ryofiles.desktop .gitignore |
    tar --null -T - -cf - | tar -xC "$work/repo"
cd "$work/repo"
git init -q
git add .
git -c user.name=Test -c user.email=test@example.invalid commit -qm 'Package fixture'
revision=$(git rev-parse HEAD)
name="ryofiles-$(cat VERSION)"
binary="$name-$(uname -m).tar.gz"

reject() {
    if ./package.sh "$@" > "$work/rejection" 2>&1; then
        echo "Unexpected success: package.sh $*" >&2
        exit 1
    fi
}

cp updater/CHANNEL "$work/channel"
printf 'preview\n' > updater/CHANNEL
reject --tarball
cp "$work/channel" updater/CHANNEL

ln -s "$work" dist
reject
reject --tarball
rm dist
reject --destdir /
reject --destdir /usr
reject --destdir "$work/missing/.."
reject --destdir "$work/pkg" --prefix /usr/../../etc
mkdir "$work/pkg"
ln -s "$work" "$work/pkg/usr"
reject --destdir "$work/pkg"
rm "$work/pkg/usr"

./package.sh
system="dist/$name/usr"
cmp updater/CHANNEL "$system/share/ryofiles/CHANNEL"
grep -Fxq 'export RYOFILES_AUTOUPDATE=0' "$system/bin/ryofiles"
for tool in backend updater; do
    elf="$system/share/ryofiles/$tool/ryofiles-$tool"
    readelf -h "$elf" > "$work/elf"
    grep -Eq 'Type:[[:space:]]+DYN' "$work/elf"
done
echo sentinel > "$system/sentinel"
reject
test "$(cat "$system/sentinel")" = sentinel
./package.sh --destdir "$work/pkg" --prefix /opt/ryofiles
test -x "$work/pkg/opt/ryofiles/bin/ryofiles"

# The local tarball sees working-copy edits. The release must use the commit.
echo dirty > quickshell/release-fixture
if grep -qx unstable updater/CHANNEL; then
    printf 'stable\n' > updater/CHANNEL
else
    printf 'unstable\n' > updater/CHANNEL
fi
./package.sh --tarball
tar -xOzf "dist/$binary" "$name/share/ryofiles/CHANNEL" | cmp updater/CHANNEL -
test "$(tar -xOzf "dist/$binary" "$name/share/ryofiles/quickshell/release-fixture")" = dirty
packaging/build-release.sh "$revision"
(cd dist && sha256sum --check --strict ./*.sha256)
source_archive="dist/$name-source.tar.gz"
test "$(tar -xOzf "$source_archive" "$name/REVISION")" = "$revision"
test "$(tar -xOzf "$source_archive" "$name/SOURCE_DATE_EPOCH")" = "$(git show -s --format=%ct HEAD)"
tar -xOzf "$source_archive" "$name/updater/CHANNEL" | cmp "$work/channel" -
tar -xOzf "dist/$binary" "$name/share/ryofiles/CHANNEL" | cmp "$work/channel" -
tar -tzf "$source_archive" > "$work/members"
grep -Fxq "$name/backend/vendor/modules.txt" "$work/members"
for module in image sys; do
    tar -xOzf "$source_archive" "$name/backend/vendor/golang.org/x/$module/LICENSE" |
        cmp - "$system/share/licenses/ryofiles/LICENSE-Go"
done
tar -tzf "dist/$binary" > "$work/members"
if grep -Fxq "$name/share/ryofiles/quickshell/release-fixture" "$work/members"; then
    echo "The release included an uncommitted file." >&2
    exit 1
fi
tar -xOzf "dist/$binary" "$name/bin/ryofiles" > "$work/launcher"
if grep -Fq 'export RYOFILES_AUTOUPDATE=0' "$work/launcher"; then
    echo "The personal install launcher disabled updates." >&2
    exit 1
fi

cat "$source_archive.sha256" "dist/$binary.sha256" > "$work/expected.sha256"
packaging/build-release.sh "$revision"
(cd dist && sha256sum --check --strict "$work/expected.sha256")
echo 'Package staging, vendored source reproducibility and offline release build passed.'

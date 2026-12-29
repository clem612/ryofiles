#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise the experimental snapshot helper against a disposable local remote.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_ALLOW_PROTOCOL=file
git init -q --bare -b unstable "$scratch/remote.git"
git init -q -b unstable "$scratch/work"
cp --parents scripts/experimental-release.sh packaging/{staging,vendor}.sh "$scratch/work"
cd "$scratch/work"
git config user.name "Release test"
git config user.email "test@example.invalid"
git remote add origin "$scratch/remote.git"
mkdir -p backend deps/example updater dist
printf 'dist/\n' > .gitignore
echo 0.36.1 > VERSION
cat > deps/example/go.mod <<'EOF'
module example.invalid/dep

go 1.25
EOF
cat > deps/example/dep.go <<'EOF'
package dep

const Value = 1
EOF
cat > backend/go.mod <<'EOF'
module ryofiles-backend

go 1.25

require example.invalid/dep v0.0.0

replace example.invalid/dep => ../deps/example
EOF
cat > backend/main.go <<'EOF'
package main

import _ "example.invalid/dep"

func main() {}
EOF
cat > updater/go.mod <<'EOF'
module ryofiles-updater

go 1.25
EOF
cat > updater/main.go <<'EOF'
package main

func main() {}
EOF
touch CHANGELOG.md
git add .
git commit -qm "Start experimental release test"
git push -q origin unstable
initial="$(git rev-parse HEAD)"

mkdir -p "$scratch/bin"
cat > "$scratch/bin/gh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
: > "$GH_LOG"
for arg in "$@"; do
    printf '%s\0' "$arg" >> "$GH_LOG"
done
EOF
chmod +x "$scratch/bin/gh"
export PATH="$scratch/bin:$PATH"
export GH_LOG="$scratch/gh-args"

reject() {
    before_status="$(git status --porcelain)"
    before_tags="$(git tag)"
    if ./scripts/experimental-release.sh "$@" >"$scratch/log" 2>&1; then
        echo "Unexpected success for $*" >&2
        exit 1
    fi
    test "$(git rev-parse HEAD)" = "$initial"
    test "$(git status --porcelain)" = "$before_status"
    test "$(git tag)" = "$before_tags"
}

reject --revision 0
reject --revision 01
reject --revision abc
reject --revision 999999999999999999999
reject --commit deadbeef
touch dirty
reject --revision 1
rm dirty
git tag v0.36.1.r1 "$initial"
reject --revision 1
git tag -d v0.36.1.r1 >/dev/null

./scripts/experimental-release.sh > "$scratch/plan"
grep -Fq 'Prepared ' "$scratch/plan"
test ! -e "$GH_LOG"
test -z "$(git tag)"
test "$(tr -d '\n' < VERSION)" = 0.36.1
archive="dist/ryofiles-0.36.1.r1.tar.gz"
test -s "$archive"
tar -tzf "$archive" > "$scratch/list"
test "$(sed -n '1p' "$scratch/list")" = "ryofiles-0.36.1.r1/"
tar -xzf "$archive" -C "$scratch" "ryofiles-0.36.1.r1/REVISION" "ryofiles-0.36.1.r1/VERSION" \
    "ryofiles-0.36.1.r1/backend/vendor/example.invalid/dep/dep.go"
test "$(cat "$scratch/ryofiles-0.36.1.r1/REVISION")" = "$initial"
test "$(cat "$scratch/ryofiles-0.36.1.r1/VERSION")" = 0.36.1
if grep -Fq dirty "$scratch/list"; then
    echo "dirty file leaked into archive" >&2
    exit 1
fi

first_sum="$(sha256sum "$archive")"
reject --revision 1
reject --revision 1 --push --repository test/example
./scripts/experimental-release.sh > "$scratch/next"
test -s dist/ryofiles-0.36.1.r2.tar.gz
test "$(sha256sum "$archive")" = "$first_sum"

echo 0.99.0 > VERSION
./scripts/experimental-release.sh --revision 5 --commit HEAD >/dev/null
test -s dist/ryofiles-0.36.1.r5.tar.gz
test "$(tar -xOzf dist/ryofiles-0.36.1.r5.tar.gz ryofiles-0.36.1.r5/VERSION)" = 0.36.1
git restore -- VERSION
test -z "$(git tag)"
if [ -e "$GH_LOG" ]; then
    echo "local build unexpectedly called gh" >&2
    exit 1
fi

git tag v0.36.1.r7 "$initial"
git tag v0.36.1.r9 "$initial"
git push -q origin refs/tags/v0.36.1.r9
git tag -d v0.36.1.r9 >/dev/null
reject --revision 9 --push --repository test/example
./scripts/experimental-release.sh --push --repository test/example > "$scratch/push"
tag="v0.36.1.r10"
test "$(git cat-file -t "$tag")" = commit
test "$(git rev-parse "$tag")" = "$initial"
test "$(git -C "$scratch/remote.git" rev-parse "refs/tags/$tag")" = "$initial"
test "$(git rev-parse HEAD)" = "$initial"
test "$(tr -d '\n' < VERSION)" = 0.36.1
mapfile -d '' -t args < <(cat "$GH_LOG")
test "${args[0]}" = release
test "${args[1]}" = create
test "${args[2]}" = "$tag"
test "${args[3]}" = "$PWD/dist/ryofiles-0.36.1.r10.tar.gz"
test -s "${args[3]}"
joined="$(printf '%s\n' "${args[@]}")"
grep -Fxq -- '--title' <<< "$joined"
grep -Fxq -- 'Ryofiles 0.36.1.r10 (experimental)' <<< "$joined"
grep -Fxq -- '--prerelease' <<< "$joined"
grep -Fxq -- '--latest=false' <<< "$joined"
grep -Fxq -- '--verify-tag' <<< "$joined"
grep -Fxq -- '--repo' <<< "$joined"
grep -Fxq -- 'test/example' <<< "$joined"
grep -Fq "https://github.com/test/example/commit/$initial" <<< "$joined"
grep -Fq 'packed with its Go modules' <<< "$joined"
test -z "$(git -C "$scratch/remote.git" tag -l 'v0.36.1')"
test "$(git -C "$scratch/remote.git" tag -l 'v0.36.1.r*' | wc -l)" = 2
echo 'Snapshot revision, archive contents and simulated publish passed.'

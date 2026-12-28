#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Build a relocatable Ryofiles package tree. The default run stages a DESTDIR
# tree under dist/ so nothing is written outside the checkout:
#
#   ./package.sh
#   ./package.sh --destdir "$pkgdir" --prefix /usr
#
# `--tarball` instead builds the release archive that `install.sh` unpacks
# into ~/.local/share/ryofiles and that the in-app updater downloads:
#
#   ./package.sh --tarball
#
# The tree holds the launcher, lock helper, QML, backend, updater, VERSION, CHANNEL,
# desktop entry, icon and license. The target machine needs no Go or Node
# toolchain.
set -euo pipefail

script="$(readlink -f -- "$0")"
here="$(cd "$(dirname "$script")" && pwd)"
source "$here/packaging/staging.sh"
prefix=/usr
destdir=""
tarball=0

while [ $# -gt 0 ]; do
    case "$1" in
        --prefix)
            prefix="${2:?--prefix needs a value}"
            shift 2
            ;;
        --destdir)
            destdir="${2:?--destdir needs a value}"
            shift 2
            ;;
        --tarball)
            tarball=1
            shift
            ;;
        *)
            echo "usage: $0 [--prefix /usr] [--destdir DIR] [--tarball]" >&2
            exit 2
            ;;
    esac
done

if [ "$tarball" -eq 1 ] && { [ -n "$destdir" ] || [ "$prefix" != /usr ]; }; then
    echo "--tarball cannot be combined with --destdir or --prefix." >&2
    exit 2
fi

version="$(tr -d '[:space:]' < "$here/VERSION")"
if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "VERSION does not hold a MAJOR.MINOR.PATCH version: $version" >&2
    exit 1
fi

channel_file="$here/updater/CHANNEL"
if [[ ! -f "$channel_file" || -L "$channel_file" ]] ||
    { ! cmp -s "$channel_file" <(printf 'unstable\n') && ! cmp -s "$channel_file" <(printf 'stable\n'); }; then
    echo "updater/CHANNEL must contain stable or unstable on one line." >&2
    exit 1
fi

command -v go >/dev/null 2>&1 || {
    echo "go is missing from PATH; it is needed to build Ryofiles." >&2
    exit 1
}

build="$(mktemp -d)"

stage=""
cleanup() {
    rm -rf -- "$build"
    if [[ -n "$stage" ]]; then rm -rf -- "$stage"; fi
}
trap cleanup EXIT

if [[ "$tarball" == 1 ]]; then
    prepare_dist "$here"
    stage=$(mktemp -d "$here/dist/.package.XXXXXXXX")
else
    destdir=${destdir:-"$here/dist/ryofiles-$version"}
    check_install_stage "$destdir" "$prefix" "$here"
    target="$destdir$prefix"
    mkdir -p -- "$(dirname -- "$target")"
    stage=$(mktemp -d "$(dirname -- "$target")/.package.XXXXXXXX")
fi

export GOWORK=off GOTOOLCHAIN=local
build_args=(-buildmode=pie -trimpath -buildvcs=false)
if [[ -f "$here/REVISION" ]]; then
    export GOPROXY=off GOSUMDB=off GOVCS='*:off'
    build_args+=(-mod=vendor)
fi
if [ -n "${RYOFILES_LDFLAGS:-}" ]; then
    build_args+=(-ldflags "$RYOFILES_LDFLAGS")
fi

echo "Building the backend..."
(cd "$here/backend" && go build "${build_args[@]}" -o "$build/ryofiles-backend" .)

echo "Building the updater..."
(cd "$here/updater" && go build "${build_args[@]}" -o "$build/ryofiles-updater" .)

if [ "$tarball" -eq 1 ]; then
    out="$build/ryofiles-$version"
    # The archive root is part of the updater's contract: it refuses a tree
    # whose top directory is named for another version.
    install -d "$out/bin" \
        "$out/share/ryofiles/backend" \
        "$out/share/ryofiles/updater" \
        "$out/share/icons/hicolor/256x256/apps" \
        "$out/share/licenses/ryofiles"
else
    out="$stage/tree"
    install -d "$out/bin" \
        "$out/share/ryofiles/backend" \
        "$out/share/ryofiles/updater" \
        "$out/share/applications" \
        "$out/share/icons/hicolor/256x256/apps" \
        "$out/share/licenses/ryofiles"
fi

echo "Staging Ryofiles $version..."
install -m755 "$here/ryoku-ryofiles-lock" "$out/bin/ryoku-ryofiles-lock"
install -m755 "$build/ryofiles-backend" "$out/share/ryofiles/backend/ryofiles-backend"
install -m755 "$build/ryofiles-updater" "$out/share/ryofiles/updater/ryofiles-updater"
install -m644 "$here/VERSION" "$out/share/ryofiles/VERSION"
install -m644 "$channel_file" "$out/share/ryofiles/CHANNEL"
cp -a "$here/quickshell" "$out/share/ryofiles/quickshell"

if [ "$tarball" -eq 0 ]; then
    sed "s|/usr/share/ryofiles|$prefix/share/ryofiles|g" \
        "$here/ryofiles.desktop" > "$out/share/applications/ryofiles.desktop"
    chmod 644 "$out/share/applications/ryofiles.desktop"
fi

install -m644 "$here/assets/ryofiles.png" \
    "$out/share/icons/hicolor/256x256/apps/ryofiles.png"
install -Dm644 -t "$out/share/icons/hicolor/scalable/apps" "$here"/assets/icons/ryofiles-ink-*.svg
if [ "$tarball" -eq 1 ]; then
    install -Dm755 -t "$out/share/ryofiles/icons" "$here"/packaging/icons/{install.sh,ryofiles-icon}
    install -m644 -t "$out/share/ryofiles/icons" "$here"/packaging/icons/ryofiles-icon.{path,service}
fi
licenses="$out/share/licenses/ryofiles"
install -Dm644 -t "$licenses" "$here/LICENSE" "$here/NOTICE"
install -m644 "$here/third_party/go/LICENSE" "$licenses/LICENSE-Go"
install -m644 "$here/LICENSE" "$out/share/ryofiles/LICENSE"

cat > "$out/bin/ryofiles" <<'LAUNCHER'
#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Ryofiles launcher for a release tree. The install root is exported so the
# updater can swap the whole tree; a distro install under /usr reports that
# the package manager owns updates instead of pretending it can update itself.
set -euo pipefail
here="$(cd "$(dirname "$(readlink -f -- "$0")")/.." && pwd)"
# File jobs need no window: they go to the backend before the lock and Quickshell.
if [ "${1:-}" = --ask ]; then
    shift
    exec "$here/share/ryofiles/backend/ryofiles-backend" ask "$@"
fi
qs_bin="${RYOKU_QS:-/usr/bin/qs}"
if [ ! -x "$qs_bin" ]; then
    echo "ryofiles: quickshell is missing at $qs_bin" >&2
    exit 1
fi
export RYOFILES_INSTALL_ROOT="$here"
LAUNCHER
if [[ "$tarball" == 0 ]]; then
    echo 'export RYOFILES_AUTOUPDATE=0' >> "$out/bin/ryofiles"
fi
cat >> "$out/bin/ryofiles" <<'LAUNCHER'
exec "$here/bin/ryoku-ryofiles-lock" "$qs_bin" -p "$here/share/ryofiles/quickshell" -- "$@"
LAUNCHER
chmod 755 "$out/bin/ryofiles"

if [ "$tarball" -eq 1 ]; then
    install -m755 "$here/packaging/install.sh" "$out/install.sh"
    arch="$(uname -m)"
    archive="ryofiles-$version-$arch.tar.gz"
    epoch=${SOURCE_DATE_EPOCH:-}
    if [[ -z "$epoch" && -f "$here/SOURCE_DATE_EPOCH" ]]; then
        epoch=$(cat "$here/SOURCE_DATE_EPOCH")
    fi
    echo "Packing $archive..."
    tar --sort=name --owner=0 --group=0 --numeric-owner \
        --mtime="@${epoch:-$(date +%s)}" \
        -C "$build" -cf - "ryofiles-$version" | gzip -n > "$stage/$archive"
    (cd "$stage" && sha256sum "$archive" > "$archive.sha256")
    mv -fT -- "$stage/$archive" "$here/dist/$archive"
    mv -fT -- "$stage/$archive.sha256" "$here/dist/$archive.sha256"
    echo "Built $here/dist/$archive and its checksum."
    exit 0
fi

mv -T -- "$out" "$target"
echo "Staged Ryofiles $version under $target."
echo "Install the tree under $prefix, or run $target/bin/ryofiles from here."

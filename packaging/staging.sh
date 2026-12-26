# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only
# Sourced by package builders. Refuse aliases before creating any directories.
require_stage_path() {
    local path=$1
    if [[ "$path" != /* || "$path" == / ||
          "$(realpath -ms -- "$path")" != "$path" ||
          "$(realpath -m -- "$path")" != "$path" ]]; then
        echo "Use an absolute staging path without symlinks, . or ..: $path" >&2
        return 1
    fi
}

prepare_dist() {
    require_stage_path "$1/dist"
    mkdir -p -- "$1/dist"
}

check_install_stage() {
    local destdir=$1 prefix=$2 checkout=$3
    require_stage_path "$destdir"
    case "$destdir" in
        /usr|/usr/*|/etc|/etc/*|/opt|/bin|/sbin|/lib|/lib64|/boot|/boot/*|/dev|/dev/*|/proc|/proc/*|/sys|/sys/*|/var|/home|/root|"${HOME:-}"|"$checkout")
            echo "Choose a dedicated packaging directory for --destdir." >&2
            return 2 ;;
    esac
    if ! [[ "$prefix" =~ ^(/[a-zA-Z0-9._+-]+)+$ ]] ||
        [[ "$(realpath -ms -- "$prefix")" != "$prefix" ]]; then
        echo "--prefix must be an absolute installation prefix without . or .." >&2
        return 2
    fi
    local target="$destdir$prefix"
    require_stage_path "$target"
    if [[ -e "$target" ]] && { [[ ! -d "$target" ]] ||
        [[ -n "$(find "$target" -mindepth 1 -maxdepth 1 -printf x -quit)" ]]; }; then
        echo "The staging prefix is already occupied: $target" >&2
        return 1
    fi
}

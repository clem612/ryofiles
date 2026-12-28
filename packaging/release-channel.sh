#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Match the committed channel to the PR base or the actual release event.
# A manual run must name the exact version reviewed on main.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat VERSION)
if [[ ! $version =~ ^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$ ]]; then
    echo "Invalid release version." >&2
    exit 1
fi

case "$GITHUB_EVENT_NAME" in
    pull_request) target="$GITHUB_BASE_REF" ;;
    push)
        [[ $GITHUB_REF == refs/heads/unstable ]] || { echo "Only unstable accepts release pushes." >&2; exit 1; }
        target=unstable
        ;;
    workflow_dispatch)
        if [[ $GITHUB_REF != refs/heads/main || ${STABLE_VERSION:-} != "$version" ]]; then
            echo "Select main and confirm its exact VERSION to prepare a stable draft." >&2
            exit 1
        fi
        target=main
        ;;
    *) echo "Unknown release event." >&2; exit 1 ;;
esac
case "$target" in
    main) channel=stable ;;
    unstable) channel=unstable ;;
    *) echo "Unknown release target." >&2; exit 1 ;;
esac
if [[ ! -f updater/CHANNEL || -L updater/CHANNEL ]] || ! cmp -s updater/CHANNEL <(printf '%s\n' "$channel"); then
    echo "The $target branch requires the $channel channel." >&2
    exit 1
fi
echo "$channel"

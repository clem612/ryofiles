#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise RF-QA-023: a package-managed install is classified locally and
# shown as package-managed even when the launcher sets RYOFILES_AUTOUPDATE=0,
# while a genuine user opt-out stays opted out and no check command runs.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,updater,config,cache,runtime,home/Documents}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
printf alpha > "$docs/alpha.txt"
printf beta > "$docs/beta.txt"

cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/UpdateInstallType.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/ryofiles-backend" .)

# Fake helper records every command it is asked to run. UPDATE_FAKE_INFO
# selects the local classification returned by `info`.
cat > "$scratch/updater/ryofiles-updater" <<'EOF'
#!/bin/sh
printf '%s\n' "$1" >> "$UPDATE_CALL_LOG"
case "$1" in
    info)
        case "${UPDATE_FAKE_INFO:-user}" in
            system_install)
                printf '%s\n' '{"ok":false,"code":"system_install","error":"the install tree is not under your home directory"}'
                exit 1
                ;;
            stable|unstable)
                printf '%s\n' "{\"ok\":true,\"result\":{\"install\":\"user\",\"current\":\"2.0.0\",\"channel\":\"$UPDATE_FAKE_INFO\"}}"
                ;;
            user)
                printf '%s\n' '{"ok":true,"result":{"install":"user","current":"0.36.1"}}'
                ;;
            *)
                exit 2
                ;;
        esac
        ;;
    status) printf '%s\n' '{"ok":true,"result":{"state":"none"}}' ;;
    ack|apply) printf '%s\n' '{"ok":true,"result":{}}' ;;
    check) printf '%s\n' '{"ok":true,"result":{"update":false,"current":"0.36.1","remote":"0.36.1"}}' ;;
    *) exit 2 ;;
esac
EOF
chmod +x "$scratch/updater/ryofiles-updater"

# Verify the real helper classifies a staged system tree locally, with no
# network access, and a per-user release tree as updatable.
# Check this host's real NixOS refusal separately. Its first gate otherwise
# prevents the disposable /usr and per-user trees from being classified.
if [[ -e /etc/NIXOS ]]; then
    (cd updater && go build -o "$scratch/ryofiles-updater-host" .)
    if output=$("$scratch/ryofiles-updater-host" info); then
        echo "NixOS install unexpectedly accepted" >&2
        exit 1
    fi
    printf '%s\n' "$output" | grep -q '"code":"nixos"'
fi
(cd updater && go build -ldflags "-X 'main.nixosMarker=$scratch/absent'" -o "$scratch/ryofiles-updater-real" .)
system_tree="$scratch/usr"
user_tree="$scratch/home/.local/share/ryofiles"
for tree in "$system_tree" "$user_tree"; do
    mkdir -p "$tree/bin" "$tree/share/ryofiles/backend" "$tree/share/ryofiles/updater" "$tree/share/ryofiles/quickshell"
    cp "$scratch/ryofiles-updater-real" "$tree/share/ryofiles/updater/ryofiles-updater"
    cp VERSION "$tree/share/ryofiles/VERSION"
    cp updater/CHANNEL "$tree/share/ryofiles/CHANNEL"
    printf '#!/bin/sh\n' > "$tree/bin/ryofiles"
    printf '// shell\n' > "$tree/share/ryofiles/quickshell/shell.qml"
    printf 'backend\n' > "$tree/share/ryofiles/backend/ryofiles-backend"
done
chmod +x "$system_tree/bin/ryofiles" "$user_tree/bin/ryofiles"
if output=$(env -i PATH="$PATH" HOME="$scratch/home" XDG_DATA_HOME="" \
        XDG_RUNTIME_DIR="$scratch/runtime" RYOFILES_INSTALL_ROOT="$system_tree" \
        "$system_tree/share/ryofiles/updater/ryofiles-updater" info); then
    echo "system install info unexpectedly succeeded: $output" >&2
    exit 1
fi
printf '%s\n' "$output" | grep -q '"code":"system_install"'
output=$(env -i PATH="$PATH" HOME="$scratch/home" XDG_DATA_HOME="$scratch/home/.local/share" \
    XDG_RUNTIME_DIR="$scratch/runtime" RYOFILES_INSTALL_ROOT="$user_tree" \
    "$user_tree/share/ryofiles/updater/ryofiles-updater" info)
printf '%s\n' "$output" | grep -q '"install":"user"'
printf '%s\n' "$output" | jq -e --arg version "$(cat VERSION)" --arg channel "$(cat updater/CHANNEL)" \
    '.ok and .result.current == $version and .result.channel == $channel' >/dev/null

run_phase() {
    local phase="$1" fake_info="$2" optout="$3"
    : > "$scratch/calls.log"
    rm -rf "$scratch/config/ryofiles"
    mkdir -p "$scratch/config/ryofiles"
    printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
    if [ "$optout" = "yes" ]; then
        env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
            XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
            QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
            UPDATE_CALL_LOG="$scratch/calls.log" UPDATE_FAKE_INFO="$fake_info" UPDATE_PHASE="$phase" \
            LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
            timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/$phase.log"
    else
        env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
            XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
            QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software \
            UPDATE_CALL_LOG="$scratch/calls.log" UPDATE_FAKE_INFO="$fake_info" UPDATE_PHASE="$phase" \
            LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
            timeout 45 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/$phase.log"
    fi
    grep -q "UpdateInstallType $phase passed" "$scratch/$phase.log"
    # Inspect the complete process log. Teardown warnings arrive after the pass marker.
    if grep -Eq 'TypeError|ReferenceError|SyntaxError|Binding loop detected|Unable to assign \[undefined\]|backend exited with|Reloading configuration' "$scratch/$phase.log"; then
        echo "Unexpected QML diagnostic during $phase." >&2
        exit 1
    fi
    grep -qx 'info' "$scratch/calls.log"
    if grep -Eq '^(check|apply)$' "$scratch/calls.log"; then
        echo "A disabled install tried to update during $phase." >&2
        exit 1
    fi
}

run_phase system-package system_install yes
run_phase user-optout user yes
run_phase stable stable yes
run_phase unstable unstable yes
run_phase system-no-env system_install no
echo "update-install-type passed"

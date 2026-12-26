# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Download and verify the Go modules against the committed inputs. Refuse any
# change Go makes to those inputs while resolving the graph.
vendor_source_modules() (
    local source=$1 module before
    shift
    export GOTOOLCHAIN=local GOWORK=off GOFLAGS='' GOENV=off
    module_inputs() {
        sha256sum go.mod
        if [[ -f go.sum ]]; then sha256sum go.sum; fi
    }
    for module in "$@"; do
        cd "$source/$module"
        before=$(module_inputs)
        go mod download
        go mod vendor
        go mod verify
        if [[ "$(module_inputs)" != "$before" ]]; then
            echo "Vendoring changed the committed $module module inputs." >&2
            exit 1
        fi
    done
)

#!/usr/bin/env bash
# Start the private Ryofiles surface from this checkout.
# OB-016: resolve symlinks and build the backend the README requires.
set -euo pipefail

script="$(readlink -f -- "$0")"
here="$(cd "$(dirname "$script")" && pwd)"

(cd "$here/backend" && go build -o ryofiles-backend .)
qs_bin="${RYOKU_QS:-/usr/bin/qs}"
exec "$qs_bin" -p "$here/quickshell"

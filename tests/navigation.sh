#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Run the real file manager and backend. A pipe delays a handful of otherwise
# untouched backend replies until the QML test releases them.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
docs="$scratch/home/Documents"
cleanup() {
    chmod u+rwx "$docs/alpha" "$docs/blocked" 2>/dev/null || true
    rm -rf -- "$scratch"
}
trap cleanup EXIT
mkdir -p "$scratch"/{backend,config/ryofiles,cache,runtime,release}
mkdir -p "$docs"/{alpha,beta,blocked,empty,held-success,held-late-success,held-close}
chmod 700 "$scratch/runtime"
printf alpha > "$docs/alpha/alpha.txt"
printf beta > "$docs/beta/beta.txt"
printf hidden > "$docs/blocked/hidden.txt"
chmod 000 "$docs/blocked"
if [[ -r "$docs/blocked" ]]; then
    echo "Run the navigation test as an unprivileged user to check unreadable folders." >&2
    exit 1
fi
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
cp -R quickshell "$scratch/"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/Navigation.qml; } > "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-}" -o "$scratch/backend/real-backend" .)
cat > "$scratch/backend/ryofiles-backend" <<'PY'
#!/usr/bin/env python3
import json
import os
from pathlib import Path
import subprocess
import sys
from threading import Lock, Thread
import time

backend = subprocess.Popen([Path(__file__).with_name("real-backend")],
                           stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
release_dir = Path(os.environ["NAV_RELEASE_DIR"])
held_requests = {}
output_lock = Lock()


def send(line):
    with output_lock:
        print(line, end="", flush=True)


def release(name, line):
    marker = release_dir / name
    while not marker.exists():
        if backend.poll() is not None:
            return
        time.sleep(0.02)
    send(line)


def read_replies():
    for line in backend.stdout:
        name = held_requests.pop(json.loads(line)["id"], None)
        if name:
            Thread(target=release, args=(name, line), daemon=True).start()
        else:
            send(line)


reader = Thread(target=read_replies)
reader.start()
try:
    for line in sys.stdin:
        request = json.loads(line)
        if request["cmd"] == "listDir":
            name = Path(request["path"]).name
            if name.startswith("held-") and not (release_dir / name).exists():
                held_requests[request["id"]] = name
        backend.stdin.write(line)
        backend.stdin.flush()
finally:
    backend.stdin.close()
    reader.join()
    backend.wait()
PY
chmod +x "$scratch/backend/ryofiles-backend"

launch() {
    local phase=$1
    env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
        XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
        QT_QPA_PLATFORM="${RYOFILES_NAV_QPA:-offscreen}" QT_QUICK_BACKEND=software \
        WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-}" RYOFILES_AUTOUPDATE=0 \
        NAV_RELEASE_DIR="$scratch/release" NAV_PHASE="$phase" \
        LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
        timeout 55 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/$phase.log"
}
launch test
grep -q 'Navigation passed' "$scratch/test.log"
python3 - "$scratch/config/ryofiles/session.json" <<'PY'
import json
import sys
with open(sys.argv[1]) as source:
    session = json.load(source)
assert len(session["tabs"]) == 1
for path in session["tabs"][0]["history"]:
    assert not path.rsplit("/", 1)[-1].startswith(("missing", "held-late", "held-close", "held-missing", "blocked")), path
PY
launch restore
grep -q 'Navigation restore passed' "$scratch/restore.log"

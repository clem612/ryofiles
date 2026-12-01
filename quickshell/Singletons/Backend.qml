pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Io
import "../lib/protocol.js" as Protocol

// The one process bridge to the Go backend. Requests go out as one JSON line
// each; replies come back on stdout and are matched by id.
Singleton {
    id: backend

    signal listing(id: int, path: string, entries: var)
    signal failed(code: string, message: string, kind: string)

    property bool _started: false
    readonly property bool ready: _started && process.running

    property var _pending: ({})
    // Shared for the whole session, so a tile that is destroyed by scrolling
    // cannot take the decoded thumbnail with it.
    property var thumbnails: ({})
    property var _queue: []
    property int _nextId: 1
    property string _buffer: ""
    property int _consumed: 0
    property int _restarts: 0

    Timer {
        id: restartTimer
        interval: 250
        repeat: false
        onTriggered: {
            process.running = false;
            Qt.callLater(() => process.running = true);
        }
    }

    // Any checkout runs the binary beside quickshell; a deployed app finds it
    // on PATH. Both the old Ryoku app dir and a standalone checkout end here.
    readonly property string _binary: Quickshell.shellDir.endsWith("/quickshell")
        ? Quickshell.shellDir + "/../backend/ryofiles-backend"
        : "ryofiles-backend"

    Process {
        id: process
        command: [backend._binary]
        running: true
        stdinEnabled: true

        stdout: StdioCollector {
            waitForEnd: false
            onTextChanged: backend._read(this.text)
        }
        stderr: StdioCollector {
            waitForEnd: false
            onTextChanged: console.warn("ryofiles backend:", this.text)
        }
        onStarted: {
            backend._started = true;
            backend._restarts = 0;
            backend._consumed = 0;
            backend._buffer = "";
            const queued = backend._queue;
            backend._queue = [];
            for (const line of queued)
                process.write(line + "\n");
        }
        onExited: {
            backend._started = false;
            backend._consumed = 0;
            backend._buffer = "";
            const stranded = backend._pending;
            backend._pending = ({});
            for (const key in stranded) {
                const pending = stranded[key];
                if (pending.kind === Protocol.kinds.operation && pending.callback)
                    pending.callback(false, "backend_exit", "Backend exited");
                backend.failed("backend_exit", "Backend exited", pending.kind);
            }
            console.warn("ryofiles backend exited with", exitCode);
            if (backend._restarts < 3) {
                backend._restarts++;
                restartTimer.start();
            }
        }
    }

    // Every request goes through one size check. A line over the cap is
    // retired locally, so QML never sends a line the backend would reject
    // with a reply it cannot match to this request.
    function _submit(id, kind, request) {
        const line = JSON.stringify(request);
        if (!Protocol.requestFits(line)) {
            delete backend._pending[id];
            backend.failed("request_too_large", "Request too large", kind);
            return false;
        }
        if (!backend._started) {
            backend._queue.push(line);
            return true;
        }
        process.write(line + "\n");
        return true;
    }

    // One place for the id, the pending entry and the submit, in that order.
    // Cancel and its reply rely on the entry existing before the request is
    // written, so every command goes through here.
    function _send(kind, fields, pending) {
        const id = backend._nextId++;
        const request = Object.assign({ id: id, cmd: kind }, fields);
        backend._pending[id] = Object.assign({ kind: kind }, pending);
        backend._submit(id, kind, request);
    }

    function listDir(path) {
        const clean = path || "";
        backend._send(Protocol.kinds.listDir, { path: clean }, { path: clean });
    }

    // Whole disks and partitions are the only rows the sidebar can act on;
    // the backend drops loop and RAM devices before replying.
    function devices(callback) {
        backend._send(Protocol.kinds.devices, {}, { callback: callback });
    }

    // One request for many paths, so a folder of 5000 files costs one batch.
    function stat(paths, callback) {
        backend._send(Protocol.kinds.stat, { paths: paths }, { callback: callback });
    }

    // The desktop Trash directory is owned by the backend, which also uses it
    // to confine permanent deletes.
    function trashPath(callback) {
        backend._send(Protocol.kinds.trashPath, {}, { callback: callback });
    }

    // Recursive sizes for folders, batched like stat. The backend walks the
    // tree and honours cancellation, so this never blocks the request queue.
    function folderSize(paths, callback) {
        backend._send(Protocol.kinds.folderSize, { paths: paths }, { callback: callback });
    }

    // On-demand thumbnail. The cache lives in the backend; this QML map only
    // avoids asking twice for the same path in one session.
    function thumbnail(path, callback) {
        const cached = backend.thumbnails[path];
        if (cached) {
            if (callback) callback(cached);
            return;
        }
        backend._send(Protocol.kinds.thumbnail,
            { path: path, size: 128 },
            { path: path, callback: callback });
    }

    // A cached file can be pruned while the app is open. Drop the stale path
    // so the next request goes to the backend and gets a fresh render.
    function forgetThumbnail(path) {
        if (!path || !backend.thumbnails[path]) return;
        var thumbnails = Object.assign({}, backend.thumbnails);
        delete thumbnails[path];
        backend.thumbnails = thumbnails;
    }

    // Leaving a folder kills decoders that are still running for it. The
    // backend answers with an error for the old id; since we drop the pending
    // entry here, that error is ignored instead of showing a notice.
    function cancelThumbnails() {
        const ids = [];
        for (const key in backend._pending) {
            if (backend._pending[key].kind === Protocol.kinds.thumbnail) ids.push(Number(key));
        }
        for (const id of ids) {
            delete backend._pending[id];
            backend._send(Protocol.kinds.cancel, { cancelId: id });
        }
    }

    // A write operation. The callback receives (ok, code, message) so the
    // caller can close a dialog or show the failure.
    function operation(cmd, fields, callback) {
        const request = Object.assign({ cmd: cmd }, fields);
        backend._send(Protocol.kinds.operation, request, { callback: callback });
    }

    function ping() {
        backend._send(Protocol.kinds.ping, {});
    }

    // StdioCollector keeps the whole stream, so consume only the new slice.
    function _read(text) {
        backend._buffer += text.slice(backend._consumed);
        backend._consumed = text.length;

        let newline;
        while ((newline = backend._buffer.indexOf("\n")) >= 0) {
            const line = backend._buffer.slice(0, newline);
            backend._buffer = backend._buffer.slice(newline + 1);
            backend._dispatch(line);
        }
    }

    function _dispatch(line) {
        const reply = Protocol.parseLine(line);
        if (!reply) return;
        // Id 0 is a protocol notice. It has no pending request and must never
        // retire one by id lookup.
        if (reply.id === 0) {
            backend.failed(reply.code, reply.error, "protocol");
            return;
        }

        const pending = backend._pending[reply.id];
        const pendingKind = pending ? pending.kind : "unknown";
        delete backend._pending[reply.id];

        if (!reply.ok) {
            if (pendingKind === Protocol.kinds.cancel) return;
            if (pending && pendingKind === Protocol.kinds.operation) {
                if (pending.callback) pending.callback(false, reply.code, reply.error);
                return;
            }
            if (pending)
                backend.failed(reply.code || "backend_error", reply.error || "Backend error", pendingKind);
            return;
        }
        if (!pending) return;

        if (pendingKind === Protocol.kinds.operation) {
            if (pending.callback) pending.callback(true, "", "");
            return;
        }

        if (pendingKind === Protocol.kinds.ping || pendingKind === Protocol.kinds.cancel) {
            if (pending.callback) pending.callback(reply.ok);
            return;
        }

        // One validation path for every reply kind. Adding a command needs a
        // name in protocol.js and a validator, not a new branch here.
        const validator = Protocol.validatorFor(pendingKind);
        if (!validator) {
            backend.failed("bad_result", "Unknown reply kind " + pendingKind, pendingKind);
            return;
        }
        const result = validator(reply.result);
        if (!result) {
            backend.failed("bad_result", "Invalid " + pendingKind + " from backend", pendingKind);
            return;
        }

        if (pendingKind === Protocol.kinds.cancel) return;
        if (pendingKind === Protocol.kinds.thumbnail) {
            var thumbnails = Object.assign({}, backend.thumbnails);
            thumbnails[pending.path] = result.file;
            backend.thumbnails = thumbnails;
            if (pending.callback) pending.callback(result.file);
            return;
        }
        if (pendingKind === Protocol.kinds.stat) {
            if (pending.callback) pending.callback(result.stats);
            return;
        }
        if (pendingKind === Protocol.kinds.folderSize) {
            if (pending.callback) pending.callback(result.sizes);
            return;
        }
        if (pendingKind === Protocol.kinds.trashPath) {
            if (pending.callback) pending.callback(result.path);
            return;
        }
        if (pendingKind === Protocol.kinds.listDir) {
            backend.listing(reply.id, result.path || pending.path, result.entries);
            return;
        }
        if (pending.callback) pending.callback(result);
    }
}

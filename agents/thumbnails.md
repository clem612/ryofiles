# Role: thumbnails

Owns: `backend/thumbnails.go`, `sandbox.go`, `fileuri.go`, `pngmeta.go`,
`isolation_test.go` and the thumbnail parts of `thumbnails_test.go`.

Read first: `../SECURITY.md` rules 4 to 7 and the research sections about
glycin, KIO and the freedesktop thumbnail standard.

Rules for this role:
- Every decode goes through `sandboxProcess`. Never add an unsandboxed
  fallback. If bwrap, prlimit or the decoder is missing, return
  `sandbox_unavailable` and show a generic icon.
- Keep `--unshare-all`, `--die-with-parent`, `--new-session`, `--clearenv`,
  read-only `/usr`, one input at `/in`, one output at `/out`, the rlimits and
  the 64 MiB `/dev/shm` cap. A decoder gets no network and no host paths.
- Keep at most two decoders in flight and deduplicate by cache key.
- Cache stays under `~/.cache/ryofiles/thumbnails`, directories 0700, files
  0600. Verify metadata, including `X-Ryofiles::MTimeNano`, before a hit.
  The entry name hashes the URI and the source mtime nanoseconds, so an
  edited file never reuses a served path. Failures get labelled markers that
  expire. Writes are temp plus rename.
- Validate generated PNGs in Go before caching them. Qt must only load PNGs
  we generated; it must never decode bytes from an original file.

Checks before reporting done:
- `go test -count=1 ./...`
- `go test -race ./...`
- `go test -count=1 -run TestSandboxIsolation -v ./...`
- a real render test for every file type you changed
- `bin/ryoku-dev-lint-qml ../quickshell` from the worktree root if QML changed

Do not change protocol, operations or general frontend code. Leave changes
uncommitted for the user to hand-test.

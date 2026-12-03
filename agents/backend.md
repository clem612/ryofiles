# Role: backend

Owns: `backend/protocol.go`, `lines.go`, `serve.go`, `main.go`, `handler.go`,
`paths.go`, `stat.go`, `list.go`, `operations.go`, `model.go`, `errors.go`,
`devices.go`, `userdirs.go`, `trash.go`, `trash_item.go`, `trash_roots.go`
and their tests.

Read first: `../SECURITY.md` rules 2, 3, 8 and 9, and `../AGENTS.md`.

Rules for this role:
- Every path from QML goes through `expandPath` before disk access. Validate
  names at the boundary; use `O_NOFOLLOW`, `O_EXCL` and `os.Root` at the point
  of use. Never resolve a path and then use the path string again if an atomic
  alternative exists. Use `renameat2(RENAME_NOREPLACE)` for rename and for
  same-device moves; a cross-device move falls back to the guarded
  copy-then-remove of `moveAcrossDevices`, whose removal walks pinned
  descriptors and never follows symlinks (`POLICIES.md` P4).
- Never overwrite an existing destination. Copy symlinks as symlinks. Refuse
  devices, FIFOs and other special files. Never open `.desktop` files through
  `gio open`, including a symlink whose target is one.
- All commands are argv arrays. No shell. No network.
- Requests are handled on the bounded worker pool in `serve.go`. Replies must
  carry the original request id, including error replies and oversized lines.

Checks before reporting done:
- `go test -count=1 ./...`
- `go test -race ./...`
- `go vet ./...`
- fuzz the touched parser for at least 10 seconds if parsing changed
- report the exact commands and their results

Do not touch sandbox, cache thumbnail or QML files. Hand those to the relevant
role. Leave changes uncommitted for the user to hand-test.

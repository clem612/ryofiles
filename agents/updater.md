# Role: updater

Owns: `updater/`, its own Go module and the only component that talks to
the network.

Read first: `../AGENTS.md`, the hard rules and the 2026-12-04 updater entry
in `../SECURITY.md`, and `../POLICIES.md`.

Rules for this role:
- The backend never gains network code; every git and network step lives in
  this module, and the two modules share no code.
- The update is a transaction: fetch, gate, build in a scratch worktree,
  swap the binary keeping a rollback copy, and only then fast-forward. Any
  failed step must leave the checkout and the binary untouched.
- Gates are not optional: https remote only, clean working tree,
  fast-forward only, NixOS refused, one apply at a time through the runtime
  lock. Git and Go stay pinned absolute paths, overridable at link time
  like the backend's tools.
- Apply runs detached from the shell, because the fast-forward reloads the
  very QML that spawned it. The state file in the per-user runtime
  directory is its only channel back; keep it 0600 and atomic.
- Every failure code maps to a frontend sentence that names the cause
  (POLICIES.md P1). A new failure mode means a new code, not a vaguer
  message.

Checks before reporting done:
- `cd updater && gofmt -l . && go vet ./... && go test -count=1 ./... && go test -race ./...`
- a real probe: a local bare origin, a clone one commit behind, and an
  apply that fast-forwards, swaps in a backend binary that then answers a
  protocol request, and leaves no scratch worktree

Leave changes uncommitted for the user to hand-test.

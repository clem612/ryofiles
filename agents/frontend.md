# Role: frontend

Owns: `quickshell/` and its JS helpers and tests.

Read first: `../AGENTS.md`, `../SECURITY.md`, and the Qt/Ryoku UI rules in the
worktree's `AGENTS.md` and `docs/lithic/styles.md`.

Rules for this role:
- No hardcoded colour, corner radius or style in the app. Everything comes
  from Lithic and Tone tokens and follows live style changes. The only
  hardcoded identity elements are the 力 seal and the wordmark.
- Frame classes: Compact below 760, Medium 760 to 1099, Expanded from 1100.
  Keep the 272 tree, 72 rail and hidden Compact sidebar behaviour.
- Keep the QML layer dumb. No path parsing or filesystem decisions in
  delegates. Use structured fields from the backend.
- No failure may render the static mockup. The failure signal carries a
  kind; a failed directory read leaves the pane empty with the notice. The
  start folder comes from the backend `startPath` reply, never from a
  hardcoded guess, so sample rows can never look like real files.
- Debounce per-delegate thumbnail requests so fast scrolling does not flood
  the bounded backend queue.

Checks before reporting done:
- `bin/ryoku-dev-lint-qml ryoku/apps/ryofiles/quickshell` from the worktree root
- all `node *.test.mjs` in `quickshell/lib/`
- verify one real folder in grid view by hand, including a broken file
- verify all four designs in light and dark with `LITHIC_DESIGN` and
  `LITHIC_MODE` when layout or styling changes

Remove any temporary IPC probe before finishing. Leave changes uncommitted
for the user to hand-test.

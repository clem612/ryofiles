# ryofiles

A private-first file manager for Ryoku, drawn in the desktop's live design
language. It is a Quickshell frontend over a small Go backend, both in this
directory. See `ROADMAP.md` for the version plan, `BACKLOG.md` for ideas that
are not scheduled yet, `OPEN-BUGS.md` for known bugs, and `FIXES.md` for recent
bug records.

## Layout

```
ryofiles/
  quickshell/            the Quickshell app (qs -p .../quickshell)
    shell.qml            entry point: ShellRoot, FloatingWindow, style watchers
    MainWindow.qml       all layout and spacing knobs, navigation, operations
    FileListItem.qml     one row in the list layout
    FileGridItem.qml     one tile in the grid layout
    FileContextMenu.qml  the Lithic right-click menu
    OperationDialog.qml  rename, destination and trash confirmation prompts
    PropertiesDialog.qml  read-only details for one item, a folder or a group
    PropertiesSection.qml  one hairline section of the properties sheet
    HeadingTicks.qml     the masthead tick ruler under the pane heading
    PlacesGroup.qml      one collapsible group of the Places rail
    RyokuBrand.qml       力 seal and wordmark
    SidebarToggle.qml    the pane-frame toggle plaque
    SidebarGlyph.qml     the morphing glyph inside that plaque
    nav/TreeRow.qml      the Hub's nav row, unchanged
    Singletons/Backend.qml  the one process bridge to the Go backend
    Singletons/Tone.qml  design tokens derived from Lithic
    Singletons/Icons.qml real icon theme paths via ryoku-shell
    lib/                 pure JS helpers, each with a Node test
  backend/               Go backend, line-delimited JSON over stdin/stdout
  ryofiles.desktop       launcher, behind flock + ryoku-summon
  ROADMAP.md             private version plan
  BACKLOG.md             unscheduled ideas
  OPEN-BUGS.md           known bugs not fixed yet
  FIXES.md               recent bug records
```

## Running it privately

For development, run the script from this checkout. It builds the backend,
then opens the frontend from the real script directory even through a symlink:

```
./run.sh
```

The backend binary is resolved from `../backend/ryofiles-backend` relative to
the shell directory, or from `PATH` when installed. It is ignored by git.

The installed launcher is `~/.local/share/applications/ryofiles.desktop`. It
uses `ryoku-summon`, the `ryoku-ryofiles-lock` helper and `qs -p` at this
checkout for now, so an edit is picked up by reopening the app. The helper
keeps the lock in the per-user runtime directory and pins `flock` and `qs` by
absolute path.

## Tests and checks

- `go test ./...` in `backend/` covers protocol, paths, listing, stat,
  operations and thumbnails, including real ffmpeg and pdftoppm renders.
- `node *.test.mjs` in `quickshell/lib/` covers response validation, file kind
  mapping, search filtering and file URLs.
- QML lint lives in the Ryoku repo as `bin/ryoku-dev-lint-qml`. It is not
  shipped here; use `qmllint` locally and watch for QML errors on launch.
- Design verification uses environment overrides, no config changes:
  `LITHIC_DESIGN=lithic|material|adwaita|fluent` and `LITHIC_MODE=dark|light`.
  All eight combinations load with no QML errors and distinct plane colours.

## Design and behaviour

Security is a hard requirement here, not a final pass. `SECURITY.md` holds the
threat model, the rules, what the mature file managers do, and a dated log of
every security change. Read it before changing the backend.

All surfaces read live Lithic tokens. There is no in-app style or colour
picker, no hand-set colour or corner radius. The app watches the four files
Lithic resolves its look from and calls `Lithic.reload()` on change, so a style
change in Ryoku Settings retints the open window live.

Frame classes follow Ryotunes 2.0.0: Compact below 760dp, Medium 760 to 1099,
Expanded from 1100. Expanded shows the 272px tree and lets the reader fold it
to a 72px rail. Medium forces the rail. Compact hides the tree and lets the
search icon expand into a field. The pane cuts are large at the head and mid
at the foot, as in the native frame.

The header text uses one shared `monoSm` role with uppercase and tracking, and
the tick ruler is a copy of the Hub masthead's ruler: a tick every 8px, every
fifth taller, on a full-width 1px baseline. The wordmark and 力 seal are the
only hardcoded identity elements.

Keyboard shortcuts: Ctrl+L focuses the path field, Ctrl+F focuses search,
Alt+Left and Alt+Right move through history, F2 renames the selection, Delete
trashes it, and Escape dismisses the menu and clears the selection.

## Backend protocol

One JSON request per line, one reply per line, matched by `id`. Commands:
`ping`, `listDir`, `stat`, `thumbnail`, `open`, `rename`, `copy`, `move`,
`trash`, `emptyTrash` and `cancel`. Errors carry a stable `code` and a human message. `listDir` returns
name, path and a coarse kind; size and mtime come from a separate batched
`stat` so a large directory needs no stat per delegate. Thumbnails are cached
under `~/.cache/ryofiles/thumbnails`, bounded to 128 files and keyed by path,
mtime and size.

## Packaging notes

This app is private and uncommitted to any release lane. For a future PR into
Ryoku it needs the normal gates: repo commit trailers, delivery check,
`qmllint` and `go test`. It should ship as part of `ryoku-desktop`, with its
desktop file and icon installed by the same path as other apps. Its backend
binary must be built by the package, like `ryoku-hub` and `ryostore`, not
expected from a developer toolchain. Until then the private launcher and the
staged QML copy are the only install steps, and none of them are part of a
package or installer.

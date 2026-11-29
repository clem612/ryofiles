# ryofiles backlog

Ideas that are wanted but not yet scheduled. Nothing here is a promise and
nothing here has a version. When an idea becomes a commitment, move it into
`ROADMAP.md` as a version with a goal, a checklist and a "done means" line.

The rule still applies: a feature lands with a test or a measurement, not a wish.

## Information and viewing

- recursive file and subfolder counts for a selected folder, as an opt-in
  property so a huge folder does not block the UI
- preview pane with metadata such as EXIF, dimensions and duration
- zoom levels beyond the three view sizes in v0.13.0
- archive browsing as virtual folders for zip and tar
- system icon theme support through `image://icon`
- tags, ratings and colour labels stored in sidecar metadata

## Navigation

- tabs, with several folders open at once
- split view
- breadcrumb editing and a bookmarks view beyond the Places list (custom Places
  entries are v0.16.0)
- type-to-search and standard location shortcuts
- recent files and frequently used folders
- a Trash place beside Places
- devices that follow mount and unmount events live

## File operations

- a real progress dialog for copy and move, with pause and resume (the sidebar
  work bar is v0.11.0; this entry is for the detailed dialog)
- conflict handling: skip, replace, rename or keep both
- trash with original-path metadata and restore
- bulk rename, create file or folder, duplicate and open-with chooser
- undo and redo for file operations
- clipboard that survives across folders and tabs
- drag to move or copy, middle-click to open, rubber-band selection

## Search and organisation

- recursive search with filters for name, type, size, date and content
- saved searches
- filter and sort by more fields, with grouping by type
- disk usage and free space per place

## Desktop integration

- Ryoku Settings page for its own options, without duplicating a settings UI
- default-handler integration through `mimeapps.list`
- terminal here and drag to the dock
- reduced motion, contrast and tint like every Ryoku surface
- a Ryoku icon pack contributed as its own theme

## Correctness and safety

- filesystem change events through inotify, with cache invalidation on edit
- a persistent sandboxed decoder worker for speed
- chunked reads and lazy models for very large folders
- accessible names, keyboard focus and screen-reader labels
- design-preview parity checks

## Packaging

- network shares such as SMB and NFS
- signed releases and an update lane matching Ryotunes and Ryoport
- an optional branding or identity pass after stable release

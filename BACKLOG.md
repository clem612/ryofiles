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
- column chooser for the list view, with size, date, type, owner and
  permissions as optional columns
- natural numeric sort so item2 comes before item10, stored with the other
  private view choices
- checksum tool: SHA-256 for selected files using Go's standard library,
  bounded reads with cancellation, copy to clipboard and verify a pasted hash
- manifest export: JSON or CSV listing of a folder with names, sizes and dates,
  hashes opt-in, chosen output path, never overwriting an existing file
- copy path and copy as URI: context menu actions that put the absolute path
  or the file URI on the system clipboard
- hidden files toggle on Ctrl+H, with the dot-prefix rule stated in the UI
- remember view mode, size step, sort direction and the hidden-files choice in
  a private 0700 config file so they survive a restart
- tags, ratings and colour labels stored in sidecar metadata

## Archives and media

- Archive support: browse zip and tar as virtual folders, extract into a chosen
  folder without overwriting, and create archives, all in one feature. Parsing
  and extraction stay inside the bwrap sandbox with size bounds. Refuse absolute
  paths, `..` and symlinks that escape the destination. Add hostile-archive
  tests before the first release; the security log records the Ark
  path-traversal CVE. Format details need a primary-source check first.
- Image upscaling: call the shipped `waifu2x-ncnn-vulkan` binary with a fixed
  argv array, never with a shell string built from a path. Write a new file
  beside the source and never overwrite it. Report progress through the work
  panel and honour cancel. Video upscaling is a separate, frame-by-frame item.
  Check the exact command behaviour against primary docs before coding.

## Integrations

- LocalSend: send selected files to nearby devices and receive shared files
  into the current folder. Handoff goes through the LocalSend app or a small
  helper, because the Go backend must never contain network code. Needs a test
  proving the handoff and that no decoder runs unsandboxed.

## Navigation

- tabs, with several folders open at once
- split view
- breadcrumb editing and a bookmarks view beyond the Places list (custom Places
  entries are v0.16.0)
- type-to-search and standard location shortcuts
- recent files and frequently used folders
- a Trash place beside Places
- devices that follow mount and unmount events live
- safe eject for a removable device from the sidebar, after confirming that no
  work is using it

## File operations

- a real progress dialog for copy and move, with pause and resume (the sidebar
  work bar is v0.11.0; this entry is for the detailed dialog)
- conflict handling: skip, replace, rename or keep both
- trash with original-path metadata and restore
- bulk rename, create file or folder, duplicate and open-with chooser
- undo and redo for file operations
- operation history for the current session only, with timestamps and repeat
  or retry actions; kept in memory so no paths are persisted to disk
- clipboard that survives across folders and tabs
- drag to move or copy, middle-click to open, rubber-band selection

## Search and organisation

- recursive search with filters for name, type, size, date and content
- saved searches
- duplicate finder: filter by size first, hash in bounded batches, honour
  cancel, group matches and never delete automatically
- filter and sort by more fields, with grouping by type
- disk usage and free space per place

## Desktop integration

- default-handler integration through `mimeapps.list`
- terminal here and drag to the dock
- reduced motion, contrast and tint like every Ryoku surface
- a Ryoku icon pack contributed as its own theme

## Private storage

- Locked folder: encrypt files with a vetted library such as age, derive the
  key from a password with a slow KDF, and keep the key only while unlocked.
  Store opaque filenames with encrypted metadata so other file managers cannot
  read names or contents. Decrypt into a private 0700 path and clean up on
  close. The Go backend stays network-free. Honest limit: another file manager
  running as the same user can still delete or rename the encrypted files, so
  this is read protection only.
- Protected vault: real delete protection through a root-owned store and a
  privileged helper installed by a system package. The helper owns the key,
  checks the password and mediates every read and write over a narrow IPC.
  Ryofiles gets no direct filesystem access. Deletion requires sudo or an
  explicit helper password check. Decoders remain inside bwrap and plaintext
  goes through a private fd or temporary mount. Needs a service unit,
  privilege-boundary tests and a review before it ships. Unscheduled until the
  standalone package and review gates exist.

## Settings

- one app settings window opened from the three-dot button in the top right,
  owned by Ryofiles rather than a page in the desktop Settings app
- view mode, size step, sort direction and hidden-files toggle in that window
- thumbnail controls in that window: refresh one preview and clear the cache,
  both with confirmation
- shortcut sheet in that window, listing the keyboard actions
- no Ryoku Settings page entry; settings live only in this app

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

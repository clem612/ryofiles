# Ryofiles known limitations

This file lists what Ryofiles does not do yet and where a feature has a
deliberate limit. The 0.x pre-alpha series is for testing and review.
Development takes place on `unstable`. There is no stable build yet.

It is not the bug list (that is [`OPEN-BUGS.md`](../OPEN-BUGS.md)) and not the
plan (that is [`ROADMAP.md`](../ROADMAP.md) and [`BACKLOG.md`](../BACKLOG.md)).
Some items below are deliberately deferred until after beta; others are rough
edges planned for beta. If something here surprises you, causes trouble or
looks like data loss, report it. Findings are triaged into `BACKLOG.md` rather
than fixed ad hoc.

## Refreshing and outside changes

- Ryofiles watches the open folder for changes made by other apps through
  Linux inotify. New, renamed, deleted and edited items refresh the listing,
  selection details and preview automatically, and an open search re-runs when
  the searched folder changes. Subfolders are watched only while open, Trash
  is not watched, and changes that a filesystem does not report through
  inotify still need Refresh (F5 / Ctrl+R).
- An edited image in the open folder gets a fresh preview on the next change
  event. A file edited outside the watched folder, or in Trash, refreshes
  after you leave and return or press Refresh.
- Thumbnails and metadata are cached. A very large folder can be slow to
  revisit if its previews were pruned from the 512 MB cache.

## Navigation and search

- Search is in the bar at the foot, also with Ctrl+F, Ctrl+Shift+F or Search
  files in the three-dot menu. Here searches
  the open folder and its subfolders; Everywhere searches from the filesystem
  root and skips top-level virtual folders (/proc, /sys, /dev and /run), and
  the chosen scope is remembered. Search filters by name, type, size, modified
  date and text content. It returns at most 500 results and stops after
  200,000 visited entries, saying the results are incomplete; content search
  reads regular files up to 8 MiB and skips binary files and larger files,
  counting the large ones in the status line. Hidden files and folders follow
  the Ctrl+H toggle. Search is unavailable in Trash, and each tab keeps its
  own search; a restored tab brings back its query, filters and open bar and
  reruns the search.
- There is no split view. The three-dot menu has no Split View entry.
- Tabs are saved in `~/.config/ryofiles/session.json` and restored at launch:
  each tab's folder, back and forward history, search bar state and
  selection, plus the tab order and the active tab. Search results
  themselves are not saved — a restored search reruns — and a missing,
  unreadable or malformed session falls back to opening Home.
- There are no frequent folders,
  typing jumps to a name but does not search, and there is no drag reordering of pinned Places entries. Adding and
  removing pins works.
- Network shares such as SMB and NFS are not supported. Devices shows local
  block devices plus phone and camera storage that GVfs mounts locally over
  MTP, PTP/gphoto2 or AFC; Ryofiles asks GVfs to mount a newly connected
  phone automatically and watches GVfs volume events so reconnects appear
  without waiting for the device poll. Phone storage opens, refreshes and
  disconnects like a mounted folder, but cannot be mounted, unmounted or
  ejected from Ryofiles. Phone storage has no desktop Trash. The file menu
  and Delete key ask before permanently deleting a selection. Deleting a
  folder includes its contents and cannot be undone. Copy or move conflicts
  that require moving the existing phone item to Trash are refused; Skip and
  Keep Both remain available. Copies to phone storage use the phone's own
  permissions and dates and verify the copied files and folders before
  reporting success. If permissions, executable bits, ACLs or extra
  attributes cannot be carried, Copy asks before copying file contents only,
  while Move keeps the original. Moves also verify the full tree before
  removing a phone source and report any verified hidden recovery name if
  cleanup cannot finish. Phone transfers run one at a time and defer device
  scans and live folder refreshes until they finish.

  PTP/gphoto2 cameras and ordinary AFC iPhones/iPads appear as their mount
  root, while MTP and AFC house-arrest mounts expose their storage or app
  folders as separate rows. Copy and Move from PTP or AFC storage to the
  computer work with the same verification, and permanent deletion asks for
  confirmation first. Copies from PTP or AFC skip permission and timestamp
  metadata and use private local defaults (`0600` files and `0700` folders)
  because the device reports synthetic or transport-dependent permissions.
  Move from PTP or AFC copies, verifies and then deletes the device source in
  place instead of renaming it, so an interrupted cleanup can leave a verified
  copy on the computer and part of the source on the device. Writes to PTP or
  AFC storage (Copy or Move to the device, creating, renaming, linking,
  permissions, text saving, archive extraction, shrinking and git changes)
  are refused with a clear message because no verified no-overwrite publish
  path exists yet. PTP copy, move, permanent delete, write refusals and root
  protection were verified on a realme phone in PTP mode on 2026-12-27. AFC
  hardware verification, PTP/AFC write support and metadata preservation
  remain deferred; see
  [docs/phone-transfer-plan.md](phone-transfer-plan.md#ptp-and-afc-coverage-2026-12-27).

## Files, folders and Trash

- Copy and move conflicts offer Skip, Keep Both (with a chosen or automatic
  numbered name) and Replace, which moves the existing item to Trash first. Files
  up to 256 MB are read to say whether both are the same.
  Link conflicts still refuse with the existing-name message.
- Ryofiles preserves hard links within one transferred folder. Separate
  selections are independent transfers. A name outside the folder stays
  on its original filesystem and cannot share the new file across disks.
- Names that cannot be represented as UTF-8 are omitted with a warning.
  Empty Trash is unavailable while Trash contains such names.
- Copy and move have no detailed progress dialog. The bar at the foot shows
  running work and can pause or stop it.
- There is no bulk rename, duplicate or session operation history.
- **Open with** shows the desktop's associations and installed apps that
  declare the file's MIME type or an alias. **Show all apps** loads the
  remaining visible installed apps. An association alone can offer a one-off
  launch. **Always use** requires a matching declaration and a specific
  type. A desktop's existing default can remain visible even when it hides
  its menu entry. Generic and unknown types cannot gain a default here.
  Extensions sharing a MIME type share a default. The picker changes only
  that type in the user's `mimeapps.list`. If the type changes before
  saving or resetting, reopen the picker to review the new type. There
  are no custom commands or controls for other association sections.
- Undo and Redo live in memory for the current session and are lost when the
  app closes. They cover renames, same-filesystem moves, Trash and Restore,
  Create New, Copy, Link and permission edits. Permanent delete, Empty Trash
  and cross-filesystem moves are never undoable. Keep Both copies and moves
  replay their exact chosen names; an older backend refuses those named steps
  rather than using a different name.
- Undo and Redo require a backend and filesystem that can identify the
  item, including its creation time. If a file has been replaced, Ryofiles
  skips it and explains why. Other items in the group can still succeed.
  Editing the same file in place does not make it a different item.
- Permissions editing covers only the basic Owner, Group and Others
  Read, Write and Execute bits. Ownership and special bits (setuid, setgid,
  sticky) are preserved but cannot be changed here. Symlinks, Trash entries,
  `/`, special files and mixed-mode selections stay read-only.
- Create New offers text, empty, Markdown and CSV files, folders, and blank
  Word and Excel documents. Word and Excel creation needs a filesystem that
  supports unnamed temporary files.
- The home Trash uses an absolute `XDG_DATA_HOME`, falling back to
  `~/.local/share` for missing, empty or relative values. The merged view
  also includes supported per-user Trash directories on mounted volumes.
  Two items with the same name from different trashes show as separate rows.
- Restore puts an item back under its original name without overwriting. It
  refuses when the original folder is gone or the Trash record is missing or
  corrupt. Permanent delete and Empty Trash cannot be undone.
- Archives: a zip can be opened with its password, a locked 7z or rar cannot.
  Names in an old archive that are not UTF-8 are left out of the look inside,
  and Compress makes no locked archives. The look inside lists 5000 entries.
  A file in there opens to read up to 256 MB; an archive inside an archive has to
  be extracted first.
- The shelf holds 500 items, one shelf for all windows. A folder on it takes
  what lies in it along. Files from another app cannot be dropped on it.
- Two folders: comparing reads names, sizes and times. Only a file the other side
  has under another name is read. It does not go into folders. The second one shows tiles or a list, follows
  the order of the first, and has no search and no Trash. Holding a file at its
  edge does not move it along yet.
- Git: no push, fetch, merge, deleting a branch or throwing changes away. Whole
  files are committed, not parts of one. A repository of another user is left
  alone. Files kept with git-lfs or another filter can show as changed when
  they are not, because the filter does not run for a look. What another program
  writes deeper in the repository shows when the window gets the keyboard, or
  with F5. The list holds
  2000 files, and a repository git needs more than 8 seconds for is not asked
  again.
- What fills a folder: other disks mounted in there are left out, and said so. It adds up everything before it shows a number. A file with
  several names counts once, and files that share their data on btrfs count each
  in full.
- Copies: only files of 1 MiB and more, and none in hidden folders or those that
  programs fill, such as `node_modules`.
- There are no tags, ratings or colour labels, no checksum tool, no manifest export
  and no image upscaling.
- Drops from other apps always ask for confirmation. There is no setting to
  skip that confirmation yet. Drags out of Ryofiles are copy-only.
- Copy, cut and paste between Ryofiles and other apps need Wayland
  data-control (`ext_data_control_v1` or `zwlr_data_control_v1`). When it is
  unavailable, the clipboard falls back to working inside Ryofiles only.
  On a desktop without a clipboard manager, an update can clear a file
  selection copied in Ryofiles when its backend restarts. Paste before
  updating or copy the files again afterward. The originals stay in place.

## Viewing, sorting and previews

- There are seven fixed view sizes. There are no finer zoom levels.
- List and Grid sort by name, A to Z or Z to A. Details can also sort by its
  columns. Natural numeric ordering is not implemented, so `item10` can sort
  before `item2`. There is no grouping.
- The Details Size column shows file sizes and immediate folder item counts,
  not recursive folder totals. Recursive totals appear in Properties, the
  selection footer and the preview pane.
- The preview pane shows only what the backend can verify. Unknown fields stay
  empty and are never guessed. Camera and capture date come from JPEG EXIF
  only. Image dimensions come from Go's in-process decoders for PNG, JPEG,
  GIF, BMP and static WebP, and from sandboxed `ffprobe` otherwise. Video and
  audio duration come from sandboxed `ffprobe`. The pane hides in compact
  windows.
- In-process still decoding is capped at 64 MiB and 2 megapixels (1 megapixel
  for JPEG). Larger files and other formats (AVIF, video, PDF, animated WebP)
  go through the sandboxed decoder. Each of those starts a sandbox process, so
  large-image previews are slower than Dolphin's. A persistent decoder worker
  is deferred.
- On NixOS, PDF previews use `pdftoppm` without a fontconfig configuration in
  the sandbox, so non-embedded PDF fonts may render incorrectly.

## Devices, desktop and updates

- Mount, unmount and eject use `udisksctl`. System partitions cannot be
  unmounted or ejected, eject refuses internal drives, and boot, swap,
  encrypted and kernel volume members are hidden. Unmounted partitions on the
  disk holding the running system are hidden.
- The Open with picker can set a default for one file's MIME type, but there is
  no standalone default-handler editor for `mimeapps.list`, no Terminal Here
  action and no drag to the dock. Opening uses the desktop's configured default
  handler; for empty files it prefers the configured empty-file handler as
  GNOME Files does, then the type resolved from the extension. Terminal apps
  open through `xdg-terminal-exec`; without a helper the notice says the app
  needs a terminal.
- The date in many new names is the day a file was changed, not the day a photo
  was taken. A pattern that takes very long to match holds the window up.
- Live folder icons need a per-user launcher, `jq` and the optional
  `./install.sh --adaptive-icon` systemd user watch. System packages use
  the static icon. An in-app upgrade alone leaves an older launcher unchanged.
- There is no published stable build yet. New tarballs follow their own
  [release channel](release-channels.md). The unstable updater considers
  the first page of up to 100 releases. The 0.36.0 and 0.36.1 updaters can
  offer either kind of release. Switching channels requires a manual install.
  Automatic updates require a release tarball under your own home or data
  directory. Source
  checkouts, NixOS and distro
  packages under `/usr` do not update themselves; the checkout, the flake and
  the package manager own those. A system copy, a tree owned by another
  account and a folder your account cannot write are refused rather than
  guessed at.
- The updater trusts GitHub releases through the repository's account. The
  published `.sha256` catches a damaged or partial download, not a
  compromised release, and signed releases are not available yet.
- Only Linux x86_64 is built. The seccomp allowlist does not compile for arm64
  yet, and the Nix flake builds only `x86_64-linux`.

## Security and privacy

- Ryofiles is pre-alpha and has not had an independent human security review.
  The review packet in
  [`docs/security-review-v0.15.0.md`](security-review-v0.15.0.md) remains
  open. Try it on a machine you can afford to reinstall, and keep backups of
  anything important.
- The Go backend contains no network code. The only network component is the
  release updater, which is active only in a tarball install; a source
  checkout, NixOS and a distro package refuse it. The Nix package still ships
  the helper so it can name the reason.
- There is no locked folder or app-level encryption and no protected vault.
  Files stay readable by any app running as your user. Both ideas are in the
  backlog only.
- Untrusted C decoders run in a bwrap sandbox behind a syscall allowlist.
  Small stills use Go's memory-safe decoders under fixed caps. There is no
  unsandboxed C decoder fallback.
- A few trusted-session helper lookups are not pinned: the launcher chain
  calls `ryoku` through `PATH` to raise an open window, and the icon index runs
  `ryoku-shell icons` through `PATH` from QML. The process-wide
  `QML_XHR_ALLOW_FILE_READ` flag is kept for Lithic startup and guarded
  against untrusted QML paths.
- Empty Trash checks the supported folders it lists. A change during
  deletion can interrupt the operation after some entries are gone.
  A shortcut target survived testing on a private temporary filesystem;
  exFAT cannot store symlinks, so that case cannot be repeated there.
  Listing, Restore, single deletion and Empty Trash were verified on a
  physical exFAT removable volume with the permission-synthesized Trash
  root fix.

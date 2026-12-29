# Ryofiles security contract

This file is the working security record for Ryofiles. It is written for the
maintainer and for a future reviewer. Every change made in the name of security
is logged at the bottom with the exact command or test that verified it.

The reason this file exists: a file manager reads and writes every file on the
machine. A flaw here is not a cosmetic bug. A decoder bug reached through a
crafted image or PDF can become code execution, and a mistake in an operation
can destroy data. The one thing the desktop must never do is break here.

## Reporting a vulnerability

Use the latest published `0.x` pre-alpha for testing. Fixes land on
`unstable`. The frozen `main` branch holds a historical pre-alpha.

Report problems privately to the maintainer. Include what you saw, what you
expected, the version and
the exact steps or command that showed it. Confirmed problems are fixed before
the app is proposed upstream. There is no published response time yet.

## Security design in plain language

The app has four gates. Each one has one job:

1. The Go backend is the only validator. QML holds user intent, such as which
   paths were picked, but never decides whether a path is safe.
2. Paths never become shell text. Commands use fixed argument arrays, with
   `--` before user data where the tool supports it.
3. Thumbnail decoders run as hostile code: bwrap sandbox, no network, cleared
   environment, read-only system view, one input file, one output directory,
   seccomp filters, resource caps and a hard timeout.
4. The thumbnail cache is private. It lives under `~/.cache`, uses 0700
   directories and 0600 files, and checks type, ownership and permissions.

Known gaps live in `OPEN-BUGS.md`. Fixed problems with their proof live in
`FIXES.md`. The dated change log below keeps the history.

## Threat model

What we defend against:

- A hostile file downloaded from the internet or received from someone else.
  Its bytes are untrusted input to ffmpeg, pdftoppm and Qt's image decoders.
- A hostile filename or path. Names and paths cross from QML into the Go
  backend and must never turn into shell text or escape a directory.
- Cache as an attack surface. Symlinks, wrong permissions, stale entries and
  half-written files can leak data or make us decode the same hostile file
  again and again.
- Crashes and hangs. A broken decoder must not take down the shell or freeze
  the UI.
- Data loss. An operation must not silently overwrite, must not follow a
  symlink into the wrong tree, and must be undoable where the platform allows.
- Privacy leaks. No telemetry, no network calls, no file contents in logs.

What we assume:

- The user's own session is trusted. We do not defend against a malicious
  process already running as the user, nor against root.
- The Linux kernel and the installed decoders are not malicious, only buggy.
- bwrap is present on a packaged Ryoku system. If it is absent, thumbnails are
  disabled rather than decoded unsafely.

## Hard rules

1. No network code in the backend. Ever.
2. Never build a shell command from a path or name. Arguments go as an argv
   array, with `--` before user data where the tool supports it.
3. Every path from QML is expanded and cleaned in one place before any disk
   access. Names are validated before use.
4. Untrusted C decoders never run in the backend process. Image, video and PDF
   decoders that parse hostile bytes in C run in a sandbox with no network, a
   read-only view of the system, one input file, one output directory, a
   cleared environment, a memory cap, a CPU cap, a file-size cap and a
   wall-clock timeout. The one exception is a still image that fits the fixed
   caps (64 MiB, 2 MP, 1 MP for JPEG), decoded in process with Go's
   memory-safe `image` packages. AVIF, video, PDF, animated WebP and oversized
   stills still use the sandbox.
5. If the sandbox cannot start, return an error and show the generic icon. Do
   not retry unsandboxed.
6. Cache files live under `~/.cache`, never beside user files. Directories are
   0700, files 0600. Writes are temporary-file plus atomic rename in the same
   directory. Cache entries are checked for type, ownership and permissions.
7. Failures are cached per application so a broken file is not decoded on
   every visit.
8. Destructive operations go through trash by default. Refuse overwrite by
   default. Confirm in the UI. Report errors honestly.
9. Bound all concurrency. A folder with 1000 files must not start 1000
   decoders.
10. Every security change lands with a test. Protocol, paths and names also
    get fuzz tests.
11. Nothing ships before the maintainer has used it by hand and approved.

## Research: how the mature managers do it

### Thumbnails are treated as running hostile code

GNOME's glycin (used by Loupe and GTK4) spawns one sandboxed process per image
with `bwrap` or `flatpak-spawn --sandbox`. It uses `--unshare-all`,
`--die-with-parent`, a read-only `/usr`, no network, a cleared environment, a
seccomp syscall allowlist, `setrlimit(RLIMIT_AS)` for memory, and closes all
fds above 2. File bytes arrive over a Unix socket and pixels come back in a
sealed memfd. Decoders are in Rust for memory safety, and a decoder crash does
not kill the app.
Sources: https://github.com/GNOME/glycin/blob/main/README.md ,
https://blogs.gnome.org/sophieh/2023/08/30/viewing-images-in-gnome-loupe-and-glycin/ ,
https://blogs.gnome.org/sophieh/2025/06/13/making-gnomes-gdkpixbuf-image-loading-safer/ ,
https://glycin-823c56.pages.gitlab.gnome.org/rust/src/glycin/sandbox.rs.html

GNOME's desktop thumbnailer scripts have three sandbox types, none, bwrap and
Flatpak. The bwrap form read-only-binds `/usr`, exposes one input file and an
output directory, and has no network.
Source: https://github.com/GNOME/gnome-desktop/blob/master/libgnome-desktop/gnome-desktop-thumbnail-script.c

KDE's KIO only sandboxed its `.thumbnailer` scripts in October 2026, in MR
!2495. Before that a thumbnailer "could read every file of the user and use the
network". The fix read-only-binds `/usr` and the libraries, exposes the input
file plus an empty output folder, and removes network access. They note glycin
sandboxes itself so seccomp can be used broadly, that the `thumbnail://` plugin
is a separate problem, and that the performance cost is "pretty negligible".
They also admit that without bwrap or namespaces, the thumbnailer still runs
unsandboxed.
Source: https://invent.kde.org/frameworks/kio/-/merge_requests/2495/commits

XFCE had the same discussion in Tumbler bug 14626, which calls out ghostscript
and other parser CVEs and asks for seccomp, AppArmor, SELinux or bubblewrap.
Source: https://bugzilla.xfce.org/show_bug.cgi?id=14626

The parser risk is not theoretical. Talos disclosed multiple RCE bugs in
gdk-pixbuf, and a 2023 WebP issue allowed remote code execution. Recent
entries include CVE-2026-18090 (crafted icns, heap out-of-bounds read) and
CVE-2026-81893 (JPEG ICC parser invalid write). libtiff's thumbnail tool has
CVE-2026-52491.
Sources: https://blog.talosintelligence.com/vuln-spotlight-multiple-gdk/ ,
https://www.ox.security/ox-radar/cve/CVE-2026-18090/ ,
https://access.redhat.com/security/cve/cve-2026-81893 ,
https://www.sentinelone.com/vulnerability-database/cve-2026-52491/

### The cache itself is a security boundary

The freedesktop Thumbnail Managing Standard puts thumbnails in
`$XDG_CACHE_HOME/thumbnails/{normal,large,x-large,xx-large,fail}`, requires
0700 directories and 0600 files, names each PNG by the MD5 of the canonical
`file://` URI, stores `Thumb::URI` and `Thumb::MTime` in PNG text chunks so a
stale thumbnail is regenerated, writes via a temporary file in the same
directory followed by rename, and keeps per-application failure markers under
`fail/`. It also says not to consult or write the cache when the original is
not readable, otherwise the cache becomes a way to see files you cannot open.
Source: https://specifications.freedesktop.org/thumbnail/latest/

KDE's KIO workers are separate processes per connection, so a broken backend
does not kill Dolphin. Nautilus routes all I/O through GFile and runs it
asynchronously with cancellables, trash-or-delete as one flag, undo records
and a suspend inhibit. Privileged work goes through a small polkit/pkexec
helper, never the whole app as root. GIO's own docs tell helpers to clear the
environment, especially `PATH`, `GIO_EXTRA_MODULES` and the DBus addresses.
Sources: https://api.kde.org/legacy/4.14-api/kdelibs-apidocs/kioslave/html/index.html ,
https://github.com/GNOME/nautilus/blob/main/src/nautilus-file-operations.c ,
https://docs.gtk.org/gio/overview.html ,
https://blogs.gnome.org/alexl/2007/11/23/file-operations-in-nautilus-gio-and-adventures-in-the-land-of-policykit/

## Research: the mistakes we are avoiding

A second research pass looked specifically at CVEs and design mistakes in the
mature managers. These are the findings that shaped the rules above.

### Sandbox escapes and missing filters

- CVE-2019-11460 (gnome-desktop) and CVE-2019-11461 (Nautilus): a compromised
  thumbnailer escaped bubblewrap by using the TIOCSTI ioctl to push characters
  into the controlling terminal's input buffer. The 64-bit seccomp filter did
  not block the ioctl. Lesson: a sandbox is only as good as its filter, and a
  decoder must not have a controlling terminal. Our command uses bwrap's
  `--new-session`.
  Sources: https://security-tracker.debian.org/tracker/CVE-2019-11460 ,
  https://nvd.nist.gov/vuln/detail/CVE-2019-11461
- bwrap itself needs unprivileged user namespaces. On hardened kernels
  thumbnail generation fails completely; glycin prints "running without
  sandbox" and both glycin and KIO fall back to running the decoder
  unsandboxed. We do the opposite and fail closed. Nested proot environments
  also break bwrap.
  Sources: https://wiki.archlinux.org/title/GNOME/Files ,
  https://invent.kde.org/frameworks/kio/-/merge_requests/2495
- Glycin's SVG loader deliberately mounts the source file's directory into the
  sandbox so external references resolve. That is an explicit exception to
  "only one input file". We do not preview SVG at all.

### Thumbnailers reaching the network

- CVE-2018-19120: KDE's HTML thumbnailer made outbound TCP connections to
  addresses found in thumbnailed HTML, leaking the user's IP. The same bug
  class returned in KDE advisory 2024-04-23 for a Qt5 webarchive thumbnailer,
  four years later. Lesson: no network access for decoders, as a rule, not a
  per-format patch.
  Sources: https://security-tracker.debian.org/tracker/CVE-2018-19120 ,
  https://kde.org/info/security/advisory-20240423-1.txt
- CVE-2023-43641: a crafted `.cue` file in Downloads was auto-scanned by GNOME
  tracker-miners, which called libcue and gave one-click code execution. The
  danger is the automatic scanning pipeline, not just the file manager.
  Source: https://github.blog/security/vulnerability-research/coordinated-disclosure-1-click-rce-on-gnome-cve-2023-43641
- An April 2026 lcms2 overflow crashed evince-thumbnailer, poppler tools and
  D-Bus activated tumblerd with a 992-byte PDF. Lesson: crashes and hangs are
  normal thumbnailer outcomes, not rare exceptions.
  Source: https://www.openwall.com/lists/oss-security/2026/04/17/16

### Parser CVEs keep arriving

gdk-pixbuf has had CVE-2022-48622 (ANI heap overflow), CVE-2021-20240 and
CVE-2021-46829 (GIF), CVE-2025-7345 (JPEG ICC), CVE-2026-5201 (JPEG colour
components) and CVE-2026-81893 (JPEG ICC error recovery). GNOME is moving to
glycin with Rust loaders because of this. We cannot change ffmpeg or poppler,
so we isolate them and bound what they can see.
Sources: https://nvd.nist.gov/vuln/detail/CVE-2022-48622 ,
https://access.redhat.com/security/cve/cve-2025-7345 ,
https://ubuntu.com/security/notices/USN-8156-1

### Hangs are a real bug class

KDE bug 504067 had `thumbnail.so` stuck at 100 percent CPU; KF 6.24 added a
timeout in February 2026. Bug 522742 still shows hangs and worker crashes on
video and SVG folders. KF 6.28 added prompt cancellation for recursive
deletion and directory listing, and KF 6.30 moved all cache reads and writes
into one place and made cache reads bounded and asynchronous. Our timeout and
two-decoder limit follow the same shape.
Sources: https://bugs.kde.org/show_bug.cgi?id=504067 ,
https://bugs.kde.org/show_bug.cgi?id=522742 ,
https://kde.org/announcements/frameworks/6/6.30.0

### File operations, trash and trust

- CVE-2026-111802: Nautilus could recursively delete the target of a symlink
  in a removable volume's `.Trash-uid/files` when the user emptied that trash.
  It shipped since 2.21. Lesson: never trust paths on removable media, and
  show what a destructive action will affect.
  Source: https://bugzilla.redhat.com/show_bug.cgi?id=CVE-2026-111802
- CVE-2017-14604: a `.desktop` file named to look like a PDF ran its Exec line
  when opened. CVE-2026-41525: Dolphin's `ShowFolders` D-Bus call could
  activate an executable file under the wrong setting. Lesson: never
  auto-execute a desktop entry. We refuse to open `.desktop` files at all.
  Sources: https://nvd.nist.gov/vuln/detail/CVE-2017-14604 ,
  https://kde.org/info/security/advisory-20260427-2.txt
- CVE-2024-57966 (Ark) extracted archive paths starting with `/` outside the
  target directory. CVE-2026-88924 (gvfsd-admin) followed a symlink during a
  privileged `chown`. A 2025 kio-admin study raced a `stat()` with a
  `dlopen()` to run a malicious plugin in a privileged helper. The common
  cause is resolving a path, then using the path again. We check names at the
  boundary and use `O_NOFOLLOW` and `O_EXCL` at the point of use.
  Sources: https://kde.org/info/security/advisory-20250207-1.txt ,
  https://access.redhat.com/security/cve/cve-2026-88924 ,
  https://harpi.cc/blog/cves/kde-kio-admin/
- CVE-2021-32563 (Thunar) executed a file passed on the command line based on
  its type. Tumbler 4.16.1 fixed a GStreamer thumbnailer bug by checking the
  real MIME type first. We allowlist extensions in the backend and check the
  `%PDF-` header before running pdftoppm.
  Sources: https://gitlab.xfce.org/xfce/thunar/-/tags/thunar-4.16.7 ,
  https://mail.xfce.org/pipermail/xfce-announce/2022-August/001133.html
- The "Unsafe at Any Copy" paper documents how `cp` follows a symlink at the
  target and overwrites the link's destination. We never overwrite an existing
  destination and copy symlinks as symlinks.
  Source: https://arxiv.org/html/2211.16735v1

## Our layers

1. QML sends a small JSON request. No filesystem work happens in a delegate.
2. The Go backend validates and expands the request in one place.
3. Thumbnails are decoded in one of two bounded pools: small stills in process
   with Go's `image` packages, and C decoders in a bwrap sandbox with a cleared
   environment and hard resource limits. Both have six slots, a separate
   visible-first queue and an 8 second deadline.
4. Results go into a private 0700/0600 cache with metadata checks and failure
   markers.
5. Operations refuse overwrite, use argv arrays, and prefer trash.
6. Tests cover the protocol, paths, names, cache and sandbox command.

We keep our cache under `~/.cache/ryofiles/thumbnails` rather than the shared
desktop directory. That keeps our entries separate from files other apps
write, so we never display a PNG we did not generate and never prune someone
else's cache. We still use the spec's filename, metadata and permissions so
the format stays familiar and auditable.

## Change log

### 2026-12-29 Port 10 file jobs, localized names and time

Port 10 carries 15 fork commits from `0d621cc` through `cfe92aa` on
`port/10-jobs-locale` over Port 9 `e596c7e`. It adds no network access,
command or decoder. Protocol 14 gains two optional reply fields. Older
frontends ignore `startPath.folders` and `overview.looked`. With an older
backend the frontend keeps the English folder names and the previous
overview behavior.

- `backend/userdirs.go` resolves the six standard folders from one read of
  `$XDG_CONFIG_HOME/user-dirs.dirs` or `$HOME/.config/user-dirs.dirs`.
  `backend/job_space.go` shares that resolver for installer and duplicate
  plans. A link to a regular configuration file works. The reader checks the
  file before opening, opens with `O_NONBLOCK|O_NOCTTY`, and checks the open
  file's identity, type and size again. A pipe cannot block the open. A
  [limited reader](https://pkg.go.dev/io#LimitReader) caps input at 1 MiB
  even during growth. Read errors and inputs reaching the limit discard the
  whole file. A malformed path containing NUL or invalid UTF-8 is ignored
  individually so JSON cannot turn it into a different folder name.
  The [XDG user directory file](https://www.freedesktop.org/projects/xdg-user-dirs/)
  uses shell quoting. Ryofiles never evaluates it. In double quotes the
  reader decodes escaped quotes, backslashes, dollar signs and backticks,
  preserves other backslashes and stops at the first unescaped closing
  quote. Only a literal `$HOME/` prefix expands against the requested home.
  Empty, relative or home-only entries retain the English fallback.
  The frontend accepts only a complete map of absolute paths without NUL.
  Home may read the mapped folders for its overview. The map grants no
  permission to change files.
- [KDE's Places model](https://github.com/KDE/kio/blob/master/src/filewidgets/kfileplacesmodel.cpp#L239-L259)
  obtains standard folders through [Qt](https://github.com/qt/qtbase/blob/dev/src/corelib/io/qstandardpaths_unix.cpp#L269-L318).
  [Nautilus](https://github.com/GNOME/nautilus/blob/main/src/nautilus-file-utilities.c#L126-L145)
  uses [GLib's special directory lookup](https://github.com/GNOME/glib/blob/main/glib/gutils.c#L2247-L2263).
  Ryofiles keeps this lookup in Go so the window and file jobs agree on the
  paths and QML never has to parse a local configuration file.
- Ask refuses `.` and empty file names so `files_trash` cannot plan to
  trash the open folder itself. A full path supplied as a new name, pattern
  or sort target must resolve to the folder in use, including through links.
  A full path in `match` without `*` selects that one file. Sorting a named
  file leaves its sidecars in place. Office `~$...` lock files are accepted
  literally when no account-prefixed namesake exists. Other `~` names keep
  the account-name guard, and errors keep the account name private. Rename
  refuses `/` in plain find strings and non-place patterns and refers the
  caller to `files_sort`, which stays confined to the open folder.
  Applying a plan still requires confirmation.
- Smaller-image task notes show the shorter file name to the person while the
  model keeps the whole place, and long names are shortened so other notes stay
  readable.
- The Settings documents switch now asks the backend one write at a time and
  applies only the latest waiting press, so two quick presses can no longer be
  written out of order or let an older reply flip the switch. This guards the
  persistent documents-read consent shown in Settings.
- `DateRoom.qml` measures the widest formatted time for the active type.
  If the complete time cannot fit, Details shows the date alone. The find
  bar makes room for two lines of notice text. These presentation changes
  require no new backend state.

The full pinned backend suite, targeted race checks, Node tests and both
mixed-version launches passed. Parser fuzzing completed 258,473 executions.
Using disposable data, the installed launcher moved only the named photo,
left its two sidecars unchanged and restored the original paths and bytes
with Undo. A cleanup plan picked only the installer under the quoted,
localized Downloads path. No installer was removed. The installed CLI
found a word inside a document only when consent was enabled, with the
choice checked after turning it off, on, then off again. The search time
budget controls scheduling. Sensitive-text checks already in progress can
take longer. The Port 10 entry in `AGENTS.md` records the full race run,
the follow-ups for skipped tests and a pre-existing copy-progress issue.

### 2026-12-29 Port 9 device identity, scoped Trash and held presses

The 12 fork commits in Port 9 (from `bd180c8` through `27c5a63`, with folded
`db0021f` and `a7b072c`) are ported onto branch `port/9-drives` on top of Port 8
`b104f16`; the work is uncommitted for maintainer hand testing. No new network
access, command, path reach or decoder is added. Protocol stays at 14. The
standalone `deviceExpected` `DeviceIdentity` model is kept instead of the fork's
separate `device.id` and `deviceId` fields.

- `mountDevice`, `unmountDevice` and `ejectDevice` continue to accept the
  optional `deviceExpected` identity snapshot (`kind`, `label`, `size`, `model`,
  `fsType`, `uuid`, `partUuid`, `serial`, `removable` and `mounted`). The backend
  compares it through `matchesExpectedDevice` against the same `lsblk` reading
  used to decide the action and answers `device_changed` when another drive has
  taken the `/dev` name. An eject now looks again through `stillExpected` after
  every unmount, which can take seconds, and before powering the drive off. If
  the drive changed, it returns `errDeviceEject` with the new pinned
  `msgDeviceEjectHalf` ("It was unmounted but not switched off") instead of
  switching off another drive.
- When a drive was shown before its identity was known, `Backend.qml` looks it
  up again, requires the visible fields to match, and sends the refreshed
  snapshot. Open mount and eject confirmations are revalidated through
  `Devices.revalidateAction` and `_syncOpenDeviceConfirmations` before acting;
  a changed or missing drive closes the confirmation with a plain notice.
- Trash inventory for delete, replacement rollback, restore, stat and job
  planning is limited to the home Trash and the mounts the affected paths are on
  (`trashRootsOf`). Unrelated mounted drives are no longer asked, so a sleeping
  or busy stick cannot stall a delete or Undo, and the set of Trash roots
  examined for an action is narrowed. The existing safe-root and
  `openTrashInfoDir` confinement checks are unchanged.
- Undo recovery after delete now resolves a link's real parent and uses a
  scoped fallback lookup so a delete whose new Trash entry was not in the first
  inventory can still be offered for Undo; ambiguous matches are refused
  (`onlyAmong`). `Store.qml` queues writes so an older state write cannot
  overwrite a newer kept or Undo state.
- Restoring a Trash item from history now verifies a requested destination
  against the recorded original path with `sameRestoreDestination`: the base
  names must match and both parent directories must exist and be the same
  directory (`os.SameFile`). This accepts the link path the user deleted
  through while still refusing a different folder or a retargeted link. The
  restore itself still opens the recorded destination folder, and the verified
  requested path is returned so Undo and Redo history match the shown folder.
  `TestHistoryRestoreThroughLinkUsesVerifiedDestination` covers refusal and the
  link round trip.
- Held presses in work rows, the path line, the shelf and the open-drive button
  compare the item that went down with the item under the pointer at release
  (`Side.driveRow`, `Side.sameDrive` and the corresponding row/text checks), so
  a row or drive replaced while the button is held cannot receive the action.
  Side bar drive rows keep keyboard focus across number-only updates and move
  it to a neighbor when a drive is removed; key presses from a gone drive no
  longer reach the file list.
- What stays open: `udisksctl` itself goes by the `/dev` name, so a drive
  swapped in the moment between the last look and that call is not noticed. A
  drive with no known identity, or an action from a window that sends no
  `deviceExpected`, is treated as before.

Verification with pinned Go 1.26.10, the packaged Quickshell wrapper
`/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs` and
`umask 022`:

- `gofmt -l .`, `go vet ./...`, `git diff --check` and `bash -n` on the new and
  changed shell scripts were clean; all 54 Node tests across 45 test files passed, including
  new `side.test.mjs` and `devices.test.mjs` cases.
- Full `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` passed
  completely (221.9 s), including `TestStandardFolderBehindALink` after that
  test now sets its own empty drive root and `TestViewKeepsThePixelsItIsAskedFor`;
  focused `-race` backend tests for device actions, Trash scoping, restore,
  replacement and job trash passed. Without the pinned test flags the plain
  suite still lacks the thumbnail sandbox and fails only that test.
- Offscreen `tests/sidebar.sh`, `tests/device-mount.sh`, `tests/held.sh` and
  `tests/disk.sh` passed in all eight style/mode combinations. Related
  offscreen suites `device-eject`, `device-polling-overlap`,
  `device-boot-filter`, `device-gvfs`, `devices-state`, `shelf`, `recipe`,
  `kept`, `undo-redo`, `conflict`, `double-click-open`,
  `drag-selection-actions`, `keyboard`, `live-refresh`, `tabs` and `home`
  passed in the default style. `tests/pause.sh` passed (44 s) with a
  10,000-empty-file fixture that stays visible long enough to pause on the
  parallel copy engine. `tests/undo-redo.sh` passed 10 consecutive times
  after its final Empty Trash redo assertion waits with `tryVerify`, and 20
  consecutive times in the dev shell after the symlink fix.
- `tests/style-gate.sh` passed all eight combinations on its own after
  creating the isolated home's `langs.json` with the English and Arabic (RTL)
  fixture, so it needs no external language index.
- On the real Wayland display in isolated Material dark
  HOME/config/cache/runtime with the workspace backend and QML and fake drive
  tools, `tests/DeviceMount.qml` (unknown identity lookup, revalidation and
  eject), all seven `tests/Sidebar.qml` phases (`first`, `kept`, `closed`,
  `before`, `damaged`, `unknown`, `stay`) and `tests/Held.qml` (including drag
  identity) passed with no QML diagnostics, no leftover process and the real
  `~/.config/ryofiles` and `~/.cache/ryofiles` unchanged. Logs are under
  `/tmp/opencode/port9-live/log/` and the harness is
  `/tmp/opencode/run-port9-live.sh`.
- The live real-USB check on `/dev/sdc` (`Ventoy` mounted, `VTOYEFI`
  unmounted) passed in isolated Material dark state: mounting and unmounting
  `VTOYEFI` through the app and real `udisksctl`, browsing `Ventoy`, drive-row
  keyboard focus staying across device polls, canceling mount and eject
  prompts without powering the stick off, external mount revalidation and
  external unmount returning Home with "Device disconnected", home-versus-drive
  Trash scoping, and cross-drive Delete, Restore and normal Undo. No QML
  errors or leftover process occurred, the real profile matched before and
  after, and the USB stick stayed in its original mount state. Evidence is
  under `/tmp/opencode/port9-handtest/`.
- The follow-up live hand test on the real display found that Undo after
  deleting through a symlinked folder failed with `history_changed` because
  the Trash record held the real path while history held the link path; the
  `sameRestoreDestination` check above fixes it and returns the verified link
  path. Retested live in the isolated Material dark profile: Delete, Undo,
  Redo (Ctrl+Shift+Z) and Undo again through `DataLink` restored the original
  file contents, moved it back to Trash, and restored it with no failed task
  row or error notice. The disposable fixture was removed, the isolated app
  closed, the log had no QML errors, and the real profile and USB mount state
  were unchanged. Evidence is `/tmp/opencode/port9-handtest2/` (`shots/symlink-1-confirm.png` through
  `symlink-5-final-restored.png`, `log/app-symlinkverify.log`,
  `real-now-before.txt`/`real-now-after.txt`). Failed work rows staying red
  until closed or cleared is existing `Progress.prune` behavior and was not
  changed.
- The final live hardware check on 2026-12-29 exercised the physical eject,
  unplug and replug paths on the real display with the workspace Port 9
  backend and QML and real pinned `lsblk`/`udisksctl` in isolated Material
  dark state (`/tmp/opencode/port9-usb-live/`). Eject through the real
  confirmation unmounted and powered off the drive, removed it from Devices
  and returned Home with the non-error `Ejected Ventoy` notice. After each of
  two physical replugs the stick returned as `/dev/sdb1` with the same serial;
  the mount prompt remounted `Ventoy` (`rawda` listed) and `VTOYEFI` ended
  unmounted. A surprise unplug while browsing returned Home after two scans
  with the non-error `Device disconnected` notice and kept internal drives
  listed. No QML diagnostics, no leftover app or backend process, real
  profile files byte-identical (4,220 lines each), no stick writes, and
  `UsbLive passed`. Two transient `ryofiles request failed` console warnings
  (`listDir read_failed` during eject, `listDir no_folder` during surprise
  unplug) were the expected listing race and ended in the correct Home notice.

### 2026-12-29 Port 7 find bar, slow disk and watch races

The 24 fork commits in Port 7 (from `ac374e8` through `6075de8`) are ported onto
branch `port/7-find-bar` on top of Port 6 `76f0123`; the work is
uncommitted for maintainer hand testing. No new network access, command, path
reach or decoder is added. The backend gains a decoration lane and per-device
spindle limits in `backend/spindle.go` and `backend/decor.go`, an optional
`tile` field on tile-only requests, an optional directory `stamp` on listings
and watches, folder cancellation for `peekFolder` and tile reads, and the
frontend recognizes `cancelled` replies. `protocol.js` validates the new
optional fields; protocol stays at 14 and older peers keep working when fields
are absent.

- A request now says itself whether it only decorates a tile. `peekFolder`,
  `shapes`, `readText`, `overview` and `stat` take the optional `tile` field
  (true or absent); `protocol.go` refuses any other value and `protocol.js`
  mirrors it. Only requests marked that way enter the bounded decoration lane,
  are stopped by the bulk `cancel` of kind `decor`, or yield the head of a slow
  disk. A read the reader opened, such as `readText` for the pane or drawer, is
  never in that lane and is never stopped by leaving tiles behind.
- A rotating disk is recognized from
  `/sys/dev/block/MAJ:MIN/queue/rotational` (a partition asks its parent disk).
  A device that turns, a network mount and a mount without a block device are
  read by one reader for folder walks, listings, copies and deletes, and a slow
  disk keeps at most two decorating reads at once. The mount table and the
  test-only `RYOFILES_SLOW_MOUNT` prefix list are read at most every two
  seconds; a changed table forgets cached device answers. A read the reader
  asked for counts itself in without waiting for a token and asks decorating
  holders to stop at their next step; decoration stands back for it, bounded
  to one second so walking a big folder cannot stop the previews of the folder
  on screen. A preview reads nothing of its file before it has a token; cached
  previews need none. A stopped tile read is kept as unknown and asked again,
  and the window retries a stilled preview at most 20 times.
- A list result now carries `stamp`, the folder's modification time, omitted
  when the folder changed too recently or is the top of a FAT stick at epoch 0.
  `watchDir` and `watchBeside` accept that `stamp`; if the folder differs when
  the watch is attached, the backend emits a listing `dirChanged` at once so a
  change between the listing and the watch is not missed. The field is
  optional in both validators; search results do not carry it.
- `peekFolder` is cancelable now and reports `cancelled` when stopped. `stat`
  with `tile` stops between files when the folder is left. A stopped picture
  shape batch or tile folder peek is kept unknown, not as a plain tile failure,
  so it is asked again once the disk is free.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and `umask 022`:

- `gofmt -l .`, `go vet ./...` and `git diff --check` were clean.
- Full `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` passed except
  the known host-only `TestStandardFolderBehindALink` (`/mnt/data` ambiguity).
- Focused `-race` tests matching Decor, Spindle, Watch, Peek, Stat, Overview,
  Thumbnail, Shapes, DirChanged, Stamp and Cancel passed
  (`/tmp/opencode/wave7-race.log`). New backend tests are `decor_test.go`,
  `decor_ask_test.go` and `spindle_test.go`, with additions to
  `watch_test.go` and the existing queried command tests.
- All 44 Node test files passed.
- Offscreen QML suites passed using the packaged
  `/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs`
  wrapper with isolated HOME, config, cache and runtime:
  `tests/search.sh`, `tests/home.sh`, `tests/slow-trash.sh` (in a private mount
  namespace with tmpfs over `/mnt/data`), `tests/reread.sh`,
  `tests/device-mount.sh`, `tests/live-refresh.sh`, and `tests/find-lag.sh`
  with `FILES=10` across all 11 shape and way cases (`plain`, `asked`,
  `listed`, `filters`; `escape`, `cross`, `beside`, `again`).
- `bash -n` on the new scripts and `python3 -m py_compile` on `slowdrive.py`
  and `find-frames.py` passed. `tests/tile-drop.sh` and `tests/slow-drive.sh`
  passed in a private user/mount namespace with the store `fusermount3` and
  temporary libfuse 3.18.2 headers fetched into `/tmp/opencode/fuse3` (linked
  against the store fuse library; no repo or system files changed).
  `tile-drop.sh` logged `TILE ok` with 12 cards, 12 shapes and 6 lines after
  the presses and a 52 ms slowest pressed read. `slow-drive.sh` exited 0 with
  worst press 0.50 s against the 1.50 s bound, and dropped looks and covers
  on leaving (`/tmp/opencode/wave7-tile-drop.log`,
  `/tmp/opencode/wave7-slow-drive.log`).
- On the real Wayland display in Material dark with isolated HOME, config,
  cache and runtime and the workspace backend and QML, `tests/Search.qml`
  passed in 19 s and `tests/Reread.qml` passed in 22 s (the latter behind the
  delayed-`held` proxy backend). Real `~/.config/ryofiles` and
  `~/.cache/ryofiles` matched before and after, and no process or fixture was
  left behind (`/tmp/opencode/wave7-live.log`).

### 2026-12-29 Port 6 copy engine keeps descriptors pinned and metadata whole

The 18 fork commits in Port 6 (from the pause seat fix `dab2ae1` through
`2df991c`) are ported onto branch `port/6-copy` on top of Port 5
`a6dce39`; the work is uncommitted for maintainer hand testing. Local copies
use the new parallel engine in `backend/copy_worker.go`, `copy_io.go` and
`copy_file.go`; phone and symlink copies keep the sequential record flow, so
the standalone staged publish, verification, phone read-back, hard-link count
and ctime rechecks, move retirement and recorded cleanup remain in charge.

`copytree.go`'s engine is split across `copy_worker.go`, `copy_io.go` and
`copy_file.go`. One node holds the pinned source and destination descriptors
of a folder; children are reached with `openat2(RESOLVE_BENEATH |
RESOLVE_NO_SYMLINKS)` or `openat` below the parent already held, never by
resolving a path again. Source entries are opened with `O_NOFOLLOW`, new
destination entries with `O_EXCL | O_NOFOLLOW` and mode `0600`, so a name that
appears during the copy is an error and a swapped source entry cannot be
followed. The source root descriptor keeps `RESOLVE_NO_SYMLINKS`. Workers
follow the disk: eight on fast local folders, four on btrfs, one on a
spinning disk or unidentified network/FUSE mount. Files use
`copy_file_range` in chunks of at most four megabytes with pause and cancel
between chunks and progress counted per chunk. FAT and exFAT bound delayed
close and date work to 32 helpers and a stop no longer waits forever; folders
are opened only while a worker holds them, keeping descriptor use bounded on
wide or deep trees. The pause test waits for its pause to be answered rather
than racing a quick copy, and the pause seat holds its lock across the claim
so two woken loops cannot lose a pool place.

A file is read to its real end rather than the stat size: a sizeless `/proc`
file, a file that grows or shrinks during the copy, and a filesystem claim
larger than the data all finish at the bytes read. Sparse files are laid out
by `SEEK_DATA`/`SEEK_HOLE` with `ftruncate`, and a hole reported before data
falls back to reading the rest; holes are preserved only on filesystems known
to keep them (FAT and exFAT are written out piece by piece so a stop or pause
is felt). A reflink is still tried first on btrfs. A local move compares the
length the copy actually wrote with the landing file and keeps every original
when it is short or changed, and the source is rechecked before retirement.
Dates are set through the open descriptor, with nanosecond precision, and a
symlink's date is set with `AT_SYMLINK_NOFOLLOW`; user `user.*` attributes
are copied best-effort and a successful move reports `notesLost` when they
could not follow. Download-origin attributes are not counted as lost.

`backend/rights.go` keeps copy permissions narrow: a new file or folder is
private while written, copies apply umask and drop special bits, and POSIX
access lists are read from the source and destination and combined with the
target's inherited list before the entry is published. Moves preserve the
source mode, sticky and setgid bits and check ownership and inherited-ACL
loss; setuid/setgid files are refused, with pinned refusal messages. A file
with an access list cannot become group-readable through lost bits, and an
unreadable list keeps the copy private to its owner. Shrinking a picture or
a film through a job uses the same rights path in `shrink.go` and
`job_smaller.go`, staging at `0600` and applying the original's list before
sync and rename.

Parallel hard-link origins share one record; followers wait on a ready
channel and serialized link stamps under a mutex. The origin validates its
first name before releasing followers, because each follower updates the shared
destination stamp as the link count rises. This ordering was added after
`go test -race` caught a real data race in `TestTransferHardLinkedSymlinks`;
repeating that test 10 times under `-race` and the full focused race suite
then passed.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and `umask 022`:

- `gofmt -l .`, `go vet ./...` and `git diff --check` were clean.
- Full `go test -count=1 ./...` passed except the two known host-only checks:
  `TestStandardFolderBehindALink` (`/mnt/data/Documents` ambiguity) and
  `TestViewKeepsThePixelsItIsAskedFor` (thumbnail sandbox not installed).
- Focused `-race` copy, transfer, hard-link, rights, notes, move, discard,
  replacement, cross-device, phone, shrink, smaller and pause tests passed
  (`/tmp/opencode/wave6-race2.log`); the hard-link test passed 10 repeated
  `-race` runs after the fix. Focused tests cover the ported fork cases:
  hollow regions and no-hole drives, sizeless/over-claiming/grown/short-cut
  files, FAT delayed ends and immediate stop, low descriptor caps, worker
  choice and fan-out, private copy rights, ACL lists and moves, user notes,
  link date, swapped-source move, short-copy move, and the pause seat.
- All 44 Node test files passed.
- The new tests are adapted to this branch's staging layout and seams:
  mid-copy rights checks inspect `.ryofiles-copy-*` entries without calling
  `t.Fatal` from worker goroutines, hole block counts sync the source
  fixture first (ext4 delayed allocation), and the fork's copy-log hooks use
  `copyTreeRecord`/`copyTreeCtx` and friends.

### 2026-12-28 Parallel permanent Trash deletion

`backend/remove.go` ports the fork's parallel Trash remover from `1b89333`
and `877cf96`, replacing `os.Root.RemoveAll` in `removeTrashEntry`. The
opened Trash root is held as a descriptor and every folder below it is opened
through `openChild`, which uses `openat2` with
`RESOLVE_BENEATH | RESOLVE_NO_SYMLINKS | RESOLVE_NO_XDEV`. Links are removed
as links and never followed, and a mount point or a symlink swapped into a
listed folder's name stops that branch instead of crossing out of the
directory. Each folder descriptor stays open until an atomic child count
reaches zero, so closing a parent can never race a worker through a reused
descriptor number. Directory entries come from the existing `getdents`
helper with one buffer per worker, and the listed directory type avoids a
failed file unlink for every folder. Up to eight workers clear fast local
directories; spinning disks, unidentified network or FUSE mounts and btrfs
use one worker through the existing `spindles.oneReader` rules.

`trashBatch`'s root and item preflight, identity checks between removals,
invalid top-level name refusal, mount checks and metadata cleanup behavior
are unchanged. Raw nested names still pass through as bytes, and a failure
on one entry does not stop the rest of the tree from being attempted.
Cross-device move cleanup stays sequential: its `copyRecord.removeCopied`
keeps per-record source and destination stamps, a published check before
each unlink, hard-link count and ctime rechecks, phone read-backs and staged
name recovery, which the fork's `copiedStamp` remover does not provide.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and `umask 022`:

- `gofmt`, `go vet ./...`, `git diff --check` and focused deletion tests
  under `-race` passed. The focused deletion and Empty Trash tests passed
  20 consecutive runs.
- `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` passed except
  the known host-only `TestStandardFolderBehindALink` (`/mnt/data`
  ambiguity). All 44 Node test files passed.
- New `backend/remove_test.go` covers closed folders, worker-descriptor
  lifetimes, concurrent swaps and removals, nested paths, raw nested names
  and a 300-level tree under a 256-descriptor limit in both one-worker and
  eight-worker modes; existing Trash item and Empty Trash tests run in both
  modes where applicable.
- On the real Wayland display in isolated Material dark HOME/config/cache/
  runtime with the workspace backend and QML, the visible window listed a
  disposable home Trash with a 900-file tree (including a raw nested name
  and an outside symlink), a 120-level chain, a top-level symlink and a
  plain file. Delete on the tree opened and confirmed Delete permanently;
  Delete with nothing selected opened and confirmed Empty Trash. All items
  and `.trashinfo` records were gone, the outside symlink target remained,
  no error notices or QML diagnostics appeared, no process remained, and
  real `~/.config/ryofiles` and `~/.cache/ryofiles` matched before and after.
  A private mount namespace with a tmpfs over `/mnt/data` kept the host's
  mounted Trash out of the test. Evidence: `/tmp/opencode/wave5-live/log/run.log`.

### 2026-12-28 Search stays inside its folder and reads within bounds

`searchFiles` now walks through `walkFolders` (`walk.go`). The searched
folder is opened once with `O_NOFOLLOW` and held; every folder below it is
opened against that descriptor with `openat2` and
`RESOLVE_BENEATH | RESOLVE_NO_SYMLINKS`, so a folder swapped for a link
while the walk runs leads nowhere. Directory entries are cut from `getdents`
records with every length checked before use, and `DT_UNKNOWN` falls back to
`fstatat` with `AT_SYMLINK_NOFOLLOW`. Symlinks are neither followed nor
entered. Files are opened through their folder's descriptor with
`O_NOFOLLOW | O_NONBLOCK | O_CLOEXEC`; only regular files are read. Shared
file lists hold a count on the folder descriptor, and the last list given
back closes it, including on cancel.

Up to sixteen workers read folders at once, with one reader at a time on a
disk that turns or whose backing cannot be identified (a network share or a
FUSE mount), wherever that disk lies below the start. The walk reads names
with no allocation beyond the folders it enters, checks cancel at every
name and file, and returns the same names in the same order as the old
single-threaded walk. The standalone visited ceiling of 200,000 entries
still stops a broad search and marks the answer truncated, and invalid UTF-8
names are skipped and counted in the content path too. The text matcher
counts comparisons while scanning, so a needle that appears too often ends
that probe and cannot hold a worker. Content reads keep the 8 MiB per-file
cap, the binary probe and `contentSkipped` counts; a buffer grown past 1 MiB
takes one of four shared places, keeping all workers together under 60 MiB.

Protocol 14 adds the unsolicited `found` event (id 0, `request` the search
id, validated `SearchResult`). `found.go` sends the answer so far after a
50 ms first delay and at most every 250 ms, only while it grows, and waits
for an in-flight notice before the final answer is written, so no notice
can arrive after the answer. The window ignores stale notices, defers
updates while files are dragged or box-selected, and treats the answer as
final. A kept folder order and a guarded reread keep closing the find bar
from re-sorting or re-reading unless the listing may be out of date.

Verification:

- `gofmt -l`, `go vet -ldflags "$RYOFILES_TEST_LDFLAGS" ./...` and focused
  `go test -count=1` and `-race` runs over Search, Walk, Contents, Found and
  Spindle passed with pinned tools under `umask 022`. Full
  `go test -count=1 ./...` passed except the known host-only
  `TestStandardFolderBehindALink`, whose `/mnt/data/Documents` ambiguity
  exists on this machine; the isolation and sandbox cap tests passed.
- `TestSearchAnswersAsBefore` compares 40 random trees and 12 queries per
  tree against the old walk; `TestSearchStaysInsideWhenAFolderBecomesALink`,
  `TestSearchSkipsUnsupportedNamesInContent`, `TestSearchStopsAtVisitedCeiling`,
  `TestTextSearchIsNotHeldByANearlyFullNeedle`, `TestTextReaderCrossesItsBuffers`,
  the `FuzzTextSearch` seeds and `TestServeSearchWritesFoundLines` passed.
- All 44 Node test files passed. Offscreen `tests/search.sh` passed for
  lithic, material and fluent in light and dark; its Adwaita dark and light
  runs fail at the pre-existing style warning also seen on untouched base
  `85df655`. Offscreen `navigation`, `session` and `file-gestures` passed;
  `live-refresh` and `tabs` fail identically on untouched base `85df655`.
- On the real Wayland display in material dark, `tests/Search.qml` passed
  in 19 s with isolated HOME/config/cache/runtime, disposable fixtures and
  the Port 2 worktree backend and QML over the packaged Quickshell wrapper.
  Real `~/.config/ryofiles` and `~/.cache/ryofiles` stayed unchanged and no
  process remained. A wire probe against the built backend over 70,000
  disposable files returned a `found` line for request 1 at 57.9 ms with 24
  entries and the final answer at 73.8 ms with 35 entries after it.

Committed locally on `port/2-search`; nothing was pushed.

### 2026-12-28 Phone verification phase and staging cleanup

Phone tree verification now holds one `Verifying` progress phase across an
entire staged or published tree check. `progress.beginVerifying` uses a
nested counter so per-file digest checks no longer toggle the phase and make
the window flicker. Local transfers keep their existing progress behavior.

Failed phone copies clean up only entries recorded by the private staging
copy. `copyRecord.discard` retries transient stat, unlink, chmod and rmdir
errors up to three times with short pauses and continues past one failed
child, so a single GVfs error cannot strand the rest of the hidden stage.
Identity checks remain in place: a replaced entry is refused with
`errDiscardChanged` and never deleted, and an unrecorded child still blocks
directory removal.

Verification:

- `backend/transfer_stage_test.go` covers a missing child, a transient
  unlink retry, a replaced entry preserved while other tracked children are
  cleaned, and exactly two steady `verifying` spans for a simulated
  multi-file phone copy.
- `(cd backend && go vet ./...)`, focused `go test -count=1` and `-race`
  transfer, phone and cleanup tests passed. All 44 Node test files passed.
  The Nix package check with pinned tools passed and built
  `/nix/store/zw8fxsbdg62mfqs6wd2yvmksipmszfym-ryofiles-0.36.1`.
- On the connected realme RMX3636 over GVfs MTP, the packaged backend copied
  a disposable 4-file folder: phase runs were `"" -> verifying -> "" ->
  verifying -> ""` (two steady spans), all SHA-256 values matched, no hidden
  stage remained, and the test folder was removed. A throwaway build injected
  two transient `EAGAIN` failures per cleanup unlink/rmdir; a cancelled
  12-file copy retried every failed cleanup call, returned `cancelled`,
  preserved the source and left neither a destination nor a `.ryofiles-*`
  stage. Both tests used unique disposable folders under `Download`, and
  the final phone listing matched the pre-test baseline.

Nothing was committed or pushed.

### 2026-12-28 Release channels

The updater embeds `updater/CHANNEL`. The installed marker must be a
bounded regular file matching that value before any network check. The
updater requires explicit draft and prerelease flags, rejects snapshots
and downgrades, and validates the staged channel before rename. It
rechecks the installed version and marker before discarding the old tree.
The backend remains offline. A local marker error stops polling. A wrong
download stays out of the install. Legacy 0.36.0 and 0.36.1 clients still
consider both kinds of numeric release. See the
[transition checklist](docs/release-channels.md).

The workflow checks the channel against the PR base or release event.
Only a version change on unstable may publish a prerelease. A manually
confirmed main version creates a stable draft. A failed release lookup
stops the job. Retrying a partial prerelease draft requires the same
commit and channel, preserves existing files and uploads only missing
ones. The local source revision, package version, markers and checksums
are checked before upload. All four reported GitHub asset digests must
match before the job can publish a prerelease. The release account
remains trusted. Checksums do not authenticate a publisher.

Checks on the prepared code:

- `(cd updater && go test -count=1 ./... && go test -race -count=1 ./... && go vet ./...)`
  passed, including wrong-channel refusal, bad checksums and rollback.
- `(cd backend && go vet ./...)` and
  `(cd backend && go test -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" -json ./...)`
  passed with pinned tools, umask 022 and an empty test mount at /mnt.
  The suite passed 743 top-level tests including `TestSandboxIsolation`.
  `TestSmallerPDF` passed separately with Ghostscript and its sandbox
  closure. `TestSandboxStoreBindsEmptyWithoutClosure` passed separately
  without the Nix closure.
- `node --test quickshell/lib/*.test.mjs` passed all 44 files.
  `bash tests/update-install-type.sh` passed all five cases in each
  design and mode, including older helper and package-managed behavior.
  `tests/launch.sh`, `tests/app-icon.sh`, `tests/file-open-with.sh` and
  `tests/file-creation.sh` passed.
- `tests/release.sh`, `tests/release-channels.sh`,
  `tests/experimental-release.sh`, `tests/package-release.sh`,
  `tests/nix-desktop.sh`, `nix/build-desktop.sh` in a disposable copy,
  ShellCheck and `actionlint .github/workflows/release.yml` passed.
  The Nix guard initially stopped after store cleanup. Restoring the
  cached inputs and test helpers allowed the guarded build to complete.
- Local release servers exercised both built archives, the original
  v0.36.1 updater and a rejected checksum. The files installed by the
  three successful paths matched the corresponding disposable installs.
  No GitHub draft or release was created. The first real publication and
  public upgrade through the UI remain pending.

The OB-044 and OB-045 follow-up changes the restart and panel lifetime only.
`MainWindow` skips a restart for an empty or already running target, and a
failed reload can start one idle recovery helper restart. The secondary
Updates/Settings window now loads through a Qt `Loader` that clears its
context before deferred destruction, and retains requests made during
compilation. No network, sandbox, decoder, path or protocol rule changed.
Live Wayland upgrades on disposable private feeds reloaded once for both
stable and unstable, kept both saved tabs and the active folder, matched
all 217 installed files, and logged zero undefined binding or panel
warnings. Interrupted, corrupt and wrong-channel downloads left the tree
unchanged. The forced failed-reload case recovered once while the window
browsed a new folder. All 16 style/mode update-panel runs and all 44
JavaScript test files passed. The rebuilt package is
`/nix/store/9q6843pz734pnynqrjs3vhc7qf620qrw-ryofiles-0.36.1`. The
remaining clipboard ownership limit is recorded with OB-044 in `FIXES.md`.
Evidence is under `/tmp/opencode/ryofiles-channels.DGvdSJ/fixes.3z8ekQ/`.

### 2026-12-27, Open with a chosen installed app

The file context menu can now hand one local file to an installed desktop app
using protocol 13 on both sides. The picker requests `openWith`, loads
`openWithApps` on demand and passes the chosen `desktopId` to `open`.
The lookup and both default changes repeat the guarded-open checks.
`inspectOpenWithTarget` resolves the path, refuses
folders, and `inspectOpenTarget` keeps the desktop-entry, symlink, regular-file
and GIO content-type guards. The handler list merges pinned `gio mime` with
`LC_ALL=C` and direct bounded reads of XDG desktop entries declaring the MIME
type or one of its XDG `mime/aliases` names, which finds handlers that GIO
misses when a profile ships no `mimeinfo.cache` (for example VLC for
`video/matroska` through `video/x-matroska`). It accepts only validated
desktop IDs, keeps the configured default first and drops missing, hidden or
non-desktop entries. `NoDisplay` entries stay valid as the configured default
handler but other `NoDisplay` handlers are not offered in the menu, matching
the desktop spec. Duplicate name-and-command handlers appear once.

Launching reuses `openEntryWithApp`. The desktop ID is validated again
(`.desktop` suffix, bounded length, no separators or controls) and resolved
only inside the XDG application directories. The chosen desktop file is parsed
with the bounded parser and must be an `Application` entry with a name and
`Exec`; `Hidden` entries are refused. The launch is fixed argv
`gio launch -- <validated desktop file> <guarded file>`. The picker can search the entry's
command field. GIO processes the installed entry. Ryofiles never constructs
a shell command from this field, a filename or a desktop ID.

`openWithApps` scans the XDG application directories in precedence order with
a 10,000-entry walk cap, a 256 KiB per-file cap, a 2,000-app cap, regular-file
stat checks and `O_NONBLOCK` opens. Entries must be UTF-8, are parsed from
`[Desktop Entry]` only, strip control characters, bound names, keywords and
commands, filter `Hidden` and `NoDisplay`, require `Type=Application`, `Name`
and `Exec`, and deduplicate identical name and command rows. The catalog
carries only display and search fields. A player category alone never puts
an application in the handler list. `OpenWithResult` adds `typeLabel` and `canSetDefault`.
`backend/mime_type_info.go` reads bounded, regular, UTF-8 shared-mime-info XML
package files (8 MiB per file, 256 files, 128-byte cleaned labels) and falls
back to the MIME type, while generic and unknown types
(`application/octet-stream`, `application/x-zerosize`, `application/unknown`,
`application/x-unknown`) cannot persist a default. `backend/mime_aliases.go`
reads the bounded XDG alias tables and requires both MIME type and subtype to
start with a letter or digit, rejecting dot-only fragments. The frontend
validates `typeLabel` and `canSetDefault` in `protocol.js` and shows names and
labels as plain text.

The picker lists handlers for the type with the default selected. **Show
all apps** loads the visible catalog on demand. Each handler's `eligible`
flag comes from the same type and alias check used when saving. A recommendation
from GIO can be used once even when the app lacks that declaration. Only
an explicit true flag can enable the checkbox in either list. The server
rechecks the desktop entry and never trusts eligibility from the client.
**Always use** saves the default before launching. A failed save keeps the
dialog open with its cause and launches nothing. The dialog cannot close
while saving. Reset appears only for a user override.

`setOpenWithDefault` and `clearOpenWithDefault` require the
`expectedContentType` shown when the choice was made. The backend determines
the effective type again, including the empty-file fallback. If it differs or
the expected type is missing, the request returns `errChanged` before writing.
Replacing a text file with a PNG while the dialog is open therefore cannot
redirect the change to the user's image default.

Per-type defaults are changed only for the file's effective MIME type.
`setOpenWithDefault` validates the chosen desktop ID, refuses generic or
unknown types with `errUnsupported` and `msgOpenWithDefaultGeneric`, requires
that the installed, non-`Hidden` application declares that type or one of its
aliases, and refuses missing or ineligible apps. `clearOpenWithDefault` removes
only this type's user override. `backend/mimeapps.go` reads
`$XDG_CONFIG_HOME/mimeapps.list` as a bounded (512 KiB), no-follow regular
file, refuses symlinks and non-regular files, and writes changes atomically
through a temporary file with the existing permissions, `fsync` and rename,
preserving unrelated keys, sections, comments and order. The effective default
still comes from GIO after the edit; the override flag is informational so the
UI offers Reset only when the user pinned this type. An ineligible app remains
selectable for a one-off launch, but its checkbox is disabled with an
explanation and the backend refuses to save it as default.

`backend/open_with_test.go`, `backend/mimeapps_test.go`,
`backend/open_app_test.go`, `backend/mime_aliases_test.go`,
`backend/mime_type_info_test.go` and `backend/desktop_catalog_test.go` cover
the guards, MIME parsing, labels and generic-type policy, hidden and invalid
handlers, desktop entry parsing, catalog filtering, atomic per-type writes,
alias matching, symlink refusal, stale types and the set/reset lifecycle.
`tests/FileOpenWith.qml` covers handler-only lists, lazy **Show all apps**, the
single checkbox saving and resetting defaults per type, `.mp4` and `.mkv`
independence, music-only apps excluded from video handlers, a non-video file
launching the chosen editor for an image,
generic and failed-lookup cases, save and launch failures, search, keyboard
selection and the final `mimeapps.list` bytes. An isolated-config wire probe
on this host confirmed handler lists, type labels, generic-type refusal and
set/reset against the real desktop entries without touching the user's
`mimeapps.list`.

The handler-first menu follows [KIO file item actions](https://github.com/KDE/kio/blob/master/src/widgets/kfileitemactions.cpp).
[KIO's chooser](https://github.com/KDE/kio/blob/master/src/widgets/kopenwithdialog.cpp)
and [GNOME Files](https://github.com/GNOME/nautilus/blob/main/src/nautilus-app-chooser.c)
tie a persistent choice to accepting the dialog. Ryofiles keeps that
interaction in QML and leaves validation, saving and launching to the Go
backend. It edits the user's [XDG default entry](https://specifications.freedesktop.org/mime-apps-spec/latest/default.html)
for the selected type only.

Verification used the package's pinned flags and `umask 022`. The direct host
check passed 46 targeted Go tests. In `backend/`, `go vet -ldflags
"$RYOFILES_TEST_LDFLAGS" ./...` passed. The unmodified checkout and this
change both encountered an ambiguous `data/Documents` in
`TestStandardFolderBehindALink` when the real `/mnt/data/Documents` was
visible. The full suites ran with an empty private `/mnt` and the same code
and assertions. Both `go test -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" ./...`
and the same command with `-race` passed 743 top-level tests each with
two configuration-specific skips and no race reports. The optional PDF
and no-closure checks
also passed separately with a test-only Ghostscript runtime closure and
an empty closure respectively. The updater passed `go test -count=1 ./...`
and `go vet ./...`. All 44 files passed `node --test quickshell/lib/*.test.mjs`.

`bash tests/file-open-with.sh` and `bash tests/file-creation.sh` passed in
all eight design and mode combinations. The real Wayland run used the
installed backend, packaged QML, a test entry point and a temporary XDG
profile. A test editor received exactly the requested text file through
GIO. Reset removed the override. The actual user's association file
matched its initial checksum. A separate installed-backend check refused
Set and Reset after a text-to-image replacement and preserved both entries.

### 2026-12-27, PTP and AFC phone transfers copy from the device and refuse writes

PTP/gphoto2 and AFC endpoints now share the phone transfer path with MTP but
with transport-aware rules. `backend/gvfs_devices.go` treats MTP and AFC
house-arrest (`afc:host=...,port=3`) mounts as containers of storage roots,
while gphoto2 and ordinary AFC mounts expose the mount itself as the storage
root. `backend/gvfs_phone_path.go` classifies root and nested paths for both
shapes, so permanent delete keeps refusing the mount or storage root.

Writing to PTP or AFC storage is refused before any mutating call with the
pinned `unsupported` code and `msgPhoneWriteUnsupported` message. The guard
covers Copy and Move destinations, Create New, rename and renameAll, Link,
Set Permissions, text save, archive extract/compress, shrink and Trash
restore through `openDestinationFolder`, git mutations through `gitReady`,
and job plans through `jobPlaceWhy`. Trash already refused phone storage.
Copy and Move from PTP/AFC to local storage verify the bytes and complete tree
as before. Because GVfs PTP rename is download plus upload plus delete and
AFC no-replace rename semantics are unproven, a PTP/AFC Move retires its
source with guarded in-place deletion after publication verification instead
of a device-side rename. This is explicitly non-atomic and the UI reports a
partial move if cleanup stops. PTP/AFC sources report synthetic or
transport-dependent permissions, so local copies skip `copyMetadata` and use
private `0600` file and `0700` folder defaults.

`backend/gvfs_devices.go` and `backend/gvfs_volumes.go` now read friendly
phone display names from top-level `Mount(N): Name -> uri` lines of
`gio mount -li` for `mtp`, `gphoto2` and `afc`, keep a bounded validated
cache, and fall back to the decoded mount spec, so a PTP row shows the device
name instead of a percent-encoded USB address. PTP mounts expose synthetic
`store_*` roots below the mount; `backend/gvfs_phone_path.go` treats those as
storage roots too, so Copy, Move and permanent deletion refuse the mount and
`store_*` roots while items inside them still work.

`backend/phone_ptp_afc_test.go` covers mount-root path classification,
gphoto2/ordinary AFC/AFC house-arrest Copy and Move from device, changed
source preservation, refusal to copy or move the mount root or PTP store
root, write refusals for every guarded command, and permanent deletion with
root protection. `backend/gvfs_devices_test.go` covers scheme-aware device
rows, `gvfsPhoneHasStorageDirs` and friendly mount labels.
`backend/errors_test.go` pins the new message. Final backend Go tests
(`-count=1`, pinned flags, umask 022, 49.002s), focused `-race`
phone/GVFS/delete tests (2.945s), `go vet`, updater Go tests and vet, and all
44 Node tests passed.

Live PTP verification, 2026-12-27: a realme RMX3636 switched to Picture
transfer mode exposed one `gphoto2` device row (`RMX3636`, 223.9G) across
`store_00010001` and `store_00020001`, and browsing and refresh worked. In
the installed package, Copy and Move of test images to the computer matched
SHA-256 with private `0600` modes, confirmed permanent delete removed one
image, and the phone kept only the copy source with no hidden stage. Copy and
Move to PTP, Create New file/folder/document, rename, renameAll, Link, Set
Permissions, text save, compress and git add were refused with
`msgPhoneWriteUnsupported`, and deleting or moving the mount or `store_*`
root was refused with no device changes. No iPhone/iPad was available, so
AFC remains fixture-only and real AFC hardware, write support, metadata
preservation and atomic moves remain deferred in
[docs/phone-transfer-plan.md](docs/phone-transfer-plan.md#ptp-and-afc-coverage-2026-12-27).
Committed locally as `a5080ef` on `rebase/on-ryoku-dev-unstable-dev`; nothing
was pushed.

### 2026-12-27, microSD storage uses the same verified phone path

A second mounted phone storage root such as `SD card` needs no separate
write path. `backend/phone_storage.go` treats every validated storage root
under the MTP mount as its own phone storage, with its own per-root size,
and the phone transfer, delete, gate and containment checks already use
that storage root. GVfs reports each root's own capacity through MTP.

`backend/phone_transfer_test.go` now covers copying between internal
storage and the SD card root and moving back from the SD card.
`backend/phone_delete_test.go` covers permanent deletion of an SD-card file
and nested folder while refusing deletion of the SD card root itself.
`tests/DeviceGvfs.qml` requires the SD card row to show a size, SD-card
paths to count as phone storage, and cross-storage requests to count as
phone work.

Full backend Go tests (`-count=1`, pinned flags, umask 022), focused
`-race` phone tests, `go vet`, all 44 Node test files and
`tests/device-gvfs.sh` passed. On the connected realme RMX3636 with the
microSD card mounted, the installed package
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` listed
Internal shared storage at 223.9G and SD card at 29.1G. A disposable wire
matrix against the installed backend passed all 22 cases: Copy and Move
of files, empty files and folders between the desktop and the SD card,
Copy and Move across internal storage and the SD card in both directions,
Keep Both on the SD card, permanent deletion of a card file and folder,
and refusal to delete the SD card root. Copy, Move, source retention,
metadata notices, SHA-256 checks and stage cleanup matched; one pre-existing
hidden phone folder from 25 December was left untouched. A visible installed
window on native Wayland passed four transfer cases and a 3-item permanent
delete through the phone-storage confirmation dialog, with distinct row
sizes and matching source and destination snapshots. No test leftovers
remained. Evidence is in `/tmp/opencode/ryofiles-sd-qa/`.

### 2026-12-27, very large phone transfers stream, pause and show verification

Copies now use one pooled 1 MiB buffer per active copy instead of a fresh
32 KiB buffer per file. Every chunk still checks cancellation and pause, and
byte totals stay 64-bit through the backend and safe integers in the window,
including values past 4 GiB. Single regular-file copies set their total from
the pinned source stamp instead of a background directory walk that would
touch MTP again; directory copies keep the background measurement.

Phone read-back verification now reports an optional `phase: "verifying"`
progress event and the job's pause-aware context. Post-publication
verification and move source retirement use that context: Stop is still
refused after publication because the `committing` flag blocks cancel, while
Pause holds the read-back and the work row can say **Verifying**. Source
cleanup uses `context.WithoutCancel` so a late cancellation cannot interrupt
it and leave a duplicate; shutdown releases a paused gate so committed
cleanup can finish. Protocol 10 raises both sides for the optional phase;
unknown phases are ignored by the window.

`backend/large_payload_test.go` covers 1 MiB streaming, a synthetic count
past 4 GiB, pausing one large file, known single-file totals, verifying phase
events, pause during phone publication verification and pause during phone
move source cleanup. `quickshell/lib/files.test.mjs`,
`progress.test.mjs` and `protocol.test.mjs` cover GB/TB formatting, progress
past 4 GiB, phase parsing and protocol 10. Full backend Go tests
(`-count=1`), focused `-race` tests and `go vet`, all 44 Node test files,
`tests/pause.sh` and `tests/device-gvfs.sh` passed. The rebuilt package at
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` matches
`quickshell/` and passed a live installed-window run on the realme RMX3636
with disposable 64 MiB files: copy to phone took 14.98 s with Pause during
Verifying and a phone metadata notice; copy from phone took 6.45 s with Pause
holding bytes steady; move from phone took 15.43 s with Pause during
Verifying and an empty source folder. All SHA-256 checks matched and no
hidden stages remained. Evidence is in `/tmp/opencode/ryofiles-large-qa/`.

### 2026-12-27, phone transfers share one MTP session

Phone transfers now take the serialized phone gate immediately after path
expansion when either endpoint is lexically inside an MTP mount, before
source existence, destination and symlink checks can touch GVfs. A later
post-resolution check still covers endpoints that reach MTP through a
symlink, and every return path releases the gate once. The single-item
verification, staging, no-replace publication, tree checks, source
retirement and recovery rules are unchanged.

The window counts active batches whose source or target is on a phone volume.
While any is active, device scans from the two-second poll, the 80 ms
monitor-event timer and manual refresh wait until the last batch ends, and a
pending live-folder refresh waits instead of listing the slow phone folder
again. Phone batches run one request at a time. The deferred device scan and
live refresh run after completion. This adds no path authority, relaxes no
check, and introduces no network or shell use.

`backend/phone_transfer_test.go` holds the phone gate before both a phone
source and a phone destination and proves both transfers wait before path
checks and then fail honestly after release. `tests/DeviceGvfs.qml` checks
phone source and destination detection, deferred device scans and deferred
live refresh during a marked phone operation, plus their automatic
resumption. Backend Go tests (`-count=1`, focused race tests, `go vet`),
Node `quickshell/lib/operations.test.mjs`, and focused QML suites
(`device-gvfs`, `device-polling-overlap`, `live-refresh`, `pause`, `conflict`)
passed. The rebuilt Nix package at
`/nix/store/g8sbkbav46mdmg0fbb09wivm7zxdfx7s-ryofiles-0.36.1` matches
`quickshell/` and passed the full 12-case visible installed-window matrix on
the realme RMX3636. The 72-file paste dropped from 338 seconds to 44.25
seconds (about 0.61 seconds per file), the 72-file return copy took 3.04
seconds, and every source and destination structure and SHA-256 check passed
with no new hidden stage. Evidence is in `/tmp/opencode/ryofiles-speed-qa/`.

### 2026-12-27, phone storage transfers follow a verified MTP policy (OB-038, OB-039)

Transfers touching a local GVfs MTP storage no longer apply POSIX metadata
blindly or retire a move source on a bare rename result. Ordinary filesystems
keep the strict POSIX path. A phone endpoint is recognized from the owner-only
GVfs root, the mounted storage identity and the MTP scheme. Phone operations
are serialized so a queued transfer or delete can still be cancelled.

When copying to MTP storage, Ryofiles stages under an app-owned sibling name,
uses the phone's projected `0600`/`0700` defaults and dates, skips redundant
`chmod` and attribute writes that the transport rejects, and reports metadata
differences once per action. A source needing executable bits, restrictive
modes, ACLs or extra attributes requires explicit **Copy File Contents**
confirmation; a Move refuses and keeps the source. Symbolic links are refused.
Replace is not offered on phone storage because it has no verified Trash; Skip
and Keep Both remain. The UI offers no Undo entry for phone arrivals and
keeps the clipboard when a transfer fails.
[GVfs FUSE mode handling](https://github.com/GNOME/gvfs/blob/1.60.3/client/gvfsfusedaemon.c#L2154-L2172)
[GIO copy flags](https://docs.gtk.org/gio/flags.FileCopyFlags.html)

Every published file is reopened and verified by byte count and SHA-256 after
the write and close, with the complete tree checked for names and empty
directories before a no-replace publish. Before removing any Move source,
Ryofiles verifies both trees and the pinned object identity. A GVfs MTP root
timestamp change after the app's own staging rename is accepted only after
that full independent verification; descendants and bytes are rechecked before
each unlink. If cleanup cannot finish, Ryofiles tries to restore the public
name without overwriting a new item, reports a partial result with the
verified recovery path when one remains, and never claims the source was
removed. Hidden staging directories are cleaned on success.

Protocol 9 adds the `phone_copy_metadata` reply and structured partial
transfer results. Older helpers keep their previous refusal and the window
shows the existing update notice where a new command is unavailable.
`backend/phone_transfer_test.go` covers endpoint policy, metadata consent,
damaged stages, writable-stage cleanup, disconnected destinations, changed
trees and rename-time root updates, refused Replace and links, and cancelled
waits. `backend/errors_test.go`, `backend/conflict_test.go` and
`backend/transfer_hardlink_test.go` cover protocol and transfer regressions;
QML protocol tests cover the new fields and dialog. Installed-build live
verification with the realme RMX3636 and package
`1dgxpf4laybwky29mfhga9x0cflg8sdi` passed all 12 visible-window cases, including
72-file paste and return copy, nested moves both ways, Keep Both, contents-only
Cancel/Confirm and attribute-move refusal; all source and destination bytes
matched, no new hidden stages remained, and disposable fixtures were removed.
The 72-file paste took 338 seconds, so reducing repeated MTP verification round
trips is a follow-up performance change. Details are in
[docs/phone-transfer-plan.md](docs/phone-transfer-plan.md).

### 2026-12-26, asking from the window

The window can ask Oni Helper about what it shows (`jobAsk`, `ask context`) and
hears of the plans that come of it. No change is made without the same yes as
before; Redo in the window (`jobAgain`) is that yes, and only for the very files
the job was planned with.

- The snapshot of folder and choice lies only in `$XDG_RUNTIME_DIR/ryofiles`
  (0700), written beside and renamed, 0600, and is removed when the
  window closes. One a killed window left goes at a later start, after a day.
- The window's token is no secret and gives no right. The token a window reports
  to `ask context` must look like one before it names a file.
- `jobView`, `jobUndo` and `jobAgain` answer only for plans with this window's
  token. No event and no view comes from a file that does not read as a plan. A
  view names nothing outside the plan's folder.
- `oni-helper`, `ryoku-shell` and `qs` get fixed argument lists and time limits.
  The context goes on stdin and stays under 64 KB.

- Error answers of the tools name places as `~/x`, without the account's name
  (`nameless`), like every other answer.

Verified: `go test ./...` in `backend/` (`job_window_test.go`, with a fake
`oni-helper`, `ryoku-shell` and `qs`), `tests/jobs.py`, `tests/jobs-killed.py`.

### 2026-12-01, small stills decode in process under fixed caps

PNG, JPEG, GIF, BMP and static WebP that fit the caps now decode in the
backend process with Go's memory-safe `image` packages instead of starting a
sandboxed ffmpeg for every file. This is a deliberate, bounded exception to
hard rule 4, not a fallback: AVIF, video, PDF, animated WebP and any file over
the caps still go to the sandbox, and no C decoder ever runs unsandboxed.

The caps are 64 MiB per file, 2 MP decoded for PNG/GIF/BMP/WebP and 1 MP for
JPEG, where Go's decoder loses to ffmpeg. `DecodeConfig` runs before a pixel is
allocated, `safeDecode` turns a decoder panic into a normal failure, and a
context-aware reader stops a cancelled decode at its next read. The result is
re-encoded to a PNG no larger than 4 MiB before it is cached. The route needs
the extension and the leading bytes to agree, so a renamed file is refused.

Why: process startup dominated small files. On the 12 core dev box a 128 px
PNG took 1.1 to 1.5 ms in Go against 52 to 60 ms through the sandbox, and a
0.7 MP JPEG took 63 ms against 181 ms. Above the caps ffmpeg wins, so large
JPEGs get `-lowres 1` above 1 MP and `-lowres 2` above 4 MP, before `-i`.

Thumbnails now have their own queue and workers, so a burst of previews can
never occupy the pool that serves listings and operations. The queue is
visible-first and bounded at 1024 jobs, with one render per key, 8 thumbnail
workers, 6 in-process slots and 6 sandbox slots. A bulk
`cancelKind: "thumbnail"` stops queued and running work; a cancelled Go decode
stops at its next read instead of finishing the file.

A cache hit no longer reads the whole PNG. The entry is opened with
`O_NOFOLLOW`, checked by fstat on the handle, and only chunk headers and tEXt
payloads are read, with the tEXt CRC verified and IDAT skipped. Eviction uses
an in-memory index of size and last use, loaded once, so a cold folder does
not rescan the directory every 64 writes. The index is an optimization only: a
missing entry is added on the next hit or write, and a file that is already
gone frees its entry when eviction reaches it.

A source is opened with `O_NONBLOCK` and checked by fstat, so a path swapped
for a FIFO between the directory listing and the open cannot stall a worker.

Tests: `decode_test.go` covers the format table, magic mismatches, the pixel
and file caps, animated WebP, CMYK and 16 bit, animated GIF, EXIF orientation
1 to 8, cancel, panic recovery and fuzzing. `exif_test.go` covers both byte
orders, malformed TIFF and fuzzing. `cacheindex_test.go` covers LRU, the byte
cap, drift and the first load. `pngmeta_test.go` proves the streaming reader
agrees with the in-memory reader, skips IDAT, and rejects a bad tEXt CRC or a
truncated file. `thumbnailqueue_test.go` covers the two lanes, bounds, close
and drain. Serve tests cover starvation, bulk cancel and EOF. The full suite
and `-race` pass.

Measured cold at 128 px on the 12 core dev box: 1456 wallpapers in 44 to 52 s
at 6 sandbox slots (about 33 ms per file), 1833 small pins in 18 to 21 s at 6
Go slots (about 10 ms per file), the first 60 wallpapers in 1.3 to 1.8 s, and
the first 60 pins in 0.45 to 0.66 s. Warm protocol hits average 0.06 ms. Peak
tree RSS was about 650 MB for the wallpaper folder and 270 MB for the pins.
Dolphin's Qt decoder path measured 3.1 ms per wallpaper at 8 threads on the
same 100 copied files. The remaining gap is the sandboxed process per large
image, which the deferred persistent decoder worker would remove.

### 2026-11-29, decoder output is read without following links (OB-028)

Pentest finding, a single layer rather than an exploitable bug. The backend
followed symlinks when reading the decoder's output file. A proof of concept
used coreutils `ln -s` as the "decoder" to link `/out/thumb.png` to a private
PNG outside the sandbox; strace showed the seccomp allowlist killing
`symlinkat` with SIGSYS, so nothing was read. The read is now safe on its own:
`O_NOFOLLOW` and `O_NONBLOCK` on open, fstat of the open handle for a regular
file within `maxCachedPNG`, and a bounded read. Plain Linux syscalls, the same
on Arch and NixOS.
### 2026-11-29, Open asks GIO before handing a file over (OB-027)

Pentest finding, rated low. `gio info` on the host returned
`application/x-desktop` for a `.kdelnk` file whose `[KDE Desktop Entry]`
header the old byte check missed, so the Open guard let it through. The
static extension and header lists now match the shared-mime-info rules we
observed, and the backend asks GIO for the content type of the resolved file
before `gio open`, refusing `application/x-desktop` and refusing when the
query fails. GIO reads the same MIME database through the inherited
`XDG_DATA_DIRS` that `gio open` uses, so the check and the action agree on
Arch and NixOS. Observed with `gio info` on this host; the precise glob and
magic list of shared-mime-info was not read from its source, which is why the
GIO query, not the static list, is the deciding check.
### 2026-11-29, actions act only on visible selected files (OB-026)

Pentest finding, rated low to medium. A search filter could hide selected
rows, and Delete, Trash, copy and move still acted on them. In Trash that made
a permanent delete reach files the user could not see. `operationPaths` now
keeps only selected paths in the visible listing, and the selection is pruned
whenever the shown rows change. Pure JS with a Node test; no backend change,
since the backend already confines each command and cannot know what the user
sees.
### 2026-11-29, NixOS build: link-time tool pins and a closure-only sandbox

On NixOS every pinned `/usr/bin` path was missing. The backend failed closed,
as designed: `sandboxReady` refused, so no thumbnail rendered, and gio and
lsblk failed. The sandbox tests skipped instead of running, so the suite
looked green while proving nothing about isolation on that host.

Tool pins. `backend/tools.go` now owns every trusted binary (bwrap, prlimit,
ffmpeg, pdftoppm, gio, lsblk). The defaults are still the `/usr/bin` paths.
`nix/package.nix` replaces them at link time with `-ldflags -X`. Nothing reads
them from the environment or a file at run time, so a planted PATH or
variable still cannot pick a binary. `decoderPath` replaces the
`"/usr/bin/"+tool` concatenation, and any name other than the two decoders
gets an empty path.

Sandbox layout. When the build sets `sandboxClosure`, the sandbox binds only
the store paths listed in the decoders' `closureInfo`, read-only. It binds
neither `/usr`, the `/lib` and `/bin` symlinks, nor the host's
`/etc/ld.so.cache` and `/etc/fonts`. This is narrower than binding all of
`/nix/store`, which would expose every package on the machine.
`readClosure` accepts the list only from inside the store, and each entry
only as a clean top-level store path. A bad list stops the sandbox from
starting; it never falls back to an unsandboxed decoder or a wider bind.
`sandbox_closure_test.go` covers traversal, nested and relative entries.
FHS behavior is unchanged.

Seccomp. The Nix ffmpeg links libnuma through x265. libnuma's init calls
`get_mempolicy`, and the allowlist killed it, so every image render died
with SIGSYS (seen with strace). The allowlist filter now answers
`get_mempolicy` with `SECCOMP_RET_ERRNO | ENOSYS`. It is still not allowed,
and `set_mempolicy`, `mbind` and `socket` still kill
(`TestSeccompRefusesMempolicyWithoutKilling`). The errno has to come from the
allowlist filter itself. seccomp(2) says stacked filters return the action
of highest precedence, and KILL outranks ERRNO, so a separate errno filter
would lose. `SECCOMP_RET_ERRNO` is `0x00050000U` in `linux/seccomp.h`. Both
facts were checked against the man page and the header. PENDING
verification: that libnuma treats ENOSYS as "NUMA unavailable" was not
checked in its source. We only observed that ffmpeg renders correctly after
the change.

Tests. The probes now use `testBash`, `testEnv`, `testDf` and `testSleep`,
which the Nix check pins the same way. The bash probes start through
`env SHELL=/bin/sh`. With SHELL unset, bash asks NSS for the user's shell,
and NixOS glibc then opens an AF_UNIX socket to nscd, which the allowlist
kills on purpose. We saw this with strace; the nscd cause is inferred from
the trace. Without the fix, the orphan test's inner bash would die at startup
on NixOS and the test would pass without proving anything. The real decoder
environment is unchanged. `TestThumbnailGeneratesFromPdfInSandbox` now
checks the pinned `pdftoppmBin` instead of PATH. `go test` links package main
under its module path, so the test pins use `-X ryofiles-backend.name`, not
`-X main.name`. We observed this locally, so it is recorded as pending
verification.

`nix build` runs the whole suite inside the Nix build sandbox, including the
isolation, teardown, tmpfs and seccomp probes, and it fails if bwrap cannot
start. The only tests skipped by name are the two live lsblk tests, which
need the host's `/sys/block`. Their hermetic versions still run, and the live
ones pass on the host under `nix develop`.

Residuals. In Nix mode pdftoppm gets no fontconfig configuration, so a PDF
whose fonts are not embedded may render with fallback glyphs. The fix would
be a store `fonts.conf` in the closure, which is left for later. The icon
helper `ryoku-shell` still resolves through PATH, as before. aarch64 is not
built: the shared allowlist names x86_64-only syscalls such as `access`, so
the backend has never compiled for arm64. This is pre-existing and was left
unchanged.

### 2026-11-29, decoder routing checks verified signatures (F10)

`decoderFor` still chooses ffmpeg or pdftoppm from the filename extension, but
`thumbnailForContext` now checks a short leading signature for the families
with documented magic bytes before a decoder is selected. A mismatch is
refused with `bad_source` and a safe message. Every render still runs inside
the bwrap sandbox; this is defense in depth, not a replacement for isolation.

Checked against primary sources: W3C PNG 3rd edition section 5.2 for the eight
byte PNG signature, Google's WebP container specification for `RIFF` plus
`WEBP` at offset 8, the GIF89a specification for `GIF87a`/`GIF89a`, Microsoft's
BITMAPFILEHEADER documentation for `BM` (`0x4d42`), and the existing `%PDF-`
check. The five families are PNG, WebP, GIF, BMP and PDF.

JPEG joined the checked families on 2026-12-01: a JPEG starts with the SOI
marker `ff d8`, followed by another marker that starts with `ff`, so
`ff d8 ff` is the documented prefix. AVIF and the video containers
(MP4/MOV, MKV/WebM, AVI) are still pending. Their signatures need deeper
parsing, such as ISO-BMFF brands or EBML DocType, that was not verified from
primary sources here. Those extensions keep the old extension-only behavior.
`TestSourceMatchesDecoder` pins verified families and the pending
passthrough; `TestThumbnailRefusesMismatchedContent` proves a fake `.png` is
refused early. Against the previous code that file reached the decoder.
`go test -count=1 ./...` passes.

### 2026-11-29, process-count cap is pending (F8)

The decoder allowlist includes `SYS_CLONE` and `SYS_CLONE3`. The chain caps
address space, file size and CPU time, and each render has an 8 second
deadline, but there is no process or thread count cap. A compromised decoder
could fork until host PID allocation is stressed. The audit rates this MINOR
and gates it on a prior decoder compromise; the host-wide outcome is
UNVERIFIED.

A stronger fix was attempted and rejected. A cBPF filter that allowed `clone`
only with `CLONE_VM`, with `clone3` removed from the allowlist, killed the real
sandbox probe and both ffmpeg thumbnail renders. Removing `clone3` alone also
broke ffmpeg, so glibc on this host uses `clone3` for threads. Shipping either
change would break thumbnails, which violates the "no new risk" rule, so both
were reverted and the full suite passes again.

`prlimit --nproc` is also rejected: `getrlimit(2)` defines `RLIMIT_NPROC` as a
limit on threads for the real user ID system-wide, so it would throttle the
whole desktop session rather than the sandbox. The bubblewrap man page has no
pids-limit option.

Status: PENDING, retry later. The interim state is a documented residual. A
cgroup-v2 pids limit needs a writable delegated cgroup, which was not proven
available here. This is not a closed finding.

### 2026-11-29, the sandbox chain starts with an explicit empty environment

Audit finding F7: `sandboxProcess` set `cmd.Env = nil`. Go's `os/exec.Cmd`
documentation says a nil `Env` makes the new process use the current process's
environment, so `prlimit` and `bwrap` inherited the backend environment. The
decoder itself was still cleaned by bwrap's `--clearenv`, so no host variable
reached it. This was defense-in-depth fragility, not a demonstrated leak.

Under the stronger-fix rule, `Cmd.Env` is now an explicit empty slice rather
than nil. That keeps the whole chain empty until bwrap applies its three
`--setenv` values. Two tests that previously asserted `cmd.Env == nil`, which
passed only because of the bug, now require a non-nil empty slice. A canary
variable is set in the backend environment and checked both at command
construction and through the real sandbox isolation probe.

Fact-check: Go's `os/exec` docs state the nil-inherits rule; the bubblewrap
man page documents `--clearenv` as unsetting all variables except PWD and any
later `--setenv` values; the `prlimit` man page confirms it runs the given
command. The PWD exception is not used as a security control here. No
user-visible change, so the changelog is untouched.

### 2026-11-29, oversized lines use a reserved reply id

Audit finding F3: `tooLongLine` took the first `"id"` match in a truncated
prefix with a regex. A fake early id could steer the rejection to an unrelated
pending callback, and id 0 was dropped by QML before pending state was cleared.
The backend now answers every oversized line with reserved id 0 and
`request_too_large`; no id is guessed. QML accepts id 0 only for that code and
shows it as a generic notice before any pending lookup.

A client-side cap closes the remaining gap. Every request goes through
`Protocol.requestFits`, which allows at most 16,000 UTF-16 code units. MDN
documents `String.length` as UTF-16 code units, and RFC 3629 bounds each unit
at three UTF-8 bytes, so 16,000 units guarantee at most 48,000 bytes, below
the backend's 64 KiB byte limit. When a line is too large, QML removes its own
pending entry and reports the failure locally, so no callback is stranded.
`TextEncoder` is not used because Qt's list of QML JavaScript objects does not
include that Web API.

Tests: `TestTooLongLineIgnoresFakeEarlyID` and
`TestOversizedReplyUsesReservedID` on the Go side; Node checks for the client
cap and for the id-0 code allowlist. `go test -count=1 ./...` and the Node
suite pass.

### Drafted, pending verification: Quickshell stdin write encoding

Quickshell's official `Process.write` documentation says it writes a string to
the process stdin but does not state the encoding. A local probe wrote
`Aé漢😄\n` through `Process.write` and captured
`41 c3 a9 e6 bc a2 f0 9f 98 84 0a`, which is UTF-8. That is evidence from a
probe, not a documented guarantee. The client size cap above is deliberately
conservative and assumes UTF-8. Status: drafted, pending verification against
official Quickshell documentation or a maintained source reference. Re-run the
probe and revise this note if Quickshell changes how `write` encodes strings.

### 2026-11-29, duplicate request ids no longer steal cancellation

Audit finding F2: `serve` keyed its active map only by the client-supplied id.
A second request with the same id overwrote the first cancel function, and the
first worker then deleted the newer entry when it finished. A cancel could
therefore report `stopped:false` while work ran, or stop the wrong request.

Active entries are now stored by pointer. Each job removes only the exact entry
it registered using `CompareAndDelete`, and a second request with an id that is
still active is refused with `bad_request` instead of overwriting the first.
Normal QML ids stay monotonic, so this is protocol hardening rather than a UI
reachability fix.

`TestServeRefusesDuplicateActiveID` sends a cancellable request with id 5, a
duplicate id 5, then a cancel. The duplicate is refused and the cancel reaches
the original request and reports `stopped:true`. Against the previous code the
test times out waiting for a refusal. `go test -count=1 ./...` passes.

### 2026-11-29, permanent delete refuses a redirected Trash root

Audit finding F12: `deleteTrashItem` checked that the requested path was
lexically under `~/.local/share/Trash/files`, then called `os.OpenRoot` on that
string. `os.OpenRoot` follows symlinks in the directory name, so a symlinked
`files` root made `RemoveAll` delete inside the link target while returning
success. A scratch probe confirmed the behavior. The existing test planted a
symlink inside a real root, so it did not cover the root itself.

The root is now `Lstat`ed and refused if it is a symlink, missing or not a
directory, before `os.OpenRoot` is called. The code never resolves the root and
deletes through the target. This borrows the "do not use a symbolic-linked
trash directory" safety rule from the freedesktop Trash specification; that
rule is written for a top-level `.Trash` directory, so it is applied here as a
principle rather than as a direct requirement for the home Trash folder.
Ordinary deletes in a real Trash directory are unchanged.

`TestDeleteTrashItemRefusesSymlinkedRoot` and
`TestDeleteTrashItemRefusesNonDirectoryRoot` fail against the previous code:
the symlinked root returned success and the victim file was gone. `go test
-count=1 ./...` passes.

### 2026-11-29, open guard fails closed

Audit findings F4 and F5: `unsafeToOpen` returned "safe" whenever the checked
open or read failed, and that step had no deadline. A final-component swap
could make the guard return a path that GIO then resolved to a different file,
and a FIFO with no writer could block in open(2) before any request deadline
was created.

`unsafeToOpen` now takes the request context and returns a verdict or a safe
refusal. Extension checks still identify desktop entries; every other failure
to verify is refused with `bad_target`. The resolved target must be a regular
file, the guard opens with `O_NOFOLLOW|O_NONBLOCK` and checks cancellation
before and after its bounded read. `openEntry` creates the GIO deadline before
the guard, so one deadline covers the check and the activation.

`TestOpenRefusesFIFOWithoutBlocking`, `TestOpenRefusesFailedCheck`,
`TestOpenGuardRunsUnderDeadline` and `TestOpenRefusesCancelledContext` cover the
new behavior; the four existing OB-008 cases were updated to the verdict
signature. Against the previous code, a FIFO with a one second deadline stayed
blocked for at least 1.5 seconds. `go test -count=1 ./...` passes.

Follow-up: refusing every non-regular file also refused folders, so Open on a
directory returned "Cannot check that destination". Directories are now handed
to GIO directly, under the same deadline, with no content guard because a
folder cannot be a desktop-entry payload. `TestOpenAcceptsDirectory` covers it.

### 2026-11-29, fallback rows cannot become destructive targets

Audit finding F1: the static fallback rows had no `path`, and `expandPath`
mapped a missing or empty path to the user's home directory. A Ctrl+A then
Delete on the fallback listing could therefore send a trash request aimed at
home. The UI route was supported statically; runtime was not reproduced.

`expandTargetPath` now rejects an empty or whitespace-only path at the
operation boundary for rename, copy, move, trash, permanent Trash delete and
open. `~` still means home when a client asks for it explicitly. Every fallback
row now carries a NUL sentinel path, which the backend already rejects, so a
display-only row cannot become a usable target even if a future UI path skips
the guard.

`TestDestructiveCommandsRejectMissingPath` checks all six commands through
`HandleLine`, `TestTrashStillAcceptsHomeAlias` keeps `~` working, and
`TestFallbackRowsCarrySentinelPath` guards the QML rows. All three fail against
the previous code. `go test -count=1 ./...` passes.

### 2026-11-29, backend correctness and containment

The seed audit set in `OPEN-BUGS.md` is clear. Every fix has one stable OB ID,
a short why comment in the code, a deterministic test and a record in
`FIXES.md`. User-visible changes are in `ryoku/apps/CHANGELOG.md`.

Path and operation safety: copy and move resolve symlinks before validation and
pin directories with file descriptors, so a swapped parent cannot redirect
bytes (OB-002 to OB-006). Only a not-found lookup means a destination name is
free (OB-007). The Open guard uses the resolved path and refuses a renamed
desktop payload by content (OB-008).

Protocol and cancellation: no raw Go error text or paths reach QML (OB-009).
Trash, empty trash, copy and open run under a shared 15 second deadline and
honour cancel. Cancel replies state whether work actually stopped (OB-010,
OB-011, OB-017).

Launcher and cache: the lock lives in the per-user runtime directory and
refuses symlinked paths (OB-014). The Lithic XHR capability is documented and
guarded against untrusted code paths (OB-015, a constraint rather than a
removal). The failure cache is pruned amortized (OB-013). `run.sh` resolves
symlinks and builds the backend (OB-016).

Sandbox: gio, flock and qs are pinned by absolute path, with a documented
`ryoku-summon` residual (OB-018). Both sandbox tmpfs mounts get the 64 MiB cap
(OB-019). The seccomp allowlist permits `nanosleep` and `clock_nanosleep` while
network syscalls and terminal ioctls stay blocked (OB-020).

Each change passed QML lint, all Node tests, Go build, vet and tests, and a
fresh launch with no QML errors. Nothing was pushed.

### 2026-11-23, contract and research

- Read the vault map and checked the machine: bwrap 0.13.1 and prlimit are
  installed, unprivileged user namespaces are enabled (`/proc/sys/kernel/
  unprivileged_userns_clone` is 1), kernel 7.3.5-2-cachyos.
- Proved a real sandbox command works: a 64x64 mp4 and a one-page PDF were
  both decoded under bwrap with `prlimit --as=1073741824 --fsize=8388608
  --cpu=10`, producing valid PNGs.
- Found that a 512 MiB address-space cap breaks ffmpeg's thread creation
  (`pthread_create() failed: Resource temporarily unavailable`). A 1 GiB cap
  with `-threads 1 -filter_threads 1` works. This is why the cap is 1 GiB.
- Wrote this contract, added v0.7.0 to the roadmap and a pointer in the README.
- No application code changed in this step.

### 2026-11-23, thumbnail sandbox and private cache

Code changed:

- Added `backend/sandbox.go`. Every decoder now runs through
  `prlimit --as=1073741824 --fsize=8388608 --cpu=10 -- bwrap ...`. The bwrap
  flags are `--unshare-all`, `--die-with-parent`, `--new-session`,
  `--clearenv`, `--chdir /`, `/usr` and the loader cache read-only, minimal
  `/dev`, a tmpfs `/tmp`, one input bind at `/in`, one writable output bind at
  `/out`, and a `PATH` of `/usr/bin`. The child gets no inherited environment
  and no shell. If bwrap, prlimit or the decoder is missing, the backend
  returns `sandbox_unavailable` and never decodes the file.
- Rewrote `backend/thumbnails.go`. The cache is now
  `~/.cache/ryofiles/thumbnails/normal` with failures under
  `fail/ryofiles-1.0`, directories 0700 and files 0600. Keys are the MD5 of
  the canonical `file://` URI. A cache hit is accepted only when the entry is
  a regular, private, owned file whose `Thumb::URI`, `Thumb::MTime` and
  `Thumb::Size` chunks still match the source. Writes go to a temp file in the
  same directory and then `rename()`. Failures get a one-pixel PNG marker
  that expires after seven days. A render runs in a private 0700 temp
  directory, at most two at a time, with in-flight requests for the same file
  sharing one render. Old flat cache files from the previous layout are
  removed on startup.
- Added `backend/fileuri.go` for stable GLib-style `file://` URIs.
- Added `backend/pngmeta.go` to read and write PNG tEXt chunks without
  decoding pixels. It checks every chunk's CRC and bounds every length.
- Added `backend/fuzz_test.go`, `backend/hardening_test.go` and rewrote
  `backend/thumbnails_test.go` to cover the sandbox command, cache metadata,
  permissions, symlinks, fail records, pruning, legacy cleanup and real
  sandboxed renders.
- Changed `quickshell/FileGridItem.qml` so even plain images load only the
  PNG produced by the sandbox. Qt no longer decodes bytes from an original
  file. SVG is now a plain file in `backend/model.go` because Qt's SVG reader
  can follow external references.
- Added v0.7.0 to `ROADMAP.md` and a pointer to this file in `README.md`.

Why the limits are what they are:

- A 512 MiB address-space cap made ffmpeg fail with
  `pthread_create() failed: Resource temporarily unavailable`. With
  `-threads 1 -filter_threads 1` and a 1 GiB cap it works. The limit is 1 GiB.
- `--new-session` was added after the TIOCSTI sandbox escapes in
  CVE-2019-11460 and CVE-2019-11461.
- Failures are never retried unsandboxed. A crafted file gets one attempt,
  a failure marker and a neutral icon.

Exact verification:

- A manual bwrap and prlimit command decoded a 64x64 mp4 and a one-page PDF
  into valid PNGs. The first attempt with a 512 MiB cap failed as described.
- `go test ./...` passes, including `TestThumbnailGeneratesFromPdfInSandbox`,
  `TestThumbnailGeneratesFromVideoAndCaches`,
  `TestBrokenVideoIsRecordedAsFailure` and
  `TestSandboxCommandHasNoShellAndIsLockedDown`.
- Fuzzers ran for 10 seconds each: FuzzParseRequest did 976182 executions,
  FuzzExpandPath 1154981, FuzzValidNewName 1270360 and FuzzPNGMetadata
  1100451. No crashes or failures.
- A temporary IPC probe in the live Quickshell app asked the backend to render
  a JPEG. It returned
  `/home/clem/.cache/ryofiles/thumbnails/normal/5e6fe6e04ea9b7b835ee14d8cf9fe70f.png`.
  Cache files are mode 600. The probe was removed afterwards.
- `bin/ryoku-dev-lint-qml ryoku/apps/ryofiles/quickshell` passes. The relaunched
  app has zero QML errors.

### 2026-11-23, protocol and file operation hardening

Code changed:

- `backend/protocol.go` and `backend/main.go`: requests are limited to 64 KiB
  per line, with the scanner buffer set to match. Oversized requests are
  rejected instead of buffered without limit.
- `backend/paths.go` and `backend/stat.go`: NUL bytes are rejected, stat goes
  through the same path expander as everything else, and a batch is capped at
  2048 paths. One bad entry still fails only its own row.
- `backend/operations.go`: names are capped at 255 bytes, copying a folder
  into itself is rejected before any copy starts, regular files are opened
  with `O_NOFOLLOW` and destinations with `O_EXCL|O_NOFOLLOW` so a symlink
  swapped in after the first check cannot redirect the read or write,
  special files such as FIFOs are refused, and `.desktop` files are never
  handed to `gio open`.
- `backend/pngmeta.go`: chunk CRCs are verified when reading metadata.

Verification: `go test ./...` passes after every change. New tests include
`TestProtocolRejectsOversizedRequest`, `TestStatBatchIsBounded`,
`TestNulPathsAreRejected`, `TestDesktopFilesAreNotOpened`,
`TestCopyIntoItselfIsRejected`, `TestSpecialFilesAreNotCopied` and
`TestSymlinksAreCopiedAsLinks`.

### 2026-11-23, protocol resilience found during test review

While writing down how to verify the tests, an oversized request was sent to
the backend binary. It produced no reply at all. The cause was
`bufio.Scanner`: a line over its buffer made the scanner stop and the process
exit, so one bad request ended the session instead of being rejected.

Added `backend/lines.go` with a bounded `readLine` that consumes an oversized
line, returns `{"cmd":""}` so `parseRequest` rejects it as `bad_request`, and
keeps the reader usable for the next line. `backend/main.go` now uses it.
Added `lines_test.go` covering short lines, lines larger than the reader
buffer, an oversized line followed by a good one, and a last line without a
newline.

Verified: sending a 70 KiB line followed by a ping now returns
`{"id":0,"ok":false,"error":"missing cmd","code":"bad_request"}` and then
`{"id":2,"ok":true,"result":{"pong":true}}`. `go test -count=1 ./...` passes.

Also ran a direct sandbox boundary check with a canary file. Inside bwrap,
`/in` read `SECRET_CANARY`, reading the canary's host path failed with "No such
file or directory", and a curl to example.com returned nothing. This proves
the mount namespace hides host paths and the network namespace has no route.

### 2026-11-23, automated isolation check

The maintainer said they cannot personally catch deep isolation bugs. Rather
than ask them to, the boundary check is now an automated test.

Split `sandbox.go` so `sandboxProcess` builds the bwrap command and
`sandboxCommand` only allows the two installed decoders by absolute path.
Added `backend/isolation_test.go`. It runs a probe through the exact same bwrap
command a real decoder uses and asserts that the probe can read `/in`, cannot
read a host path, cannot write a host path, has no DBus variable, and has no
network route. If a bwrap flag is removed later, this test fails. It passed
with all checks reported.

Both this and the line-reader fix are newer than commit `f82f98cf3` and are
still uncommitted.

### 2026-11-23, independent adversarial review and its fixes

A fresh AI reviewer with no context read the backend and actively tried to
break it. It found concrete issues, not generic advice. The important ones and
what changed:

- **Symlinked destination folder.** `destinationFor` used `os.Stat`, which
  follows a symlink. A symlink inside a browsed folder pointing at
  `~/.config/autostart` could redirect a copy there, and a `.desktop` file
  could then run at next login. Now the final target component must be a real
  directory, and writes go through `os.OpenRoot`, which confines every path
  used by copy to that folder. `go.mod` moved to Go 1.25 for `os.Root`.
- **Overwrite race.** `renameEntry` and `moveEntry` checked with `Lstat` and
  then called `os.Rename`, which overwrites whatever appears in between. Both
  now use `renameat2(RENAME_NOREPLACE)` through `golang.org/x/sys/unix`, which
  is one atomic operation. EEXIST maps to the existing `exists` code.
- **Single-threaded backend.** One slow thumbnail blocked every reply for up
  to 8 seconds. `serve.go` now reads on one goroutine and handles requests on
  a bounded pool of four workers with a 256 request queue. Replies are matched
  by id, so ordering does not matter. Output writes are mutex protected.
- **Reply desync.** The oversized-line rejection carried id 0, so QML waited
  forever on the real id. `readLine` now extracts `"id"` from the prefix it
  read and returns a rejection with that id; `parseRequest` maps the sentinel
  command to `request_too_large`.
- **Large writable /dev/shm.** bwrap's default `/dev/shm` was about 7.8 GiB.
  It is now capped at 64 MiB with `--size 67108864 --tmpfs /dev/shm`.
- **Same-second edits.** Cache metadata now carries
  `X-Ryofiles::MTimeNano` in addition to the spec's second-granularity
  `Thumb::MTime`, so two same-size edits in one second are not served stale.
- **Failure markers.** A fail record now stores URI, mtime and size instead
  of being an unlabelled one-pixel PNG, so a stale or swapped marker cannot
  suppress previews for a different file.
- **Cache directory mode.** `MkdirAll(0700)` does not fix an existing loose
  directory, so `thumbnailDirs` now calls `Chmod(0700)` every time.
- **`.desktop` symlinks.** `unsafeToOpen` resolves symlinks before checking
  the extension, so a `note.pdf` symlink to a `.desktop` file is refused.

Tests added or strengthened: real PNG decode through the sandbox, symlink
destination refusal, `.desktop` symlink refusal, cache mode enforcement,
reply-id preservation, concurrent slow/fast requests, and an isolation probe
that now checks read-only `/in`, the 64 MiB shm cap, both rlimits, and a real
network attempt using bash's `/dev/tcp` rather than an optional curl binary.
Two new fuzz targets feed arbitrary bytes to `readPNGMetadata` and `readLine`.

Verification: `go test -count=1 ./...` passes, `go test -race ./...` passes,
and all six fuzzers ran 8 seconds each with no failures.

Later phases added the seccomp allowlist and the orphan teardown test, so
neither is open now. The remaining gaps have their own entries in
`OPEN-BUGS.md` and in the still-open list at the end of this file.

### 2026-11-23, v0.8.0 phase 1: decoder teardown

Added `backend/orphan_test.go`. It checks two things:

- `TestOrphanDetectorWorks` deliberately creates an orphan outside the
  sandbox and proves that the process detector can see it. Without this
  control, the sandbox test could pass simply because the detector was
  broken. The first version of the probe used `sleep 20 <marker>`, which is
  invalid and created no child; the control test caught that mistake.
- `TestSandboxTeardownKillsDescendants` runs a forking bash process through
  the exact sandbox a decoder uses, cancels the context and checks that no
  child survives. This is the behaviour `--die-with-parent` and the PID
  namespace are supposed to give us.

Both pass, along with `go test -count=1 ./...` and `go test -race ./...`. No
orphaned probe processes were left behind. No application behaviour changed.

### 2026-11-23, v0.8.0 phase 2: seccomp allowlist

Added `backend/seccomp.go` with architecture files `seccomp_amd64.go`,
`seccomp_arm64.go` and `seccomp_other.go`. The backend now compiles a classic
BPF program in Go and passes it to bwrap with `--add-seccomp-fd 3`. A second
program on fd 4 is ANDed with the first: it allows ordinary ioctl but kills
TIOCSTI (0x5412) and TIOCSCTTY (0x540e), the terminal ioctls behind the GNOME
sandbox escape. A third program on fd 5 pins the ABI. `--seccomp` cannot be
combined with `--add-seccomp-fd`, so all filters use the repeatable option.

The allowlist contains only syscalls the decoders and their utilities need.
Network creation syscalls (socket, connect, bind, sendto, recvfrom and friends)
are not on it. Information calls `getpeername` and `getsockname` were added
after tracing because ffmpeg needs them. Privileged setup syscalls are not on
it either. If there is no syscall table for the architecture, thumbnail
generation fails closed.

How the list was found:
- traced a real video and a real PDF render with `strace -f -c`
- added the observed userspace syscalls, then removed network and setup ones
- ran the renders under the filter and traced the SIGSYS when they failed
- the first missing syscall was `ioctl(TCGETS2)`, which ffmpeg uses to check
  whether stderr is a terminal; that is why ioctl is allowed in one filter
  and restricted in the other
- later misses from the probe shell were `getresuid`, `getpgrp` and
  `getpeername`; all are harmless information calls

Added `backend/seccomp_test.go`. It decodes the compiled filter and runs a
small cBPF evaluator over it, so the test asserts that read and ordinary ioctl
are allowed, that socket, connect, bind, sendto and recvfrom are killed, and
that TIOCSTI and TIOCSCTTY are killed even though other ioctls pass. This is a
machine-checkable policy, not a comment.

The isolation test now treats the network attempt as proof that seccomp is
active: the child exits 159, which is 128 plus SIGSYS. A network namespace
alone would produce exit 1 instead. It also checks the shell probe cannot see
host paths or the environment, and that both rlimits are the expected values.

Runtime check found a QML warning at `FileGridItem.qml` line 31: a destroyed
delegate could still receive a thumbnail callback with a null `modelData`.
Added guards for both the request and the callback. Relaunched with zero
errors and no thumbnail failures.

Verification: `go test -count=1 ./...`, `go test -race ./...`, QML lint and a
clean relaunch. Fuzz tests are unchanged but still pass.

### 2026-11-23, v0.8.0 phase 3: cancellation

Added a `cancel` command to the protocol with a `cancelId` that names the
request to stop. `serve.go` registers a context cancel function for every
active request id and handles `cancel` on the reader goroutine, so a cancel
does not have to wait for a free worker. `HandleContext` passes that context
to `thumbnailForContext`, and the sandbox command derives its timeout from it.
Leaving a folder now kills decoders that are still working on it instead of
letting them finish.

`Backend.cancelThumbnails()` drops pending thumbnail entries and sends a
cancel for each. `MainWindow` calls it when navigating, going back or forward,
and when the window is destroyed. Error replies for requests whose pending
entry was dropped are now ignored instead of raising a notice, so cancellation
is quiet.

Added `TestCancelStopsRunningRequest`, which starts a blocked request, sends a
cancel for its id and checks that both replies arrive promptly, and
`TestCancelledContextStopsRender`, which checks that an already cancelled
context stops a real render. `go test -count=1 ./...` and `go test -race ./...`
pass. A live probe requested a video thumbnail, cancelled it and showed zero
pending requests, an empty notice and zero QML errors. Probe removed.

The user then reported that going back from a large, still loading folder was
still slow. The cause: cancel was registered only when a worker picked up a
request, so the rest of the queue kept rendering after navigation. Cancel is
now registered when the request is queued, and a worker checks the context
before starting work. `TestCancelStopsQueuedRequest` starts 20 blocked
requests, cancels number 20 while it is still queued and asserts it is never
handled. All tests pass and the app relaunched cleanly.

### 2026-11-27, OB-001 thumbnail flight cleanup

A cancelled request could become the single-flight leader, return before the
cleanup code, and leave that cache key wedged forever. Later requests for the
same file waited on a channel that nobody closed.

Cleanup now runs in a defer immediately after the flight is registered, so it
runs on every exit path. The cancellation error is stored on the flight before
returning so any waiter that arrived in that short window receives the same
error instead of an empty result.

`TestCancelledLeaderDoesNotWedgeThumbnailKey` fails before the fix and passes
after it. The audit's own observer test now reports `second call returned
code=Could not read that file` instead of blocking. `go test -count=1 ./...`,
`go vet ./...` and `go test -race -count=1 ./...` pass.

### 2026-12-03, cross-device move and fd-pinned removal

Cut and paste between two filesystems used to fail: a bare `renameat2`
returns EXDEV across devices, and the move reported the generic "Operation
failed". Moves now fall back to copy-then-remove, reusing the guarded copy
walk (`copyPathAt` under the open destination root, with the OB-029
partial-tree cleanup), and the source is deleted by a new `removeTreeAt`
helper that works only through pinned directory descriptors and `unlinkat`.
A symlink inside a moved tree is unlinked as a link, never followed, so the
removal cannot reach a target outside the tree;
`TestMoveAcrossDevicesCopiesThenRemoves` proves the target survives.

Cancellation is honest about the one-way door: a cancel during the copy
phase removes the partial tree and leaves the source intact, but once the
copy has fully landed the removal proceeds even if a cancel arrives at that
instant, because a move abandoned there would silently leave a duplicate.
A removal that fails reports "Copied, but the original could not be
removed" instead of claiming a clean move. `move` joined
`cancelableCommand`, so a cancel now tells the truth about a running move.

Operation errors are mapped by `classifyOpError` to pinned path-free
messages (EACCES/EPERM, ENOSPC/EDQUOT, ENOENT classes) instead of one
generic "Operation failed", which hid write-protected destinations from
users; `TestErrorMessageContract` pins every new string.
`go test -count=1 ./...` and `go test -race -count=1 ./...` pass, and
`TestMoveAcrossRealDevices` covers the true EXDEV path between the temp
filesystem and `/dev/shm` when they differ.

### 2026-12-03, merged Trash view and per-mount trash roots

The Trash view listed only `~/.local/share/Trash/files`, while `gio trash`
follows the freedesktop trash spec and uses a mounted filesystem's top-level
`$mount/.Trash-$uid` directory for items deleted from it. A folder trashed
from a data disk therefore never appeared in any Trash the app showed, even
though it was still on disk.

`backend/trash_roots.go` enumerates the home trash plus per-mount trashes
from `/proc/self/mountinfo` (injectable path for tests, mount points
octal-unescaped). A planted trash directory on any writable mount is why
every mount root passes the spec's safety gates before it is listed or
deleted from: the top directory must be a real directory, not a symlink,
owned by the running uid, mode 0700, with a `files` subdirectory. That
extends the redirected-home-trash-root refusal (8bf56d5) to every root.
`deleteTrashItem` confines each item to the one enumerated root that
contains it, still through `os.Root` and the symlinked-root refusal, and
the merged `listTrash` reply carries real absolute paths, so stat,
thumbnails, open and permanent delete run through the existing path checks
unchanged.

`emptyTrash` remains `gio trash --empty`. Its all-mounts reach is verified
only against gio's own help text, whose `--list` documents one merged trash
with original locations; how GLib treats a planted symlink inside a mount
trash while emptying stays UNVERIFIED (existing residual below). The
shared `$mount/.Trash/$uid` form of the spec is not enumerated (it is since 2026-12-26); PENDING
VERIFICATION that gio, the only writer this app relies on, writes only
`.Trash-$uid`.

### 2026-12-03, start folder command and mtime-bound preview entries

Issue #10 (OB-031) removed the last path where the UI presented invented
rows as real data: a failed directory read no longer renders the static
mockup, and the new `startPath` command picks a start folder that exists.
`startPath` parses `$XDG_CONFIG_HOME/user-dirs.dirs` for the single
`XDG_DOCUMENTS_DIR` key with no shell: quotes are stripped, only the literal
`$HOME` prefix is substituted, NUL is rejected, relative and malformed
values are ignored, and every candidate must stat as a directory before it
is answered. A `startPath` failure falls back silently in QML, so an older
installed binary cannot wedge the window (POLICIES.md P3).

Issue #9 (OB-032) changed the thumbnail cache key: entry names now fold in
the source mtime nanoseconds, so an edited file can never be served under
the entry name its old content wrote, and a frontend that caches images by
URL cannot pin stale pixels. The metadata gates on hits (`Thumb::URI`,
`Thumb::MTime`, `Thumb::Size`, `X-Ryofiles::MTimeNano`) are unchanged and
still run on every hit; entries orphaned by the key change age out under
the existing LRU and byte caps. `TestEditedSourceGetsNewCacheEntry` was
demonstrated red against a key with the mtime neutered before it passed.

### 2026-12-15, session restore reads an untrusted file

The app now writes its open tabs (folders, history, search bar state,
selection, order and active tab) to `~/.config/ryofiles/session.json` and
restores them at launch. That file is user-writable config and therefore
untrusted input. `quickshell/lib/session.js` parses it defensively: a
256 KB size cap, at most 64 tabs and 100 history entries each, only
absolute paths, `~` forms and the `trash:` sentinel, NUL and non-strings
rejected, text fields capped, filter values normalized against a fixed
allowlist, selected paths deduplicated, tab ids reassigned when missing or
duplicated, and any structural failure nulls the whole document so QML
falls back to the home folder. Restored paths are navigation hints only:
every listing and operation goes through the backend's existing path
validation, so a hand-edited session cannot make the app act on anything
the backend would not already allow. Writes are atomic
temp-file-and-rename through Quickshell's FileView. Alongside this, the
`startPath` command stopped parsing `$XDG_CONFIG_HOME/user-dirs.dirs`
entirely — it answers the home directory — removing that parser's attack
surface; the 2026-12-03 entry above stays as the record of what it was.

### 2026-12-04, the auto-update channel

The app now updates itself from its own GitHub origin. This is the first
component that combines network access with code execution, so the trust
model is stated outright: whoever can push to the origin's main branch can
run code as the user on every auto-updating machine. The channel accepts
the same trust a manual `git pull` and rebuild always had, and bounds it.

Hard rule 1 is preserved: the backend gained no network. The updater is
its own module (`updater/`, its own main), started by the frontend as a
separate process, with git and go pinned by absolute path and overridable
at link time like the backend's tools.

An apply is one transaction: https-only remote, clean working tree,
fast-forward-only history, NixOS refused (the flake owns updates there),
one apply at a time behind a lock in the per-user runtime directory. The
fetched commit is built in a scratch `git worktree`, never in the live
checkout, and both binaries are swapped by rename in their own directory
with rollback copies kept until the fast-forward has landed. A failed
build or merge restores the previous binaries and leaves the tree
untouched; unit tests pin both promises and an end-to-end probe against a
local bare origin ran the real path, including a swapped backend
answering a protocol request.

Apply runs detached from the shell, because the fast-forward live-reloads
the QML that started it (documented Quickshell behavior: configs reload on
file changes by default, and a tracked Process child is killed on reload
unless launched with `startDetached`). The detached run reports through a
0600 state file in `$XDG_RUNTIME_DIR`; whichever frontend instance
survives the reload reads it and acknowledges it. The missing-helper case
is a local probe, not documentation: Quickshell 0.3.2 logs a warning and
fires neither `started` nor `exited` for an absent binary, so a watchdog
counts unanswered polls and the frontend disables the channel after
three.

Commit signature verification (`git verify-commit` for every incoming
commit, `RYOFILES_UPDATER_REQUIRE_SIGNATURES=1`) is implemented and ships
off while the project's own commits are unsigned. Residuals: trust in the
origin's TLS and the GitHub account, no reproducible-build or artifact
pinning, and the signature gate has no GPG fixture test.

### 2026-12-13, packaged install and version source

`package.sh` stages a DESTDIR tree with the launcher, the singleton lock
helper, the QML, the built backend, a desktop entry and a hicolor icon, so a
target machine needs no Go or Node. The desktop entry and the terminal
launcher run through the lock helper with a pinned `/usr/bin/qs`, keep the
per-user lock check from OB-014, and set `RYOFILES_AUTOUPDATE=0`: a packaged
install updates through the package manager, so the git-based updater, the
only network component, never runs. The Nix package installs the same icon and takes its
version from the new root `VERSION` file; `quickshell/lib/version.test.mjs`
fails when `Config.qml` reports a different version.

Verified: `./package.sh` staged 0.13.0, and the staged launcher started under
offscreen Qt with a scratch HOME, XDG_CONFIG_HOME, XDG_CACHE_HOME and a 0700
XDG_RUNTIME_DIR. The log showed "Configuration Loaded", the auto-update
opt-out, and the backend process starting from
`share/ryofiles/backend/ryofiles-backend`.

Residuals: the desktop entry pins `/usr/bin/qs` and the lock helper pins
`/usr/bin/flock`; a system that installs Quickshell elsewhere must use the
terminal launcher with `RYOKU_QS` or edit the entry. The lock helper is
resolved on `PATH` from the desktop entry, and the package installs it beside
`qs`. Signed packages and a package-manager update lane remain backlog, so a
packaged build carries no provenance beyond the tree that was staged.

### 2026-12-13, symlink metadata without following

`listDir` reports a symlink as `link` from the directory entry, and `stat`
now uses `Lstat`, so Properties shows the link's own size, mode and owner
instead of the target's. A stat of a link also returns `target` (the stored
target made absolute lexically) and `targetKind` (`dir` or `file`, empty for
a broken link). The listing adds a display-only `linkKind` from one `os.Stat`
per link, so the tile can draw the target's folder or file icon under the
link badge; the row's own kind stays `link`, and the hint never affects an
operation. Opening still goes through `unsafeToOpen`, which resolves the
chain and keeps the desktop-entry, regular-file and content-type guards; QML
never resolves a path itself.

Verified: `go test -count=1 ./...`; a scratch-HOME probe listed a directory
link, a file link and a broken link as `link` with absolute targets, and a
double-click on the directory link navigated into its target's listing. An
offscreen render showed the folder, file and broken links with the badge in
Grid and List, and the plain entries without it.

### 2026-12-13, file drag and drop

Box selection previews the paths under the rectangle and commits only
entries still in the filtered listing on release. A change to the listing
or selection cancels the gesture. The gesture test changes a filter while
the box is active and checks which paths a file action would receive.

Only a live in-window drag can offer Move Here or Link Here. The drop checks
the source object. An explicit menu choice confirms the action and checks the
paths against the current filtered selection. Ctrl at drop requests a copy.
All three use Paste's bounded operation queue. On a partial move, successful
sources leave the clipboard and the directory refresh preserves the error.
A request rejected locally for size releases its operation slot.

Link Here creates a symbolic link to the selected absolute path, which can
point outside the destination. The source must resolve to a file or folder.
The backend validates the name, rejects a folder inside itself and uses
[`os.Root.Symlink`](https://pkg.go.dev/os#Root.Symlink) in the pinned
destination. An existing entry wins even if it appears during creation.
Copy's separate restrictions on links inside source trees still apply.

The drag uses the rendered tile artwork or its existing icon or validated
thumbnail URL. It never asks Qt to decode the original file. The desktop drag
keeps the [grab result](https://doc.qt.io/qt-6/qml-qtquick-itemgrabresult.html)
alive until the drag finishes.

Crossing the window boundary offers the selected file URLs to the desktop as
a copy. A drag returning to Ryofiles can reopen the menu only if the live
source object matches. It uses the selection kept in memory. Incoming drops
from other apps must offer copy and a local file list. The app shows
the sources and destination as plain text before copying. A rejected entry
rejects the whole list. The parser caps input at 1,048,576 code units, 1,024
unique paths and 4,096 code units per path. Qt receives the MIME data before
these limits apply. No external move or removal is requested. Trash is
excluded. See [Qt Drag](https://doc.qt.io/qt-6/qml-qtquick-drag.html),
[Qt DragEvent](https://doc.qt.io/qt-6/qml-qtquick-dragevent.html) and
[the file URI scheme](https://www.rfc-editor.org/rfc/rfc8089).

Checks include `node --test quickshell/lib/*.test.mjs`, `tests/file-gestures.sh`
and `cd backend && go test -count=1 ./...`. Local probes showed the drag icon
over a second Qt app under X11 and nested niri on Wayland. Nested Weston
received the file URLs but did not display the icon. Other desktop apps and
compositors still need hand-testing.

### 2026-12-14, new files and folders

`createFile` and `createFolder` accept an absolute or home-relative parent
and one name. The backend rejects virtual locations and applies the same
name checks as Rename. It opens the parent with
[`openat2` and `RESOLVE_NO_SYMLINKS`](https://man7.org/linux/man-pages/man2/openat2.2.html).
This also rules out a shortcut in an ancestor. The open directory descriptor
anchors [`mkdirat`](https://man7.org/linux/man-pages/man2/mkdir.2.html) or
[`openat`](https://man7.org/linux/man-pages/man2/open.2.html) with
`O_CREAT | O_EXCL | O_NOFOLLOW` for the file. Requested modes are 0700 for
folders and 0600 for empty files. An existing name wins, even a dangling link.

`createDocument` uses the same name and parent checks. It writes only
fixed [Word](https://learn.microsoft.com/en-us/office/open-xml/word/structure-of-a-wordprocessingml-document)
or [Excel](https://learn.microsoft.com/en-us/office/open-xml/spreadsheet/structure-of-a-spreadsheetml-document)
parts, with no user-supplied XML, template paths or external relationships.
The backend creates an unnamed 0600 file in the pinned folder with
[`O_TMPFILE`](https://man7.org/linux/man-pages/man2/open.2.html), finishes
and syncs the ZIP, then uses [`linkat`](https://man7.org/linux/man-pages/man2/link.2.html)
on its own open descriptor through `/proc/self/fd`. A collision or failed
write leaves no partial name. Unsupported filesystems report a failure.
An older backend that rejects this command never receives a fallback
request to create an empty Office file.

`cd backend && go test -count=1 ./...` covers invalid names, concurrent
claims, permission failures, document parts and links. `tests/file-creation.sh`
exercises both menus, scrolling, the shortcut, cancellation and retries in
a disposable home. Local probes opened the blank files with python-docx
and openpyxl. Testing in desktop editors remains pending.
With a backend built from `262b5a2`, a local probe showed the update hint
and navigation still worked after dismissal.

### 2026-12-14, About and local license text

`LicenseView.qml` reads the fixed `../LICENSE` beside the trusted QML
directory using [FileView](https://quickshell.org/docs/v0.2.1/types/Quickshell.Io/FileView/).
Packaged builds provide a relative link to their installed license. The
reader displays plain text and reports an unreadable file locally. It
never uses the selected path, renders markup or fetches a replacement.

Only the Source code button asks the desktop to open the fixed Ryofiles
HTTPS repository via [Qt.openUrlExternally](https://doc.qt.io/qt-6/qml-qtqml-qt.html#openUrlExternally-method).
No filename, search term or clipboard data enters the URL. A rejected
request leaves the address visible. The backend remains offline.

`tests/licensing.sh` compares the packaged notices and checks the link
destination, keyboard navigation, selection and missing-license handling
in a disposable installation without launching a browser.

### 2026-12-15, desktop file clipboard

`backend/clipboard_wayland.go` connects only to the local Wayland display
socket (`AF_UNIX`, verifying `XDG_RUNTIME_DIR` ownership and `S_ISSOCK`, with
zero `net` imports and no external subprocesses) using
[`ext_data_control_v1`](https://wayland.app/protocols/ext-data-control-v1) or
`zwlr_data_control_v1`. Outgoing `setClipboard` validates every path through
`expandTargetPath`, caps lists at 1,024 paths, rejects `trash:`, and offers
`text/uri-list`, `x-special/gnome-copied-files`,
`application/x-kde-cutselection`, and `text/plain`.

Incoming `getClipboard` caps MIME offers (64 types, 256 bytes per name),
receives payloads over an `O_CLOEXEC` pipe with a 1.5 s deadline and 1 MiB cap,
and validates every URI with the same rules as `drop.js` (local `file:` only,
empty or `localhost` host, no query/fragment/NUL/`%2F`/`..`, max 4,096 bytes per
path, max 1,024 unique paths). A single invalid entry rejects the whole offer
with a pinned message in `backend/errors.go`. Plain-text clipboards are never
treated as file transfers. External copy and cut offers require confirmation in
`TransferDialog.qml` with every path sanitized through `Drop.displayPath`, and an
external cut clears the selection after moving.

Verified: `cd backend && go test -count=1 ./...` (including
`TestWaylandClipboardSocketpair` and `TestParseDesktopOfferRejectsHostilePayloads`),
`go test -race -count=1 -run "Test.*Clipboard|TestParseDesktopOffer" ./...`,
`FuzzParseClipboardPayloads` (10 s), `node` protocol tests,
`tests/desktop-clipboard.sh`, and a live `wayland-0` probe against `wl-paste`
and `wl-copy`. Cross-app tests against Dolphin and Nautilus remain pending.

### 2026-12-15, drop menu for other apps and window-level file shortcuts

Incoming desktop drops still accept only `Qt.CopyAction` on the drag protocol,
so another app never receives a move or link acceptance that could remove its
originals. After the drop, `drop.js` still parses and validates the local URI
list with the existing caps and rejects the whole list on any bad entry. The
validated paths now open `FileDropMenu.qml` at the drop point with Copy Here,
Move Here, Link Here and Cancel. Choosing an action opens `TransferDialog.qml`
with origin `drop`, which shows every sanitized source path and the destination
before the backend runs `copy`, `move` or `link`. An external drop move does
not clear the desktop clipboard because it did not come from a clipboard cut.
Outgoing desktop drags remain copy-only. `Ctrl+C`, `Ctrl+X`, `Ctrl+V`, `Ctrl+A`
and `Ctrl+H` moved from the file pane's `Keys.onPressed` handler to guarded
window-level `Shortcut` items so focus loss after a menu or dialog no longer
disables them; text fields, dialogs, menus, drags and selection tracking keep
the shortcuts disabled.

Verified: `tests/desktop-clipboard.sh` covers shortcuts with root and sidebar
focus plus external Copy Here, Move Here and Link Here through the drop menu
and confirmation dialog. `tests/file-gestures.sh`, `cd backend && go test
-count=1 ./...` and the QML tests pass.

### 2026-12-15, device mount and safe eject

`backend/devices.go` lists unmounted filesystems with a non-empty `FSTYPE` on
removable drives and secondary disks, keeps mounted system partitions visible
(such as the Ryoku root partition, which opens at `/`), and reports `mounted`
and `removable` flags. It hides boot mounts and EFI/BIOS boot and swap
partition types (`PARTTYPE` GUIDs and MBR codes), kernel volume filesystems
(`swap`, `crypto_LUKS`, `linux_raid_member`, `LVM2_member`) and unmounted
partitions on the disk that hosts the operating system. `MOUNTPOINTS` is used
when available so a btrfs partition carrying `/` opens at `/` instead of at a
package-cache or log mount. Mount and eject reject nodes that are not in the
listed device set, so hidden boot and system-disk leftover partitions cannot
be acted on through the protocol.
`backend/device_actions.go` adds `mountDevice`, `unmountDevice` and
`ejectDevice`, all over the pinned `/usr/bin/udisksctl` binary (`udisksctlBin`
in `backend/tools.go`, also pinned in `nix/package.nix`). The helper is
invoked with fixed argv arrays and no shell, is checked as a regular
non-group/world writable file, and has a 15 s deadline. Request device paths
must be a direct `/dev/<validDeviceName>` node that appears in the current
`lsblk` tree. Mount refuses non-mountable filesystems. Unmount refuses
unmounted targets, hidden nodes and system partitions (the root, boot, home
and package subvolumes), so the installed system cannot be detached through
this command. Eject refuses non-removable drives (checked against the parent
drive's `RM`/`HOTPLUG`), unmounts every mounted filesystem on the drive
including hidden boot partitions, then powers off the drive node.
`mountDevice`, `unmountDevice` and `ejectDevice` return the refreshed device
list; `Sidebar.qml` keeps the running-system partition first, shows each
device's size, and draws mount, unmount and eject icons with hover tooltips
(`nav/RowTooltip.qml`). The mount icon mounts directly while clicking an
unmounted row opens a confirmation prompt; the device menu offers Mount,
Unmount or Eject based on the `mounted`, `unmountable` and `removable` flags.
Eject asks for confirmation in `MainWindow.qml`, and both Unmount and Eject are
blocked while Ryofiles has running tasks. `protocol.js` keeps P3 fallback for
older backends by inferring
`mounted` from `path` and defaulting `removable` and `unmountable` to false, so
no device actions are offered against an old binary. Device state refreshes on
window focus and every two seconds while active.

Primary documentation checked: udisksctl(1) for udisks 2.12.0 (Debian manpage)
documents `mount --block-device`, `unmount --block-device`,
`power-off --block-device`, `--no-user-interaction`, mount printing the mount
point, and power-off ensuring no process is using the drive; lsblk(8) documents
`MOUNTPOINT`, `FSTYPE`, and JSON `children[]`, and the local `lsblk --list-columns`
and JSON probe confirm `MOUNTPOINTS`, `PARTTYPE`, `RM` and `HOTPLUG`.

Verified: `cd backend && go test -count=1 ./...` (including
`TestDevicesHideBootPartitionsOnRemovableDrives`,
`TestDevicesShowSystemPartitionAndKeepSecondaryStorage`,
`TestMountDeviceSuccess`, `TestMountDeviceRejectsBadTargets`,
`TestMountAndEjectRejectHiddenSystemDevices`,
`TestMountedSystemPartitionOpensAtRoot`,
`TestUnmountDeviceSuccess`, `TestUnmountDeviceRefusesSystemAndHiddenTargets`,
`TestUnmountDeviceRejectsBadTargets`, `TestUnmountDeviceHelperFailure`,
`TestEjectDeviceUnmountsAllThenPowersOffDrive`,
`TestEjectDeviceUnmountsHiddenBootPartitionToo`,
`TestEjectDeviceRefusesNonRemovableDrive` and
`TestEjectDeviceStopsWhenUnmountFails`), `node --test
quickshell/lib/*.test.mjs`, and `tests/device-mount.sh` with fake pinned
`lsblk`/`udisksctl` helpers. The maintainer hand-tested mounting, unmounting
and ejecting a real USB drive on 2026-12-15.

### 2026-12-15, editable basic permissions in Properties

`backend/permissions.go` adds `setPermissionsEntry` for regular files and
folders, accepting only `0..0o777` mode bits without changing ownership or
elevating privileges. It resolves the parent with `EvalSymlinks`, opens the
parent with `openat2(..., RESOLVE_NO_SYMLINKS)` and opens the target with
`openat(..., O_PATH | O_NOFOLLOW | O_CLOEXEC)` so read-protected (`0o000`)
owned items remain editable while symlinks (`S_IFLNK`) and special files
(FIFOs, sockets, devices) are refused via `Fstat` without following links.
`Chmod` runs against `/proc/self/fd/<fd>` while preserving any existing special
mode bits (`0o7000`), then re-stats the pinned descriptor so the reply carries
the real mode from disk. `backend/stat.go` reports numeric `Mode` (`-1` on error
rows), and `quickshell/lib/protocol.js` defaults missing `mode` to `-1` for P3
compatibility with older backends.

`PropertiesDialog.qml` and `quickshell/lib/properties.js` offer Owner, Group
and Others Read/Write/Execute toggles on single regular files, folders and
uniform-mode groups outside Trash, keeping symlinks, Trash items and mixed-mode
groups read-only with an explanatory hint, and naming errors inline from pinned
constants (`msgInvalidPerm`, `msgPermSymlink`, `msgPermUnsupported`,
`msgWriteDenied`, `msgReadOnly`, `msgSourceGone`).

Verified: `cd backend && go test -count=1 ./...` (including
`TestSetPermissionsFileAndZeroRestore`,
`TestSetPermissionsDirectoryPreservesSpecialBits`,
`TestSetPermissionsRejectsSymlinksAndSpecialFiles`,
`TestSetPermissionsRejectsBadInputs` and `TestSetPermissionsHandleLineZeroMode`),
`go test -race -count=1 -run "TestSetPermissions|TestStatPaths" ./...`,
`node` protocol and properties tests, and `tests/permissions-edit.sh`.

### 2026-12-15, Trash restore and Trash undo

`backend/trash_info.go` adds a bounded, symlink-safe reader for freedesktop
`.trashinfo` records. The info directory must be a real directory and is
opened through `openat2(RESOLVE_NO_SYMLINKS)` after `EvalSymlinks`; each record
is opened with `O_NOFOLLOW | O_NONBLOCK`, checked with `Fstat` to be a regular
file, and read with a 64 KiB cap. Parsing requires `[Trash Info]` as the first
line, uses the first `Path=` key, decodes strict percent escapes, rejects NUL,
`..` components, the root directory and invalid relative values, resolves
relative paths from the parent of the Trash directory as the spec defines, and
rejects original paths inside any enumerated Trash directory. `listTrash`
reports `originalPath` only when the record is valid; a symlinked or corrupt
record leaves Restore disabled. `backend/trash_restore.go` adds
`restoreTrashItem`, which validates the requested path is a direct child of a
matched Trash root, pins the info directory, Trash files root and destination
parent as real directories, requires the original folder to exist as a real
directory (not a symlink), refuses an occupied original name with `msgExists`,
and moves the item with `renameat2(RENAME_NOREPLACE)` or the existing bounded
copy-then-remove fallback on `EXDEV`. It never overwrites and removes the
matching `.trashinfo` record through the pinned info descriptor after the move.
`trashEntry` now snapshots Trash entries before calling `gio trash` and returns
the new item path whose record names the original path; `deleteTrashItem`
removes the matching top-level `.trashinfo` record with `unlinkat` on the
pinned info directory. New pinned failures are `errTrashInfo` / `msgTrashInfo`
and `msgRestoreFolder`. `history.js`, `MainWindow.qml`, `FileContextMenu.qml`,
`protocol.js`, `files.js`, `properties.js` and `progress.js` add Restore, the
original-location row, Undo/Redo Trash and Undo/Redo Restore, while permanent
delete and Empty Trash remain not undoable.

Primary documentation checked: the freedesktop Desktop Trash Can
Specification (`https://specifications.freedesktop.org/trash/latest/`)
documents the `[Trash Info]` first line, `Path` as an absolute path or a path
relative to the directory holding the Trash directory without `..`,
URL-style escaping, and first-key-wins parsing. A local `gio trash` probe in a
scratch `HOME` wrote an absolute percent-encoded `Path` and a
`DeletionDate`. The spec says implementations SHOULD support absolute paths
only in the home trash; restore accepts absolute `Path` values on enumerated
mount roots as well, because those roots already pass the owner and mode 0700
gates and the destination still has the real-folder and no-overwrite checks.

Verified: `cd backend && go test -count=1 ./...` (including
`TestParseTrashInfoReadsEscapedPath`,
`TestParseTrashInfoResolvesRelativePath`,
`TestParseTrashInfoRejectsBadRecords`, `TestListTrashReportsOriginalPath`,
`TestListTrashRefusesSymlinkedInfoRecord`,
`TestRestoreTrashItemMovesBackAndRemovesRecord`,
`TestRestoreTrashItemUsesRecordedNameNotTrashName`,
`TestRestoreTrashItemRestoresFolder`,
`TestRestoreTrashItemRefusesExistingDestination`,
`TestRestoreTrashItemRefusesMissingFolder`,
`TestRestoreTrashItemRefusesSymlinkFolder`,
`TestRestoreTrashItemRefusesInvalidOrMissingRecord`,
`TestRestoreTrashItemRefusesSymlinkedRecord`,
`TestRestoreTrashItemRefusesSymlinkedInfoDir`,
`TestRestoreTrashItemRefusesOutsideAndNestedPaths`,
`TestRestoreTrashItemInMountRoot`,
`TestRestoreTrashItemHonoursCancellation`,
`TestRestoreTrashItemFallsBackAcrossDevices`,
`TestTrashEntryReturnsNewTrashPath` and
`TestHandleContextDispatchesRestoreTrashItem`), `go vet ./...`, all
`node quickshell/lib/*.test.mjs` tests, and `tests/undo-redo.sh`. The
maintainer hand-tested Restore, Trash undo/redo and Restore undo/redo on
2026-12-15.

### 2026-12-15, Undo and Redo Phase 2

This change adds no backend commands and no new path or file handling. The
frontend history in `quickshell/lib/history.js` adds create, copy, link and
permissions entries, validated per kind when pushed and when results move
between stacks. Undo of Create New, Copy or Link calls the existing `trash`
command on the created path, so undo moves the item to Trash and never
deletes permanently; redo re-runs the original validated `createFile`,
`createFolder`, `createDocument`, `copy` or `link` command, which still
refuses overwrites and checks its destination. Undo and redo of a permission
edit call the existing `setPermissions` command with the previous or new
`0o777` mode; the backend still validates the range, pins the parent and leaf
without following symlinks, refuses links and special files, preserves
`0o7000` bits and never changes ownership. History stays in memory for the
session and is not written to disk. Clipboard pruning on undo removes only the
trashed created path, so a copy source remains available for paste. Permanent
delete and Empty Trash are not recorded in history and stay not undoable.
Older backends keep their existing `unknown_command` messages for create,
copy, link and permissions.

Verified: all `node quickshell/lib/*.test.mjs` tests (including the new
create, copy, link and permissions cases in `history.test.mjs`),
`tests/undo-redo.sh`, `tests/file-creation.sh`,
`tests/permissions-edit.sh` and `cd backend && go test -count=1 ./...`. The
maintainer hand-tested Undo/Redo Create, Copy, Link and permission edits on
2026-12-15.

### 2026-12-15, Delete key in Trash

The Delete shortcut now follows the Trash context instead of sending a Trash
path back to `trash`. In Trash, Delete with selected items calls the existing
`deleteTrashItem` confirmation and permanently deletes only the visible
selection; Delete with nothing selected opens the existing Empty Trash
confirmation. Outside Trash it still calls the existing confirmed `trash`
action. The shortcut uses `fileShortcutsEnabled` so text fields, menus and
dialogs keep their own Delete handling and cannot trigger Empty Trash or a
permanent delete while focused. No backend command or path handling changed;
both destructive actions still require confirmation and are never recorded in
Undo/Redo history. Verified with `tests/undo-redo.sh`, including selected
permanent delete and Empty Trash from the Delete shortcut. The maintainer
hand-tested the Delete shortcut in Trash on 2026-12-15.

### 2026-12-15, copy and move conflict choices

`Request` adds `conflict` with `skip`, `keep-both` and `replace`; the empty
default keeps the existing no-overwrite refusal. `name` is reused as the
requested keep-both name: it is only accepted with `keep-both` (other choices
return `msgBadConflict`), validated with `validNewName` (no separators, dot
names, NUL or names over `NAME_MAX` bytes), and checked free inside the pinned
`os.Root`; an occupied name is refused with `msgExists` and never auto-renamed
or overwritten. An empty name keeps the automatic numbering. `backend/operations.go`
resolves the occupied name inside the pinned destination `os.Root`, never by a
reopened path string. Skip returns an empty path without touching either side.
Keep Both chooses the first free `name (n).ext` through `root.Lstat`, trims the
base on a UTF-8 boundary to stay within `NAME_MAX`, and still creates through
`O_EXCL` / `Mkdir` / `Symlink` or `renameat2(RENAME_NOREPLACE)`, retrying the
next free name if a racing writer takes an auto-numbered choice (an explicit
name reports `msgExists` instead). Replace is only
reachable with an explicit `replace` value from the conflict dialog: it first
moves the existing destination to Trash through the existing `trashEntry`
(`gio trash` with fixed argv and no shell), verifies the name is gone, then
places the new item with the same no-replace guards. If Trash fails, the
destination and source are untouched. Replacing an item onto itself is refused
before Trash (`msgSameItem`), so a source can never be trashed by its own
copy or move. Link conflicts keep the existing refusal. New pinned messages:
`msgBadConflict`, `msgNoFreeName` and `msgSameItem`. `ConflictDialog.qml`
offers Skip, Keep Both and Replace (danger), shows an editable New name field
for Keep Both prefilled with the free numbered suggestion (or left empty for
automatic naming), and closing it skips. An occupied or invalid name keeps the
same dialog open with the pinned cause. The frontend
queues multiple clashes one at a time, keeps skipped cut items in the
clipboard, and records keep-both and replace outcomes in Undo/Redo; undo of a
replace removes the new item while the replaced original stays recoverable in
Trash.

Verified: `cd backend && go test -count=1 ./...` (including the new
`TestConflictChoiceValidation`, `TestCopyConflictDefaultStillRefuses`,
`TestCopyConflictSkip`, `TestCopyConflictKeepBoth`,
`TestMoveConflictSkipAndKeepBoth`, `TestReplaceTrashesExistingDestination`,
`TestReplaceRefusesSameItem`, `TestReplaceKeepsDestinationWhenTrashFails`,
`TestHandlerConflictSkipResult`, `TestKeepBothCustomNameCopy`,
`TestKeepBothCustomNameFolder`, `TestKeepBothCustomNameMove`,
`TestHandlerConflictChosenName` and `TestKeepBothName`), `go test -race
-count=1 ./...`, `go vet ./...`, all `node quickshell/lib/*.test.mjs` tests,
and `tests/conflict.sh`, `tests/file-gestures.sh`,
`tests/desktop-clipboard.sh`, `tests/undo-redo.sh`, `tests/file-creation.sh`,
`tests/permissions-edit.sh`, `tests/settings-and-menu.sh`,
`tests/device-mount.sh` and `tests/licensing.sh`. The maintainer hand-tested
conflict choices, including chosen and automatic keep-both names, on
2026-12-15.

### 2026-12-15, preview pane and media metadata

`mediaInfo` reads metadata for one path through the existing `expandPath` and
`os.Stat` checks and `openSource` (O_NONBLOCK regular-file check); a missing or
invalid path returns pinned `msgBadSource`, and cancellation returns
`cancelled`. Directories and non-media files succeed with zero fields, and
decoder failures leave unknown fields at zero rather than failing the request,
so the UI never invents metadata. Still image dimensions use the existing
in-process Go decoders (`probeStill`) under the existing caps. JPEG EXIF
extends `backend/exif.go` with bounded IFD reads: offset and count are checked
against the segment, ASCII strings are capped at `exifMaxString = 160` bytes,
offsets must be `>= 8` and fit inside the buffer, NUL terminates the value,
and control and line-separator runes are replaced; Make, Model, DateTime,
DateTimeOriginal and DateTimeDigitized are parsed, with malformed fields
leaving empty values and orientation 1 without failing. Video and audio
duration, and image dimensions Go cannot probe, use `ffprobe` through
`sandboxCommand` in the same bwrap sandbox as other decoders, with fixed argv
(`-v error -print_format json -show_entries ... -o /out/meta.json /in`), no
shell, a 15 s `thumbnailTimeout` context, a sandbox slot, and output read
through `readRendered` under the existing bounds; there is no unsandboxed
fallback. `ffprobeBin` is pinned in `backend/tools.go` and `decoderPath` allows
`ffprobe`; `nix/package.nix` pins it from `ffmpeg-headless` without changing
the sandbox closure. Dimensions and durations are clamped to
`mediaMaxDimension = 1 << 20` and one leap year, and durations are rounded to
milliseconds. The `mediaInfo` request runs in the general worker pool, not the
thumbnail queue, and is listed in `cancelableCommand` so changing selection or
closing the pane cancels it. No new error codes or messages were added.

Verified: `cd backend && go test -count=1 ./...` (including
`TestMediaInfoStillImage`, `TestMediaInfoJPEGExif`,
`TestMediaInfoPlainAndDirectoryAndMissing`,
`TestMediaInfoCorruptMediaHasNoInventedFields`,
`TestMediaInfoProbesVideoAndAudio`, `TestMediaInfoHandler`,
`TestSanitizeDuration`, `TestExifInfoParsesFields`,
`TestExifInfoRefusesBadStringOffsets` and `TestCleanExifText`), `go vet ./...`,
all `node quickshell/lib/*.test.mjs` tests including `preview.test.mjs` and
the `mediaInfo` protocol cases, `tests/preview-pane.sh` (repeated runs),
`tests/settings-and-menu.sh`, `tests/licensing.sh`, `tests/conflict.sh`,
`tests/file-gestures.sh`, `tests/undo-redo.sh`, `tests/file-creation.sh`,
`tests/permissions-edit.sh`, `tests/desktop-clipboard.sh`,
`tests/device-mount.sh`. The View menu now has more rows
than fit in its visible cap and scrolls; `tests/About.qml` scrolls to the
last row before clicking it. The maintainer hand-tested the preview pane on
2026-12-15.

### 2026-12-15, recursive search and live folder refresh

`search` walks the cleaned folder with `filepath.WalkDir`, which does not
follow symlinks; a symlinked root is resolved with `filepath.EvalSymlinks` for
the walk while reported paths keep the caller's root, and a root that is not a
real directory returns the existing `msgCouldNotOpenFolder`. Dot-named entries
and subtrees are skipped unless `showHidden` is set. Filters are validated
before the walk: type must be a known search type, sizes and times must be
non-negative with min <= max and after <= before, and empty criteria return
the new pinned `msgSearchEmpty`; invalid filters return `msgBadSearch`.
Results are capped at 500 with a 200,000 visited-entry cap and a `truncated`
flag so a broad query cannot produce an unbounded reply, and the walk checks
`ctx.Err()` for cancellation (`errCancelled`). Content search reads only
regular files through `os.Root.OpenFile` with `O_NOFOLLOW | O_NONBLOCK |
O_CLOEXEC`, checks `Stat` for a regular file, limits reads to 8 MiB plus one
byte, rejects binary content by probing the first 8192 bytes for NUL, skips
larger files and counts them in `contentSkipped`, and never returns or logs
file contents. `trash:` returns `errBadPath`. `search` is listed in
`cancelableCommand`. When the cleaned search root is `/` (the Everywhere
scope), the walk skips the top-level virtual folders `/proc`, `/sys`, `/dev`
and `/run` so a broad search does not traverse kernel pseudo-files.

`watchDir` and `unwatchDir` use one inotify descriptor per backend with
`IN_NONBLOCK | IN_CLOEXEC` and a single watch on the cleaned folder, replacing
the previous watch and closing the descriptor when stopped or on shutdown.
Events are parsed from the fixed 16-byte headers without unsafe pointers,
touched names are bounded to 128 per event, and unsolicited `dirChanged`
lines carry only the watched path, bounded names and two booleans; they are
written under the existing output mutex so lines cannot interleave with
replies. `watchDir` refuses `trash:`, non-directories and unreadable paths
with the new pinned `errWatch` / `msgWatchFailed`. The frontend ignores watch
failures in the notice, falls back to manual Refresh against an older backend
(`unknown_command`), and forgets only touched thumbnail entries on change
events. No file contents are read or sent by the watcher.

Verified: `cd backend && go test -count=1 ./...` (including
`TestSearchNameRecursive`, `TestSearchTypeFilter`,
`TestSearchSizeAndDateFilters`, `TestSearchContent`,
`TestSearchDoesNotFollowSymlinks`, `TestSearchRootSymlink`,
`TestSearchTruncatedAtLimit`, `TestSearchRejectsBadRequests`,
`TestSearchCancelled`, `TestSearchThroughHandler`,
`TestSearchSkipsVirtualDirsAtRoot` and
`TestDirWatcherReportsChanges`, `TestDirWatcherReplacesWatch`,
`TestDirWatcherUnwatchStops`, `TestDirWatcherRejectsBadPaths` and
`TestServeSendsDirChangedEvents`), `go test -race -count=1 ./...`,
`go vet ./...`, all `node quickshell/lib/*.test.mjs` tests (23 passing),
every `tests/*.sh` script passing, and `tests/tabs.sh`, `tests/search.sh`,
`tests/live-refresh.sh` and `tests/settings-and-menu.sh` passing with
`LITHIC_DESIGN=material`, `adwaita` and `fluent`. Hand-test is pending.

### 2026-12-16, FHS sandbox resolves packaged library alternatives

Ubuntu's FFmpeg and FFprobe depend on `libblas.so.3`, whose system link resolves
through `/etc/alternatives`. The FHS sandbox now bind-mounts that directory
read-only, so trusted system library links resolve while the decoder still
gets no writable host paths. The Nix sandbox continues to expose only its
declared store closure. `TestFHSAlternativesAreReadOnly` guards the mount mode.
Verified with `cd backend && go test -count=1 ./...`,
`go test -race -count=1 ./...`, `go vet ./...` and
`go test -count=1 -run '^TestSandboxIsolation$' -v ./...` on the local system.
The Ubuntu CI run on `7abffbc` confirmed the missing library link; the fix is
now hand-tested through `./run.sh`; the maintainer reports the video check
passed, and the app log showed no media errors. CI on `c473df0` resolves the
library but FFmpeg and FFprobe still exit with `SIGSYS` (159). The allowlist
has not been widened without knowing the exact syscall. The first strace rerun
could only report a kill because the production filter uses `KILL_PROCESS`.
The failure-only rerun sets `RYOFILES_SECCOMP_DIAGNOSTIC=1`, so the test helper
swaps that one filter's default action to `TRAP`. It still blocks the syscall
but exposes `si_syscall` to strace. Ordinary tests and the production filter
remain `KILL_PROCESS`; `TestSeccompDiagnosticFilterTrapsUnlistedCalls` guards
both actions. Verified locally with the full backend suite, race suite,
`go vet` and `TestSandboxIsolation`. CI also reported a surviving child in
`TestSandboxTeardownKillsDescendants`; the focused test passes locally. Both CI
findings need a rerun. The teardown assertion now prints matching process
command lines on failure to show what survived.

### 2026-12-16, refuse the media decoder memory-lock request

The failure-only trace on `a92a600` reports `mlock` for both FFmpeg and
FFprobe. The filter returns `ENOSYS` for `mlock`, as it already does for a
library's NUMA probe. The kernel still does not execute the call. The policy
test checks that `mlock` yields the specified error and that `mlock2` and
`mlockall` still terminate the decoder. Other unlisted calls still use the
default kill action. Local backend and race suites, `go vet`, isolation,
video metadata and thumbnails passed. The maintainer hand-tested the preview
with a fresh screen recording. CI confirmation on the affected runner is
pending.

### 2026-12-16, confirm the sandbox child started before testing teardown

The CI run on `a92a600` also reported surviving Bubblewrap and shell processes.
The startup check could match the launcher itself because it carried the
probe marker in its arguments. Both the real and the control probe now wait
for a file written by the forked child before cancellation. This checks
teardown of an initialized sandbox. Cancellation during Bubblewrap startup
remains open (OB-037). Local backend and race suites and the isolation probe
passed. The teardown and control checks passed 20 consecutive runs.

### 2026-12-16, release tarball install and checksum-verified updates

Release packaging builds `ryofiles-<VERSION>-x86_64.tar.gz` plus a `.sha256`.
`package.sh --tarball` stages the launcher, lock helper, QML, backend, updater,
`VERSION`, licenses and icon under one `ryofiles-<VERSION>/` directory, and
`packaging/install.sh` copies that to `~/.local/share/ryofiles` with two
renames, links `~/.local/bin/ryofiles` and writes the desktop entry. The
launcher exports `RYOFILES_INSTALL_ROOT` and no longer forces
`RYOFILES_AUTOUPDATE=0`. Pull requests run the Go and Node tests with a
read-only token. A push to `main` that changes `VERSION` runs the same tests,
then publishes a draft release only after both assets upload
(`.github/workflows/release.yml`); the release job alone receives write access
and skips when the tag already exists. Every 0.x release is marked as a GitHub
pre-release and titled
`Ryofiles <version> (pre-alpha)`; the intended first one is `v0.36.0`, and
`v1.0.0` would be the first normal release.

The updater was rewritten from git fast-forward to release download. It is
the only network code and stays out of the backend. Gates:

- `https` only, GitHub hosts only (`api.github.com`, `github.com`,
  `objects.githubusercontent.com`, `release-assets.githubusercontent.com`),
  port 443 with every redirect re-checked and at most five hops; API 20 s and
  1 MiB, checksum 8 KiB, archive 256 MiB and 5 min. The JSON answer is read
  with the standard decoder and never executes.
- the tag must be `vMAJOR.MINOR.PATCH`; a draft is refused, while a
  pre-release is accepted because every 0.x release is one. The updater reads
  the release list and picks the highest version, since GitHub's
  `/releases/latest` hides pre-releases. Non-version tags are skipped. The
  asset names must match `ryofiles-<version>-<arch>.tar.gz` and its
  `.sha256`; the checksum must be 64 hex digits, name the archive, and match
  both the downloaded byte count and SHA-256. A mismatch changes nothing.
- extraction accepts only regular files and empty directories: no links,
  devices, absolute names, `..` or NUL, one `ryofiles-<version>/` top
  directory, at most 12,000 entries, 512 MiB of file data and 528 MiB total
  decompressed input including metadata and padding, `O_EXCL` writes and fixed
  0644/0755 modes from the entry kind rather than the header's.
- the staged tree must carry `bin/ryofiles`, `VERSION`,
  `quickshell/shell.qml`, the backend and the updater, executable where
  needed, and its `VERSION` must equal the release. Only then are two renames
  performed; the old tree stays whole until the new one answers and is
  restored on any failure.
- `RYOFILES_INSTALL_ROOT` or the updater's own standard-layout position must
  name a real release tree; a source checkout reports `source_build`. The tree
  must also sit strictly inside the running user's home or data directory and
  be owned by that user, so a distro package's `/usr` reports
  `system_install` instead of being renamed away, even by a root process. NixOS
  (`/etc/NIXOS`) is refused, and a parent directory without write permission
  reports `not_writable` instead of attempting a swap.
- the apply lock and the 0600 state file stay in `$XDG_RUNTIME_DIR`; apply is
  detached and the surviving frontend acknowledges the handshake. The window
  polls every 30 minutes (GitHub's anonymous API allows 60 requests an hour),
  waits for running operations, and calls `Quickshell.reload(true)` after a
  successful swap so the new QML runs.

The old commit-signature gate and `RYOFILES_UPDATER_REQUIRE_SIGNATURES` are
gone with git mode. Trust is now the GitHub release account over TLS; the
checksum covers corruption, not a malicious release.

The archive cap also covers decompressed metadata and trailing data, and a
directory header with a payload is refused before extraction can discard it.
This closes paths around the regular-file byte counter through PAX records,
archive padding or a directory member. `TestDirectoryDataInArchiveIsRefused`
and `TestUnpackBoundsTotalDecompressedArchive` cover the malformed directory
and expanded-size cap.

Verified: `gofmt -w updater/unpack.go updater/updater_test.go`, `cd updater &&
go test -count=1 ./...` (local HTTP release fixture,
checksum mismatch, traversal archive, symlink and data-bearing directory
archives, missing asset, injected swap failure, lock, URL gate, per-user tree
guard, newest pre-release choice, draft skipping and version ordering),
`go vet ./...`, `gofmt`, `node quickshell/lib/update.test.mjs`,
`./package.sh --tarball`, unpacking that real archive with the updater's
extractor and `verifyTree`, and `install.sh` into a scratch `HOME` and
`XDG_DATA_HOME` (tree, launcher symlink and desktop entry). The maintainer
hand-tested the 0.13.0 archive checksum, install, launch and folder browsing,
then hand-tested the 0.36.0 archive checksum, scratch install, launch and
version display. The live release update still needs a published first tag.
The workflow permission change was checked with `git diff --check`; its
pull-request run is pending publication of this branch.

Residuals: the release account can still publish code that runs as the user;
the checksum is hosted beside the archive; the release build is neither
reproducible nor signed; and the download-plus-swap path is not exercised
against a real GitHub release until the first tag is published.

### 2026-12-16, optional desktop icon watch

The default per-user install copies four local SVGs and picks the current
design once. Only `./install.sh --adaptive-icon` enables a
[systemd user path unit](https://www.freedesktop.org/software/systemd/man/latest/systemd.path.html).
It starts a short-lived helper at login and on changes to
`ryoku/shell.json`. The installer checks the user manager's directories
before enabling it. The helper runs as the user with `NoNewPrivileges` and
uses the session's trusted tools. It reads just the design choice through
`jq`. Only four fixed names can reach the icon path and substitution.

The helper skips missing, symlinked or non-owned launchers, custom icons
and missing artwork. It replaces only the known
[`Icon` key](https://specifications.freedesktop.org/desktop-entry/latest/recognized-keys.html)
in the main group of the user's `ryofiles.desktop` by atomic rename.
For direct app ID lookups the helper also creates a relative
`ryofiles.svg` link in the user's icon directory. It only replaces a link
to one of the four known filenames. A regular file or unrelated link at
that location is preserved. No links are added to the release archive.
The [Quickshell AppId](https://quickshell.org/docs/v0.3.0/guide/advanced/#appid)
stays `ryofiles` across style changes. The user's launcher,
icons, helper and units live outside the in-app update tree. The watch does
not write Ryoku settings, start Ryofiles or contact the network.

`tests/app-icon.sh`, `tests/licensing.sh`, `./package.sh --tarball`,
`systemd-analyze --user verify ryofiles-icon.path ryofiles-icon.service`,
`go test -count=1 ./...` in both Go modules and
`node --test quickshell/lib/*.test.mjs` passed. A scratch install with a
missing SVG failed before swapping trees. The complete archive passed
`sha256sum -c` and launched under headless Weston. A local Quickshell
probe saw all four desktop entry changes through a disposable path watch.

### 2026-12-16 Testing releases from unstable

GitHub locks `main` at `bbc710e`. The default branch, `unstable`, requires a
pull request and a passing, up-to-date `test` check. A version change there
can publish a pre-release only after testing. Pull request jobs keep
read-only repository permissions. The publishing job refuses to reuse a tag
or draft for a different commit and keeps new releases in draft until both
assets are attached.

`actionlint .github/workflows/release.yml` and `tests/release.sh` passed.
The latter used a disposable local remote to verify branch selection, version
validation and that the helper never pushed to either protected branch.
The updater still accepts numeric pre-releases. A separate stable update
channel is needed before stable promotion.

### 2026-12-22, data loss in moves, replace, names and eject

A full scan of the backend found four ways to lose data without an attacker:

- a move across filesystems deleted the source tree by path after the copy,
  including files written there meanwhile. It now removes only entries whose
  size and time still match what it copied, after a `syncfs`.
- Replace could trash a folder that contained the source of the same move.
- a name with invalid bytes arrives from JSON as U+FFFD and could match
  another file. Paths holding U+FFFD are refused.
- eject checked the partition, not the drive, so it could power off the drive
  that holds `/`.

The request limit is now 4 MiB and 16384 clipboard paths, still bounded, so a
large selection is not refused. `backend/dataloss_test.go` covers each one and
was seen to fail without its fix. The updater also refuses an install root
whose folder name does not start with `ryofiles`, since the swap replaces the
whole folder.

### 2026-12-22, a folder from the command line

`ryoku-ryofiles-lock` takes one path after `--` and makes it absolute. The
first launch reads it from `RYOFILES_OPEN`, a later one receives it over
Quickshell's per-user socket. The app only accepts an absolute path and only
lists or selects it, through the same backend checks as a typed path. It never
opens a file. `tests/open-folder.sh` covers both ways in.

### 2026-12-23, the text reader and larger previews

`readText` returns the content of a file to QML for the first time, so it is
held to these rules:

- The path goes through the same checks as every command. The file is opened
  without blocking and must be a regular file, so a pipe or a device never
  hangs the backend. At most 1 MiB, 20,000 lines and 2,000 characters a line
  are read, and the request can be cancelled.
- Bytes that are not text are refused. Control and bidirectional marks become
  U+FFFD, so a file cannot reorder what its reader sees.
- Highlighting is a linear lexer in Go with no regular expressions and no
  subprocess. `FuzzHighlightKeepsTheText` proves the pieces always join back
  to the text (983,298 runs), and hostile input stays under the test's limit.
- QML escapes every piece before it becomes rich text (`lib/reader.js`), so a
  file cannot bring markup of its own. Only the palette and the desktop's own
  font reach the markup.
- A link opens only when clicked, and only `http` and `https`. Nothing is
  fetched. A picture in a page is a local file under the same path rules and
  goes through the thumbnail sandbox like any other.
- No content is logged or stored.

Previews may now be up to 1024 pixels (512 before). They come from the same
decoders under the same caps. Verified with `go test ./...`,
`node quickshell/lib/reader.test.mjs` and `tests/preview-pane.sh`.

### 2026-12-23, a look into a folder for its icon

New backend command `peekFolder`: one path in; the number of visible entries
and the paths of the first three pictures out. It reads names only, at most
513 of them, and opens no file in the folder.

- The folder is opened with `O_NOFOLLOW` and refused when it is a link, not a
  folder, or on another file system than its parent, so drawing an icon cannot
  mount an automount point or wake a network share.
- The pictures it names go through the existing thumbnail command and its
  sandbox. The reply is validated in `protocol.js`: absolute paths, three at
  most. A failure draws a plain folder and says nothing.
- Text tiles use the existing `readText`, 24 lines, asked only for tiles near
  the screen.

Verified with `go test -run TestPeekFolder ./...` (links, files, `/proc`, a
missing path, a folder past the limit) and `protocol.test.mjs`.

### 2026-12-23, shapes of pictures and what Home says

Two new backend commands, both read-only.

`shapes`: at most 256 paths in, their width and height out, so rows of pictures
can be laid out before any is decoded.

- Each path goes through the same checks as every command. Files open without
  blocking and must be regular, so a pipe with a picture's name cannot hold
  the reply up.
- Only Go's own header readers see the bytes, behind the signature check and
  `safeDecode`, and at most 1 MiB of a file. No C decoder runs and no pixel is
  decoded. A file nobody can read is 0 by 0 and keeps a plain shape.

`overview`: one folder in; the size and free space of its disk out, with the
count and size of what has not changed there for 30 days.

- It reads names, sizes and dates of at most 4096 entries, opens no file and
  enters no folder. Hidden names are left out. It also names the six entries
  that changed last and the eight largest old files, as path, kind and number.
- Home shows the paths through the existing thumbnail command and its sandbox.
  What fills the disk comes from the existing `folderSize`, one folder at a
  time and at most every ten minutes.
- Home keeps one new setting on this computer, the last folder and file that
  were open (`leftOff` in `view.json`), beside the session that already holds
  them. Nothing is sent anywhere.

What is typed in the find bar is read by plain rules in `lib/ask.js`. It is
never run, and only becomes the fields the search command already checks.

Replies are validated in `protocol.js`. A failure of either command, or of
`peekFolder`, draws something plain and puts nothing in the notice. Verified
with `go test -run 'Shapes|Overview' ./...`, `protocol.test.mjs` and
`tests/home.sh`.

### 2026-12-23, pictures for the whole window, folder cards and the protocol's age

An opened picture was a preview of 1024 pixels at the most. `thumbnail` now
takes sizes up to 4096 for a picture that fills the window. The path of the
bytes has not changed: Go decodes a still that fits its caps, everything else
runs in the bwrap sandbox, and Qt only loads a PNG that Go has checked.

- Nothing is made larger than the source, so a small file cannot ask for a
  large result.
- Results over 1024 pixels lie in a cache area of their own, `view`, private
  like the others, with 64 entries and 256 MiB. One PNG there may be 48 MiB
  (4 MiB for tiles). The sandbox's file limit is twice the cap that applies.
  Memory, time and process limits are as before.
- Clearing the cache and changing a file clear that area too.

`peekFolder` returns up to three entries of any kind, as a path and a kind from
the fixed list, where it returned pictures only. It still reads names alone, at
most 513, behind the same `O_NOFOLLOW` and file system checks. The window reads
the first lines of a text file through `readText`, and only once the pointer is
on its folder. `protocol.js` checks each card. After the first 512 entries it
counts the names of up to 9,488 more, so a card says 900 and not "512+"; those
names are not kept and no file is asked about.

A search that asks only for a date leaves out folders that tools fill: known
names such as `node_modules`, and any that holds a `CACHEDIR.TAG`. The mark is
looked up with `lstat` and never opened.

`ping` answers with the number of the protocol. The window asks it before
anything else, so new window files never talk to a process that is older than
they are: it is started anew once, and if it stays old the window says so.

Verified with `go test -run 'View|Reduced|PeekFolder' ./...`,
`protocol.test.mjs`, `tests/old-backend.sh` and `tests/layout.sh`.

### 2026-12-23, a drag through a change of the list

Any new list of the open folder ended a drag, so a folder that something was
writing to could not be dragged from. A watched change now waits until the drag,
the drop menu or the selection box is done. A list that still arrives ends the
drag only if a dragged path is gone from it. The rest is as it was: the paths
come from this window's own selection, the choice in the drop menu compares them
with the selection once more, moves need Move Here, and drags out offer copies.

Verified with `tests/file-gestures.sh`, which changes the folder in mid-drag.

### 2026-12-23, drops without a question, and covered secrets

A drop inside the window on the same disk now moves at once. The rule that made
it ask was there because a move could lose files; since then a move never
replaces anything without the conflict question, and Undo puts it back. Before
it runs, the backend tells the disk of every dragged path and of the folder
(`stat` replies carry `disk`). Anything else asks as before: another disk, an
error in one of the stats, Alt held, and every drop that comes from another app.

A preview can be seen by whoever looks at the screen, or by a shared one.
`readText` now answers the form `secret`, without a single word of the file, for
key files, `.env` files, VPN profiles, credential stores and settings that hold
a password or a token (`backend/secret.go`). Only a request with the mode
`reveal`, which the button in the large view sends, gets the words. This hides
words from a glance. It is not a protection against a program of the same user.

Verified with `TestSecretsStayCovered`, `lib/drop.test.mjs` and
`tests/file-gestures.sh`.

### 2026-12-23, saving a text

The backend can now write into a file of the reader: `saveText`, sent only by
the save key and button of the drawer. `editText` gives the words together with
a stamp (inode, size, time of the last change). `saveText` writes only
if the file still has that stamp. Otherwise it answers `changed`, and only the
reader's own choice sends the mode `force`.

- Regular files only, opened without following a link swap, at most 480 KiB.
  A text with a NUL byte, broken UTF-8, mixed line ends or a very long line is
  refused, because it would not come back byte for byte.
- The new text goes to a private temporary file beside the old one, is flushed,
  gets the old mode and takes its place by a rename. A file with several names,
  extended attributes or another owner, or in a folder that cannot be written,
  is written in place, since a rename would lose those.
- A covered file (above) needs `reveal` for `editText` as well. `inkText` colours
  the words it is sent and touches no file.
- Nothing of the text goes into a log, a message or the session file.

Verified with `edit_test.go` and `tests/text-editor.sh`, which compares the files
on disk byte for byte.

### 2026-12-23, archives

`listArchive` and `extract` read archives with libarchive's `bsdtar` and `bsdcat`,
C code on hostile bytes, so both run only in the decoder sandbox (hard rules 4
and 5): pinned binaries, no network, a cleared environment and the archive as
the one input. The listing has no place to write at all.

- `extract` can write into one place: a new folder `.ryofiles-<random>`, mode
  0700, beside where the result goes. Only a whole result is renamed out of it,
  without replacing anything, and the folder is removed in every other case.
  Owners, setuid bits, ACLs, extended attributes and file flags of the archive
  are not taken over. Names with `..` and paths through links are refused by
  `bsdtar`, and there is nothing else in the sandbox they could reach.
- The unpacker gets its own limits (`sandboxLimits`) and a few more system calls,
  all of them about names and modes of files (`unpackSyscalls`). The thumbnail
  decoders keep the list they had.
- An archive that unpacks to far more than it is stops before it fills the disk:
  256 MiB, or a fiftieth of a small disk, always stay free.
- A password goes to the tool's standard input, never into an argument, a log, a
  message, the session or the undo history. A redo asks for it again.
- `compress` is Go's own zip and tar on the reader's files. Links stay links, and
  a tar holds no user or group names.

Verified with `archive_test.go` (round trip, `..` and links that lead out,
folders nobody may write in, locked and broken archives, a stop halfway, names
that are taken) and `tests/archive.sh`.

### 2026-12-23, git

A repository can name programs in its own files: hooks, filters, a diff or a
file watcher, a signing tool. Looking into a downloaded folder must start none of
them, and the backend must stay without a network.

- What the window asks by itself (`gitStatus`, `gitDiff`) runs the pinned `git`
  in the sandbox: no network, a cleared environment, the repository and its git
  folder read-only, a limit on time and memory. The settings of the system and
  of the reader are left out, but for the ones about line ends and the list of
  ignored files. If the sandbox is missing there is no git, never one without.
- A repository of another user is not opened, as git itself has it, and neither
  is `/`. Every name from the window must lie inside the repository, and git
  takes it as a name, never as a pattern (`GIT_LITERAL_PATHSPECS`).
- `gitAdd`, `gitDrop`, `gitCommit` and `gitUncommit` write, as the reader, and only
  after a click. Before, the backend looks for all the programs the repository
  would start and answers with their names and nothing done. The window asks, for
  each repository once, and only then sends the mode `trust`. Transport is off
  there too (`GIT_ALLOW_PROTOCOL=none`), and git never asks for a password.
- Names and words go to git's standard input, not into arguments. The words of a
  check that refused are bounded, plain text, and no error message of ours.
- Lines of a difference go through the same cleaning as the text reader, so
  marks that turn the order of the words around are visible signs.
- `gitUncommit` moves only the branch, and only if the named commit is still the
  last one and no remote branch holds it. Files are never touched.
- One more folder is watched: the one git keeps its state in.

Verified with `git_test.go` (`TestGitRunsNothingUnasked` plants a hook, a filter,
a file watcher and a diff tool, and none of them runs; names that lead out;
linked work trees) and `tests/git.sh`.

### 2026-12-23, the shelf

- The shelf is a list of paths in the settings file, at most 500, each checked
  like a pinned place when it is read. It opens and copies nothing by itself.
- A move may now act on files that are not chosen in the open folder: only on
  those that lie on the shelf. A drag of anything else still has to match the
  selection. The backend checks every path again and never overwrites.
- `stat` says of a plain file what the listing would (`type`), by its name alone.

Verified with `shelf.test.mjs` and `tests/shelf.sh`.

### 2026-12-23, a second folder

- `watchBeside` keeps one more inotify watch, with the same checks as
  `watchDir`; an empty path ends it. No other command is new.
- A move may act on what is chosen in the second folder. The dropped paths must
  be exactly that choice, or the one of the open folder.

Verified with `TestServeWatchesTwoFolders` and `tests/beside.sh`.

### 2026-12-23, many new names

- `renameAll` takes up to 16384 paths and as many names. Every name passes the
  check a single rename has, so it cannot lead out of its folder. The folders
  are opened first, without following a link, and each step is a rename on that
  handle that never replaces a file.
- A name one item gives up may go to another. In a ring one item waits under a
  hidden random name. When a step fails the ones before it are undone; if that
  fails too, the message says that the folder has to be looked at.
- The pattern to find is a regular expression of the reader's own, run in the
  window over names only.

Verified with `TestRenameAll`, `TestRenameAllIsAllOrNothing`, `names.test.mjs`
and `tests/names.sh`.

### 2026-12-23, what fills a folder

- `space` and `copies` only read. Both walk down from one folder, follow no link
  and stay off other mounts. `space` asks for sizes and opens no file. `copies`
  opens files of 1 MiB and more that have the same length, without following a
  link, only if they are plain files, and hashes them with SHA-256 in memory. No
  hash is kept or shown.
- Both can be cancelled, and are when the drawer closes. They tell at most 200
  parts, 60 large files and 200 groups of copies.
- Taking a file away from there is the ordinary move to the Trash.

Verified with `TestSpace*`, `TestCopies*`, `protocol.test.mjs` and
`tests/space.sh`.

### 2026-12-23, branches, a file inside an archive, files under another name

- `gitBranches` reads the names of the branches in the sandbox, like `gitStatus`.
- `gitSwitch` and `gitBranch` run `git switch` as the reader, after a click. They
  look for the programs of the repository first, as a commit does; the hook
  `post-checkout` and the `smudge` side of a filter are among them now. A name may
  not begin with `-`, is at most 200 bytes and has to pass `git check-ref-format`.
  Submodules are left alone, no option that throws changes away is ever passed,
  and a branch that is only known from a server is made from what is already
  here: nothing is fetched.
- `lookInto` takes one file out of an archive through the same sandbox and limits
  as `extract`, into `ryofiles/looks/<random>/` in the cache, mode 0700. Only a
  plain file is handed on, never a link, and it gets the mode 0400. The folder is
  locked (`flock`) while its backend runs. It is removed when the window closes,
  and one that a killed window left is removed by the next start.
- A password for that takes the way it has for `extract`.
- `alike` takes the paths of files the window compares and reads only plain files
  of the same length, without following a link. It tells which are the same and
  shows no hash.
- `space` counts a part of the same disk mounted elsewhere (a btrfs home) in, but
  no snapshots and nothing twice. It still stays
  off other disks and off what is no real disk.

Verified with `TestGitBranches`, `TestLookInto`, `TestAlikeAmong`, `TestOtherDisks`,
`tests/git.sh`, `tests/archive.sh` and `tests/beside.sh`.

### 2026-12-24, kept searches and workspaces

- `kept.json` beside the settings holds what the reader keeps under a name: at
  most 1 MiB, at most 60 of a kind. It is read as far as it goes: a broken file,
  a wrong shape or a name that is not text is nothing, never an error and never
  a command. Kept words are shown as text only. A file that says more than was
  understood, damaged or from a newer window, is copied to `kept.json.old` before
  the first change is written over it.
- A kept search is read back through one tolerant function: the line, the names
  and the filters are cut to fixed lengths, a folder has to be an absolute path,
  and a scope that is not known is "here". Its folder is asked with `stat` before
  it is used, and when it is gone the window says so and does nothing else.
- A kept workspace is read back through the same path checks as the session file
  and the shelf (absolute, no NUL, at most 500 paths). Folders that are gone are
  left out and counted, never made, and the open window is not touched when none
  is left. Opening one runs no search and no command; no backend command is new.

Verified with `kept.test.mjs`, `search.test.mjs`, `session.test.mjs` and
`tests/kept.sh`.

### 2026-12-24, pausing running work

- `pause` and `resume` name a running or waiting job by the `cancelId` it was
  sent with, like `cancel`. Only copy, move, extract and compress say yes; any
  other job answers no and is left alone. A paused job gives up its place in the
  long pool and waits for one again when it goes on, so paused work never holds
  up other work.
- Extract runs `bsdtar` in the sandbox. To stop it, SIGSTOP and SIGCONT go to
  the process groups led by descendants of the sandbox launcher we started,
  found by reading `/proc`. The group of the backend itself is never signalled,
  and nothing is signalled once the launcher has been reaped, so a reused pid
  cannot be hit. No command or path is built from a name.
- Stop of a paused job always gets through, ends the stopped tool and removes
  what was half written. A paused move across disks removes nothing at the
  source before every copy is done. When the window is gone (stdin ends), paused
  jobs end as if stopped. A job paused before its first step has not moved the file
  it replaces to the Trash yet. Known limit: a backend that is killed (SIGKILL, power
  cut) while it unpacks leaves its hidden `.ryofiles-*` folder behind. It is not
  swept later, since a name is no proof of whose folder it is.
- A window beside an older backend gets `unknown_command` for its first `pause`
  and hides the button; no error is shown.

Verified with `TestPauseHoldsACopy`, `TestPausedCopyCancelsClean`,
`TestPausedMoveAcrossDrivesKeepsTheOriginal`, `TestPauseFreezesTheSandboxedTool`,
`TestPausedJobEndsWhenTheWindowIsGone`, `protocol.test.mjs`, `tests/pause.sh`
and `tests/old-backend.sh`.

### 2026-12-24, recipes and pictures made smaller

- A recipe is a few steps kept in `kept.json`, a file anybody may write. It is
  read back by `recipe.js`, which drops a step that is not understood, a path
  without a leading `/` or with `..`, a name with a slash or a control sign and
  a number outside its limits. There is no step that runs a program. Every step
  is an operation the window had already: rename, copy, move, compress, extract,
  trash and a new one, `shrink`. A recipe asks for `keep-both` when a name is
  taken, never `replace`, moves only on one disk and ends at the first step that
  fails. What it did is one entry in the history, and one Undo runs it backwards.
- `shrink` (apiVersion 5) takes `path`, `longest` (16 to 8192) and `quality`
  (40 to 95) and makes a smaller copy beside the picture, never over anything. The
  picture is opened without following a link and has to be a plain file of at most
  64 MiB and 64 megapixels, of a type its magic bytes agree with. A still that fits
  the preview caps (2 megapixels, 1 for JPEG) is decoded in process by Go's own
  decoders; any other goes to the same ffmpeg sandbox the previews use, asked for
  the size it is to get and never more than 4096, and what comes back is a PNG that
  Go checks and decodes in full. If the sandbox cannot start the picture is refused,
  never decoded without it. The copy holds only pixels, no EXIF, place or colour
  profile. It is written under a hidden random name in the same folder, synced, and
  put in place with a rename that cannot replace; a stop or a failure removes it.
  It has the access and the date of the first picture, as a copy has. The folder may
  be reached through a link; it is resolved once and then opened without following
  any. A JPEG without its end mark is refused, since the decoder would fill in the
  lost part with grey and call it done.
- `copy` and `move` without a conflict choice take `name` as well, checked like the
  name of a rename: the item lands under it or is refused. Undo uses it to give a
  file the name back that it lost where its own was taken.
- New words on the wire, all fixed: a size or a quality out of range, a picture that
  is too large, and a type that cannot be made smaller.

Verified with `TestShrink*`, `recipe.test.mjs`, `history.test.mjs`,
`protocol.test.mjs` and `tests/recipe.sh`.

### 2026-12-24, after the test users

- The name that `copy` and `move` take for an undo may be one a rename would refuse,
  such as a blank or `a\b.txt`, since the file had it before. It still has to stay in
  the folder: not empty, not `.` or `..`, no slash, no NUL, at most 255 bytes, and only
  where nothing is replaced.
- `no_folder` is a new error code of `listDir` for a folder that does not exist. It says
  nothing that `not found` did not say. The window then lists the nearest folder above.
- The settings of the window moved from `view.ini` to `view.json` in the same folder,
  written whole through a file beside it. The old file is read once and stays.

Verified with `conflict_test.go`, `ob009_test.go`, `tests/live-refresh.sh` and
`tests/disk.sh`.

### 2026-12-25, Office documents in search

- `backend/model.go` maps Office document extensions (`.doc`, `.docx`, `.xls`,
  `.xlsx`, `.ppt`, `.pptx`, `.odt`, `.ods`, `.odp`, `.rtf`) to `KindDocument`
  in `kindByExtension`, so `search` with `filterType: "document"` includes
  created Word and Excel files alongside PDFs. `decoderFor` in
  `backend/thumbnails.go` stays restricted to `.pdf` (`pdftoppm`) and
  media/still extensions, so Office extensions never reach
  `sourceMatchesDecoder` or `pdftoppm` even when carrying PDF magic bytes.
- `Prefetch.eligible(kind, nameOrPath)` in `quickshell/lib/prefetch.js` gates
  document thumbnail requests on `.pdf`, and the fork's thumbnail call sites
  pass each entry's name or path. `iconFor(kind, name)` and
  `glyphFor(kind, name)` in `quickshell/lib/files.js` give Office document,
  spreadsheet and presentation entries distinct icons and glyphs separate from
  `application-pdf`. No new path authority, decoder or network code is added.

Verified with backend tests, race tests, vet, updater tests, all Node tests,
`tests/search.sh` with a pinned fake `pdftoppm` that must never see Office
files, and offscreen plus native private Wayland checks in the fork styles.
### 2026-12-26, file jobs

A model may now ask for changes through `ryofiles --ask mcp`. It gets read-only
tools only: a tool looks or keeps a plan (0600, `$XDG_STATE_HOME/ryofiles/jobs`),
and `ask apply` is run by the person's yes, once, within 15 minutes, after every
file is checked again. Plans stay below the home folder and the person's drives,
out of the Trash and hidden files, never rename, move or trash a standard folder
or a folder that holds a mounted drive, never write over a name and never delete.
The large selection is read only from a file of the person's own below
`$XDG_RUNTIME_DIR/ryofiles/`. File names reach the model as data; a tool never
reads out what a file says. Proof: `go test -count=1 -run 'Job|Rename|Ask' ./...`.
A job is locked while it runs, also by the `gio` it started, so an undo right after a
crash waits for the Trash to settle. Still trusted: any process of the same user can
run `ask apply` itself.

### 2026-12-26, smaller copies

`files_smaller` makes copies small enough to send. The decoders and encoders
are the sandbox's as before: no network, one input file, one folder to write
in, the same seccomp lists. Two limits are longer for this job alone: 4 GiB of
address space, since libx264 does not start in 1 GiB, and 8 hours of CPU,
since a long film takes that. The output file cap is the size asked for plus
1 GiB for the notes of a first pass. A run stops when its job is cancelled.

Ghostscript (`/usr/bin/gs`) is a new pinned tool, used only here, for PDFs.
It reads untrusted files with a large parser that has had escapes before, so
it runs only in that sandbox, with `-dSAFER`. It is not a dependency: without
it, and in the Nix build, PDFs are not made smaller. The FHS sandbox also
binds `/etc/ghostscript` read only.

### 2026-12-26, files_find reads documents

`files_find` (`backend/job_find.go`) looks into documents for words a person
describes. PDFs are parsed by the pinned `pdftotextBin` inside the decoder
sandbox, with no output directory and at most 1 MiB of its output kept. Office
files are read in the backend with Go's `archive/zip` and `encoding/xml`, both
memory safe, with limits on file size, entries, parts and unpacked bytes, so a
zip bomb costs 4 MiB. Files are opened through `os.Root` with `O_NOFOLLOW`,
links are skipped. No answer quotes a file, but it does say which of the words
asked for a document holds, 20 at a time and without a yes from the person. An
independent review showed that this could spell out a text, because the start of a
word counted too. Now only whole words count, and what hangs together with a digit
in it counts only in full (`standsAlone`). Left: whole words can still be guessed,
so a four-digit number takes at most 500 calls.

Files that sound like a secret are never opened (`soundsSecret`: password, PIN, key,
login, wallet and the like, in the name or a folder above, in about 25 languages).
Others are read here and dropped when they show one (`keepsSecret`, `showsSecret`).
This is a net with holes: a password in a text that does not call it one is not
recognised. The window's own cover (`keepsSecret`) is unchanged. Tests:
`job_find_test.go`, `job_private_test.go`.

### 2026-12-26, the Trash of sticks and shared drives

An independent review found that a Trash job on a FAT or exFAT stick could not be
undone. `trashRoots` asked for mode 0700, which such a drive cannot keep, and it did
not look into the shared `$mount/.Trash/$uid` that was pending since 2026-12-03. Now:

- On FAT and exFAT (`statfs`), a `.Trash-$uid` of this user counts when group and
  others may not write. Everywhere else it still has to be 0700.
- `$mount/.Trash/$uid` counts when `.Trash` is a real directory with the sticky bit.
- The Trash view, restore and delete use the same list, so they see these items too.
- `files_trash` is refused, in the plan and again before it is done, where gio would
  use a Trash that is not in that list (`trashInSight`). When gio took a file and it
  is not found afterwards, no undo is offered.
- One Trash reached by two names, through a link at `~/.local/share`, is listed once.
- Undo no longer trusts inode numbers on FAT and exFAT, where they are given anew at
  each mount: name, size and date decide (`isIt`).

Tests: `job_proof_test.go`, and by hand in a virtual machine with real vfat, exFAT and
ext4 drives, unmounted and mounted again between job and undo.

### 2026-12-26, second review of the file jobs

- **A record on a stick could lead home.** Whoever had the stick before can write a
  file `holiday.jpg` into its Trash whose record says it came from
  `~/.config/autostart/evil.desktop`; Restore put it there. A record in the Trash of a
  drive now counts only when it leads back to that drive (`readTrashInfoAt`), for the
  view, Restore, Undo and file jobs alike, on every file system. Restore checks the
  real folder and its device once more, against links on the stick.
- **Names in a ring on FAT and exFAT.** Files with the same size and date that took
  each other's names could not be told apart after a cut, and undo called wrong names
  put back. Such a plan is refused (`swapsAlike`). Files that differ, and rows of
  names, are told apart; every stop of a job and of its undo was tried on both.
- **Documents are opened only after the person's yes** (`job_documents.go`), asked for
  by the backend and not by what a model is told.
- **The account's name left in `structuredContent`.** Every place a tool answers with
  now goes through `placeName`, in one spot for all tools (`runTool`).
- `listTrash` no longer reads the records: 5,000 on a slow stick took 24 seconds.
  `stat` answers `originalPath` for up to 100 paths at a time.
- Known: FAT keeps no owners, so another person's `.Trash-$uid` with the same number
  shows as one's own.

Tests: `job_proof_test.go`, `job_documents_test.go`, `job_private_test.go`,
`tests/slow-trash.sh`.

### 2026-12-25, backend exits and recovery

- `quickshell/Singletons/Backend.qml` keeps the restart count across process
  starts and clears it only after a successful reply from the running backend
  or five seconds of stable running. Automatic restarts back off at 250, 500
  and 1000 ms and stop after three attempts (`restartStopped`,
  `restartExhausted`) with a manual `retryRestart()`.
- Requests that change files (`operation`, mount/unmount/eject, clipboard
  writes, fork git writes and `saveText`) submitted while the backend is not
  running fail immediately with `backend_exit` / "Backend exited" instead of
  sitting in the queue to be replayed after a restart. Read requests may still
  queue. On recovery `recovered()` lets `MainWindow.qml` reissue only the
  current listing or `startPath` read and clear the transient backend notice.
- The fork's Retry controls live on the empty sheet (`Paper.qml`) and in the
  bottom bar (`FindBar.qml`); no new path authority, decoder or network code is
  introduced.

Verified with `tests/backend-exit-recovery.sh` (normal startup, repeated early
exits with backoff and Retry, refused mutation not replayed, and reset after
successful replies) plus `tests/live-refresh.sh` and `tests/old-backend.sh`
offscreen in Lithic dark.

### 2026-12-25, Undo and Redo file identity guard (`7eda6b3`)

- `backend/history.go` verifies `statx` device, inode, file type and birth time
  (`STATX_INO | STATX_TYPE | STATX_BTIME`) across `rename`, `renameAll`,
  `move`, `copy`, `link`, `setPermissions`, `trash`, `restoreTrashItem`,
  `createFile`, `createFolder`, `createDocument`, `extract`, `compress`, and
  `shrink` when `recordHistory` is requested, and verifies the expected identity
  on the guarded `history` wire command before mutating.
- `quickshell/lib/history.js`, `quickshell/Singletons/Backend.qml`,
  `quickshell/MainWindow.qml`, `quickshell/CreateDialog.qml`,
  `quickshell/RecipeRun.qml`, and `quickshell/lib/recipe.js` carry `historyId`,
  `historySourceId`, and `historyIds` from backend replies and retain only
  verified inverse items on the Undo/Redo stacks. Older backends without
  `history` refuse replay with an update notice instead of silently skipping
  the identity check. No new path authority, decoder or network code is added.

Verified with `go test -count=1 ./...`, `go test -count=1 -race ./...`,
`go vet ./...`, all 41 Node tests, offscreen QML tests (`undo-redo.sh`,
`recipe.sh`, `names.sh`, `archive.sh`, `conflict.sh`, `permissions-edit.sh`,
`file-creation.sh`, `old-backend.sh`), and a private headless Weston Wayland
run of `tests/UndoRedo.qml`.

### 2026-12-25, staged transfers and hard link preservation (`584f770`)

- Replaced the un-staged `operations.go` copy/move tree walkers with the staged
  transfer pipeline (`backend/transfer*.go`, `backend/copy_tree.go`,
  `backend/copy_metadata.go`, `backend/move_cleanup.go`,
  `backend/transfer_hardlink.go`) across `copy`, `move`, and cross-device
  `restoreTrashItem`.
- Preserves hard links within a single staged tree via `linkat` from a pinned
  `openat2` descriptor under the private stage and re-verifies exact link-count
  and `ctime` transitions (`afterLinkChange`) on both creation and cleanup.
- Stages replacements before calling `gio trash` and marks publication
  non-cancellable at the `beginPublication` cutoff (`serve.go`), rolling back
  only a Trash item verified against its recorded inode and `.trashinfo`.
- Preserved fork `waitWhilePaused`, `measure`/byte-progress reporting,
  `staysInFolder` undo destination names, and `msgReplaceHoldsSource`.

Verified with `backend` Go tests (`-count=1`, `-count=1 -race`, `go vet`),
`updater` Go tests/vet, `tests/transfer-storage.sh`, all 41 Node tests,
QML transfer/undo tests (`undo-redo.sh`, `conflict.sh`, `pause.sh`,
`file-gestures.sh`, `recipe.sh`), and private headless Weston Wayland testing.

### 2026-12-25, configured home Trash and Empty Trash (`e368b3d`)

- `backend/trash_item.go` resolves the home Trash strictly from an absolute
  `XDG_DATA_HOME` (falling back to `~/.local/share` when missing, empty, or
  relative) and refuses symlinked/non-directory `Trash` or `files` roots.
- `backend/trash.go` passes `XDG_DATA_HOME` explicitly to `gio trash` so GIO
  and the Trash listing agree even with spaces or a custom data directory.
- `backend/trash_empty.go` empties the exact Trash roots listed by
  `trashRootsFor`, verifies no nested mount points beneath each opened
  `os.Root`, snapshots entries and rejects non-UTF-8 names before permanent
  deletion, and re-checks entry identity and root stability during removal.
- `backend/list.go`, `backend/search.go`, `backend/trash_roots.go`,
  `quickshell/lib/protocol.js`, `quickshell/Singletons/Backend.qml`, and
  `quickshell/MainWindow.qml` surface `unsupportedNames`, block Empty Trash
  when unsupported names exist, refuse unmapped Trash paths for Undo/Redo,
  and show affected paths in `OperationDialog.qml` / `ConfirmationPaths.qml`.

Verified with `backend` and `updater` Go tests (`-count=1`, `-race`,
`go vet`), all 41 Node tests, `tests/undo-redo.sh` (with spaces in
`XDG_DATA_HOME`), `tests/keyboard.sh`, `tests/file-gestures.sh`,
`tests/search.sh`, and private headless Weston Wayland testing.

### 2026-12-25, Keep Both names in Undo and Redo (`c6b525d`)

- `quickshell/lib/history.js` now sends `historyCmd` as `copyNamed` or
  `moveNamed` with `historyName` when the source and destination basenames
  differ, keeping older backends from silently ignoring a chosen name, and
  `nextItem` refuses any reply whose result path does not match `step.dest`.
- `backend/history.go` and `backend/protocol.go` validate `HistoryName` on
  `copyNamed` / `moveNamed` (rejecting missing, extra, or invalid names with
  `history_changed`) and set `conflictKeepBoth` + `Name = HistoryName`.
- `backend/transfer_destination.go` applies explicit `chosen` names before the
  initial `stampAt` lookup and rejects an occupied explicit name with `exists`
  instead of auto-numbering, while preserving the fork's `staysInFolder`
  allowance for `conflictRefuse`.

Verified with `backend` and `updater` Go tests (`-count=1`, `-race`, `go vet`),
all 41 Node tests, all 8 style/mode combinations of `tests/conflict.sh`,
`tests/undo-redo.sh`, and private headless Weston Wayland testing.

## 2026-12-22 Clipboard ownership and Trash pruning

[RF-QA-007](BUG_REPORT.md#rf-qa-007) showed that Empty Trash cleared an
unrelated desktop clipboard selection. Empty Trash now returns the Trash
paths it actually removed, and the frontend prunes only those paths from
the app clipboard and undo history. Removed folders also prune copied
descendants, while partial failures keep their surviving paths. The
frontend no longer clears the clipboard when Empty Trash succeeds with no
overlap.

Desktop clipboard set and clear requests now accept an `ifOwned` flag.
The Wayland backend flushes pending events before checking ownership and
refuses to replace or clear another client's selection. If ownership was
lost, the UI refreshes its clipboard state from the current offer. Requests
without the flag keep the previous behavior, so an older frontend remains
compatible. No new network or path authority is introduced.

Tests also cover [RF-QA-008](BUG_REPORT.md#rf-qa-008): Empty Trash
snapshots its supported roots and mounts once, verifies the same roots after
removal, and reports partial results with pinned messages when items remain
or verification fails. Error replies retain that structured result only for
Empty Trash, so clipboard and Undo pruning still follows the paths actually
removed without broadening deletion to new mounts or unsupported roots.

Backend tests cover the real data-control wire format with a second client,
including mixed selections, cancelled ownership and both ifOwned commands.
They also cover remaining items, failed verification scans, a later root
failing after an earlier removal, and metadata cleanup failing after the
item itself was removed. The full ordinary and race backend suites, `go vet`,
all 24 JavaScript tests, the undo/redo UI suite and the desktop clipboard UI
suite in all four designs passed. The maintainer confirmed the fix works in
the installed build. The physical removable-media retest remains pending.

<a id="rf-qa-005-keep-both"></a>
## 2026-12-23 Honor the chosen Keep Both name on the standalone fixes branch

[RF-QA-005](BUG_REPORT.md#rf-qa-005) reported that a custom Keep Both name
was ignored when the original destination disappeared while the conflict
dialog stayed open. `selectDestination` in `backend/transfer_destination.go`
already validates and selects the chosen name before checking the source
basename, and local commit `c6b525d` carried that correction. This pass adds
explicit regressions, a new live hand-test launcher and documentation; no
production source changed.

The chosen destination keeps Ryofiles' existing policy. The backend validates
the name, checks it for occupation before publication, and returns the pinned
`msgExists` error instead of auto-numbering or replacing when it is taken. If
another writer claims the path during publication, the no-overwrite publish
step preserves the other writer's file. This matches the prior research into
[KIO's CopyJob](https://github.com/KDE/kio/blob/master/src/core/copyjob.cpp)
and [GNOME Files conflict handling](https://github.com/GNOME/nautilus/blob/main/src/nautilus-file-conflict-dialog.c),
which honor the user's chosen destination and check occupation before
publishing.

`backend/conflict_test.go` adds `TestKeepBothCustomNameAfterOriginalDisappears`
for copy and move with a free chosen name after the original destination was
renamed away and with an occupied chosen name returning `msgExists`.
`backend/transfer_race_test.go` adds `TestLateChosenNameClaimPreservesOtherWriter`
for a late writer claiming the chosen path during copy and move publication.
`tests/Conflict.qml` adds flows 15 and 16, and `tests/conflict.sh` verifies the
fixtures and bytes, including an occupied chosen name reopening the dialog and
a corrected chosen name completing the move.

On NixOS with the pinned test tools and linker flags, all of these passed:

```sh
go test -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" ./...
go test -race -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" ./...
go vet ./...
node --test quickshell/lib/*.test.mjs
for design in lithic material adwaita fluent; do
  for mode in dark light; do
    LITHIC_DESIGN="$design" LITHIC_MODE="$mode" tests/conflict.sh || exit 1
  done
done
```

The full Backend and race suites passed, `go vet` was clean, all 24
JavaScript tests passed, and all eight conflict UI runs printed
`Conflict passed` with the byte assertions satisfied. The installed checkout
build already contained the behavior from `c6b525d`. The live disposable hand
test at `/home/ryoku/Ryofiles-005.57qBhY69/try-vanished-clash` passed both the
copy and move flows on the installed build, including an occupied chosen name
reopening the dialog without changing `taken.txt`. Its launcher watches the
filesystem transitions while the conflict dialog is open and fails early if
the app uses the source basename or auto-numbers. No personal files or Trash
are used. Regression coverage and documentation are committed locally with
this change; nothing was pushed.

<a id="rf-qa-008-exfat-trash"></a>
## 2026-12-23 Physical RF-QA-008 retest on an exFAT removable volume

The pending physical retest found that the 0700 top-directory gate skipped a
real removable Trash. On the exFAT drive mounted at
`/run/media/ryoku/PASSPORT`, `gio trash` created and used `.Trash-1000` with
mode 0755, and `chmod 700` had no effect because the kernel synthesizes
permissions from the mount's `uid`, `fmask` and `dmask` options. The app
therefore listed only the home Trash and never deleted the drive Trash,
recreating the visibility gap RF-QA-008 fixed for permission-supporting
filesystems.

`mountTrashModeAllowed` keeps the exact 0700 requirement on ordinary
filesystems. On exFAT and FAT (`EXFAT_SUPER_MAGIC` and `MSDOS_SUPER_MAGIC`
from the Linux statfs interface), it also accepts a top directory owned by
the running uid when it is owner-rwx and no group or other user can write it.
The real-directory, non-symlink, owner and `files` subdirectory checks are
unchanged. This avoids trusting an arbitrary loose mode while matching the
only mode GIO can create on those volumes. No network or new path authority
is introduced.

Tests add `TestTrashRootsPermissionSynthesizedMounts` (exFAT and vfat accepted;
group/world-writable, owner-read-only and ext4 0755 rejected) and
`TestEmptyTrashOnPermissionSynthesizedMount`. On NixOS with the pinned test
tools, the full backend and race suites, `go vet` and all 24 JavaScript tests
passed. On the physical drive, a direct backend run with a disposable home
listed both the home and drive entries, Empty Trash returned and removed both
paths and verified no remaining items, and the follow-up listing was empty.
Restore and single permanent deletion also worked on the drive. The exFAT
volume cannot store symlinks, so the shortcut-target case remains covered
only on the private temporary filesystem. The local Nix package was rebuilt
with this change, installed at `.nix-ryofiles`, and its backend passed the
same physical list, Empty Trash and follow-up listing check. Committed
locally; nothing was pushed.

## 2026-12-23 Keep failed recursive statistics explicit (RF-QA-009)

The recursive size reply carries validity with a pinned read-failure cause.
Go keeps the readable part of the walk when a child cannot be read.
Properties, the preview and the selection status report the result without
using the directory's inode size. Empty folders remain exact. Older reply
rows use the existing pinned error to identify a failed walk. The permission
editor refreshes recursive totals when updated access can change readability.

The backend suite and race suite ran with the Nix tool pins and `umask 022`.
`TestSandboxIsolation`, `go vet ./...`, all 24 Node tests and the package
checks passed. See [RF-QA-009](BUG_REPORT.md#rf-qa-009) for the permission
fixtures, reference implementations and UI coverage.

## 2026-12-26 Revalidate device identity and serialize actions (d2036ed)

Mount, unmount, and eject requests now carry an optional `deviceExpected`
identity snapshot (`kind`, `label`, `size`, `model`, `fsType`, `uuid`,
`partUuid`, `serial`, `removable`, and `mounted` for mount/unmount) sourced from
`lsblk` (`backend/devices.go`, `backend/protocol.go`,
`quickshell/lib/devices.js`). In `backend/device_actions.go`, all three actions
acquire `deviceActionMu`, re-read `lsblk`, and verify `deviceExpected` against
the live listed device before invoking the pinned `udisksctl` helper. If the
block node was swapped or changed identity, the backend refuses with pinned
error `device_changed` (`"That device changed before the action could run"`) and
includes the refreshed `devices` list on the error reply so QML clears stale
rows without ever running `udisksctl` against the wrong drive. No new path
authority or network code is introduced.

## 2026-12-26 Hide boot mountpoints while keeping full eject safety checks (b5aef7f)

`backend/devices.go` adds `bootMount(mount)` for `/boot`, `/efi` and their
descendants (reused by `systemMount`), adds GPT XBOOTLDR
(`bc13c2ff-59e6-4262-a352-b275fd6f7172`) and MBR `0xea` to `bootPartition`,
and excludes mounted devices whose preferred mountpoint is a boot mountpoint
from `devicesFromTree` while retaining multi-subvolume root `/` partitions and
user mounts such as `/mnt/boot`. `backend/device_actions.go` checks every
partition on the target removable drive in `ejectDeviceExpected` before running
`udisksctl`, refusing with `device_system_mount` when any partition holds a
system mount such as `/boot` or `/efi`. Hidden boot and system partitions remain
refused for direct mount, unmount and eject with `device_system`. No new path
authority or network code is introduced.

A pre-port probe confirmed the fork did not already cover generic ext4 `/boot`
or `/efi` mounts, XBOOTLDR partitions, or removable drives carrying a hidden
`/boot` partition. Verified with focused and full backend Go tests
(`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS`),
updater Go tests and vet, all 42 Node test files, all eight style/mode
combinations of `tests/device-boot-filter.sh`, `tests/device-polling-overlap.sh`,
`tests/device-mount.sh`, `tests/devices-state.sh`, `tests/device-eject.sh`,
`tests/tabs.sh`, and `tests/navigation.sh`. The local Nix package was rebuilt at
`/nix/store/2g9vqfbz72b6y0a7yr8apj5afr17n5ww-ryofiles-0.36.1` and passed the
real `devices` wire probe, private headless Weston Wayland runs of
`tests/DeviceBootFilter.qml` in `lithic/dark` and `material/dark` for workspace
and installed files, and an installed `.nix-ryofiles/bin/ryofiles` smoke launch.

## 2026-12-26 Verify full source identity for cached previews (a9575fe)

`backend/thumbnails.go` now keys and validates cached PNGs with the full source
stat identity: size, nanosecond modification and change times, device and
inode. A same-size replacement with a preserved nanosecond mtime, whether
rewritten in place or renamed over the path, gets a new cache entry, and
legacy metadata without the full identity is rejected instead of trusted.
`refreshThumbnail` invalidates all cached sizes for the replaced source. In
QML, `quickshell/lib/urls.js` adds `versionedFileUrl`, and
`quickshell/Singletons/Backend.qml` tracks a per-key revision and reset epoch
so regenerated images reload even when the backend cache path stays the same.
`quickshell/PreviewPane.qml` and `quickshell/FilePreview.qml` load the
versioned URLs, and `quickshell/MainWindow.qml` reloads the open preview pane
when Settings refreshes a preview or clears the cache. `Backend.qml` also
emits explicit invalidation and reset signals handled by `FilePreview.qml`, so
listing tiles reload even when live refresh keeps identical row metadata. The
fork's view-size cache entries and fallback paths are preserved. No new path
authority, decoder or network code is introduced.

Verified with focused and full backend Go tests (`-count=1`, `-count=1 -race`,
`go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and
vet, all 42 Node test files, all eight style/mode combinations of
`tests/thumbnail-replacement.sh`, `tests/preview-pane.sh`,
`tests/settings-and-menu.sh`, `tests/live-refresh.sh`, `tests/tabs.sh`,
`tests/navigation.sh`, `tests/session.sh` and `tests/search.sh`. The rebuilt
local Nix package at
`/nix/store/icchvb78wfj9z5ya0pda0jvrnblxprpd-ryofiles-0.36.1` passed private
headless Weston Wayland runs of `tests/ThumbnailReplacement.qml` in
`lithic/dark` and `material/dark` for both workspace and installed files, plus
an installed `.nix-ryofiles/bin/ryofiles` smoke launch. No `BUG_REPORT.md`
changes were added.

## 2026-12-26 Zoom with Ctrl+wheel in long folders (ef3ef32)

`quickshell/DetailsView.qml` now handles Ctrl+wheel directly on its scrolling
`ListView` through a `WheelHandler` that emits `sizeWheel` to
`quickshell/MainWindow.qml`, where it calls the existing
`listingPane.applySizeWheelDelta`. This stops ordinary wheel scrolling from
swallowing the shortcut in overflowing Details lists while preserving ordinary
scrolling, the seven-step size limits and the listing-pane fallback. A pre-port
probe showed the fork's custom `Board` (`Flickable`) already forwards
Ctrl+wheel for List, Grid and Days to the existing listing-pane handler, so
only Details needed the in-view handler. No new path authority, network code,
decoder or file operation is introduced.

Verified with backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 42
Node test files, all eight style/mode combinations of
`tests/ctrl-wheel-zoom.sh` and `tests/scroll.sh`, and default
`tests/preview-pane.sh`, `tests/tabs.sh`, `tests/navigation.sh` and
`tests/settings-and-menu.sh`. The pre-port base failed the Details layout
check while List, Grid and Days passed. The rebuilt local Nix package at
`/nix/store/1nfglgaa4m7sjrzpjxy4jlqjg42xdyy0-ryofiles-0.36.1` passed private
headless Weston Wayland runs of `tests/CtrlWheelZoom.qml` in `lithic/dark` and
`material/dark` for both workspace and installed files, plus an installed
`.nix-ryofiles/bin/ryofiles` smoke launch. No `BUG_REPORT.md` changes were
added.

## 2026-12-26 Keep shortcuts identifiable with missing theme icons (RF-QA-022)

`quickshell/Singletons/Icons.qml` uses `lib/icons.js` for both lookup and
availability checks. A missing theme entry can select only the bundled
`file.svg`, `folder.svg` or `link.svg` from the trusted QML tree. The resolver
accepts explicit paths and file URLs as before. An `image://icon/` value
supplies only an index key. Inherited properties, relative paths and
non-string index values cannot supply an icon. The fork keeps its existing
thumbnail, folder cover and text rendering paths. This adds no decoder or
backend operation.

`quickshell/lib/icons.test.mjs` covers lookup order and malformed entries.
`tests/icon-fallback.sh` exercises shortcuts, a damaged image, drag snapshots
and a valid thumbnail through two theme changes. All eight style and mode
combinations passed offscreen and on private Wayland for the source and
installed package. The full backend suite and `TestSandboxIsolation` passed.

## 2026-12-26 Keep Home folder covers and preview invalidation in sync

The follow-up to `1a23a0f` keeps the stale thumbnail reply guard. When a
visible request takes priority for the same path and size, it also takes
the waiting callbacks. A late reply cannot publish an old image or notify
those callers twice. After deleting cached images, the frontend discards
their paths before requesting new previews. The backend's source identity
checks, decoder isolation and size limits are unchanged.

`tests/thumbnail-replacement.sh` covers completion, cancellation and
discarding deleted image paths. `tests/layout.sh` checks that Home shows
its folder tiles. Both passed on the corrected build.

## 2026-12-26 Distinguish package-managed updates from opt-out (6f5b504)

`updater/info.go` adds a local `info` command that reuses the existing install
gates without network access and classifies the install as a user tree or a
permanent reason code. `Updater.qml` runs `info` before polling, stops update
checks for package-managed copies, NixOS installs and `RYOFILES_AUTOUPDATE=0`,
and falls back to the previous startup behavior for older helpers without
`info`. `SettingsWindow.qml` shows "Package managed" with package-manager
guidance and disables the update controls while a genuine opt-out stays
"Opted out". `quickshell/lib/update.js` validates the local result. This adds
no network code to the backend and no broadened path authority.

Verified with updater Go tests (`-count=1`, `-count=1 -race`), updater `go vet`,
backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), all Node test files, all eight
style/mode combinations of `tests/update-install-type.sh`,
`tests/settings-and-menu.sh` and `tests/session.sh`, and private headless
Weston Wayland checks for the source and installed package. The rebuilt local
Nix package lives at
`/nix/store/zv2bbgzvjvvsa41xph5xrw22vpyi1naq-ryofiles-0.36.1`. Its installed
helper classifies the package tree as `system_install` locally without network
access, and the package passed an installed launcher smoke launch. No
`BUG_REPORT.md` changes were added.

## 2026-12-26 Act on every drag-selected item (e745941)

`SelectionBox.finished(var paths)` delivers a QML `var` list as an array-like
`QVariantList` rather than a JavaScript `Array`. `quickshell/lib/selection.js`
adds `toArray` with bounded index copying and uses it in `toggle`, `range`,
`pick`, `all`, `visibleOnly` and `inBox`. Before this, `visibleOnly` and
adjacent helpers rejected a drag selection, so Delete, Move to Trash and other
actions fell back to one path while appearing to act on the whole dragged
group. `quickshell/MainWindow.qml`, `BesidePane.qml`, `FileDrag.qml`,
`FileDropMenu.qml` and `TransferDialog.qml` normalize path lists at QML
property and signal boundaries, including the fork's shelf, recipe, preview,
rename, permission and side-by-side paths. `quickshell/lib/clipboard.js`,
`drop.js`, `conflict.js` and `operations.js` accept array-like inputs. The
backend remains the sole path validator; no path authority, network code,
decoder or sandbox change is introduced.

Verified with Node assertions in `selection.test.mjs`, `clipboard.test.mjs`,
`drop.test.mjs`, `conflict.test.mjs` and `operations.test.mjs`, all 43 Node
test files, all eight style/mode combinations of
`tests/drag-selection-actions.sh`, offscreen QML tests (`file-gestures`,
`conflict`, `undo-redo`, `desktop-clipboard`, `permissions-edit`, `beside`,
`shelf`, `space`, `recipe`, `preview-pane`, `session`, `tabs`, `navigation`,
`kept`, `names`, `live-refresh`), backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
and updater Go tests and vet. Private headless Weston Wayland runs of
`tests/DragSelectionActions.qml` in `lithic/dark` and `material/dark` passed
for both workspace and installed files, with the four shortcut key presses
replaced by direct action calls because headless Weston does not activate
windows (the offscreen run keeps the shortcut checks), and an installed
launcher smoke launch passed. The rebuilt local Nix package is at
`/nix/store/in1kxck5764avyjzpa7ks96pqxn8bxa1-ryofiles-0.36.1`. No
`BUG_REPORT.md` changes were added.

## 2026-12-26 Open empty files with desktop handlers (9eb8dae)

`backend/operations.go` in the fork now ports upstream `9eb8dae` while
keeping the fork's existing guards. A zero-byte header probe is accepted as a
regular empty file, and the desktop extension, header-marker and GIO
content-type checks still run before anything is opened. When GIO reports
`application/x-zerosize`, `backend/open_app.go` asks pinned `gio mime` for the
desktop's empty-file handler and launches it with fixed argv
`gio launch -- <desktop> <file>`. If no empty-file handler is set,
`backend/mime_glob.go` and `backend/xdg_data.go` resolve the extension through
shared-mime-info `globs2` and `aliases` under the XDG data directories with
bounded reads, then launch that type's default app; extensions mapped to a
desktop type are still refused. Desktop IDs are validated (`.desktop` suffix,
at most 1024 bytes, no separators, controls or NUL), and the matching desktop
file is found with regular-file checks and a bounded XDG directory walk.
`backend/gio_command.go` prepends only the pinned `xdg-terminal-exec`
directory to `PATH` for `gio open` and `gio launch`, so `Terminal=true` apps
open in the desktop terminal without a shell. It captures stderr with a 16 KiB
cap, drains it in the background so a launched child inheriting stderr cannot
block the backend, and waits at most 100 ms for a diagnostic on failure. Open
failures map to the pinned `msgNoDefaultApp`, `msgOpenAppMissing`,
`msgOpenTerminal` and `msgOpenFailed` messages without exposing paths or raw
helper stderr. The Nix package pins `xdg-terminal-exec` at link time. No
network code, new path authority, decoder or sandbox change is introduced.

The fork already opened regular and empty files on double-click through
`MainWindow.activateEntry`, so upstream's `Files.activates(kind)` gate fix from
the RF-QA-028 work was not added. That source work remains preserved as local
commit `d93dd15` on `fix/bug-findings`, with its focused Node test and
`tests/double-click-open.sh` passing on the source worktree; it awaits
maintainer hand testing there. The new `tests/DoubleClickOpen.qml` and
`tests/double-click-open.sh` are adapted to the fork and turn off the fork's
default in-app `Config.openHere` path so they exercise the guarded backend
`stat` and `open` path across List, Grid and Details, modifier double-clicks,
folders, folder links and file links. `tests/keyboard.sh` now writes a
non-empty `notes.txt` because its mock `gio open` expects a plain text file
rather than the new zero-size handler path. `BUG_REPORT.md` stays absent.

Verified with `backend/open_app_test.go`, `backend/mime_glob_test.go`,
`backend/gio_command_test.go` and `backend/xdg_data_test.go`, including real
pinned-GIO tests for default lookup, preferring a configured
`application/x-zerosize` handler over the extension default, extension
fallback and a `Terminal=true` entry through a fake terminal executor. Backend
Go tests (`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS`
and `umask 022`), updater Go tests and vet, and all 43 Node test files passed.
All eight style and mode combinations of `tests/double-click-open.sh` passed
offscreen. The broader offscreen QML batch passed, including `keyboard` after
the fixture change; `archive.sh` could not run because `bsdtar` is not
installed in this environment. Private headless Weston Wayland runs of
`tests/double-click-open.sh` passed in `lithic/dark` and `material/dark` for
both workspace and installed QML
(`/tmp/opencode/wayland-9eb8dae-dco-{ws,inst}-{lithic,material}-dark.log`).
The rebuilt Nix package at
`/nix/store/bbz39hnk25wrm36fpjkxw9q2cjafji8m-ryofiles-0.36.1` passed its
package checks and `diff -rq` matched `quickshell/`. An installed-backend wire
probe opened an empty `.txt` through a configured `application/x-zerosize`
fixture and a non-empty `.txt` through `text/plain`; the empty-file handler
ran and the text handler did not run for the empty file
(`/tmp/opencode/port-9eb8dae-installed-probe.log`). An installed
`.nix-ryofiles/bin/ryofiles` smoke launch passed with `Configuration Loaded`
under private Wayland (`/tmp/opencode/wayland-installed-9eb8dae-smoke.log`).
Approved by the maintainer and committed locally on
`rebase/on-ryoku-dev-unstable-dev`; nothing was pushed.

## 2026-12-26 Reject non-UTF-8 names in backend paths and JSON (88e1adf)

`backend/json_unicode.go` adds `unmarshalIdentityJSON`, which validates raw
UTF-8 and rejects unpaired UTF-16 surrogate escapes after `encoding/json`
parsing, so a malformed request cannot be silently turned into a different
path containing U+FFFD. `parseRequest` and the `lsblk` JSON parsers use it.
`backend/paths.go` rejects invalid UTF-8 before and after path resolution
while keeping the fork's existing U+FFFD refusal; `backend/operations.go`
validates new names and resolved source directories; `backend/stat.go` drops
invalid UTF-8 symlink targets; `backend/thumbnails.go` and
`backend/userdirs.go` reject invalid UTF-8 cache and home paths;
`backend/trash_info.go` refuses invalid UTF-8 Trash original paths;
`backend/watch.go` filters invalid UTF-8 event names; `backend/devices.go`
decodes the first rune when capitalizing mount names. No network code,
decoder, sandbox or path authority change is introduced.

Verified with new `backend/filename_identity_test.go` and
`backend/json_unicode_test.go` (adapted to the fork's `listDir(path, dates)`
signature and its existing U+FFFD path guard), plus backend Go tests
(`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and
`umask 022`), updater Go tests and vet, all 43 Node test files, offscreen QML
tests (`navigation`, `search`, `live-refresh`, `undo-redo`,
`desktop-clipboard`, `names`, `file-creation`, `device-mount`), and private
headless Weston Wayland runs of `tests/live-refresh.sh` in `lithic/dark` and
`material/dark` for workspace and installed QML. The rebuilt Nix package at
`/nix/store/cash5bxr2mhy0npwdffsn5nck49nkp34-ryofiles-0.36.1` passed an
installed-backend wire probe (valid Unicode listing with one skipped invalid
name, raw invalid UTF-8 and unpaired surrogate rejected as `bad_json` with the
request id preserved, valid surrogate pair accepted) and an installed launcher
smoke launch. Committed locally on `rebase/on-ryoku-dev-unstable-dev`; nothing
was pushed.

## 2026-12-26 Rebase the 32 port commits onto fork tip 2efd426

The 32 ported commits were replayed onto `ryoku-dev/unstable-dev` at `2efd426`
on branch `rebase/on-ryoku-dev-unstable-dev`. The backup branch
`backup/rebase-20261226-before-fork-2efd426` was left untouched. Every conflict
was resolved as a union of fork features and ported fixes and recorded in
`/tmp/opencode/rebase-2efd426-conflicts.md`.

Security-relevant resolutions:

- `gio` calls keep the fork's `gioLock` `ExtraFiles` handoff while routing
  through the ported `runGioCommand`; `XDG_DATA_HOME` stays pinned for
  `gio trash`. Both `gsBin` and `terminalExecBin` remain pinned.
- The ported `openTarget` struct was renamed `openTargetInfo` so the fork's
  `openTarget(ctx, path)` job helper stays intact.
- The fork's on-demand Trash identity loading (`OriginalPath` through `stat`
  and `statPaths`) remains in place; ported tests were adapted
  (`backend/trash_data_home_test.go`, `backend/filename_identity_test.go`,
  `tests/DragSelectionActions.qml`) instead of restoring per-entry Trash
  record reads.
- Fork-only file jobs, recipes, shelves, drawer, mount Trash discovery and
  multi-step history operations are preserved, with the ported identity guards
  extended across the fork's extra operations.
- No conflict resolution added network code, a decoder, a sandbox change or
  new path authority.

Verified on the rebased tree: backend Go tests (`-count=1`, `-count=1 -race`,
`go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and
vet, all 44 Node test files, offscreen QML tests including all eight style and
mode combinations for the UI-heavy suites, `tests/release.sh`,
`tests/archive.sh` with pinned `bsdtar`, and `tests/transfer-storage.sh` with
its NixOS branch forced under pinned tools
(`/tmp/opencode/rebase-2efd426-full-go.log`,
`/tmp/opencode/rebase-2efd426-race-vet.log`,
`/tmp/opencode/rebase-2efd426-updater-node.log`). `tests/style-gate.sh` fails
at `lithic dark` identically on untouched `2efd426` because its isolated home
does not seed `langs.json` for the Arabic mirroring fixture; this is a
pre-existing test fixture gap, not a rebase regression. `tests/licensing.sh`
and `tests/open-folder.sh` hit the missing `/usr/bin/flock` on this NixOS host
when their FHS branch runs. The Nix package rebuilt after the rebase is
`/nix/store/azis4yiqnmzxkkwqgmmf5ankih6fdfyc-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. Installed backend probes passed for empty-file opening and
UTF-8 identity, and private headless Weston Wayland runs passed for the
installed launcher smoke launch, `double-click-open` and `live-refresh`
(workspace and installed QML, `lithic/dark` and `material/dark`) and
installed `drag-selection-actions` in both designs with direct action calls
for headless Weston's inactive-window shortcut checks. Nothing was pushed.

## 2026-12-26 Keep ACL-protected items read-only in Properties (ddc3673)

Approved by the maintainer and committed locally on 2026-12-26.
`backend/acl.go` adds `aclState`, which treats missing and unsupported ACL
attributes as absent and anything else as unknown. `backend/stat.go` reports
`hasACL` and `aclUnknown` for regular files and directories through
`Lgetxattr`, and `backend/model.go` carries the fields. `backend/permissions.go`
checks the pinned proc fd before chmod and refuses ACL-protected items with
`errUnsupported` and `msgACLProtected`, or unknown ACL status with
`errOperation` and `msgACLUnknown`. Those two pinned messages are restored in
`backend/errors.go` and `backend/errors_test.go` because the earlier `e368b3d`
fork port had dropped them. `quickshell/lib/protocol.js` forwards the two
fields, `quickshell/lib/properties.js` makes the basic permission editor
read-only for ACL and unknown-ACL items, and `quickshell/PropertiesDialog.qml`
names the reason.

`backend/copy_metadata_test.go` covers copying ACLs, default ACLs, user
attributes and mtimes, blocking chmod on access and default ACLs, telling
unknown apart from absent ACL status, refusing replacement under an
incompatible inherited ACL before touching the destination, and copying a
read-only file with attributes. No network code, decoder, sandbox or path
authority change is introduced.

Verified with backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 44
Node test files, and all eight style and mode combinations of
`tests/permissions-edit.sh`. Private headless Weston Wayland runs passed in
`lithic/dark` and `material/dark` for workspace and installed QML
(`/tmp/opencode/wayland-ddc3673-perm-{ws,inst}-{lithic,material}-dark.log`),
including the ACL read-only hint with a real filesystem ACL. The rebuilt Nix
package `/nix/store/8wvzz91c8qy742jyvl1y8nxp312ijhs9-ryofiles-0.36.1`
matches `quickshell/`, passed the installed backend ACL probe
(`/tmp/opencode/port-ddc3673-installed-probe.log`: `hasACL` set, ACL edits
refused, plain edits allowed), and passed the installed launcher smoke launch
under private Wayland. The desktop entry and `~/.local/bin/ryofiles` target
that package. Committed locally on `rebase/on-ryoku-dev-unstable-dev`; nothing was pushed.

## 2026-12-26 Keep literal escape text distinct in confirmation paths (1cf7937)

The upstream `1cf7937` port is committed locally after maintainer approval.
`quickshell/lib/drop.js` now escapes literal backslashes as well as additional
invisible and bidirectional characters in `displayPath`, so escape text cannot
look like the character it represents. `quickshell/ConflictDialog.qml` and
`quickshell/TransferDialog.qml` render source and destination paths through
the shared `ConfirmationPaths` list with plain text formatting, while the
fork's side-by-side conflict comparison, for-all handling and undo stay in
place. `ConflictDialog.qml` no longer trims a chosen Keep Both name, so
leading and trailing spaces survive.

`quickshell/lib/drop.test.mjs` adds assertions for literal escape text,
bidirectional and invisible characters. `tests/Conflict.qml` and
`tests/conflict.sh` add a regression that a chosen name with leading and
trailing spaces is kept. No backend, network, decoder, sandbox or path
authority change is introduced.

Verified with all 44 Node test files, backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
updater Go tests and vet, and all eight style and mode combinations of
`tests/conflict.sh` and `tests/desktop-clipboard.sh`. Private headless Weston
Wayland runs passed in `lithic/dark` and `material/dark` for workspace and
installed QML on the conflict flow and a transfer-dialog path check covering
literal backslash versus bidirectional filenames, copy, move and link
(`/tmp/opencode/wayland-1cf7937-{conflict,transfer}-{ws,inst}-{lithic,material}-dark.log`).
The rebuilt Nix package
`/nix/store/s3b0ps9razi0lrpmsfb5pg7k4660a3hf-ryofiles-0.36.1` matches
`quickshell/`, passed the installed launcher smoke launch under private
Wayland (`/tmp/opencode/wayland-installed-1cf7937-smoke.log`), and is linked
from `.nix-ryofiles` and `~/.local/bin/ryofiles`. Live hand testing of the
installed package on the Ryoku desktop with isolated temporary config and cache
verified the conflict dialog's whitespace-preserving Keep Both name and
distinct literal-backslash and bidirectional transfer paths while copying both
files with exact names. The test app closed cleanly, the disposable fixture
was removed and the previous desktop clipboard was restored. Committed
locally; nothing was pushed.

## 2026-12-26 Update Go toolchain and module dependencies (39d54b1)

The upstream `39d54b1` port updates the backend Go directive to 1.26.0 and
upgrades `golang.org/x/sys` from v0.27.0 to v0.51.0 and
`golang.org/x/image` from v0.30.0 to v0.49.0, with matching `go.sum`
checksums. The fork's pinned Nix package updates its `vendorHash` to
`sha256-MEUaQvpi1fapdqp7DH+VQEm5+dgGyi1aJmx07A4cnPI=` so the package builds
with the new module graph. `updater/go.mod` remains at Go 1.25 as upstream
left it. No network, decoder sandbox, path authority or protocol change is
introduced; in-process still decoding stays under the existing fixed caps and
x/sys is still used for the same unix syscalls.

Verified with `go mod verify`, all 44 Node test files, backend Go tests
(`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and
`umask 022`) on Go 1.27.3 and Go 1.26.10, updater Go tests and vet, and
offscreen `tests/thumbnail-replacement.sh` and `tests/preview-pane.sh`. The
Nix package built with Go 1.26.10 and passed its backend Go and Node checks at
`/nix/store/3x6qid991xcd4rhaa1n5hj082mm59f98-ryofiles-0.36.1`, matching
`quickshell/` and linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`.
Private headless Weston Wayland runs of `Search` passed in `lithic/dark` and
`material/dark` for workspace and installed QML
(`/tmp/opencode/port-39d54b1-wayland-search-{ws,inst}-{lithic,material}-dark.log`),
and an installed launcher smoke launch passed
(`/tmp/opencode/port-39d54b1-wayland-installed-smoke.log`). Live hand testing
of the installed package on the Ryoku desktop with isolated temporary config
and cache confirmed the `sample.png` orange/blue thumbnail and its 256x192
cached PNG with expected pixel colours, plus recursive search finding the
nested file, with no QML errors. Screenshots and log:
`/tmp/opencode/port-39d54b1-live-{listing,thumbnail,search}.png` and
`/tmp/opencode/port-39d54b1-live.log`. The test app closed cleanly, the
disposable fixture was removed and the real session stayed untouched. A
targeted live hand test on 2026-12-26
(`/tmp/opencode/port-39d54b1-targeted-live.sh`) confirmed the packaged backend
reports `go1.26.10`, `golang.org/x/image v0.49.0` and
`golang.org/x/sys v0.51.0`; the lossless WebP fixture decoded to a 256x256
cached PNG with expected orange top and blue bottom pixels visible on the
desktop, and an externally created `zebra-refresh.txt` appeared via inotify
live refresh. The app closed cleanly with a clean log; evidence is
`/tmp/opencode/port-39d54b1-targeted-*`. Committed locally on 2026-12-26 after
maintainer approval; nothing was pushed.

## 2026-12-26 Build local binaries as PIE with trimpath (1b06e83)

The upstream `1b06e83` port builds both local binaries from `run.sh` with
`-buildmode=pie -trimpath`, and `backend/ob016_test.go` asserts those exact
arguments for `ryofiles-backend` and `ryofiles-updater`. Position-independent
executables harden the local backend and updater against memory-corruption
exploits, and `-trimpath` removes absolute source paths from the binaries.
The fork's `install.sh` FHS branch and pinned Nix build flags were left
unchanged. No network, decoder sandbox, path authority or protocol change is
introduced.

Verified with `go test -count=1`, `go vet`, `go test -count=1 -race` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`, updater Go tests and vet, all 44
Node test files, and all eight style and mode combinations of offscreen
`tests/launch.sh`. A direct build with the same flags produced DYN (PIE)
binaries for both modules with no absolute checkout path. The Nix package
rebuilt at
`/nix/store/7n53gaip7cz2va8r7ydzfq89rkvf13iz-ryofiles-0.36.1`, matching
`quickshell/` and linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`.
Private headless Weston Wayland runs of `Search` passed in `lithic/dark` and
`material/dark` for workspace and installed QML
(`/tmp/opencode/port-1b06e83-wayland-search-{ws,inst}-{lithic,material}-dark.log`),
and an installed launcher smoke launch passed
(`/tmp/opencode/port-1b06e83-wayland-installed-smoke.log`). Live hand testing
of the installed package on the Ryoku desktop with isolated temporary config
and cache confirmed the fixture listing showed `notes.txt`, the orange/blue
`sample.png` thumbnail and `sub`, wrote a 128x96 cached PNG with expected
pixel colours, and search for `deep` found `deep.txt`, with no QML errors.
Screenshots and log: `/tmp/opencode/port-1b06e83-live-{listing,search}.png`
and `/tmp/opencode/port-1b06e83-live.log`. The test app closed cleanly, the
disposable fixture was removed and the real session stayed untouched. A
targeted live hand test on 2026-12-26
(`/tmp/opencode/port-1b06e83-targeted-live.sh`) launched the checkout through
`run.sh` and confirmed both rebuilt local binaries are DYN PIE with
`build -buildmode=pie` and `build -trimpath=true`, with no checkout or
`/home/ryoku` path in `strings`. The running window's backend executable was
the checkout's `backend/ryofiles-backend`; the UI listed the fixture, found
`deep-local` by search, and closed cleanly with a clean log. Evidence is
`/tmp/opencode/port-1b06e83-targeted-*`. Committed locally on 2026-12-26 after
maintainer approval; nothing was pushed.

## 2026-12-26 Split packaging and add the NixOS desktop build (3c974bb)

The upstream `3c974bb` port splits release packaging into
`packaging/staging.sh` (symlink, alias and occupied-prefix checks),
`packaging/make-source.sh` (committed-tree source archive with vendored Go
modules and a verified `REVISION`, refusing module-file changes), and
`packaging/build-release.sh` (offline extraction and deterministic PIE binary
builds with checksum checks). `package.sh` uses those helpers and keeps the
fork's `--ask` fast path and `--` launcher arguments. `nix/build-desktop.sh`
and `nix/desktop.nix` add the guarded NixOS desktop build against the running
generation's Ryoku QML modules, and `install.sh` uses it on NixOS. The fork's
pinned tools, `nix/package.nix` launcher behavior and decoder isolation are
unchanged; the package gains PIE builds and the `qsBin` override. The
workflow publishes both binary and source tarballs. No backend network code,
path authority or decoder sandbox rule changes.

One adaptation was required after the installed launcher smoke test exposed a
real compatibility regression: the running generation's Quickshell 0.3.0
(Qt 6.11) lacks `Accessible.expanded`, which the fork's `RecipeStep.qml` uses,
so the installed app logged QML errors. The NixOS desktop build therefore
keeps the checkout's locked Quickshell 0.3.2 (Qt 6.12) while still pinning the
running generation's Ryoku QML runtime; the installed launcher then loaded
cleanly. README.md states this behavior.

Verified with `tests/nix-desktop.sh`, `tests/release.sh`, `tests/app-icon.sh`,
`tests/package-release.sh`, `tests/licensing.sh` with
`RYOKU_FLOCK=$(command -v flock)`, `./nix/build-desktop.sh --dry-run` (only
the launcher and Ryofiles derivations), and `./nix/build-desktop.sh`. The
rebuilt package
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` matches
`quickshell/`, has DYN PIE backend and updater binaries, is linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, and passed the installed launcher
smoke test under private headless Weston
(`/tmp/opencode/port-3c974bb-wayland-installed-smoke.log`). Private Wayland
`tests/Search.qml` runs passed in `lithic/dark` and `material/dark` for
workspace and installed QML. `./install.sh` completed the FHS build and wrote
the desktop entry. Live hand testing of the installed package on the Ryoku
desktop with isolated temporary config and cache confirmed the fixture listing
showed `notes.txt`, the orange/blue `sample.png` thumbnail and `sub`, wrote a
128x96 cached PNG with expected pixel colours, and search for `deep` found
`deep.txt` with no QML errors. Screenshots and log:
`/tmp/opencode/port-3c974bb-live-{listing,search}.png` and
`/tmp/opencode/port-3c974bb-live.log`. The test app closed cleanly, the
disposable fixture was removed and the real session stayed untouched. A
targeted live hand test on 2026-12-26
(`/tmp/opencode/port-3c974bb-targeted-live.sh`) passed the
`./nix/build-desktop.sh --dry-run` guard, confirmed packaged QML matches
`quickshell/` and packaged binaries are DYN PIE, staged the split package with
`./package.sh --destdir ... --prefix /opt/ryofiles`, and verified
`./install.sh` wrote only scratch-home FHS artifacts while the real launcher
and desktop entry stayed unchanged. The staged package launcher ran on the
desktop with isolated config and cache, loaded its packaged QML, listed the
fixture with a 256x256 thumbnail, found `deep-file` by search, and closed
cleanly with a clean log. Evidence is
`/tmp/opencode/port-3c974bb-targeted-*`.

## 2026-12-26 Enumerate and mount GVfs phone storage as read-only devices (RF-QA-025)

`backend/gvfs_devices.go` adds local MTP, PTP/gphoto2 and AFC storage
discovery below `$XDG_RUNTIME_DIR/gvfs` (or `/run/user/<uid>/gvfs`). It
accepts only the current user's owner-only directory or FUSE mount point as
the root and reads only validated, non-hidden real storage directories below
`mtp:`, `gphoto2:` and `afc:` mount entries. Symlinks, control characters,
path traversal and other GVfs schemes such as network shares and Trash are
ignored. Each storage unit becomes a mounted `kind: "phone"` row with a
`gvfs:` identifier and statfs size; a scan that times out, finds an unsafe
root, cannot read a phone mount or is still waiting for an auto-mount reports
`phoneScanComplete: false`, so the UI never mistakes an incomplete scan for a
disconnect. `backend/gvfs_volumes.go` asks the pinned `gio mount -li` helper
for local phone and camera activation roots, keeps the session environment
and supplies the trusted NixOS `GIO_EXTRA_MODULES` directory only when the
variable is missing or empty, accepts only validated local `mtp`, `gphoto2`
and `afc` roots with printable ASCII, bounds output at 256 KiB and parses
only structured `Volume` blocks. Connected but unmounted phone volumes are
mounted in the background through fixed-argv `gio mount -- <uri>` with
single-flight per URI, bounded concurrency, a retry delay and pruning when
the volume disappears. The cached volume snapshot keeps `phoneScanComplete`
false until discovery and mounts settle. `backend/gvfs_monitor.go` keeps one
pinned fixed-argv `gio mount -o -i` monitor child with a bounded 4 KiB line
scanner, `Pdeathsig` SIGKILL and idempotent stop. It validates
`activation_root` before starting a mount, bypasses the retry window for a
fresh added Volume, triggers discovery on volume, drive or mount events, and
pushes only the exact fixed id-0 `devicesChanged` event to the UI. Raw
helper output never reaches it.

`listDevices` and device action replies merge those rows with the block
inventory. Mount, unmount and eject still accept only `/dev/` kernel names
and reject every `gvfs:` identifier as `bad_path` before any helper runs;
phone rows are read-only in the sidebar and offer only Open in New Tab.
`quickshell/lib/protocol.js` validates the phone kind, GVfs identifiers,
completeness flag and exact `devicesChanged` event envelope.
`quickshell/Singletons/Backend.qml` forwards that event,
`quickshell/MainWindow.qml` coalesces it into an 80 ms refresh while keeping
the two-second poll fallback and uses two complete scans before returning or
marking affected tabs on a disconnect, and `quickshell/Sidebar.qml` shows a
smartphone glyph with no block actions. No new path authority, network code,
decoder or sandbox change is introduced.

Verified on 2026-12-26 with full backend Go tests (`-count=1`, `-count=1
-race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go
tests and vet, all 44 Node tests, all eight style/mode combinations of
`tests/device-gvfs.sh` offscreen (including fixture auto-mount and reconnect
through monitor events without a manual refresh), and the related
`devices-state`, `device-mount`, `device-eject`, `device-boot-filter` and
`device-polling-overlap` suites across all 48 style/mode runs with zero
failures. `tests/DevicePollingOverlap.qml` now writes its fixture state
synchronously through a `Process` instead of asynchronous
`FileView.setText()`, and passed 24/24 parallel Fluent dark stress runs.
Private headless
Weston native Wayland runs of `DeviceGvfs.qml` passed in `lithic/dark` and
`material/dark` for workspace and installed QML. After Nix store GC removed
cached dependencies, 17 paths were prefetched from `cache.nixos.org` without
building from source, and `./nix/build-desktop.sh` built only the four
expected Ryofiles derivations. `./install.sh` completed its FHS build and
wrote the desktop entry. The local Nix package at
`/nix/store/sl4vyf3w0wjs402qqz3x17jn22yip8qs-ryofiles-0.36.1` (linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`) has packaged QML matching
`quickshell/` and passed the installed launcher smoke launch. On the live
Ryoku desktop with the connected realme RMX3636 phone (`22d9:2764`), the
installed backend probe auto-mounted
`mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/` within about 1.5 s and returned one
ready row, `Internal shared storage` at `223.9G` with
`phoneScanComplete: true`; the installed app showed the phone row and opened
its storage. The pre-existing
`.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` folder on the phone was left
untouched. Logs and evidence are under `/tmp/opencode/port-88c9db6-*`,
including `port-88c9db6-installed-live-probe.log` and
`port-88c9db6-live-desktop.png`. The port is prepared on
`rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval; nothing
was pushed.

## 2026-12-26 Update docs for unsupported names and ACL rules (2afd863)

The upstream `2afd863` port is documentation only. `POLICIES.md` P2 records
that a byte string that cannot survive JSON is never replaced by another
filename, omitted names are reported and Empty Trash is blocked while such
names remain, and confirmation escapes ambiguous characters while keeping the
original path for the operation. P4 records staged copy/cross-device move with
metadata checks and sync before replacement, a recheck before Trash and safe
rollback, the publication cancellation cutoff, source retirement after syncing
the published entry, recorded-only cleanup on failure, and refusing transfers
or permission edits when required metadata or ACL state cannot be preserved.
The enforcement list was adapted to the fork's existing `transfer*_test.go`,
`copy_metadata_test.go` and `tests/transfer-storage.sh`; it does not name the
not-yet-ported `tests/file-preservation.sh`. `AGENTS.md` records the upstream
RF-QA-005 handoff without restoring `BUG_REPORT.md`. No source, test or
behavior changed.

Verified with backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), focused transfer/ACL/name/Trash
tests, updater Go tests and vet, all 44 Node tests, and offscreen
`tests/names.sh`. `./nix/build-desktop.sh --dry-run` and
`./nix/build-desktop.sh` reported the package already built at
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1`, `./install.sh`
completed its FHS build, packaged QML matched `quickshell/`, and both packaged
binaries remained DYN PIE. Private headless Weston Wayland `tests/Search.qml`
passed in `lithic/dark` and `material/dark` for workspace and installed QML,
and the installed launcher smoke test loaded cleanly. A live desktop check of
the installed build with isolated temporary config and cache showed the
fixture listing and search with no QML errors; screenshots and logs:
`/tmp/opencode/port-2afd863-live-{listing,search}.png` and
`/tmp/opencode/port-2afd863-live.log`. The app closed cleanly, the fixture was
removed and the real session stayed untouched. A targeted live hand test on
2026-12-26 (`/tmp/opencode/port-2afd863-targeted-live.sh`) verified on the
desktop with isolated config and cache that a raw non-UTF-8 filename is
omitted from the listing with the skipped-entry warning, an ACL-protected
file's Properties stays read-only with the ACL cause shown, Rename gives
distinct titles for a literal `L\u200b.txt` and a filename containing a real
U+200B zero-width space and renames each exactly on disk, and Trash with an
unsupported name shows the warning while disabled toolbar and context-menu
Empty Trash clicks change nothing. The app closed cleanly with a clean log;
evidence is `/tmp/opencode/port-2afd863-targeted-*`.

## 2026-12-27 Confirm permanent deletion on phone storage (RF-QA-029)

Phone storage uses a separate `deletePhoneItem` command. The Delete key and
file menu list the selected paths and require explicit confirmation. An
ordinary Trash request refuses with `trash_unsupported`. Pinned GIO runs
Trash in the C locale so its system-internal-mount refusal can map to that
same safe message. Nautilus asks before deleting when GIO cannot trash an
item. Dolphin uses KIO, which forces a separate confirmation when no Trash
is available. Ryofiles uses its existing confirmation dialog for a selection
on a recognized local GVfs phone volume.
[Nautilus](https://raw.githubusercontent.com/GNOME/nautilus/main/src/nautilus-file-operations.c)
[Dolphin](https://github.com/KDE/dolphin/blob/master/src/views/dolphinview.cpp)
[KIO](https://github.com/KDE/kio/blob/master/src/widgets/deleteortrashjob.cpp)
[GIO](https://raw.githubusercontent.com/GNOME/glib/main/gio/glocalfile.c)

The backend identifies local GVfs MTP, gphoto2 and AFC storage, refuses the
mount or storage root itself, verifies the storage directory identity, and
opens the target's parent without following symlinks or crossing a mount.
`os.Root.RemoveAll` then receives a single name under that pinned parent.
The serve loop allows cancel until removal begins. The UI stops submitting
remaining items when requested, refreshes after partial failure, prunes
successfully deleted paths from the clipboard, and records no Undo entry.
Protocol 8 identifies the new command. An older helper continues to browse
and shows an update message if asked to delete a phone item.

`backend/phone_delete_test.go` covers refusal of roots and non-phone paths,
symlinked parents inside and outside storage, missing devices, early and late
cancellation, serial deletion, recursive removal and Trash errors. Run the
Go suites with `go test -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" ./...`
and `-race`, and the device UI test with `bash tests/device-gvfs.sh`.
See [REBASE.md](REBASE.md#featurephone-storage-plan) for the port checks.

## 2026-12-27 Keep experimental snapshots tied to their source

The snapshot helper reads `VERSION` from the archived commit and records
that commit in `REVISION`. The normal and experimental source builders share
the same module verification and refuse changes to committed dependency
inputs. The snapshot uses a private staging directory under the checked
distribution path and atomically creates the archive name, preserving any
existing archive. Explicit publishing uses the selected push remote and
asks GitHub CLI to verify the tag already exists before it creates a release.
[GitHub CLI `release create`](https://cli.github.com/manual/gh_release_create)

`tests/experimental-release.sh` checks version selection, revision numbering,
archive preservation and publishing through a stub. `tests/package-release.sh`
checks the normal source archive and offline build after sharing the vendoring
step. An updater test also checks that an `.rN` release is skipped.

## 2026-12-27 Rebase 54 port commits onto fork tip 76a9e0a

The port branch was replayed onto `ryoku-dev/unstable-dev` at `76a9e0a`
(15 commits after `2efd426`) and committed locally at `98867c6`; nothing
was pushed. The fork update confines every file-job tool path and told name
to one resolved place, takes back every place name told to a model, refuses
ambiguous places and other-account drives, treats only `*` as a wildcard,
and maps `~` in the middle of longer names (such as `Mail/NAME CV.pdf` told
as `Mail/~ CV.pdf`) back to the account name only when one place fits. It
also delivers saved job plans the window has not heard of and keeps a folder
click made during recovery.

The rebase had one textual conflict in
`quickshell/Singletons/Backend.qml` at `4e778af`. The fork's `_jobsHeard`
property and the port's `recovered()` and `restartExhausted()` signals all
remain. The ported phone and camera storage guard in `jobPlaceWhy` remains
beside the fork's path and name resolution. All 54 patch IDs match the
pre-rebase branch; no commit was dropped or changed beyond the conflict
context. The backup branch
`backup/rebase-20261227-before-fork-76a9e0a` stays at `c5f4448`.

Verification used the pinned environment and `umask 022`. Backend Go tests
(`-count=1`, `-count=1 -race`, `go vet`), updater Go tests and vet, and all
44 Node tests passed. The 376-run offscreen QML matrix completed across 47
suites and eight style/mode combinations with 370 passes; the six failures
were pre-existing: the two Adwaita `search` runs also failed on the original
port, and the other four passed on repeat or on baseline builds. Private
headless Weston checks passed for restart, exit recovery and navigation,
and headless Sway focus checks passed on the installed package. Packaging,
release, archive, launcher, low-space and NixOS transfer-storage checks
passed; source-tree and one package `live-refresh` runs had pre-existing
dark-mode timing misses that passed on repeat. The Nix package is
`/nix/store/m2s1g4j400y3wq8zbfb6xw2n7gh38ymz-ryofiles-0.36.1`, packaged QML
matches the worktree, mixed-version checks passed in both directions, and
a visible installed-build live test on native Wayland with an isolated
profile and disposable fixture passed open, preview, rename, recovery, Undo
and second-launch selection without touching real user data or settings.
Pre-existing findings from the probes are recorded as OB-040 through OB-043
in `OPEN-BUGS.md`; they were not fixed in the rebase.

## Still open after the 2026-11-29 pass

- inotify watches only the folder currently open (not Trash or subfolders);
  an edit elsewhere invalidates its thumbnail on the next visit or search
  refresh.
- a persistent sandboxed decoder worker instead of one process per file,
  which would address the speed concern without weakening isolation.
- a real independent security review before the app is proposed upstream. The
  packet in `docs/security-review-v0.15.0.md` lists the scope, commands and
  findings format.
- `ryoku-summon` still resolves through `PATH` in the launcher chain. Its
  install path is not stable enough for a portable desktop file, and its own
  `ryoku` lookup is shared desktop code outside this app (OB-018 residual).
- `QML_XHR_ALLOW_FILE_READ` remains process-wide for Lithic startup and is
  guarded against untrusted QML paths rather than removed (OB-015).
- the icon index runs `ryoku-shell icons` through `PATH` from QML
  (`quickshell/Singletons/Icons.qml`). Like `ryoku-summon`, it is outside the
  threat model because the session is trusted, but it is not pinned.
- `gio trash --empty` was not exercised against a removable volume's
  `.Trash-uid` holding a symlink, the CVE-2026-111802 class, because the test
  would empty the real Trash. How GLib treats such a link is UNVERIFIED.
- the auto-updater trusts the GitHub release account over TLS; the published
  `.sha256` catches corruption or a partial download but not a malicious
  release, and releases are not signed or reproducible.
- the seccomp allowlist does not compile for arm64, because its shared list
  names x86_64-only syscalls. The flake builds only `x86_64-linux` until the
  arch split is fixed.
- in the Nix sandbox pdftoppm has no fontconfig configuration. A store
  `fonts.conf` in the closure would fix non-embedded PDF fonts.

## 2026-12-30 Port 11 wallpaper action and validation

Port 11 adds right-click **Set as Wallpaper** on single pictures via
`ryogami wallpaper import` when `ryogami` is present on `PATH`. Before calling
`ryogami`, `backend/wallpaper.go` opens the target with `openSource` (`O_NONBLOCK`
and regular-file check), inspects header bytes and still-image completeness
(`stillCut`, `jpegWhole`, `stillDecodeConfig`), and verifies rendering through the
sandboxed `thumbnailForContext` path. Oversized non-JPEG stills (> 64 MP) and
complete PNGs whose chunk CRCs all verify above 16 MP or 64 MiB return
`msgWallpaperLarge` (`This picture is too large for a wallpaper`), while damaged
or truncated images return `msgWallpaperBroken` (`This picture is damaged, so the wallpaper stays`).

Because `ryogami` takes the path on its command line and places the copied
filename into an unencoded `file://` URL, basenames containing URI-unsafe ASCII
characters (`#`, `%`, `?`, quotes, braces, pipes, angle brackets, carets,
backslashes, backticks, control characters) or paths containing `--` or newlines
are passed via a private temporary symlink (`XDG_RUNTIME_DIR/ryofiles-*`) with a
verified picture extension (`pictureEnding`). `ryogami` is invoked with fixed
`argv` (`exec.CommandContext`) and no shell, and command output is never sent on
the wire; only pinned constants in `backend/errors.go` are returned.

Verified with `go test -race -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 -run "^(TestSetWallpaper|TestWallpaperHeavyPNG|TestErrorCodeContract|TestErrorMessageContract)$" ./...`, full `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...`, Node tests, and `tests/wallpaper.sh` across all eight style/mode combinations.

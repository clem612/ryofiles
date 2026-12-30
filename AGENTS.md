# Ryofiles agent handoff

This is the standalone Ryofiles repo, extracted from the Ryoku worktree. Paths
to the parent Ryoku repo and its tools no longer apply here; the source of
truth is this repository.

This file is the entry point for any agent or AI that picks up this project.
Read it before changing anything. It is written so Rashin can continue the
work without asking the user to retell the history.

## What this is

Ryofiles is a private-first file manager for Ryoku. It is a Quickshell frontend
in `quickshell/` over a Go backend in `backend/`, which speaks line-delimited
JSON over stdin and stdout. This standalone repo at
`/home/clem/Projects/ryofiles-app`, branch `unstable`, is the source of truth. It is
mirrored at `https://github.com/clem612/ryofiles`. Push only when the maintainer
asks.

The app is local and has one user. It is pre-alpha, public for review, and
still unreviewed. The
maintainer said a file manager "must never break" and warned that a decoder bug
reached by a crafted image can become code execution. Treat security as a hard
requirement, not a final pass.

## Read first, in this order

1. `SECURITY.md` threat model, hard rules, research and dated change log.
2. `ROADMAP.md` for the version plan and what is deferred.
3. `README.md` for the tester install steps, private run and checks.
4. `POLICIES.md` for the engineering policies: error messages, honest UI,
   protocol skew and destructive phases.
5. This file for who does what and where work stands.
6. The role file in `agents/` for the task you are about to do.

## Non-negotiable rules

- No commit or push until the user has hand-tested the change and said it is
  good. Prepare changes, leave them uncommitted, and report what you did. An
  explicit push request overrides this only for that push.
- No network code in the backend. No shell built from a path or name.
- Untrusted C decoders never run in the backend process; they run in the
  bwrap sandbox. The only in-process decoders are the fixed Go still decoders
  under their caps (64 MiB, 2 MP, 1 MP for JPEG). Never fall back to an
  unsandboxed C decoder. `go test -count=1 ./...` must pass, including the
  isolation test.
- Never overwrite by default. Trash before delete. Confirm destructive
  actions. A thumbnail failure must never replace the directory listing.
- Every user-visible failure names its cause with a pinned, safe message,
  and the UI never shows invented or stale data as real. The engineering
  policies, including these two, live in `POLICIES.md`.
- One concern per file. Small files with tests. A reviewer must be able to
  read the code quickly.
- Prefer the strongest safe fix within scope, not the first one that works.
  State the minimal fix and the stronger option, pick the strongest that adds
  no new risk, and ask before a wider refactor.
- Fact-check claims that depend on an external API or protocol against primary
  documentation. If a behavior is shown only by a local probe, record it as
  pending verification, not verified.
- Report everything you are doing as you do it, so the maintainer can read
  what is going on: before each step or tool call, say in plain language what
  you are about to do and why, then report what actually happened, including
  failures, conflicts or unexpected changes. Do not wait until the end to
  summarize.
- When you finish, write a dated entry in `SECURITY.md` if security changed,
  and update the "current state" section below.

## Agent roster

The roles are prompt contracts, not installed binaries. Any agent can adopt
one by reading its file. Use the matching role for the task; do not mix roles.

| Role | File | Owns |
|---|---|---|
| security-reviewer | `agents/security-reviewer.md` | adversarial review, findings only, never edits |
| backend | `agents/backend.md` | protocol, paths, operations, serve loop |
| updater | `agents/updater.md` | fetch gates, transactional build swap, state handshake |
| thumbnails | `agents/thumbnails.md` | sandbox, cache, decoder pipeline |
| frontend | `agents/frontend.md` | QML, responsive frames, listing fallback |
| handoff | `agents/handoff.md` | docs, vault memory, Rashin memory and index |
| user-liaison | `agents/user-liaison.md` | hand tests, plain-language reports, commit gate |

## Commit and PR rules

These are the commit rules for this standalone repo. Earlier Ryofiles commits
did not follow all of them.

- Subject: `[area] scope: imperative summary`, 72 characters or fewer, no
  trailing period. Areas are `global`, `installation`, `system`, `ryoku`,
  `docs`, `test`, `tooling`, `release`. For this app use `[ryoku] apps:` or
  `[ryoku] ryofiles:`.
- No em-dash anywhere in text. No authorship or attribution trailers. No AI or
  bot co-author trailers. No filler.
- One logical change per commit. Update `CHANGELOG.md` under `## Unreleased`.
- User-visible changes need a plain-language trailer:
  `Note: New: ...`, `Note: Fixed: ...` or `Note: Removed: ...`, optionally with
  ` | <media path>`. Write it the way you would tell a friend.
- Never use `--no-verify`. All hooks must pass. This includes no em-dash in
  staged text, valid shell syntax, no duplicated QML property or handler,
  gofmt on added Go lines, and the delivery check.
- Work on a branch off `unstable`, keep it to one focused change with its
  changelog entry, and verify it on a running system before proposing it.
- Do not push until the maintainer says to.

## Current state, 2026-12-30 Tidy side bar

Local branch `chore/tidy-sidebar` starts at committed `46a0454`
(`fix/tab-scroll`). The side bar tidy-up is committed locally after maintainer
hand testing; nothing was pushed.

The side bar no longer has a New Tab button in its footer. New Tab stays in
the menu, on Ctrl+T and above each open folder. `Sidebar.qml` removes the
`newTabButton` `RailButton`, so `sideToggle` sits below the Trash row at the
foot of the icons. `tests/Sidebar.qml` asserts the button is absent and checks
the new footer positions. `CHANGELOG.md`, `README.md` and
`docs/hand-test-v1.0.0.md` no longer point at a button above "+".

All eight style and light/dark combinations of `tests/sidebar.sh` passed. The
rebuilt package at
`/nix/store/8zmm8x3vhm7cpxr9x1dfz0rraq38va07-ryofiles-0.36.1` passed its
package check, matches the workspace QML byte for byte, has no
`newTabButton` in its packaged `Sidebar.qml`, and both launchers point at it.
The installed launcher loaded this package in an isolated headless Weston
session with no QML errors and the real config and cache unchanged.

## Current state, 2026-12-30 Tab row scrolling

Local branch `fix/tab-scroll` starts at committed `56cdfc7`
(`fix/toolbar-details`). The wheel fix is committed locally after maintainer
hand testing; nothing was pushed.

A live Wayland probe with a real injected wheel notch showed Qt reports
`angleDelta.y = 120`, `pixelDelta.y = 15` and `phase = NoScrollPhase` for one
clicky wheel step. `Spine.qml` used the pixel delta first and needed four
clicks to reach 48 pixels. `lib/tabs.js` adds `wheel()`, which recognizes a
discrete wheel event from its angle, phase and pixel shape and turns one
120-unit notch into one tab immediately. A touchpad keeps proportional pixel
scrolling (48 pixels per tab), a scroll phase marks a touchpad, and the helper
follows the stronger axis so sideways drift cannot swallow a mostly vertical
scroll. RTL mirroring and the drag guard are unchanged. `lib/tabs.test.mjs`
and `tests/TabRow.qml` cover sideways drift, vertical drift, the recorded
`pixel 15 / angle 120` wheel shape and a phased touchpad event.

All 46 Node test files passed, including `tabs.test.mjs`. `tests/tabs.sh`
passed (Tabs, TabRow, TabLayers) in all eight style and light/dark
combinations. `tests/style-gate.sh`, `bash -n tests/tabs.sh`, `git diff
--check` and QML lint passed; lint reports only the pre-existing unqualified
`I18n` access warnings. `./nix/build-desktop.sh` rebuilt and linked
`/nix/store/xg1g0cs2lzjdmzp8ik54dgll7c55vp56-ryofiles-0.36.1`; packaged QML
matches the workspace byte for byte and both launchers point at it. The
installed launcher loaded this package in an isolated headless Weston session
with no QML errors and the real config and cache unchanged. A live Wayland
probe fed real wheel notches through `tabs.js`: each notch produced delta 1,
moved 1 and left pending 0, and the reverse notch moved back one tab.

## Current state, 2026-12-30 Toolbar Details choice

Local branch `fix/toolbar-details` starts at committed
`feature/layered-folder-tabs` (`cdd545c`). The maintainer asked to restore
Details to the toolbar because the wide labels offered only Tiles, List and
By day. The change is committed locally as `56cdfc7`; nothing was pushed.
The folder-tabs work is unchanged.

`MainWindow.qml` adds Details to the toolbar `ViewSwitch` after By day, with
the same `table_rows` glyph, label and order as `ViewMenu` and `Ctrl+4`.
`ViewSwitch.qml` narrows icon-only choices from 32 to 26 px so four icons fit,
and `MainWindow.qml` lowers the `PathStrip.roomy` threshold from 96 to 88 px
(42 folded + 62 open folder - 16 lead) so the deep path stays enabled in a
700 px window. `tests/Layout.qml` adds `checkTools`: the four toolbar buttons
stay inside the window and clear of the path and folder title from 1908 to
700 px, clicking Details opens the table and returns to Tiles in both label
and icon modes, and Home shows Overview beside the same four choices.

`tests/layout.sh` passed at scales 1 and 1.6. `tests/style-gate.sh`,
`tests/keyboard.sh`, `tests/home.sh`, `tests/preview-pane.sh`, `tests/tabs.sh`,
all 55 Node tests and QML lint passed; lint reports only the pre-existing
unqualified-access warnings in `ViewSwitch.qml`. The eight-style layout
matrix passed in `lithic`, `material`, `adwaita` and `fluent`, light and dark
(two scales each, logs under `/tmp/opencode/toolbar-layout-*.log`).
`./nix/build-desktop.sh` rebuilt and linked
`/nix/store/mgamqwxbd38ylwz7k42j44n2aw4mk6jr-ryofiles-0.36.1`; packaged QML
matches commit `56cdfc7` byte for byte and both launchers point at it. The
installed launcher loaded this package in an isolated headless Weston session
with no QML errors and the real config and cache unchanged.

## Current state, 2026-12-30 Layered folder tabs

Local branch `feature/layered-folder-tabs` starts at `unstable` (`d8db137`).
It is committed locally as `cdd545c` after maintainer approval and hand
testing; nothing was pushed. The verification below records that work.

### Folder shape and placement

The open folder is part of the front sheet. Its name and open-folder icon
stand beside the path. The vertical 36 px `UpTab` (`one-up`) still opens the
parent. Other folders peek out in a 44 px horizontal row above the sheet,
with a small stagger like [assorted one-third-cut manila folders](https://www.smead.com/collections/top-tab-file-folders/products/standard-file-folders-1-3-cut-tab?variant=45685499560107).
`Sheet.qml` and `lib/folio.js` draw a single front outline, including its
shoulder, and a separate back cover behind the tabs and path. The front
outline follows the style's corners, palette and rim light. No extra accent
stripe is needed. A thin separator line sits on the back cover at the tab row
height, starting tucked under the open folder's shoulder and running to the
far edge. It uses `Tone.paneStroke`, falling back to `Tone.line`, and carries
the same pointer-following accent `RimLight` as the folder outline through its
new horizontal mode. It fades with the tab row and is hidden on Home.
Home uses just the row and has no duplicate active title.

`MainWindow.qml` keeps view controls inside the sheet. The preview and second
folder start level with it. Narrow layouts switch to icons, keep view choices
in the existing menu and give the controls another line if the title needs
the space. The tab picker and overflow arrows reserve their own room. One
open tab takes no extra row.

### Motion and input

- `Glide.qml` defers frame-dependent updates by default. The tab row opts out
  so rapid closing, reopening and a motion preference change in the same
  event loop cannot leave the spring at the old height. The row, title,
  path, listing and Home all use this height.
- `Stage.qml`, `Paper.qml` and `ActiveTab.qml` bring the title forward and
  fade in the new listing while the sheet stays still. Opening a folder
  from a tile keeps its original animation. Reduced motion settles changes
  immediately.
- `Spine.qml` and `FolderTab.qml` use the live theme's motion. Hover lifts
  the shoulder without moving click or drop targets. Only the last flap's
  label and width remain as the row closes. Its path, tab ID and input
  disappear at once. Dragging takes the grab on the background so a reused
  button cannot stay pressed.
- [Dolphin](https://github.com/KDE/dolphin/blob/master/src/dolphintabbar.cpp#L135-L176)
  records the press and pointer offset. [Nautilus](https://github.com/GNOME/nautilus/blob/main/src/nautilus-window.c#L894-L931)
  uses AdwTabView and [libadwaita](https://github.com/GNOME/libadwaita/blob/main/src/adw-tab-box.c#L1111-L1154)
  animates reorder offsets. Ryofiles keeps the grabbed folder under the
  pointer and moves its neighbours from their current positions with the
  existing QML clock. `lib/tabs.js` separates the visible slots from saved
  order. Clicking a slot twice switches back. Dragging or Shift+arrows
  changes order. Ctrl+Tab follows saved order.
- Reopening uses a fresh ID and listing. The last eight closures stay in
  memory until a workspace change or quit. The backend, protocol, session
  format and file operation history are unchanged.

### Verification

`tests/tabs.sh` runs `Tabs`, `TabRow` and `TabLayers`, including interruption,
reduced motion, mid-close reopening, overlapping file drops, keyboard and
pointer reorder, narrow split view, search, both reading directions and the
separator line's placement, shoulder overlap and Home visibility.
All three passed in Lithic, Material, Adwaita and Fluent, light and dark
with `RYOFILES_LDFLAGS` from `nix develop`.
Offscreen renders covered those eight combinations. A separate disposable
Lithic dark run handled 72 rapid clicks (70 during a transition) and 16
quick open/close cycles without drifting or leaving an empty row.

Layout at scales 1 and 1.6, keyboard, settings and menus, Git, Home,
sidebar, navigation, split view, session restore, kept searches, search,
preview and the style gate passed. QML lint with the matching theme
sources reported no warnings in the revised tab and frame components.
All 55 JavaScript tests and 41 updater tests passed. The pinned backend run
passed with 1,231 passes including `TestSandboxIsolation` and seven skips.
All seven passed in follow-ups using a temporary Btrfs directory, a build
without linker pins and a test-only Ghostscript closure. No decoder or
sandbox changes were made.

Installed via `./nix/build-desktop.sh` at
`/nix/store/dqyw9b9lky4xm6dc7y23zxkkcnns4m07-ryofiles-0.36.1`.
The package check passed. Its Quickshell tree and version match the
workspace byte for byte. Both launchers use `.nix-ryofiles`. The desktop
entry and icon are unchanged. On private Wayland with Mesa llvmpipe the
three tab suites passed in Lithic dark from source and Material dark from
the package, including the separator line's placement, opacity, shoulder
overlap and Home visibility. The installed launcher restored three tabs,
selected a damaged PNG in a working grid, then added a fourth tab and
selected a text file. The private display logged Qt text input focus
warnings and a Quickshell FileView warning. No QML errors occurred. See the
Tabs section of `docs/hand-test-v1.0.0.md` for the maintainer hand test.

## Current state, 2026-12-30 Port 12 CI tests workflow

On branch `port/12-tooling` off committed Port 11 `45c779b`, Port 12 is
committed locally at maintainer request. Nothing was pushed.

It adapts fork commit `aafcaba` to the standalone repository:

- **Workflow (`.github/workflows/tests.yml`).** Adds a read-only GitHub Actions
  workflow (`permissions: { contents: read }`) triggered on `push` to
  `unstable` (`paths-ignore: [VERSION]`, avoiding duplicate runs on
  version-only bumps covered by `.github/workflows/release.yml`) and
  `workflow_dispatch`. Uses `go-version-file: backend/go.mod`, installs the
  Ubuntu 24.04 test tools including `jq` and `ghostscript`, lifts unprivileged
  user namespace restrictions on the runner, runs `go test -v -count=1 ./...`
  for `backend` and `updater`, enforces `--- PASS: TestSandboxIsolation (` from
  the `backend` log, runs all `quickshell/lib/*.test.mjs` tests plus
  `tests/release.sh`, `tests/release-channels.sh`, `tests/package-release.sh`,
  and `tests/app-icon.sh`, and writes a pass/fail/skip summary (with failure
  lines and skip reasons) to `$GITHUB_STEP_SUMMARY`.
- **Docs (`README.md`).** Lists `.github/workflows/tests.yml` in the
  repository index table.

Verification in `nix develop`: full `backend` `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -v -count=1 ./...`
(`222.928 s`) + summary script (`pass 1231, fail 0, skip 7`), `updater`
`go test -v -count=1 ./...` + summary script (`pass 41, fail 0, skip 0`),
`TestSandboxIsolation` log match (`0.25s`), all `quickshell/lib/*.test.mjs` Node
tests, `tests/release.sh`, `tests/release-channels.sh`,
`tests/package-release.sh`, `tests/app-icon.sh`, `git diff --check`, and the
added-line em-dash check passed.

## Current state, 2026-12-30 Port 11 Set as Wallpaper

On branch `port/11-wallpaper` off committed Port 10 `5c7b5ae`, Port 11 is
committed locally after maintainer hand testing and acceptance. Nothing was
pushed.

It ports all six Port 11 fork commits (`36d4dac`, `90af7f4`, `da0dd61`,
`f188ff0`, `f8807b5`, `6a70d76`), adapted to the standalone codebase:

- **Backend (`backend/wallpaper.go`, `backend/handler.go`, `backend/model.go`,
  `backend/errors.go`, `backend/errors_test.go`, `backend/wallpaper_test.go`).**
  `StartPathResult` adds `wallpaper` (`canSetWallpaper()` via `exec.LookPath("ryogami")`,
  matching how `oni-helper` and `ryoku-shell` are discovered in `job_window.go`),
  and `apiVersion` rises to `15`. `setWallpaper` validates regular files, checks
  completeness and pixel/byte bounds (`noWallpaper`, `pngHeavy` with `16 << 20`
  pixel threshold and CRC32 chunk walk), proxies paths with `--`, newlines, or
  URI-unsafe basenames through a temporary `XDG_RUNTIME_DIR/ryofiles-*` symlink
  using `pictureEnding`, and runs `ryogami wallpaper import` directly with fixed
  `argv` and a 40 s timeout. Four new wire constants (`msgWallpaper`,
  `msgWallpaperOff`, `msgWallpaperBroken`, `msgWallpaperLarge`) are pinned in
  `TestErrorMessageContract`. `TestSetWallpaper` resolves `cat` via
  `exec.LookPath("cat")` before clearing `PATH` so it works on NixOS without
  `/usr/bin/cat`.
- **Frontend (`quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
  `quickshell/Singletons/Backend.qml`, `quickshell/FileContextMenu.qml`,
  `quickshell/MainWindow.qml`).** `protocol.js` bumps `apiVersion` to `15` and
  preserves the standalone NUL-path guard in `validateStartPathResult` while
  returning `wallpaper: result.wallpaper === true`. `protocol.test.mjs` pins
  `15 4e974db2aec8` and tests `startPath.wallpaper`. `Backend.qml` tracks
  `setsWallpaper`, `FileContextMenu.qml` shows **Set as Wallpaper** only for a
  single non-Trash image when `setsWallpaper` is true, and `MainWindow.qml`
  invokes `setWallpaper` and surfaces the resulting notice without Undo.
- **Tests and docs (`tests/Wallpaper.qml`, `tests/wallpaper.sh`, `README.md`,
  `CHANGELOG.md`, `docs/hand-test-v1.0.0.md`, `SECURITY.md`).** `tests/clock.sh`
  already carried `set -Eeuo pipefail` and the `ERR` trap from Port 10.

Verification in `nix develop` (Go 1.26.10, packaged `ryofiles-qs`): all Node
tests in `quickshell/lib/*.test.mjs`, `gofmt -l backend/ updater/`, `go vet ./...`,
targeted `-race` tests (`TestSetWallpaper`, `TestWallpaperHeavyPNG`,
`TestErrorCodeContract`, `TestErrorMessageContract`), full
`go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` (225.292 s),
`updater` tests, `bash -n tests/wallpaper.sh`, `tests/wallpaper.sh` across all
eight style/mode combinations (`lithic`, `material`, `adwaita`, `fluent` x
`dark`, `light`), `tests/style-gate.sh`, `tests/places.sh`, `tests/old-backend.sh`,
and `tests/clock.sh` passed. `./install.sh` built and installed the Port 11
package (`/nix/store/v44axza3xi7ip0q1w27p73m5zfsykjfc-ryofiles-0.36.1`) in
5 m 56 s, updating `.nix-ryofiles`, `~/.local/bin/ryofiles`, and the desktop
entry. Verification against the installed store path confirmed matching QML,
`api: 15`, `startPath.wallpaper` toggling with and without `ryogami` on `PATH`,
damaged/missing/directory `setWallpaper` refusals, `tests/Wallpaper.qml`
against the packaged binary and QML, and mixed-version Port 10 backend plus
Port 11 QML compatibility.

## Current state, 2026-12-29 Port 10 file jobs, localized names and time

On branch `port/10-jobs-locale` off committed Port 9 `e596c7e`, the Port 10
work is committed locally at maintainer request after automated, private-Wayland,
Nix package and live visual desktop checks passed (interactive desktop hand
testing was waived by the maintainer). Nothing was pushed.

It ports all 15 Port 10 fork commits (`0d621cc`, `908c983`, `a8b743b`,
`99ddf3c`, `c5c2fb1`, `51bba8b`, `12ec511`, `a6dc952`, `ba03514`, `c2d44e9`,
`02afe5f`, `1a5d3ef`, `c7dc677`, `ba9e0e1`, `cfe92aa`), with `cfe92aa`
replacing the earlier documents-switch counter from `ba9e0e1`. Protocol 14
adds the optional reply fields `startPath.folders` and `overview.looked`.
An older frontend ignores them. With an older backend the six English names
and the previous overview behavior remain available.

- **Localized folders.** `backend/userdirs.go` reads `user-dirs.dirs` once
  for startup or for an installer or duplicate plan in `backend/job_space.go`.
  The reader accepts a regular file smaller than 1 MiB, including through a
  link, checks the opened file again and limits the read. Invalid UTF-8 and
  NUL invalidate individual entries. Quoted names keep literal quotes,
  backslashes, dollar signs and backticks. A literal `$HOME/` prefix expands
  to the requested home. Empty, relative and home-only entries fall back
  to English. `lib/protocol.js` requires all six safe absolute paths.
  `Backend.qml` supplies initial English names and `MainWindow.qml` asks
  `startPath` even when restoring a session. Home, the sidebar, previews
  and search use the same paths. Home checks free space on the Downloads
  disk and distinguishes a missing folder from an empty one.
- **Desktop time.** `DateRoom.qml` and `Files.widestTime` measure formatted
  times. Board, Details, Home, preview, conflicts and branches respond to
  changes while open. Details shows just the date when the full time cannot
  fit. Across the 35 shipped languages, the 640 px Portuguese 12-hour
  Details view was the one default layout that needed this fallback.
- **File jobs.** `job.go` rejects empty names and `.`. `onlyName` accepts a
  whole path where a new name is needed only after verifying its parent,
  including resolution through links. `job_rename.go` refers moves to
  `files_sort`. `job_sort.go` keeps named-only sorts separate from sidecar
  groups and explains which files go together. Office `~$` lock files are
  accepted by name when no account-prefixed namesake exists. The account
  name guard still applies to other tilde names. Smaller-image notes keep
  the full path for the model and show the person a short name.
- **Ask.** `noRyoniFor` explains missing support on Void Linux and Fedora.
  Any nonempty Ask failure appears as an error. `FindBar.qml` allows two
  full lines, including Material's 35 px. `SettingsWindow.qml` writes the
  document-reading choice one request at a time and keeps the latest
  waiting choice.
- **Test reliability.** `tests/job.sh` supplies the language table and
  verifies both English and Arabic layout directions. `Job.qml` checks
  activation and history availability before sending shortcuts, restores
  enough width for the preview after checking the narrow layout and still
  waits for the Delete confirmation to open. A live tiled window started
  at 944 px, below the 980 px threshold. `SettingsAndMenu.qml` checks focus
  before Escape and covers rapid and paired presses with backend readback.
  `Keyboard.qml` clicks the fixed sidebar gap and checks for unexpected
  drive prompts. The old coordinate hit a device row on both Port 9 and 10.

Verification used Go 1.26.10, the packaged Quickshell runtime and `umask 022`.
Use `RYOFILES_LDFLAGS` for building the app and `RYOFILES_TEST_LDFLAGS` for
Go tests. They name different linker symbols.

- `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` passed in
  `backend/` (346.579 s), including isolation and the two live device
  checks omitted inside Nix. All 73 targeted race tests passed. The final
  full `-race` run passed in 311.738 s with 872 top-level passes and 26 skips.
  All 26 passed in follow-ups. The Nix derivation's exact test pins covered
  19 archive, Git and search cases. Five copy tests ran on a temporary Btrfs
  directory, which was removed. The optional PDF test used Ghostscript in
  a test-only Nix closure, and the no-closure test ran without linker pins.
  The folder parser completed 258,473 fuzz executions. All 54 Node tests, `go vet`,
  QML lint, `tests/style-gate.sh`, formatting, shell syntax, Python
  compilation and `git diff --check` passed.
- Offscreen Clock covered 35 languages at 980 and 640 px in both clock
  formats in List and Details, plus live changes in the preview, Home and
  conflict prompt. Clock, Places, Job, keyboard, settings, preview and
  conflict passed in all four styles, light and dark. Each Places run
  included seven cases, including quoted names. Each Job run verified
  left-to-right and right-to-left layout. Session, tabs, desktop clipboard,
  names, Home, search, sidebar and live refresh passed in the pinned
  environment. Run `tests/names.sh` with Bash.
- On the real Wayland display in isolated Material dark state, the original
  six Places cases, Clock, Job and both Settings launches passed. Job used
  the fake job service and helper. Settings used the test updater. The real
  configuration and cache snapshots matched across 4,227 entries. Evidence
  is under `/tmp/opencode/port10-verify.gO43423e/t.nbqx/log` (Places and Clock),
  `t.LiIB/log` (Job) and `t.3ak4/log` (Settings).
- Both combinations of Port 9 and 10 frontend/backend started and browsed
  Downloads on a private Wayland display. Direct job checks covered invalid
  names, recent-file protection, cross-folder refusal, an Office lock,
  named-only sorting and byte-for-byte Undo. A localized installer plan
  picked only the file in the quoted Downloads path.
- `./nix/build-desktop.sh` linked `.nix-ryofiles` to
  `/nix/store/wkmwnhly4j9gwylik9g6a2f3jjkvc41v-ryofiles-0.36.1`.
  The Nix checks passed (441.052 s for Go). The store path verified, the
  packaged QML, version and channel matched the workspace, both executables
  were PIE and the updater identified NixOS. The desktop entry and
  `~/.local/bin/ryofiles` resolve to this build. The installed launcher ran
  in a private Wayland session, opened localized folders, selected a damaged
  image and a text file and returned the visible Ask control's coordinates
  in the keyboard context. The test exited cleanly. Using the packaged
  backend and QML, `t.4Del/log` records seven Places cases, Clock, Job and
  both Settings launches on private Wayland with matching real snapshots.
- On the live desktop in an isolated disposable profile using the installed
  Nix package (`/tmp/rf10-live-BBooUWA8` and `/dev/shm/rf10-mHZoKPsD/Descargas`,
  removed afterward), visual checks verified Spanish `user-dirs.dirs` folders,
  quoted `Documentos "QA"`, second-disk Downloads (`April.txt`), Cairo 12-hour
  timestamps with `TZDIR=/etc/zoneinfo`, IPC and `session.json` opening into
  `Details` view, and live 12h-to-24h switching via `shell.json` in both `Home`
  and `Details`. Interactive click/keyboard walkthrough steps were blocked by
  Ryoni chat policy and waived by the maintainer before committing.
- **Search timing.** In a disposable profile the installed CLI matched a
  word inside a file only while consent was on, across off, on and off.
  With a 4 MiB blank text file present, the enabled search took 6.45 s.
  The unchanged `job_find.go` stops assigning more documents after six
  seconds, then waits for in-flight checks. The large compressed-document
  fixture took 12.60 s in a normal profiled run, mostly in sensitivity
  checks. Those privacy checks remain in place.
- **Separate finding.** An initial race-enabled run failed `TestCopyTells`
  without a race detector warning. On both `e596c7e` and this tree, parallel
  copy workers could lose a progress increment. All 2,560 fixture files
  matched. The standalone patch and its tests are in the verification
  directory as `ryofiles-copy-progress.patch` and remain outside Port 10.

## Current state, 2026-12-29 Port 9 device identity, scoped Trash and held presses

On branch `port/9-drives` off committed Port 8 `b104f16`, the Port 9 work is
committed locally after fixes found during live hand testing and maintainer
acceptance. Nothing was pushed.

It ports all 12 Port 9 fork commits (`bd180c8`, `ce55c02`, `d2ff4a3`, `83bbaac`,
`d26ba61`, `11a6643`, `ebaafcf`, `6b0ec8d`, `db0021f`, `a7b072c`, `6a96b93`,
`27c5a63`). The standalone `deviceExpected` `DeviceIdentity` model is kept
instead of the fork's `device.id`/`deviceId` fields. `backend/device_actions.go`
adds the `stillExpected` mid-eject check before power-off and keeps
`matchesExpectedDevice` in the same `lsblk` reading used to decide actions;
`backend/errors.go` adds pinned `msgDeviceEjectHalf` ("It was unmounted but not
switched off"). `backend/trash_roots.go` scopes Trash lookup with `trashRootsOf`
and a test-only `askDrive` probe seam, and `operations.go`, `job_run.go`,
`trash_info.go`, `trash_restore.go`, `stat.go` and `transfer_publish.go` use it
while preserving safe-root confinement, link-real-path fallback undo lookup and
the existing recorded-entry guards. `backend/trash_restore.go` adds
`sameRestoreDestination`, which accepts a history restore destination only when
its base name matches the Trash record and both parent directories exist and
are the same directory (`os.SameFile`); mismatches still return
`history_changed`, and a verified link path is returned so Undo and Redo
history match the folder the user sees. `quickshell/lib/side.js` adds `driveRow`,
`driveKey`, `sameDrive` and `sameLook`; `lib/devices.js` relaxes unknown to
known identity matching for revalidation. `Sidebar.qml`, `Backend.qml`,
`MainWindow.qml`, `FilePointer.qml`, `PathStrip.qml`, `ShelfPane.qml`,
`WorkRow.qml` and `Store.qml` handle drive focus retention and handoff, gone-drive
keys, open confirmation revalidation, held-press identity and queued writes.
`CHANGELOG.md`, `SECURITY.md`, `README.md` and `docs/hand-test-v1.0.0.md` are
updated, and `tests/Held.qml` and `tests/held.sh` are new.

New `tests/Held.qml` and `tests/held.sh` cover held presses on work rows, path
strip, shelf, recipe and open-drive button including drag identity.
`tests/Sidebar.qml` gains drive press identity, keyboard focus retention and
gone-drive key phases; `tests/DeviceMount.qml` and `tests/device-mount.sh` cover
unknown identity lookup, revalidation and eject; `tests/Disk.qml` and
`tests/disk.sh` cover write ordering. `backend/history_test.go` adds
`TestHistoryRestoreThroughLinkUsesVerifiedDestination`.
`backend/trash_roots_test.go`, `device_actions_test.go`, `errors_test.go`,
`side.test.mjs` and `devices.test.mjs` cover the backend and JS changes.

Verification with pinned Go 1.26.10, the packaged Quickshell wrapper
`/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs` and
`umask 022`: `gofmt -l .`, `go vet ./...`, `git diff --check` and `bash -n` on
the new and changed shell scripts were clean; all 54 Node tests across 45 test
files passed. Full `go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...`
passed completely (221.9 s), including `TestStandardFolderBehindALink` after
that test now sets its own empty `drivesAt` root instead of seeing host
`/mnt/data`; focused `-race` backend tests for device actions, Trash scoping,
restore, replacement and job trash passed. Without pinned flags the only extra
failure is the known `TestViewKeepsThePixelsItIsAskedFor` (thumbnail sandbox
not installed). Offscreen `tests/sidebar.sh`, `tests/device-mount.sh`,
`tests/held.sh` and `tests/disk.sh` passed all eight style/mode combinations;
related offscreen suites `device-eject`, `device-polling-overlap`,
`device-boot-filter`, `device-gvfs`, `devices-state`, `shelf`, `recipe`,
`kept`, `undo-redo`, `conflict`, `double-click-open`,
`drag-selection-actions`, `keyboard`, `live-refresh`, `tabs` and `home`
passed in the default style. `tests/pause.sh` now passes (44 s) with a
10,000-empty-file workload that stays visible long enough to pause on the
parallel copy engine. `tests/style-gate.sh` passes all eight combinations on
its own after creating the isolated home's `langs.json` with the Arabic
fixture. `tests/undo-redo.sh` passed 10 consecutive times after its final
Empty Trash redo check waits with `tryVerify` instead of racing the operation.
On the real
Wayland display in isolated Material dark HOME/config/cache/runtime with the
workspace backend and QML and fake drive tools, `tests/DeviceMount.qml`, all
seven `tests/Sidebar.qml` phases and `tests/Held.qml` passed with no QML
diagnostics, no leftover process and the real `~/.config/ryofiles` and
`~/.cache/ryofiles` unchanged. Logs are under `/tmp/opencode/port9-live/log/`
and the harness is `/tmp/opencode/run-port9-live.sh`. The installed Nix package
still points at the committed Port 8 build
`/nix/store/qfp8yyp4lqwdy2gb4r797xjbxx2mz07g-ryofiles-0.36.1`; it was not
rebuilt.

A live real-USB check on the real Wayland display on 2026-12-29 passed. With
isolated Material dark HOME/config/cache/runtime on `ws-14`, workspace Port 9
QML and backend (the earlier Port 9 build with its `lsblk`/`udisksctl` path
constants redirected to the real pinned tools), the sidebar listed the plugged-in
`/dev/sdc` SanDisk stick: `Ventoy` (`/dev/sdc1`, exfat) mounted with 71.7G free
and `VTOYEFI` (`/dev/sdc2`, 32M vfat) not mounted. Mounting `VTOYEFI` through
the app's prompt and real `udisksctl` moved it to `/run/media/ryoku/VTOYEFI` and
opened it; Unmount from the drive menu returned it to `32M · not mounted` with
the notice. Clicking `Ventoy` browsed its contents read-only. Tab and arrows
focused the drive rows in visual order, focus stayed on `VTOYEFI` across several
device polls, and Enter opened its mount prompt. Escape canceled that prompt and
the Eject Ventoy confirmation without mounting or powering off the stick. No
QML errors occurred (only one unrelated Quickshell `fileview` warning), no
process or window remained, real `~/.config/ryofiles` and `~/.cache/ryofiles`
matched before and after, and `Ventoy` stayed mounted with `VTOYEFI` unmounted
as found. Physical eject confirmation and drive removal were exercised in the
later live hardware check below. Evidence is in `/tmp/opencode/port9-handtest/`
(`shots/`, `log/app.log`, `real-before.txt`/`real-after.txt`). Nothing was
committed or pushed.

The later live hand test on the real desktop covered external mount and
unmount revalidation, home-versus-drive Trash scoping, cross-drive Delete,
Restore and normal Undo, and found a real bug: deleting a file through a
symlinked folder and pressing Undo failed with `history_changed` because the
Trash record had the resolved path while history held the link path. The
`sameRestoreDestination` fix above verifies the link's parent is the recorded
directory and returns the verified link path. Retested live in isolated
Material dark state (`/tmp/opencode/port9-handtest2/`): Delete through the
`DataLink` symlink, Undo restored the file with matching content, Redo
(Ctrl+Shift+Z) moved it back to Trash, and Undo restored it again, all with no
failed task row, no QML diagnostics and no leftover process. The failed
"Restoring" row seen during the hand test was investigated: failed work rows
stay red until closed or **Clear completed** by existing `Progress.prune`
design, so no change was made. The disposable fixture was removed, the real
`~/.config/ryofiles` and `~/.cache/ryofiles` matched before and after, and
`Ventoy` stayed mounted with `VTOYEFI` unmounted. Evidence is
`/tmp/opencode/port9-handtest2/shots/symlink-1-confirm.png` through
`symlink-5-final-restored.png`, `log/app-symlinkverify.log`,
`real-now-before.txt`/`real-now-after.txt`. `tests/undo-redo.sh` passed 20
consecutive times in the dev shell after the fix. Nothing was committed or
pushed.

A final live hardware check on 2026-12-29 exercised the physical eject, unplug
and replug paths on the real Wayland display with the workspace Port 9 backend
and QML against the real pinned `lsblk` and `udisksctl`, in isolated Material
dark HOME/config/cache/runtime on `ws-14` (`/tmp/opencode/port9-usb-live/`).
The SanDisk stick, `/dev/sdc1` `Ventoy` mounted and `/dev/sdc2` `VTOYEFI`
unmounted, was ejected through the drive menu and real confirmation:
`udisksctl` unmounted and powered off the drive, the stick left Devices, and
the window moved Home with the non-error `Ejected Ventoy` notice. After the
first physical replug the stick returned as `/dev/sdb1` with the same serial;
the mount prompt mounted `Ventoy` and browsing with `rawda` listed succeeded.
A surprise physical unplug while browsing `Ventoy` returned the active folder
Home after two scans with the non-error `Device disconnected` notice, kept
internal drives listed and left no error or unavailable state. After the
second replug the same serial returned, the mount prompt remounted `Ventoy`,
`VTOYEFI` stayed unmounted, and the final listing was readable. Assertions
finished with `UsbLive passed`; no QML diagnostics, no leftover app or backend
process, real `~/.config/ryofiles` and `~/.cache/ryofiles` byte-identical
(4,220 lines each), no writes to the stick, and the final stick state `Ventoy`
mounted at `/run/media/ryoku/Ventoy` exfat with `VTOYEFI` unmounted vfat. Two
transient `ryofiles request failed` console warnings (`listDir read_failed`
during eject and `listDir no_folder` during the surprise unplug) came from the
expected unmount/unplug listing race and were followed by the correct Home
notice; the UI never showed an error notice. Evidence is in
`/tmp/opencode/port9-usb-live/` (`result.txt`, `final-check.txt`,
`log/run.log`, `shots/`). Nothing was committed or pushed.

## Current state, 2026-12-29 Port 8 named side bar

On branch `port/8-sidebar` off Port 7 `2a8b699`, Port 8 is
committed locally after automated, offscreen and real-display checks and
maintainer hand testing passed. Nothing was pushed.

It ports all nine Port 8 fork commits (`754fa08`, `1db8ce7`, `ad3eeb6`,
`09d0b04`, `056e982`, `056243a`, `4b27699`, `572598e`, `fec4cd3`).
`quickshell/lib/side.js` and `quickshell/lib/side.test.mjs` add the named side
bar groups, folding and bare/list row model. `quickshell/Sidebar.qml` rewrites
the rail with the closed-by-default icon bar, named groups that fold from
their rows and keyboard, row travel, a scroll rail in the margin, hover plates
that stop at the rail, stable drive rows, drive free space and status lines
under the drive name, long-name shortening and measured text, while keeping
the standalone honest device states, pause guards, style tokens, RTL mirroring
and accessible names. `MainWindow.qml`, `SettingsWindow.qml`,
`Singletons/Config.qml`, `Singletons/FrameMetrics.qml`, `ViewMenu.qml` and
`lib/strokes.js` wire F9, Escape and the menu item, the compact overlay and
the persisted `sideOpen` and `sideShut` state. `CHANGELOG.md`, `README.md` and
`docs/hand-test-v1.0.0.md` are updated. New `tests/Sidebar.qml` and
`tests/sidebar.sh` cover seven phases across all four styles and both modes.
No backend protocol or security behavior changed.

Verification with pinned Go 1.26.10, the packaged Quickshell wrapper
`/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs`
and `umask 022`: `go vet ./...`, `git diff --check`, `bash -n tests/sidebar.sh`
and all 51 Node test files passed. Offscreen `tests/sidebar.sh` passed all
seven phases in all eight style/mode combinations (`lithic`, `material`,
`adwaita`, `fluent`; dark and light). Related offscreen suites `devices-state`,
`device-mount`, `device-eject`, `device-boot-filter`, `device-gvfs`,
`device-polling-overlap`, `tabs`, `keyboard`, `beside`, `home`, `search` and
`conflict` passed, and `desktop-clipboard` passed twice when run alone after a
parallel-load flake. `navigation`, `file-gestures`, `preview-pane`, `layout`
and `file-creation` fail the same way on untouched base `2a8b699`. On the real
Wayland display in isolated Material dark HOME/config/cache/runtime with the
workspace backend and QML and fake drive tools, all seven phases (`first`,
`kept`, `closed`, `before`, `damaged`, `unknown`, `stay`) passed with no app
diagnostics, no leftover process or window, and the real
`~/.config/ryofiles` and `~/.cache/ryofiles` unchanged. The scratch test copy
carried a scratch-only `Ryoku Settings` window title so Umbriel's shipped
window rule floats the 1280x800 test window instead of tiling it to 944 px.
Logs are under `/tmp/opencode/wave10-live/log/` and the harness is
`/tmp/opencode/run-wave10-live.sh`. The local Nix package at
`/nix/store/qfp8yyp4lqwdy2gb4r797xjbxx2mz07g-ryofiles-0.36.1` is linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, and its packaged QML matches
`quickshell/`.

## Current state, 2026-12-29 Port 7 find bar, slow disk and watch races

On branch `port/7-find-bar` off Port 6 `76f0123`, Port 7 is
committed locally after automated, offscreen and live hand testing on the real
display on 2026-12-29 passed. Nothing was pushed.

It ports the 24 Port 7 fork commits (`ac374e8`, `52b6318`, `06780a1`,
`20dc4e9`, `9ac0155`, `4c4b7cb`, `5cb01f2`, `d111b25`, `0d4f3e3`, `1ce868f`,
`fb5e2fd`, `c483bec`, `ff713f2`, `3bf9531`, `bbd8632`, `4e5122a`, `71a736c`,
`6125d07`, `5dee567`, `1ef6157`, `89891e6`, `af92763`, `2d6c40c`, `6075de8`).
`backend/spindle.go` and `backend/decor.go` add the decoration lane, slow
device head limits and one-reader walks for rotating or unidentified
network/FUSE mounts, reading `/sys/dev/block/MAJ:MIN/queue/rotational` and the
mount table at most every two seconds (`RYOFILES_SLOW_MOUNT` is test-only).
`protocol.go`, `serve.go`, `handler.go`, `peek.go`, `stat.go`, `overview.go`,
`thumbnailqueue.go`, `thumbnails.go` and `watch.go` add the optional strict
`tile` request field (decoration lane, bulk `decor` cancel, `stat` batches,
`peekFolder` cancel), the optional directory `stamp` on listings and watches
with an immediate listing `dirChanged` when the folder changed before the
watch, FAT root epoch-0 handling, and `cancelled` replies the frontend now
recognizes. `Backend.qml` sends the tile flag, tracks shapes/stills, retries a
stilled preview at most 20 times, drops tile reads on leaving, accepts stamps,
and handles stopped looks. `Answer.qml` keeps its cards across results and
matches presses to the card that went down; `MainWindow.qml` keeps the find
bar's close over the rows, rereads an unwatched folder only after the search
closes and drops that read when another folder is asked for, clears the search
error with the search, keeps a menu press during pending navigation, keeps a
new watch-before-change read, short-circuits selection pruning with no
selection, and stops a closing bar from disturbing the folder. `Board.qml`,
`DetailsModel.qml`, `Home.qml`, `BesidePane.qml`, `FilePreview.qml`,
`FolderArt.qml`, `SpacePane.qml`, `lib/files.js` and `lib/protocol.js` follow
the new calls and `decorate` caching. `CHANGELOG.md`, `README.md` and
`SECURITY.md` are updated.

Existing tests were adapted with the Port 7 hunks: `tests/DeviceMount.qml`,
`tests/Home.qml`, `tests/LiveRefresh.qml`, `tests/Search.qml`, `tests/SlowTrash.qml`
and `tests/search.sh` (real PNG fixture kept with its byte checks). New
standalone tests are `tests/Reread.qml` and `tests/reread.sh`,
`tests/FindLag.qml`, `tests/find-lag.sh` and `tests/find-frames.py`,
`tests/TileDrop.qml` and `tests/tile-drop.sh`, and `tests/slow-drive.sh` with
`tests/slowdrive.py` and `tests/slowdisk.c`. They follow the standalone `Case`
convention, no `Qt.quit()`, ERR traps, copied `Case.qml` and RYOKU_QS-aware
guards.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`), `umask 022` and
the packaged Quickshell wrapper
`/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs`:
`gofmt -l .`, `go vet ./...` and `git diff --check` were clean; full
`go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` passed except the
known host-only `TestStandardFolderBehindALink` (`/mnt/data` ambiguity);
focused `-race` Decor/Spindle/Watch/Peek/Stat/Overview/Thumbnail/Shapes/
DirChanged/Stamp/Cancel tests passed; all 44 Node test files passed; offscreen
`tests/search.sh`, `tests/home.sh`, `tests/slow-trash.sh` (private tmpfs over
`/mnt/data`), `tests/reread.sh`, `tests/device-mount.sh`,
`tests/live-refresh.sh` and `tests/find-lag.sh` (`FILES=10`, all 11 shape/way
cases) passed. `tests/tile-drop.sh` and `tests/slow-drive.sh` passed in a
private user/mount namespace with the store `fusermount3` and temporary
libfuse 3.18.2 headers fetched into `/tmp/opencode/fuse3`, linked against the
store fuse library: `tile-drop.sh` logged `TILE ok` and `slow-drive.sh` met
its bound (worst press 0.50 s against 1.50 s). On the real Wayland display in
isolated Material dark HOME/config/cache/runtime with the workspace backend
and QML, `tests/Search.qml` passed in 19 s and `tests/Reread.qml` passed in
22 s, and the real `~/.config/ryofiles` and `~/.cache/ryofiles` matched before
and after. Logs are under `/tmp/opencode/wave7-*.log` except the raw find-lag
logs, which were disposable.

Hand testing on 2026-12-29 drove the isolated app on the real Wayland display
with the workspace backend and QML in Material dark
(`/tmp/opencode/wave7-handtest`): live search refinement, card reuse and press
identity for folders and files, scope and content-filter chips, X and Escape
close, clean error clearing for a missing search place, watch updates while
searching and the search-close reread dropped when navigating away, a file
created right after navigation captured by watch-before-change, rapid external
create/rename/delete changes, selection pruning when a chosen file vanished,
a 1548-file folder with text decor and 48 PNG thumbnails, rapid mid-load folder
switching, Home's stopped-look refresh retry with seven decorated place
folders, and a file-card press. All passed with no QML errors, no leftover
process, and the real `~/.config/ryofiles` and `~/.cache/ryofiles` identical
across all 4154 entries including mtimes. Screenshots are in
`/tmp/opencode/wave7-handtest/shots/` and the app log is
`/tmp/opencode/wave7-handtest/log/app.log`.

The two remaining Port 7 subtleties were also hand-tested live the same day
(`/tmp/opencode/wave7-slow-live`), each in a fresh private user/mount namespace
with the real FUSE `slowdisk` helper (`/tmp/opencode/fuse3/slowdisk`), the
packaged `ryofiles-qs`, the workspace backend and QML copied into
`/tmp/opencode/wave7-slow-live/app`, and isolated Material dark
HOME/config/cache/runtime. Home's stopped-look cancel used a pinned place on a
2.5 s seek mount alongside six ordinary place folders: F5 pressed ~0.7 s after
the window appeared emptied the shelf during the retry gap, then all seven
cards came back including the slow `place` cover (`shots/home-0*.png`). A
60-folder scene on a 400 ms seek mount with `RYOFILES_SLOW_MOUNT` set had all
covers blank when `f02` was double-clicked; its 19 items opened while covers
were still streaming, with only three of 60 drawn on the last grid capture
(`shots/photos-*.png`). The 30-tile scene on a 150 ms seek mount showed all six
text pages while all 12 folder cards and all 12 pictures were still blank;
opening `t01.txt` showed the selection preview within 0.44 s and the full text
drawer by 1.41 s after the click returned, and after Escape closed the drawer
all 12 cards, 12 pictures and 6 texts recovered (all cards by 47 s, some still
loading at 17 s) with no tile left plain (`shots/tiles-*.png`). All three runs
closed cleanly with no leftover process or mount and no QML errors; the real
`~/.config/ryofiles` and `~/.cache/ryofiles` showed no changes during the runs
(the only timestamp delta was the pre-existing installed window closing at
06:35:21, before the live runs began at 06:37:20). Logs are
`/tmp/opencode/wave7-slow-live/log/{home,photos,tiles}.app.log`.

## Current state, 2026-12-29 Port 6 copy engine

On branch `port/6-copy` off the committed Port 5 `a6dce39`, the Port 6
copy engine is prepared and awaits maintainer hand testing. Nothing was
committed or pushed.

It ports all 18 Port 6 fork commits (`dab2ae1`, `cdc3f0c`, `257859a`,
`5a17854`, `6c50d36`, `ecab4ba`, `8a45824`, `030a194`, `be8176c`, `5a2d544`,
`3183e88`, `bebbee4`, `514b52c`, `a28eab4`, `8da32ed`, `ebb650e`, `2ab426c`,
`2df991c`). Local copies use the fork's parallel engine in
`backend/copy_worker.go`, `backend/copy_io.go` and `backend/copy_file.go`:
pinned folder nodes, `openat2(RESOLVE_BENEATH|RESOLVE_NO_SYMLINKS)` and
`O_EXCL|O_NOFOLLOW` children, 8 workers on fast local disks, 4 on btrfs, 1
on a spinning disk or unidentified network/FUSE mount, `copy_file_range` and
reflink, sparse extent copying where the filesystem keeps holes, reads to the
real end of a file, bounded FAT delayed ends and immediate stop, nanosecond
dates and symlink dates, and buffered/progress behavior with `measureAfter`.
Phone and symlink paths keep `copyAtSequential`/`copyData`, so this branch's
staged publish, verification, phone read-backs, hard-link checks, move
retirement and record-tree cleanup remain in charge. `backend/rights.go` adds
private writes, ACL combination, umask/special-bit handling, move ownership
and inherited-ACL checks; `backend/notes.go` carries `user.*` attributes and
`notesLost` on successful moves; `shrink.go` and `job_smaller.go` use the same
rights path. `transfer_hardlink.go` is parallel-safe, and the origin now
validates its first name before releasing followers after a `-race` catch.
Move length/size checks accept files that end differently than the stat said
while still keeping originals when a copy is short or changed. The fork's
copy-log tests were adapted to this branch's record/engine seams; the
mid-copy rights tests inspect `.ryofiles-copy-*` staging entries without
calling `t.Fatal` from workers; the hole block test syncs its source fixture
to settle ext4 delayed allocation.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and `umask 022`:
`gofmt -l .`, `go vet ./...` and `git diff --check` were clean. Full
`go test -count=1 ./...` passed except the two known host-only checks
`TestStandardFolderBehindALink` (`/mnt/data` ambiguity) and
`TestViewKeepsThePixelsItIsAskedFor` (thumbnail sandbox not installed).
Focused `-race` copy, transfer, hard-link, rights, notes, move, discard,
replacement, cross-device, phone, shrink, smaller and pause tests passed, and
`TestTransferHardLinkedSymlinks` passed 10 repeated `-race` runs after the
link-order fix. All 44 Node test files passed. New tests include
`copy_tree_test.go`, `rights_test.go`, `rights_copy_test.go`,
`notes_test.go`, the swapped-source move test in `movedev_test.go`, the
`ebb650e` ACL checks in `job_smaller_test.go`/`shrink_test.go`, the
`514b52c` pause guard in `pause_test.go`, and `TestSeatSurvivesWakingTogether`.
`CHANGELOG.md` and `SECURITY.md` are updated.

Because the Nix build sandbox has no POSIX ACL support, the ACL tests skip
only when the filesystem refuses `system.posix_acl_access`, and the
smaller/shrink tests gate their ACL assertion on whether the fixture ACL was
set while still comparing the landed mode to the source mode minus umask.
`./nix/build-desktop.sh` passed the package check and built
`/nix/store/40mrlysjqq9qyizq1667fjh6mb5afj6r-ryofiles-0.36.1`; `.nix-ryofiles`
and `~/.local/bin/ryofiles` link to it, and the packaged QML matches
`quickshell/`. On the real Wayland display with isolated
HOME/config/cache/runtime and the installed package's QML and backend, a
focused live test in Material dark copied the fixture tree through the app,
moved a file into it, and shell checks verified matching bytes, nanosecond
dates, modes, a named `user:ryoku` ACL on both a copied and a moved file,
`user.*` notes, hard links, sparse holes, safe relative symlinks and no
`.ryofiles-copy-*` staging left; it passed in 4 s and left real config/cache
unchanged. A normal launch of `~/.local/bin/ryofiles` loaded the packaged QML,
showed the fixture `Documents` folder in Material dark, and left real
config/cache unchanged. Logs and screenshots are in `/tmp/opencode/wave6-live/`.

## Current state, 2026-12-28 Port 5 parallel Trash deletion

On branch `port/5-trash-delete` off the committed Port 4 `0c164ae`, the
Port 5 parallel Trash deletion work is committed locally after automated,
offscreen and isolated real-display checks passed. Nothing was pushed.

It ports fork commit `1b89333`'s Trash deletion change and `877cf96`.
`backend/remove.go` adds a descriptor-confined parallel remover with up to
eight workers on fast local non-btrfs filesystems, one worker on spinning
disks, unidentified network/FUSE mounts and btrfs, one `walkBuffer` per
worker, the listed directory type rather than trying folders as files first,
raw nested names preserved, and directory descriptors closed only by the
last child release. Child folders open through `openChild`, so symlinks are
never followed and mount crossings are refused. `backend/trash_item.go`
routes `removeTrashEntry` through `removeAllAt` while keeping metadata
cleanup, its `(bool, *APIError)` contract and `trashBatch` preflight and
identity checks. Cross-device move cleanup stays sequential because
`copyRecord.removeCopied` has stricter per-record source and destination
stamps, `published()` checks, hard-link count and ctime rechecks, phone
read-backs and staged name recovery that the fork's old `copiedStamp` remover
did not have. `backend/remove_test.go` and `backend/trash_item_test.go` cover
one- and eight-worker deletion, closed folders, descriptor lifetimes under
concurrent use, concurrent swaps and removals, nested paths, raw nested names
and a 300-level tree under a 256-descriptor cap. `CHANGELOG.md` and
`SECURITY.md` are updated.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and `umask 022`:
focused deletion and Empty Trash tests passed under `-race`, passed 20
consecutive runs, `go vet ./...` and `git diff --check` passed, and all 44
Node test files passed. Full
`go test -ldflags "$RYOFILES_TEST_LDFLAGS" -count=1 ./...` failed only the
known host-only `TestStandardFolderBehindALink` (`/mnt/data` ambiguity), the
same as baseline. On the real Wayland display in isolated Material dark
HOME/config/cache/runtime with the workspace backend and QML, a disposable
home Trash was listed in the visible window; Delete on a 900-file tree
containing a raw nested name and an outside symlink opened and confirmed
Delete permanently, then Delete with nothing selected opened and confirmed
Empty Trash. A 120-level chain, a top-level symlink and a plain file were
removed with their metadata, the symlink target stayed intact, no QML errors
or error notices appeared, no process remained, and the real
`~/.config/ryofiles` and `~/.cache/ryofiles` matched before and after. The
test ran in a private mount namespace with a tmpfs over `/mnt/data`, so the
host's mounted Trash was never visible or touched. Evidence is in
`/tmp/opencode/wave5-live/log/run.log`. No move cleanup code changed.

## Current state, 2026-12-28 Port 4 backend listing speed

On branch `port/4-backend-speed` off the committed Port 3 `f8ab9a4`, the
Port 4 backend listing-speed work is committed locally on
`port/4-backend-speed` after the maintainer waived the hand test.
Nothing was pushed.

It ports fork commits `009124f`, `d1a85d3`, `eba3ad5` and `14553bb`;
`877cf96` (deleting asks less of each folder) was deferred to Port 5 because
it depends on the unported parallel-delete rewrite `1b89333`
(`backend/remove.go`), while the standalone still uses `os.Root.RemoveAll` in
`trash_item.go` and `trash_empty.go`. `backend/protocol.go` adds
`appendResponse` to write a reply's envelope and result in one pass without
reading the whole list again, with a `listDir` fast path; `backend/serve.go`
writes replies with `out.Write(append(raw, '\n'))` instead of `fmt.Fprintln`;
`backend/list.go` reads names in bulk through `getdents`, keeps UTF-8
filtering and `UnsupportedNames` counting, adds date workers
(`dateWorkers`/`dateEntries`, up to 8 only on large fast folders while slow
disks and network/FUSE mounts stay single-reader), and writes `ListResult`
directly with `MarshalJSON`, `appendJSON` and `appendQuoted`; `backend/walk.go`
adds `askEntry`/`lookAt` to retry interrupted `fstatat` calls for `direntKind`
and listing. The hand-written listing encoder is byte-for-byte identical to
`json.Marshal` and the unported `Stamp` field was not added.
`backend/list_wire_test.go` is new and covers byte-for-byte listing and
envelope formats, date workers, read-only access, single-write replies and an
interrupted drive; `CHANGELOG.md` records the speed-up under `## Unreleased`.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and the packaged
QML wrapper: focused wire/listing/date/read-only/retry tests, focused `-race`
tests, `go vet`, all 44 Node test files and `git diff --check` passed. The
full backend suite failed only the known host-only
`TestStandardFolderBehindALink` (`/mnt/data` ambiguity), the same as baseline.
Offscreen `tests/big-folder.sh`, `bash tests/names.sh`,
`tests/navigation.sh`, `tests/scroll.sh` and `tests/keyboard.sh` passed. On
the real Wayland display in isolated Material dark HOME/config/cache/runtime
with disposable fixtures and the workspace backend and QML, `BigFolder`
passed (27 s), `FilePreservation` passed (4 s, including raw and literal
escape names and preserving untouched and unsupported Trash files), and the
focused live check passed in 3 s: a 300-file folder sorted by modified
showed the correct dates and newest-first order, a 6,000-file folder listed
in 328 ms, and an invalid UTF-8 name was skipped and counted with the warning
visible. Normal isolated windows captured in
`/tmp/opencode/wave4-live-shots/shots/` show the date-sorted Details view,
the 6,000-file tiles and the skipped-name warning. Live `Keyboard` and
`Scroll` passed on the same real display once the isolated test window was
focused through `ryoku wm act window.focus`: `Keyboard` in 8 s and `Scroll`
in 23 s. The earlier stops were test-harness effects, not app regressions:
the scratch test waited for `main.Window.window.active`, and around QtTest's
synthetic wheel it temporarily disabled the TouchPad-only `PadScroll`
handler because Wayland stamps the synthetic wheel with the laptop touchpad
device; a real mouse wheel bypasses that handler. Offscreen
`tests/scroll.sh` still passed untouched. Logs are under
`/tmp/opencode/wave4-live-focus/keyboard/keyboard/run.log` and
`/tmp/opencode/wave4-live-focus/scroll/scroll/run.log`, with earlier
evidence under `/tmp/opencode/wave4-live-tests/`,
`/tmp/opencode/wave4-live-check/` and `/tmp/opencode/wave4-live-shots/`.
Real `~/.config/ryofiles` and `~/.cache/ryofiles` matched before and after
snapshots. No security behavior changed, so `SECURITY.md` was not updated.

## Current state, 2026-12-28 Port 3 big-folder work

On branch `port/3-big-folders` off the committed Port 2 `73e036d`, the
Port 3 big-folder and listing-speed frontend work is committed locally on
`port/3-big-folders` and passed automated, offscreen and isolated
real-display checks; maintainer acceptance is still pending. Nothing was
pushed.

It ports fork commits `8e733a7`, `6220e2e`, `672e0f2`, `bfad8e3`, `fc7af62`,
`d91270c`, `3c9ad76`, `3b07df6`, `106135d`, `9099166`, `6382f29`, `1ed8ede`,
`4cfa6f3`, `86f55d7`, `8381b10`, `c445373`, `277ccb6`, `121ca23` and
`00d5b4b`. `MainWindow.qml` adapts the fork's two-frame landing onto the
standalone `_requestListing`/`_showListing`/`_tabListingPending` flow:
folders over 500 entries are dressed and ordered once, then landed a frame
later while `paneHeld`/`_heldLanding`/`tellPane` keep the pane and scroll bar
steady; closing the find bar or returning to a tab with the same listing
keeps `window.files`, its order and its pictures when `Files.same` matches;
twin tabs reset the quiet flag; `Details.nameOrder` remembers the last eight
tabs and `Details.forget` drops forgotten lists on replacement and close;
`Selection.among` backs highlighted, cut and faded paths. `Board.qml` and
`board.js` lay big sheets near the screen first and the rest in 8 ms pieces,
with the full-height scroll bar from the first frame and `_whole()` on a
jump past the laid area. `DetailsView.qml`, `DetailsRow.qml`,
`DetailsModel.qml`, `FileDrag.qml`, `Paper.qml`, `PreviewPane.qml` and
`BesidePane.qml` draw and look up rows in turns, and `selection.js`,
`beside.js`, `conflict.js` and `drop.js` replace slow Qt maps and sets with
plain tables while preserving answers and order. `files.js` adds `Files.same`
with Node coverage. `tests/BigFolder.qml` and `tests/big-folder.sh` are new;
`tests/Tabs.qml` gains the same-listing and twin-tab checks with a picture
fixture in `tests/tabs.sh`; `tests/FileGestures.qml` gains the drag-ended
check when a dragged file leaves the list. The unrelated fork commits
`db0021f` (drive focus), `cfe92aa` (documents switch), `a7b072c` (gone drive
keys) and `374bdb0` (slow copy test) were left out, as were the backend copy,
device and delete commits; `5f267a1` was already ported in Port 2.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`) and
`RYOKU_QS=/nix/store/kjkr0psd1gq20n4n0b24q52d96x2wbap-ryofiles-qs/bin/ryofiles-qs`
(the wrapper in `wave2-env.sh` points at a runtime where `Lithic.CutClip` is
internal and fails to load `Spine.qml`): all 44 Node test files passed,
`git diff --check` and `bash -n tests/big-folder.sh tests/tabs.sh` passed, and
`tests/big-folder.sh` and `tests/tabs.sh` passed in the default and Material
dark styles. Related offscreen suites `file-gestures`, `preview-pane`,
`beside`, `live-refresh`, `conflict`, `drag-selection-actions`, `search`,
`session` and `navigation` passed. On the real Wayland display in an isolated
Material dark HOME/config/cache/runtime with disposable fixtures and the
workspace backend and QML, `BigFolder` passed in 27 s and `Tabs` passed in 8 s.
A normal isolated window listing 6,000 files also showed select-all, Details
rows, tab switching, the find bar closing back to the same big folder and End
jumping to the last tile with no QML errors. Evidence is under
`/tmp/opencode/wave3-live-handtest/` and `/tmp/opencode/wave3-live-tests.log`.
No security behavior changed, so `SECURITY.md` was not updated.

## Current state, 2026-12-28 Port 2 search

On branch `port/2-search` off `unstable` at `85df655`, the Port 2 search
work is committed locally and awaits maintainer hand testing. Nothing was
pushed.

It ports fork commits `a933d48`, `eac218e`, `040d8d1`, `9389893`, `9dbdafd`,
`562c0c6`, `e7ca837` and `5f267a1`, with the `1893c83` walker base and the
`2d2e770` guarded reread, and raises protocol 13 to 14 on both sides.
`backend/search.go`, `walk.go`, `contents.go`, `found.go` and `spindle.go`
read folders in parallel with one reader on slow disks, scan contents with
bounded workers and a 50/250 ms `found` stream, and confine the walk with
`openat2(RESOLVE_BENEATH|RESOLVE_NO_SYMLINKS)` and folder-relative
`O_NOFOLLOW` content opens. The standalone 200,000-entry visited ceiling,
invalid UTF-8 counting, `MaxSizeSet` zero-max semantics, content caps and
exact-limit truncation behavior are preserved. `trash_roots.go` carries mount
kind and source for spindle detection. `MainWindow.qml`, `Backend.qml`,
`protocol.js` and `details.js` show live results, ignore stale notices, wait
for drag or box selection to end before updating, and keep the folder's order
and avoid needless rereads when the find bar closes. `tests/Search.qml` covers
the stable order and live answer, and new tests are in
`backend/{walk,contents,found,spindle}_test.go` plus `search_test.go`.

Verification with pinned tools (`/tmp/opencode/wave2-env.sh`): `gofmt -l`,
`go vet`, focused `-race` search/walk/contents/found/spindle tests and all 44
Node test files passed. Full `go test -count=1 ./...` under `umask 022`
passed except the host-only `TestStandardFolderBehindALink` (`/mnt/data`
ambiguity); the isolation and sandbox cap tests passed. Offscreen
`tests/search.sh` passed in lithic, material and fluent light and dark;
Adwaita dark and light fail at the pre-existing line 129 style warning.
`navigation`, `session` and `file-gestures` passed; `live-refresh` and `tabs`
fail identically on untouched base `85df655`. On the real Wayland desktop in
material dark, `tests/Search.qml` passed in 19 s with isolated
HOME/config/cache/runtime and the workspace Port 2 backend and QML
(`/tmp/opencode/wave2-live-search/run-material-dark.log`), leaving real
Ryofiles config and cache untouched. A direct wire probe over 70,000
disposable files emitted `found` for request 1 at 57.9 ms (24 entries) and the
final answer at 73.8 ms (35 entries) after it.

## Current state, 2026-12-28 Port 1 test diagnostics

On branch `port/1-test-diagnostics` off `unstable` at `3902a7d`, the
test-only Port 1 work is committed above the separate `[ryoku] ryofiles:
close path and drop menus on Escape` fix. It
ports fork commits `95f1156`, `79b8236`, `7c23dbe` and `983b9e1`:
`tests/Case.qml` gives failing window tests their line, values and longest
stall; all 49 `TestCase` QML tests now extend `Case`; all 59 shell test
scripts use `set -Eeuo pipefail` with the `ERR` trap; 49 scripts copy
`Case.qml` into their scratch QML tree; `PermissionsEdit.qml` waits on
`dialog.opened`; `Recipe.qml`, `Layout.qml` and `Names.qml` wait for layout;
`open-folder.sh` names the missing log marker; `tests/speed/speed.py` is the
benchmark table from the fork; and `README.md` lists `Case.qml`.

`bash -n` passed on all 59 scripts, `diff --check` passed, and
`python3 -m py_compile tests/speed/speed.py` passed. With pinned tools and
the packaged QML wrapper, `permissions-edit.sh`, `recipe.sh`, `names.sh`
(run with `bash`, its repo mode is 100644), `update-install-type.sh` and
`file-open-with.sh` passed. A deliberate failing QML test printed
`FAILED at line 9 ... the window stood still for 2 ms at most`. A
`speed.py list1k` smoke run against a fresh backend produced a valid row.
`layout.sh` fails at `Layout.qml` `tryVerify(() => more.opened)` (line 254);
the untouched baseline at `3902a7d` fails the same way with the same log
progress, so this is pre-existing and not from Port 1.

The same install was hand-tested live on the real Wayland desktop on
2026-12-28 with the installed package `/nix/store/9q6843pz734pnynqrjs3vhc7qf620qrw-ryofiles-0.36.1`,
isolated config/cache, and disposable fixtures. The manual window listed the
fixture and its Properties dialog toggled permissions on disk; the wrapper,
backend and QML ran from the installed package. Against the packaged QML,
backend and updater with `LITHIC_DESIGN=material LITHIC_MODE=dark`,
`PermissionsEdit.qml` (with disk mode checks), `Recipe.qml` (with file/notes
checks) and `Names.qml` passed. A deliberate failing test printed
`FAILED at line 23 - deliberate live Case check - the window stood still for
376 ms at most`. `speed.py list1k --only ryofiles` produced a valid row from
the installed backend (2.4 ms median, 1000 entries). Live `Layout.qml` failed
at line 257 (`tryVerify(() => !more.visible)` after synthetic Escape) in 63 s;
the unchanged baseline test failed in the same 63 s with the same log
progress. The failure was a real UI bug: `FileContextMenu` consumed Escape in
its `Keys.onEscapePressed` handler even when no submenu was open, stopping the
host path popup and `FileDropMenu` from closing. The separate fix sets
`event.accepted = false` when `visibleSubmenu()` is null. With only that
workspace QML overlaid on the installed package, live `Layout.qml` passed at
scale 1 and 1.6, and offscreen `keyboard.sh` and `file-gestures.sh` passed.
The real Ryofiles config and cache matched the before snapshot exactly;
disposable fixtures were removed. Live logs are under
`/tmp/opencode/wave1-live-evidence/`. Nothing was pushed.

## Current state of the Ryoku fork, 2026-12-28 phone verify and cleanup

On branch `fix/phone-copy-verifying` off `unstable` at `649d888`, two
uncommitted phone-transfer fixes await maintainer hand testing. No commit or
push was made.

Phone verification now keeps one `Verifying` phase across an entire staged or
published tree check through `progress.beginVerifying`, instead of toggling
the phase around every file digest. `copyRecord.discard` continues past a
failed entry and retries transient stat, unlink, chmod and rmdir errors while
keeping identity checks and refusing replaced entries. New
`backend/transfer_stage_test.go` covers a missing child, a transient unlink,
a replaced entry and two steady verifying spans for a multi-file phone copy.

Focused Go tests and focused race tests passed, as did `go vet` and all 44
Node test files. The full plain Go suite only failed the two known host setup
checks (`/mnt/data` path ambiguity and missing pinned sandbox tools). The Nix
package check passed with pinned tools and produced
`/nix/store/zw8fxsbdg62mfqs6wd2yvmksipmszfym-ryofiles-0.36.1`. The installed
package and links were not changed. Live on the connected realme RMX3636,
that packaged backend copied a disposable 4-file folder with phase runs
`"" -> verifying -> "" -> verifying -> ""`, matching SHA-256 values and no
hidden stage. A throwaway backend with injected transient cleanup errors
cancelled a disposable 12-file copy, retried every failed unlink and rmdir,
kept the source intact and left no stage or destination. Both test folders
were deleted, the phone matched its pre-test listing, temporary probe files
from this investigation were removed, and nothing was committed or pushed.

## Current state of the Ryoku fork, 2026-12-28 release channels

The local branch `feature/release-channels` starts at the merged `unstable`
commit `3d3f0fe`. Channel preparation is uncommitted and awaits maintainer
hand testing. No version bump, release, stable promotion, branch unlock
or default-branch change was made. See the
[release guide](docs/release-channels.md) for the migration and approval steps.

`updater/CHANNEL` is embedded in the helper and shipped in the package.
Unstable builds follow numeric prereleases. Stable builds follow the
latest full release. A PR checks the target marker. Only a version bump
on unstable can publish automatically. A manual run on main with the
reviewed version prepares a draft. Verify the draft before publication.

The Go suites, isolation check, updater race tests, vet, all 44 JavaScript
files, 40 update-panel cases, packaging and simulated publishing passed.
The two conditional backend tests passed in separate configurations.
Both disposable tarballs launched. The original v0.36.1 updater installed
the new unstable fixture through a local server. The two new update paths
also matched all 216 installed files each. The final archives were rebuilt
and their SHA-256 values checked for reproducibility. The installed Nix
package is
`/nix/store/9q6843pz734pnynqrjs3vhc7qf620qrw-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`; its launcher and backend use
that package and its shipped channel marker is `unstable`.
See [the verification record](SECURITY.md#2026-12-28-release-channels).
The production workflow and public in-app upgrade still need verification.

On 2026-12-28 the live Wayland checks used disposable installs, a private
release feed and test versions. Stable and unstable rejected interrupted,
corrupt and wrong-channel downloads. Retrying and relaunching preserved
both saved tabs and the active folder. A build from the v0.36.1 tag also
recovered from an interrupted download and upgraded to unstable. Separate
runs installed the unmodified target archives. All 217 files matched each
archive after the swap and after relaunch, including the installer. The
new helpers correctly left further updates to NixOS.

[OB-044 and OB-045](FIXES.md) are fixed in the checkout and await
maintainer hand testing. Stable and unstable each reloaded once with the
Updates panel open, kept both saved tabs and the active folder, and logged
zero undefined binding or panel teardown warnings. A forced failed reload
ran one recovery restart while the surviving window could still browse.
All 16 update-panel and settings style/mode runs passed with zero warnings.
A private Wayland session without a clipboard manager can still lose a Copy
selection owned by Ryofiles across an update; the original files stay
intact. Local evidence is in
`/tmp/opencode/ryofiles-channels.DGvdSJ/fixes.3z8ekQ/` until temporary
files are cleared.

## Current state of the Ryoku fork, 2026-12-27 Open with

The maintainer approved and pushed `feature/open-with` at `79f889b`.
[PR 16](https://github.com/clem612/ryofiles/pull/16) passed the required
check and merged into `unstable` at `3d3f0fe`. Both GitHub commits have
tree `86c6fd33e93fe377249426f7cd27df9e2fcbabd8`. A separate SHA-256
comparison of the paths, modes and contents of all 628 files matched.
The local package
at `/nix/store/0hd9ijflva907ayavlv4p3z967mbq5f9-ryofiles-0.36.1` is linked through
`.nix-ryofiles` and `~/.local/bin/ryofiles`. The app menu follows the
checkout link. The store verification, packaged QML comparison, desktop
entry validation and installed launcher smoke check passed.
A normal launch from the desktop entry also opened the app on the live
session. The window process and its backend child both used this package.

For one file, the submenu and picker list its handlers with the default
first. **Other Apps...** opens the picker. Only **Show all apps** requests
the full visible catalog. Check **Always use** before **Open** to save an
eligible handler for that exact MIME type. Cancel leaves the default alone.
Reset clears a single override. Generic types and desktop recommendations
without a matching MIME declaration allow one-off launches. Keyboard
activation enters the submenu, hover keeps focus on the host, and Escape
closes one level without reopening on a stationary pointer. Create New
uses the same dispatch and no longer reads the host width back during
layout.

Protocol 13 adds `openWith`, `openWithApps`, `setOpenWithDefault` and
`clearOpenWithDefault`. The Go backend merges GIO associations and direct
XDG declarations including aliases. Each row's `eligible` flag reflects
the same declaration check used for saving. For example, this desktop
recommends Writer for JSON even though its entry lacks that type. Set and
Reset recheck the displayed `expectedContentType` before editing the user's
`mimeapps.list` atomically. The existing guarded `open` request launches
the validated `desktopId`. See [the security record](SECURITY.md#2026-12-27-open-with-a-chosen-installed-app).

Verification on 2026-12-27 passed 46 direct host checks, full backend tests
and race tests, vet, updater tests and vet, and all 44 Node test files.
The full suites used an empty private `/mnt` because this machine's
`/mnt/data/Documents` also makes the unmodified job test ambiguous.
Both optional backend cases passed separately. Open With and Create New
passed all 16 offscreen runs in the four designs, light and dark. The
Open With test uses a 480 by 560 window, checks the complete launch log
and defaults file, and reports success only after all steps finish.
The 90 repeated keyboard and hover sequences and the tabs, conflict,
drag-selection-actions, undo-redo and old-backend checks passed.

A visible Wayland run used the packaged QML and backend with an automated
test entry point, temporary home and real installed app catalog. The first
run stopped at an Escape assertion after pausing on the menu. The traced
rerun verified Escape and Enter, MKV and MP4 offering mpv and VLC, Valen
only after **Show all apps**, an unchecked disabled Writer option for JSON,
Cancel on MP4, a single real GIO launch into a test editor, and resetting
the test text default. The user's real association file stayed byte-for-byte
unchanged throughout the automated tests and initial normal launch. A later
check in the normal session found a single added Matroska default. Omitting
that line in memory reproduced the original checksum. The live selection
was left in place. Screenshots and logs are in `/tmp/opencode/ryofiles-chooser.dpdZYl/live-observe/` until
temporary files are cleared. The reported wrong video launch was not
reproduced. The tests assert the exact application and file received.

## Current state of the Ryoku fork, 2026-12-27 topic branch split

The combined branch `unstable` remains intact on the
single worktree `/home/ryoku/Projects/ryofiles-app` with all 54
port commits (48 code and tooling plus six docs-only) and the full handoff
docs. The work was also split into topic
branches for testing: `fix/search`, `fix/recovery`, `fix/transfers-trash`,
`fix/views-navigation`, `fix/devices`, `fix/previews-styles`,
`fix/selection-files`, `fix/security-protocol`, `fix/regressions` and
`feature/phone-storage` form the main dependency stack from `76a9e0a`, while
`fix/updater` and `chore/build-tooling` form a separate build/tooling stack.
The topic copies carry the code and tests with markdown handoff changes
stripped so they do not conflict across topics; the six docs-only commits
stay on the integration branch.

`feature/phone-storage` is a local branch ref at `00f476a` containing the
seven phone commits on top of the main code fixes. It has no separate
worktree; all topic branch refs share the repo with
`/home/ryoku/Projects/ryofiles-app` and can be inspected or checked out
from there. The combined `unstable` branch already contains the
work from every topic branch. On 2026-12-27, old source and backup branches,
the old stash and unreachable commits were removed, so only `unstable`
and the 12 split topic branches remain. There are no other worktrees. The
integration branch was renamed from `rebase/on-ryoku-dev-unstable-dev`, and
the split work was consolidated from the former
`ryofiles-app-rebase`/`ryofiles-app-port` worktrees into
`/home/ryoku/Projects/ryofiles-app`.

Every topic branch passed backend compile, `go vet`, the 44 Node test files
and updater Go tests. `feature/phone-storage` also passed the full backend Go
suite and offscreen `device-gvfs` and `device-polling-overlap` QML tests. The
branch table, commit ranges and verification details are in
[REBASE.md](REBASE.md). Nothing was pushed, and the installed package was not
changed by the split.

## Current state of the Ryoku fork, 2026-12-27 Rebase onto fork tip 76a9e0a

All 54 port commits were rebased onto `ryoku-dev/unstable-dev` at `76a9e0a`
and committed locally on `rebase/on-ryoku-dev-unstable-dev` at `98867c6`;
nothing was pushed. The fork adds 15 commits after `2efd426`, including
file-job name confinement, place resolution, old job event delivery and
restart recovery. The single conflict at `4e778af` in
`quickshell/Singletons/Backend.qml` kept the fork's `_jobsHeard` property
and the port's `recovered()` and `restartExhausted()` signals. All 54 patch
IDs and messages match the pre-rebase branch; no commit was dropped.

Backend Go tests (`-count=1`, `-count=1 -race` with no races, `go vet` with
`$RYOFILES_TEST_LDFLAGS`), updater Go tests and vet, all 44 Node tests, and
pinned packaging, release, archive, launcher, low-space and NixOS
transfer-storage checks passed. The 376-run offscreen QML matrix across 47
suites and all eight style/mode combinations completed with 370 passes; the
six failures were pre-existing: the two Adwaita `search` runs also failed on
the original port, and the other four passed on repeat or on baseline
builds. Private headless Weston checks passed for restart, exit recovery and
navigation, and headless Sway focus checks passed on the installed package;
source-tree and one package `live-refresh` runs had pre-existing dark-mode
timing misses that passed on repeat. The local Nix package is at
`/nix/store/m2s1g4j400y3wq8zbfb6xw2n7gh38ymz-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching the
worktree. Mixed-version checks passed both ways. A visible installed-build
test on the maintainer's native Wayland desktop with an isolated profile and
disposable fixture passed open, preview, rename, recovery, Undo and
second-launch selection; screenshots and logs are under
`/tmp/opencode/rebase-76a9e0a.4h7eat/live-pkg3/` and `live-pkg3.log`. The
test window, fixture and isolated profile were removed and the desktop was
left on workspace `ws-28`.

Pre-existing findings not fixed in the rebase are recorded as OB-040
through OB-043 in [OPEN-BUGS.md](OPEN-BUGS.md) and in
[REBASE.md](REBASE.md). `REBASE.md`, `SECURITY.md`, `CHANGELOG.md` and
`OPEN-BUGS.md` are updated. Nothing was pushed.

## Current state of the Ryoku fork, 2026-12-27 PTP and AFC coverage

PTP/gphoto2 and AFC support is committed locally as `a5080ef` on
`rebase/on-ryoku-dev-unstable-dev`; nothing was pushed. `backend/gvfs_devices.go`
and `backend/gvfs_phone_path.go` now use scheme-aware storage roots: MTP and
AFC house-arrest (`afc:host=...,port=3`) expose child storage/app rows, while
gphoto2 and ordinary AFC mounts use the mount root as the storage root.
`backend/phone_transfer.go`, `backend/transfer.go` and
`backend/move_cleanup.go` reuse verified Copy and Move for sources from
PTP/AFC, retire those move sources with guarded in-place deletion instead of
a device-side rename, and skip synthetic source metadata so local copies use
`0600` files and `0700` folders. All PTP/AFC writes are refused with the
pinned `msgPhoneWriteUnsupported` message from Copy/Move destinations,
Create New, rename and renameAll, Link, Set Permissions, text save, archive
extract/compress, shrink, Trash restore, git mutations and job plans.
Permanent deletion stays available after confirmation and refuses the mount
or storage root. PTP synthetic `store_*` roots are protected as storage roots
too, and `backend/gvfs_volumes.go` caches validated display names from
`gio mount -li` so a PTP device row shows its device name instead of its
encoded USB address.

Live PTP verification passed on a realme RMX3636 in Picture transfer mode on
2026-12-27 with the installed package: one `RMX3636` row at 223.9G across both
PTP stores, browse and refresh, Copy and Move to the computer with matching
SHA-256 and private `0600` modes, confirmed permanent delete, and every write
and mount/store-root refusal left the device unchanged. No iPhone/iPad was
available, so AFC hardware verification, write support, metadata preservation
and atomic moves remain deferred in
[docs/phone-transfer-plan.md](docs/phone-transfer-plan.md#ptp-and-afc-coverage-2026-12-27).

`backend/phone_ptp_afc_test.go` covers scheme-aware path classification,
gphoto2, ordinary AFC and AFC house-arrest Copy/Move from device, changed
source retention, mount-root and PTP store-root refusal, all guarded write
refusals and permanent deletion with root protection.
`backend/gvfs_devices_test.go` covers device rows, `gvfsPhoneHasStorageDirs`
and friendly mount labels; `backend/errors_test.go` pins the new message.
Final backend Go tests (`-count=1`, pinned flags, umask 022, 49.002s),
focused `-race` phone/GVFS/delete tests (2.945s), `go vet`, updater Go tests
and vet, and all 44 Node tests passed. `CHANGELOG.md`, `SECURITY.md`,
`REBASE.md`, `docs/known-limitations.md` and `docs/hand-test-v1.0.0.md` are
updated. Committed locally as `a5080ef`; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-27 very large payloads

The large-payload follow-up is committed locally as `f73d7a9` on
`rebase/on-ryoku-dev-unstable-dev` after `43dec97`; nothing was pushed.
`backend/operations.go` copies through a pooled 1 MiB buffer with pause and
cancellation checks between chunks, and single regular-file copies take their
total from the source stamp instead of a background `measure` walk that
reaches MTP. `backend/progress.go`, `backend/phone_transfer_verify.go`,
`backend/serve.go`, `quickshell/lib/progress.js`, `protocol.js`, `Backend.qml`,
`MainWindow.qml` and `WorkRow.qml` carry an optional `phase: "verifying"`
progress event and show **Verifying** while phone read-backs run, hiding copy
speed. Protocol 9 rose to 10 on both sides; unknown phases are ignored.
Post-publication verification and move source cleanup use the pause-aware job
context; cleanup uses `context.WithoutCancel` so a late stop cannot interrupt
it, and backend shutdown releases a paused gate so committed cleanup finishes.
`backend/large_payload_test.go` and the Node tests cover streaming, totals
past 4 GiB, phase parsing and pause during verification and cleanup.

Full backend Go tests (`-count=1`, 73.827s), focused `-race` tests, `go vet`
and all 44 Node test files passed, along with `tests/pause.sh` and
`tests/device-gvfs.sh`. The rebuilt package at
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` matches
`quickshell/` and passed the visible installed-window run on native Wayland
with the realme RMX3636 using disposable 64 MiB files: copy to phone (14.98 s,
Pause during **Verifying**), copy from phone (6.45 s, Pause held bytes) and
move from phone (15.43 s, Pause during **Verifying**, empty source). All
SHA-256 digests matched, no hidden stages remained, and both disposable
trees were removed. Evidence is `/tmp/opencode/ryofiles-large-qa/`.
`CHANGELOG.md`, `SECURITY.md`, `REBASE.md`, `POLICIES.md`,
`docs/phone-transfer-plan.md`, `docs/known-limitations.md` and
`docs/hand-test-v1.0.0.md` are updated. Committed locally as `f73d7a9`; the
microSD storage pass below followed it.

## Current state of the Ryoku fork, 2026-12-27 microSD storage

The microSD storage pass is verified locally on
`rebase/on-ryoku-dev-unstable-dev` after `f73d7a9`; nothing was pushed.
No app code changed: the existing phone path already treats every mounted
MTP storage root as its own phone storage, and GVfs reports each root's own
capacity. `backend/phone_transfer_test.go` covers Copy between internal
storage and the SD card root and Move back from it.
`backend/phone_delete_test.go` covers permanent deletion of an SD-card file
and nested folder and refuses deleting the SD card root.
`tests/DeviceGvfs.qml` requires an SD card size, SD-card path recognition
and cross-storage phone-work detection.

Full backend Go tests (`-count=1`, pinned flags, umask 022, 61.532s),
focused `-race` phone tests, `go vet`, all 44 Node test files and
`tests/device-gvfs.sh` passed. On the connected realme RMX3636 with the
microSD card mounted, the installed package at
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` listed
Internal shared storage at 223.9G and SD card at 29.1G. A real-card wire
probe against the installed backend passed all 22 disposable cases,
including transfers and moves both ways between desktop and SD card and
between internal storage and SD card, Keep Both, permanent delete of card
files and folders, and refusal to delete the SD card root. A visible
installed-window run on native Wayland passed four transfer cases and a
3-item delete through the confirmation dialog, with matching snapshots and
no new hidden stage. Evidence is `/tmp/opencode/ryofiles-sd-qa/`. The only
hidden phone folder is the pre-existing
`.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` from 25 December, left
untouched. The PTP/AFC pass above followed it; next is unplugging during an
active transfer.

## Current state of the Ryoku fork, 2026-12-27 phone transfer speed

The phone transfer speed follow-up is committed locally on
`rebase/on-ryoku-dev-unstable-dev` after `751ff87`; nothing was pushed.
`backend/transfer.go` now takes the serialized phone gate before any source,
destination or symlink check can touch MTP when either expanded endpoint is
on an MTP mount, keeping the post-resolution gate for symlinked endpoints and
releasing it once. `quickshell/MainWindow.qml` tracks active phone batches,
defers device polling, monitor scans and live listing refreshes during them,
resumes both after the last batch ends and schedules one device refresh.
`quickshell/lib/operations.js` runs phone-related batches one at a time.
`backend/phone_transfer_test.go`, `tests/DeviceGvfs.qml` and
`quickshell/lib/operations.test.mjs` cover the serialization and deferral.
The same verification model and byte/tree checks are unchanged.

Backend Go tests (`-count=1`, focused `-race` phone and transfer tests,
`go vet`), Node `operations.test.mjs` and focused QML suites (`device-gvfs`,
`device-polling-overlap`, `live-refresh`, `pause`, `conflict`) passed. The
rebuilt Nix package at
`/nix/store/g8sbkbav46mdmg0fbb09wivm7zxdfx7s-ryofiles-0.36.1` matches
`quickshell/` and passed all 12 visible installed-window transfer cases on
the realme RMX3636 with matching structure and SHA-256 digests and no new
hidden stage. The 72-file paste dropped from 338 seconds to 44.25 seconds
(about 0.61 seconds per file) and the 72-file return copy took 3.04 seconds.
Evidence is `/tmp/opencode/ryofiles-speed-qa/`. `CHANGELOG.md`,
`SECURITY.md`, `REBASE.md`, `docs/phone-transfer-plan.md`,
`docs/known-limitations.md` and `docs/hand-test-v1.0.0.md` are updated.
Awaiting maintainer hand testing; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-27

Live transfer testing on the installed package found OB-038 (phone
destination metadata and cleanup failures) and OB-039 (partial folder moves
off the phone). Both are fixed and committed locally on
`rebase/on-ryoku-dev-unstable-dev`; the maintainer approved committing after
the installed-window transfer matrix passed. Nothing was pushed. `backend/phone_transfer.go` applies an MTP endpoint
policy with phone defaults, explicit contents-only consent, no phone Replace
or symlinks, and a serialized cancellable phone gate.
`backend/copy_tree.go`, `backend/transfer.go`, `backend/move_cleanup.go` and
`backend/phone_transfer_verify.go` verify staged bytes, complete trees and
identity before publishing and before removing a Move source, clean writable
private stages without redundant `chmod`, and return validated partial
recovery details when retirement cannot finish. `quickshell/PhoneCopyDialog.qml`,
`ConflictDialog.qml`, `MainWindow.qml`, `Backend.qml` and `lib/protocol.js`
handle consent, limited phone conflicts, honest notices, clipboard retention,
no phone Undo and protocol 9. `CHANGELOG.md`, `FIXES.md`, `OPEN-BUGS.md`,
`SECURITY.md`, `docs/phone-transfer-plan.md`, `docs/known-limitations.md` and
`docs/hand-test-v1.0.0.md` are updated.

Backend Go tests (`-count=1`, `-race`, `go vet`), updater Go tests and vet,
all 44 Node tests, the 18-case installed-backend wire matrix, 36/36 repeated
real-phone stress cases and focused QML checks (`device-gvfs`, `conflict`,
`undo-redo`, `beside`, `old-backend`, `pause`) passed. The rebuilt package at
`/nix/store/1dgxpf4laybwky29mfhga9x0cflg8sdi-ryofiles-0.36.1` matches the
worktree QML and passed the visible installed-window matrix on the realme
RMX3636 (12/12 cases, all source and destination byte checks true, including
the 72-file paste and return copy, no new hidden stage). The 72-file paste
took 338 seconds in the work panel; the phone transfer speed follow-up above
reduced that to 44.25 seconds while keeping the same verification. Evidence is
`/tmp/opencode/ryofiles-phone-fix.2UEmwT/live-paste-72-fixed.png`,
`live-installed-results.json` and `live-installed.log`. See
[the repair record](docs/phone-transfer-plan.md) and
[REBASE.md](REBASE.md#phone-transfer-repair-ob-038-ob-039). Nothing was
pushed.

The `d2b3e3a` port adds `scripts/experimental-release.sh` for numbered tester
snapshots. The helper labels archives from the chosen commit, reserves a new
revision without overwriting earlier archives, and shares the normal verified
Go vendoring step. The release, package, updater and simulated publish tests
passed. A test run produced `ryofiles-0.36.1.r233.tar.gz`. Its app
built offline, launched from a disposable install on the live desktop, and
opened its test folder. See [REBASE.md](REBASE.md#featureexperimental-snapshot-helper-plan).

RF-QA-029 is ported on top of `1434841` on `rebase/on-ryoku-dev-unstable-dev`
and committed locally as `c73fc96`. The file menu and Delete key ask for
permanent confirmation on phone storage. The backend refuses Trash,
pins the phone directory and its target parent, and stops accepting cancel
once a single item's removal begins. The UI prunes successful deletions and
records no Undo. Protocol 8 retains browsing against older helpers. Go,
JavaScript, the 48 device runs and private Wayland checks passed. The Nix
package at `/nix/store/z3xsjhvsimbvqj1qbkd95w96zg61m2r9-ryofiles-0.36.1`
passed the installed launcher and a visible desktop check on realme MTP
storage using the packaged QML and backend. Cancel preserved the disposable
file. Confirmation removed the disposable file and nested folder and
preserved a control file. See [REBASE.md](REBASE.md#featurephone-storage-plan)
for the verification details.

## Current state of the Ryoku fork, 2026-12-26

Upstream `88c9db6` (show and auto-mount phone storage in Devices) is committed
locally as `1434841` on `rebase/on-ryoku-dev-unstable-dev`. It adds
`backend/gvfs_devices.go`, `backend/gvfs_volumes.go`,
`backend/gvfs_monitor.go` and their Go tests, `tests/device-gvfs.sh` and
`tests/DeviceGvfs.qml`, and adapts `backend/devices.go`,
`backend/device_actions.go`, `backend/serve.go`,
`backend/testmain_test.go`, `quickshell/MainWindow.qml`,
`quickshell/Sidebar.qml`, `quickshell/Singletons/Backend.qml`,
`quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
`quickshell/lib/devices.test.mjs`, `CHANGELOG.md`,
`docs/hand-test-v1.0.0.md` and `docs/known-limitations.md`.
`gvfs_devices.go` enumerates validated local GVfs MTP, PTP/gphoto2 and AFC
storage below the current user's runtime GVfs directory as mounted
`kind: "phone"` rows with `gvfs:` identifiers; `gvfs_volumes.go` uses pinned
`gio mount -li` and fixed-argv `gio mount -- <uri>` to discover and
auto-mount connected phone volumes while caching completeness;
`gvfs_monitor.go` keeps one bounded pinned `gio mount -o -i` monitor and
pushes exact id-0 `devicesChanged` events. Block mount, unmount and eject
still accept only `/dev/` block names and reject `gvfs:` identifiers as
`bad_path`; phone rows offer only Open in New Tab. Fork adaptations:
`Sidebar.qml` sets the phone glyph in its existing `drives` row mapping
instead of upstream's `deviceSymbols` map, `protocol.test.mjs` supplies the
fork's `free` field, and `DeviceGvfs.qml` walks `deviceRow` children, checks
`drives[].glyph` and `deviceMenuItems()`, and omits `Qt.quit()` to match the
fork test-cleanup rule. `backend/testmain_test.go` keeps the fork's temporary
state directory while disabling GVfs fixtures. `tests/DevicePollingOverlap.qml`
now writes its fixture state and delay through a synchronous `Process`, after
parallel load exposed an asynchronous `FileView.setText()` race against the
next fake `lsblk` scan. `BUG_REPORT.md` is absent and was not restored. Checks
passed on 2026-12-26: backend Go tests (`-count=1`, `-count=1 -race`, `go vet`
with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all
44 Node tests, all eight style/mode combinations of `tests/device-gvfs.sh`
offscreen, the related offscreen `devices-state`, `device-mount`,
`device-eject`, `device-boot-filter` and `device-polling-overlap` suites
across all 48 style/mode runs (zero failures), 24/24 parallel Fluent dark
`device-polling-overlap` stress runs, private headless
Weston native Wayland runs of `DeviceGvfs.qml` in `lithic/dark` and
`material/dark` for workspace and installed QML, `./nix/build-desktop.sh`
after prefetching cached dependencies from `cache.nixos.org` and rebuilding
only the four expected Ryofiles derivations, `./install.sh`, and the
installed launcher smoke launch. `.nix-ryofiles` links
`/nix/store/sl4vyf3w0wjs402qqz3x17jn22yip8qs-ryofiles-0.36.1` and packaged
QML matches `quickshell/`. On the live desktop with the connected realme
RMX3636 phone (`22d9:2764`), the installed backend probe auto-mounted
`mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/` within about 1.5 s and returned one
ready row, `Internal shared storage` at `223.9G` with
`phoneScanComplete: true`; the installed app showed the phone row and opened
its storage
(`/tmp/opencode/port-88c9db6-installed-live-probe.log`,
`/tmp/opencode/port-88c9db6-live-desktop.png`). The pre-existing
`.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` folder on the phone was left
untouched. Nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `dad9009` (cover file preservation and shared move modes) is
prepared on `rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval.
It adds `backend/transfer_permissions_test.go`, `tests/FilePreservation.qml`
and `tests/file-preservation.sh` as test-only coverage for preserved sticky
and setgid EXDEV move modes, unsupported filename warnings, display escaping,
ACL read-only guards and blocked Empty Trash. No production code, protocol or
QML behavior changed, so there is no `CHANGELOG.md` entry. `FilePreservation.qml`
waits for `main.currentPath` to reach the target folder after `main.newTab`,
matching the fork's asynchronous tab loading, and the script's optional ACL
fixture falls back to the current user or removes `acl.txt` when
`setfacl -u:65534` is refused by the host. Checks passed on 2026-12-26:
`TestMovePreservesSharedPermissions`, backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
updater Go tests and vet, all 44 Node tests, all eight style/mode combinations
of `tests/file-preservation.sh`, the related offscreen suites `conflict`,
`permissions-edit`, `search`, `undo-redo`, `file-gestures` and `names`, private
headless Weston Wayland runs of `FilePreservation.qml` in `lithic/dark` and
`material/dark` for workspace and installed QML, `./nix/build-desktop.sh
--dry-run`, `./install.sh`, and the installed launcher smoke launch.
`.nix-ryofiles` still links
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` and packaged QML
matches `quickshell/`. Live desktop testing with a disposable fixture and
isolated temporary config and cache verified the installed app listing and
ran `FilePreservation.qml` against the installed package QML and backend on
the real display; it exited on its own with `rc=0` after
`FilePreservation passed`, real `~/.config/ryofiles` and `~/.cache/ryofiles`
stayed unchanged, the fixture was removed and no process remained. A second
live run on the Material light desktop with real pointer and keyboard input
verified the skipped non-UTF-8 name warning, ACL read-only Properties hint,
search unsupported-name warning, conflict Replace preserving the old copy in
Trash, and disabled Empty Trash toolbar and menu actions with an unsupported
Trash name; a separate Material light `FilePreservation.qml` real-display run
also passed with clean isolated state. Nothing was pushed. Logs are under
`/tmp/opencode/port-dad9009-*.log`, the matrix summary at
`/tmp/opencode/port-dad9009-matrix.summary`, and live evidence at
`/tmp/opencode/port-dad9009-live-listing.png` and
`/tmp/opencode/port-dad9009-targeted-*.png`.

## Current state of the Ryoku fork, 2026-12-26

Upstream `937c0bd` (drop Qt.quit from the QML tests) is committed locally on
`rebase/on-ryoku-dev-unstable-dev` as `ccf0ae4` after maintainer approval;
nothing was pushed. It removes
all 19 `Qt.quit()` calls from the ten touched QML test files: the 13 upstream
deletions across nine tests, plus six fork-only `Qt.quit()` calls in
`tests/Session.qml` for its history, 65-tab and Unicode phases. Every
modified test now finishes its `TestCase` and exits on its own. No source,
production QML or protocol code changed, the fork's test cleanup and
silent-exit behavior stayed intact, and there is no user-visible or security
behavior change, so no `CHANGELOG.md` entry. Checks passed on 2026-12-26:
backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 44
Node tests, all ten affected suites offscreen in `lithic/dark`, and the
80-run eight-style matrix (`/tmp/opencode/port-937c0bd-matrix.summary`) with
only the pre-existing `tests/search.sh` `adwaita` `dark`/`light`
style-warning failure also seen on untouched parent `8b0600b` (the isolated
`live-refresh` `adwaita/light` rerun passed). Private headless Weston Wayland
`tests/Session.qml` (all nine phases) passed in `lithic/dark` and
`material/dark` for workspace and installed QML, and the installed launcher
smoke launch passed. `./nix/build-desktop.sh --dry-run` and
`./nix/build-desktop.sh` reported the package already built at
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` (linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
`quickshell/`, packaged backend and updater DYN PIE); `./install.sh`
completed its FHS build and wrote the desktop entry. Live hand testing of the
installed launcher on the Ryoku desktop with a disposable fixture and
isolated temporary config and cache showed `notes.txt`, `sample.png` and
`sub` through OCR with no QML errors
(`/tmp/opencode/port-937c0bd-live-listing.png`,
`/tmp/opencode/port-937c0bd-live.log`) and closed cleanly on TERM; the
changed `tests/Search.qml` ran on the real display against installed package
QML and backend and exited on its own with `rc=0` after `Search passed`
(`/tmp/opencode/port-937c0bd-live-run-search.log`). The real config and cache
stayed untouched, the fixture was removed and no process remained.

## Current state of the Ryoku fork, 2026-12-26

Upstream `2afd863` (update docs for unsupported names and ACL rules) is
committed locally on `rebase/on-ryoku-dev-unstable-dev` as `5484e61` after
maintainer approval, with targeted live test evidence recorded in `8b0600b`;
nothing was pushed. `POLICIES.md` now records filename identity and
confirmation escaping under P2,
plus staged transfers, the publication cancellation cutoff, source retirement,
recorded-entry cleanup and ACL/metadata preservation under P4. The enforcement
list was adapted to the fork's existing `transfer*_test.go`,
`copy_metadata_test.go` and `tests/transfer-storage.sh`; it does not name the
not-yet-ported `tests/file-preservation.sh`. `AGENTS.md` records the upstream
RF-QA-005 handoff without restoring `BUG_REPORT.md`, noting that the fork's
transfer rewrite and permanent conflict/history/race regressions already cover
it. No source, test or behavior changed, so there is no user-visible change
and no `CHANGELOG.md` entry. Checks passed on 2026-12-26: backend Go tests
(`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and
`umask 022`), focused transfer/ACL/name/Trash tests, updater Go tests and vet,
all 44 Node tests, offscreen `tests/names.sh`, `./nix/build-desktop.sh
--dry-run` and `./nix/build-desktop.sh` (already built at
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1`), and
`./install.sh`. Packaged QML matched `quickshell/`; both packaged binaries
remained DYN PIE. Private headless Weston Wayland `tests/Search.qml` passed in
`lithic/dark` and `material/dark` for workspace and installed QML, and the
installed launcher smoke test loaded cleanly. A live desktop check of the
installed build with isolated temporary config and cache showed the fixture
listing and search with no QML errors; screenshots and logs are
`/tmp/opencode/port-2afd863-live-{listing,search}.png` and
`/tmp/opencode/port-2afd863-live.log`. The app closed cleanly, the fixture was
removed and the real session stayed untouched. A targeted live test
(`/tmp/opencode/port-2afd863-targeted-live.sh`) then verified on the real
desktop with isolated state that a raw non-UTF-8 filename triggers the
skipped-name warning without being listed, an ACL-protected file's Properties
stays read-only with the ACL cause, Rename gives distinct titles for a literal
`L\u200b.txt` and a filename containing a real U+200B zero-width space and
renames each exactly on disk, and Trash with an unsupported name warns while
disabled toolbar and context-menu Empty Trash clicks change nothing. Screenshots
are `/tmp/opencode/port-2afd863-targeted-*.png`; the log is
`/tmp/opencode/port-2afd863-targeted.log`.

## Current state of the Ryoku fork, 2026-12-26

Upstream `3c974bb` (split packaging and add the NixOS desktop build) is
committed locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer
approval following live hand testing. `packaging/staging.sh`, `packaging/make-source.sh` and
`packaging/build-release.sh` split staging checks, pinned vendored source
construction and the offline release build, and `package.sh` builds PIE
binaries and keeps the fork's `--ask` fast path and `--` launcher arguments.
`nix/build-desktop.sh` and `nix/desktop.nix` provide the guarded NixOS desktop
build, packaging the checkout's working tree against the running generation's
Ryoku QML modules; the build keeps the checkout's locked Quickshell because the
running system's Quickshell 0.3.0 (Qt 6.11) lacks `Accessible.expanded` used by
the fork's QML, while the locked Quickshell 0.3.2 (Qt 6.12) loads cleanly.
`install.sh` on NixOS builds and links that package, and its FHS branch now
writes the upstream desktop entry categories while keeping the fork's pinned
launcher. `nix/package.nix` retains the fork's pinned tools and closure,
`--ask` wrapper, desktop `Exec` substitution and `RYOFILES_AUTOUPDATE=0`, and
adds the `qsBin` override and PIE build flags. `.github/workflows/release.yml`
publishes both the binary and source tarballs. Test and docs references:
`tests/nix-desktop.sh`, `tests/package-release.sh`, `README.md` and
`tests/licensing.sh` (adds `RYOKU_FLOCK`).

Checks passed on 2026-12-26: `tests/nix-desktop.sh`, `tests/release.sh`,
`tests/app-icon.sh`, `tests/package-release.sh`, `tests/licensing.sh` with
`RYOKU_FLOCK=$(command -v flock)`, `./nix/build-desktop.sh --dry-run` (exactly
the Quickshell wrapper and Ryofiles derivations), and `./nix/build-desktop.sh`.
The rebuilt package is
`/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` (linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
`quickshell/`), with DYN PIE backend and updater binaries. `./install.sh` also
completed its FHS build and wrote the desktop entry. Private headless Weston
Wayland runs passed in `lithic/dark` and `material/dark` for workspace and
installed QML on `tests/Search.qml`, and an installed launcher smoke launch
loaded cleanly with no QML errors
(`/tmp/opencode/port-3c974bb-wayland-installed-smoke.log`). Live hand testing
of the installed build on the Ryoku desktop with isolated temporary config,
cache and fixture confirmed the listing showed `notes.txt`, the orange/blue
`sample.png` thumbnail and `sub`, wrote a 128x96 cached PNG with expected pixel
colours, and search for `deep` found `deep.txt` with no QML errors. Screenshots
and log: `/tmp/opencode/port-3c974bb-live-{listing,search}.png` and
`/tmp/opencode/port-3c974bb-live.log`. The test app closed cleanly, the
disposable fixture was removed and the real session stayed untouched. A
targeted live test (`/tmp/opencode/port-3c974bb-targeted-live.sh`) passed the
`./nix/build-desktop.sh --dry-run` guard, confirmed packaged QML matches
`quickshell/` and packaged binaries are DYN PIE, staged a package with
`./package.sh --destdir ... --prefix /opt/ryofiles`, verified `./install.sh`
wrote only scratch-home FHS artifacts while the real launcher and desktop
entry stayed unchanged, and ran the staged package launcher on the desktop
with isolated state (packaged QML loaded, fixture listed with a 256x256
thumbnail, `deep-file` found by search, clean close and log). Evidence:
`/tmp/opencode/port-3c974bb-targeted-{listing,search}.png` and
`/tmp/opencode/port-3c974bb-targeted.log`. No functional or security
compromise was made; the only adaptation is keeping the
checkout's locked Quickshell instead of the running generation's older 0.3.0
so the fork's existing QML loads cleanly. `CHANGELOG.md`, `SECURITY.md`,
`AGENTS.md` and `REBASE.md` are updated. Committed locally; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `1b06e83` (build local binaries as PIE with trimpath) is committed
locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer approval.
`run.sh` builds `ryofiles-backend` and `ryofiles-updater` with
`-buildmode=pie -trimpath`, and `backend/ob016_test.go` checks the exact Go
arguments for both modules. The fork's `install.sh` and pinned Nix build flags
were kept as they were; only the local `run.sh` build path changed. `go test`
(`-count=1`), `go vet`, `go test -count=1 -race` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`, updater Go tests and vet, all 44 Node
tests, and all eight style and mode combinations of offscreen
`tests/launch.sh` passed. A direct build with the same flags produced DYN
(PIE) binaries for both modules with no absolute checkout path in either
binary. The Nix package was rebuilt at
`/nix/store/7n53gaip7cz2va8r7ydzfq89rkvf13iz-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. Private headless Weston Wayland runs of `Search` passed in
`lithic/dark` and `material/dark` for workspace and installed QML, and the
installed launcher smoke launch loaded cleanly. Live hand testing of the
installed build on the Ryoku desktop with isolated temporary config and cache
confirmed the fixture listing showed `notes.txt`, the orange/blue `sample.png`
thumbnail and `sub`, wrote a 128x96 cached PNG with the expected pixel
colours, and search for `deep` found `deep.txt`, with no QML errors. The test
app closed cleanly, the disposable fixture was removed and the real session
stayed untouched. A targeted live test
(`/tmp/opencode/port-1b06e83-targeted-live.sh`) launched the checkout through
`run.sh` and confirmed both rebuilt local binaries are DYN PIE with
`-buildmode=pie -trimpath` and no checkout or `/home/ryoku` path in `strings`;
the running window's backend executable was the checkout's
`backend/ryofiles-backend`, the UI listed the fixture and found `deep-local`
by search, and the app closed cleanly with a clean log. Evidence:
`/tmp/opencode/port-1b06e83-targeted-*`. No functional or security compromise
was made. There is no user-visible change, so `CHANGELOG.md` needs no entry;
`SECURITY.md`, `AGENTS.md` and `REBASE.md` are updated. Committed locally;
nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `39d54b1` (update Go toolchain and module dependencies) is committed
locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer approval.
`backend/go.mod` moves the backend to Go 1.26.0 and upgrades
`golang.org/x/sys` to v0.51.0 and `golang.org/x/image` to v0.49.0, with
matching `backend/go.sum` checksums. `updater/go.mod` remains at Go 1.25 as
upstream left it. The fork's pinned `nix/package.nix` now uses the matching
`vendorHash` `sha256-MEUaQvpi1fapdqp7DH+VQEm5+dgGyi1aJmx07A4cnPI=`. `go mod
verify`, all 44 Node tests, backend Go tests (`-count=1`, `-count=1 -race`,
`go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`) on Go 1.27.3 and Go
1.26.10, updater Go tests and vet, and offscreen `tests/thumbnail-replacement.sh`
and `tests/preview-pane.sh` passed. The Nix package built with Go 1.26.10 and
passed its backend Go and Node checks at
`/nix/store/3x6qid991xcd4rhaa1n5hj082mm59f98-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. Private headless Weston Wayland runs passed in
`lithic/dark` and `material/dark` for workspace and installed QML on
`tests/Search.qml`, and the installed launcher smoke launch loaded cleanly.
Live hand testing of the installed build on the Ryoku desktop with isolated
temporary config and cache confirmed the fixture listing showed the
`sample.png` orange/blue thumbnail, wrote a 256x192 cached PNG with the
expected pixel colours, and recursive search found the nested file, with no
QML errors. The test app closed cleanly, the disposable fixture was removed
and the real session stayed untouched. A targeted live test
(`/tmp/opencode/port-39d54b1-targeted-live.sh`) confirmed the packaged backend
reports `go1.26.10`, `golang.org/x/image v0.49.0` and
`golang.org/x/sys v0.51.0`, decoded the lossless WebP fixture to a 256x256
cached PNG with the expected orange top and blue bottom visible on the
desktop, and showed an externally created `zebra-refresh.txt` through inotify
live refresh, then closed cleanly with a clean log. Evidence:
`/tmp/opencode/port-39d54b1-targeted-*`. No functional or security compromise
was made. There is no user-visible change, so `CHANGELOG.md` needs no entry;
`SECURITY.md`, `AGENTS.md` and `REBASE.md` are updated. Committed locally;
nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `46cacf1` (share entry validation for list and search) is committed
locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer approval.
`quickshell/lib/protocol.js` adds the optional `relative` field to
`validateListResult` and reuses it inside `validateSearchResult` instead of
duplicating entry validation, while keeping the fork's `linkKind`,
`unsupportedNames`, optional `dated` modified values, protocol-skew defaults
and on-demand Trash identity (no list `originalPath`).
`quickshell/lib/protocol.test.mjs` adds a `relative` assertion. All 44 Node
tests, backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all eight
offscreen style and mode combinations of `tests/navigation.sh`, six of eight
of `tests/search.sh` (`lithic`, `material` and `fluent` in both modes;
`adwaita` dark and light fail identically on untouched parent `ca10a4d`), and
offscreen `tests/live-refresh.sh`, `tests/tabs.sh`, `tests/session.sh` and
`tests/names.sh` passed. Private headless Weston Wayland runs passed in
`lithic/dark` and `material/dark` for workspace and installed QML on
`tests/Search.qml`, and the installed launcher smoke launch loaded the
packaged configuration. The rebuilt Nix package is
`/nix/store/lvwpchd3v388lf5ifgg4hn0v76bzjg25-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. Live hand testing of the installed build on the Ryoku desktop
with isolated temporary config and cache confirmed the fixture listing and
recursive search for `report` returned `deep-report.md` and `top-report.txt`
with no QML errors. The test app closed cleanly, the disposable fixture was
removed and the previous desktop clipboard was restored. A targeted live test
(`/tmp/opencode/port-46cacf1-targeted-live.sh`) searched the fixture for
`target`, found root `root-target.txt` and nested
`alpha/beta/deep-target.txt`, and confirmed the nested result shows relative
folder `alpha/beta` in both Tiles and List, then closed cleanly with a clean
log. Evidence: `/tmp/opencode/port-46cacf1-targeted-{grid,list}.png` and
`/tmp/opencode/port-46cacf1-targeted.log`. No functional or security
compromise was made; there is no user-visible or security behavior change.
`AGENTS.md` and `REBASE.md` are updated. Committed locally; nothing was
pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `1cf7937` (keep literal escape text distinct in path display) is
committed locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer
approval. `quickshell/lib/drop.js` escapes literal backslashes and additional
invisible and bidirectional characters in `displayPath`.
`quickshell/ConflictDialog.qml` and `quickshell/TransferDialog.qml` render
source and existing/destination paths through the shared `ConfirmationPaths`
list with plain text formatting, and ConflictDialog keeps leading and
trailing spaces in a chosen Keep Both name. `quickshell/lib/drop.test.mjs`
adds the upstream escape assertions, and `tests/Conflict.qml` plus
`tests/conflict.sh` add a whitespace regression. All 44 Node tests, backend Go
tests (`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS`
and `umask 022`), updater Go tests and vet, and all eight offscreen style and
mode combinations of `tests/conflict.sh` and `tests/desktop-clipboard.sh`
passed. Private headless Weston Wayland runs passed in `lithic/dark` and
`material/dark` for workspace and installed QML on the conflict flow and a
transfer-dialog path check, and the installed launcher smoke launch loaded
the packaged configuration. The rebuilt Nix package is
`/nix/store/s3b0ps9razi0lrpmsfb5pg7k4660a3hf-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. Live hand testing of the installed build on the Ryoku desktop
with isolated temporary config and cache confirmed that ConflictDialog kept a
chosen `  spaced copy.txt  ` Keep Both name with its leading and trailing
spaces and that TransferDialog showed literal `\u202e` text and a real U+202E
filename distinctly while copying both files with exact names. The test app
closed cleanly, the disposable fixture was removed and the previous desktop
clipboard was restored. No functional or security compromise was made.
`CHANGELOG.md`, `SECURITY.md`, `AGENTS.md` and `REBASE.md` are updated.
Committed locally; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `ddc3673` (expose ACL state and block permission edits) is committed
locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer approval.
`backend/acl.go` adds `aclState`; `backend/stat.go` and `backend/model.go`
report `hasACL` and `aclUnknown`; `backend/permissions.go` refuses ACL edits
before chmod with `errUnsupported` and `msgACLProtected`, or `errOperation` and
`msgACLUnknown` when the check fails. The two pinned messages were restored in
`backend/errors.go` and `backend/errors_test.go` because the earlier `e368b3d`
fork port dropped them. `quickshell/lib/protocol.js` forwards the ACL fields,
`quickshell/lib/properties.js` keeps ACL and unknown-ACL items read-only, and
`quickshell/PropertiesDialog.qml` names the reason. New
`backend/copy_metadata_test.go` covers ACL and attribute preservation, refusal
paths, unknown versus absent status and replacement under an inherited ACL.
The fork's permission editor symlink and Trash guards remain. All eight
offscreen style and mode runs of `tests/permissions-edit.sh`, backend Go tests
(`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and
`umask 022`), updater Go tests and vet, and all 44 Node tests passed. Private
headless Weston Wayland runs passed in `lithic/dark` and `material/dark` for
workspace and installed QML with a real ACL hint, the installed backend ACL
probe passed, and the installed launcher smoke launch loaded the packaged
configuration. The rebuilt Nix package is
`/nix/store/8wvzz91c8qy742jyvl1y8nxp312ijhs9-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with packaged QML matching
`quickshell/`. No functional or security compromise was made.
`CHANGELOG.md`, `SECURITY.md`, `AGENTS.md` and `REBASE.md` are updated.
Committed locally; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

The 32 port commits have been replayed in one pass onto `ryoku-dev/unstable-dev`
at `2efd426` on branch `rebase/on-ryoku-dev-unstable-dev`; the 32nd port commit is
`d5f1bb9` (`[ryoku] ryofiles: reject non-UTF-8 names in backend paths and JSON`).
The backup branch `backup/rebase-20261226-before-fork-2efd426` is untouched and
nothing was pushed. Every conflict and resolution is recorded in
`/tmp/opencode/rebase-2efd426-conflicts.md`.

Conflict resolutions kept both fork features and ported fixes: `backend/tools.go`
keeps `gsBin` alongside `terminalExecBin`; `backend/trash.go` and
`backend/gio_command.go` combine the fork's `gioLock` `ExtraFiles` handoff with
pinned `XDG_DATA_HOME` and `runGioCommand`; the ported `openTarget` struct was
renamed `openTargetInfo` because the fork has `openTarget(ctx, path)` in
`backend/job_ask.go`; the fd-based ported `stampAt` helper became
`transferStampAt` beside the fork's job `stampAt`; the fork's on-demand Trash
identity (`stat`/`statPaths`) remains, with `backend/trash_data_home_test.go`,
`backend/filename_identity_test.go` and `tests/DragSelectionActions.qml`
adapted to it; fork file jobs, recipes, shelves, drawer, mount Trash discovery
and multi-step history operations were kept intact. The adapted
`tests/DragSelectionActions.qml` was folded into the drag-selection port
(`83fbe75`) so the branch has exactly 32 port commits and a clean tree.

Verification on the rebased tree passed: backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
updater Go tests and vet, all 44 Node test files, and the offscreen QML suite
(`search`, `live-refresh`, `navigation`, `tabs`, `session`, `undo-redo`,
`conflict`, `kept`, `desktop-clipboard`, `permissions-edit`, `file-creation`,
`preview-pane`, `home`, `layout`, `settings-and-menu`, `double-click-open`,
`keyboard`, `devices-state`, `device-polling-overlap`, `device-boot-filter`,
`device-mount`, `device-eject`, `backend-exit-recovery`, `backend-restart`,
`beside`, `closing`, `ctrl-wheel-zoom`, `file-gestures`, `icon-fallback`,
`job`, `names`, `old-backend`, `pause`, `recipe`, `scroll`, `shelf`,
`slow-trash`, `space`, `app-icon`, `disk`, `git`, `launch`, `text-editor`,
`thumbnail-replacement`, `update-install-type` and `drag-selection-actions`,
including all eight style and mode combinations for the UI-heavy suites).
`tests/release.sh` passed; `tests/archive.sh` passed with pinned `bsdtar`;
`tests/transfer-storage.sh` passed with its NixOS branch forced under pinned
tools because this host has no `/etc/NIXOS`. `tests/style-gate.sh` fails at
`lithic dark` identically on untouched `2efd426` because its isolated home
lacks `langs.json` for the Arabic mirroring fixture, so it is a pre-existing
test gap, not a rebase regression. `tests/licensing.sh` and
`tests/open-folder.sh` hit the missing `/usr/bin/flock` through their FHS
branch. After the rebase, the Nix package was rebuilt at
`/nix/store/azis4yiqnmzxkkwqgmmf5ankih6fdfyc-ryofiles-0.36.1` (linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`; packaged QML matches `quickshell/`
with `diff -rq`). Installed backend probes passed for empty-file opening and
UTF-8 path identity. Private headless Weston Wayland runs passed for the
installed launcher smoke launch, `double-click-open` and `live-refresh` in
both workspace and installed QML in `lithic/dark` and `material/dark`, and
installed `drag-selection-actions` in both designs with direct action calls
for the four shortcut presses because headless Weston does not activate
windows (offscreen keeps the shortcut checks). `CHANGELOG.md`, `SECURITY.md`,
`AGENTS.md` and `REBASE.md` are updated. The source `fix/bug-findings`
worktree is clean after committing RF-QA-028 locally at `d93dd15`; the focused
`quickshell/lib/files.test.mjs` and `tests/double-click-open.sh` passed there,
and `REBASE.md` records the updated branch table and source commit. Nothing was
pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `88e1adf` (reject non-UTF-8 names in backend paths and JSON) is
committed locally on `rebase/on-ryoku-dev-unstable-dev`; maintainer hand
testing is pending. `backend/json_unicode.go` adds `unmarshalIdentityJSON`,
which validates raw UTF-8 and rejects unpaired UTF-16 surrogate escapes after
`encoding/json` parsing, and `parseRequest` plus the `lsblk` JSON parsers use
it. `backend/paths.go` rejects invalid UTF-8 before and after path resolution
while keeping the fork's existing U+FFFD refusal; `backend/operations.go`
validates new names and resolved source directories; `backend/stat.go` drops
invalid UTF-8 symlink targets; `backend/thumbnails.go` and
`backend/userdirs.go` reject invalid UTF-8 cache and home paths;
`backend/trash_info.go` refuses invalid UTF-8 Trash original paths;
`backend/watch.go` filters invalid UTF-8 event names; `backend/devices.go`
decodes the first rune when capitalizing mount names. New
`backend/filename_identity_test.go` and `backend/json_unicode_test.go` cover
the behavior; the listing test uses the fork's `listDir(dir, false)` signature
and the Trash restore assertion expects the fork's existing `errBadPath` /
`msgUnreadableName` guard for U+FFFD paths. `BUG_REPORT.md` stays absent. All
backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 43
Node tests, offscreen QML tests (`navigation`, `search`, `live-refresh`,
`undo-redo`, `desktop-clipboard`, `names`, `file-creation`, `device-mount`),
and private headless Weston Wayland runs of `tests/live-refresh.sh` in
`lithic/dark` and `material/dark` for workspace and installed QML passed. The
rebuilt Nix package is
`/nix/store/cash5bxr2mhy0npwdffsn5nck49nkp34-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with the desktop entry targeting
that launcher. Its installed backend passed a wire probe for valid Unicode
listing, skipped invalid names, raw invalid UTF-8 and unpaired surrogate
rejection, and valid surrogate pairs, and the installed launcher smoke launch
loaded the packaged configuration. No functional or security compromise was
made. `CHANGELOG.md`, `SECURITY.md`, `AGENTS.md` and `REBASE.md` are updated.
Committed locally; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `9eb8dae` (open empty files with desktop handlers) is committed
locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer approval and
no functional compromise. `backend/operations.go` accepts the
zero-byte probe as a regular file while keeping the fork's desktop-entry and
GIO guards, and the new `backend/open_app.go`, `backend/mime_glob.go`,
`backend/xdg_data.go` and `backend/gio_command.go` implement the
`application/x-zerosize` handler preference, bounded shared-mime-info
extension fallback, validated desktop lookup, fixed-argv `gio launch`, pinned
`xdg-terminal-exec` `PATH` handling, bounded stderr capture and pinned open
messages (`msgNoDefaultApp`, `msgOpenAppMissing`, `msgOpenTerminal`,
`msgOpenFailed`). `nix/package.nix` pins `xdg-terminal-exec`; `tools.go` adds
`terminalExecBin`; `trash.go` routes GIO calls through `runGioCommand`;
`docs/known-limitations.md` is updated. The fork already opens regular and
empty files by double-click through `MainWindow.activateEntry`, so upstream's
`Files.activates(kind)` gate fix from RF-QA-028 was not needed and was not
added. That source work is preserved as local commit `d93dd15` on
`fix/bug-findings`; its focused Node test and `tests/double-click-open.sh`
passed before the commit, and it awaits maintainer hand testing there. The
adapted `tests/DoubleClickOpen.qml` and
`tests/double-click-open.sh` cover the guarded open path with
`Config.setOpenHere(false)` in List, Grid, Details, modifier double-clicks,
folders, folder links and file links. `tests/keyboard.sh` now uses a non-empty
`notes.txt` so its mock `gio open` test does not enter the zero-size handler
path. `BUG_REPORT.md` stays absent. All backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
updater Go tests and vet, all 43 Node tests, all eight style/mode offscreen
runs of `tests/double-click-open.sh`, and the broader offscreen QML batch
(including `keyboard` after the fixture change) passed; `archive.sh` could not
run because `bsdtar` is not installed. Private headless Weston Wayland runs
passed in `lithic/dark` and `material/dark` for workspace and installed QML,
the installed backend wire probe opened empty and non-empty files through the
configured fixtures, and the installed launcher smoke launch loaded the
packaged configuration. The rebuilt Nix package is
`/nix/store/bbz39hnk25wrm36fpjkxw9q2cjafji8m-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, with the desktop entry targeting
that launcher. No functional or security compromise was made.
`CHANGELOG.md`, `docs/known-limitations.md`, `SECURITY.md` and `REBASE.md` are
updated. Committed locally; nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `e745941` (act on every drag-selected item) is committed locally on
`rebase/on-ryoku-dev-unstable-dev` after maintainer approval and no functional
compromise.
`quickshell/lib/selection.js` adds bounded `toArray` copying and uses it in
`toggle`, `range`, `pick`, `all`, `visibleOnly` and `inBox`;
`clipboard.js`, `drop.js`, `conflict.js` and `operations.js` accept array-like
QML lists; `MainWindow.qml`, `BesidePane.qml`, `FileDrag.qml`,
`FileDropMenu.qml` and `TransferDialog.qml` normalize path lists at QML
boundaries, including the fork's shelf, recipe, preview, rename, permission and
side-by-side paths. New `tests/DragSelectionActions.qml` and
`tests/drag-selection-actions.sh` are adapted to the fork layouts and one-disk
drag-drop move; `BUG_REPORT.md` stays absent. All 43 Node tests, backend Go
tests (`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and
`umask 022`), updater Go tests and vet, all eight style/mode combinations of
`tests/drag-selection-actions.sh`, and offscreen QML tests (`file-gestures`,
`conflict`, `undo-redo`, `desktop-clipboard`, `permissions-edit`, `beside`,
`shelf`, `space`, `recipe`, `preview-pane`, `session`, `tabs`, `navigation`,
`kept`, `names`, `live-refresh`) passed. Private headless Weston Wayland runs
of `tests/DragSelectionActions.qml` for workspace and installed files in
`lithic/dark` and `material/dark`, and an installed launcher smoke launch
passed; the private Wayland harness substituted direct action calls for the
four shortcut key presses because headless Weston does not activate windows,
while the offscreen run kept the shortcut checks. The rebuilt package is
`/nix/store/in1kxck5764avyjzpa7ks96pqxn8bxa1-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`, and the desktop entry targets that
launcher. No functional or security compromise was made. `CHANGELOG.md`,
`POLICIES.md`, `SECURITY.md` and `REBASE.md` are updated. Committed locally;
nothing was pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `6f5b504` (distinguish package-managed updates from opt-out) is
committed locally on `rebase/on-ryoku-dev-unstable-dev` after maintainer
approval and no functional compromise.
`updater/info.go` adds the local `info` command, `Updater.qml` classifies the
install before any poll and keeps package-managed copies, NixOS installs and
`RYOFILES_AUTOUPDATE=0` off the network while older helpers fall back to the
previous startup behavior, and `SettingsWindow.qml` shows "Package managed"
with package-manager guidance versus "Opted out". `quickshell/lib/update.js`
adds `validateInfoResult` while preserving the fork's `reloads()` handling.
`tests/UpdateInstallType.qml` is adapted to the fork's lazy Settings window
(`main.openSettings(2)` and `main.settingsWindow`). Updater Go tests
(`-count=1`, `-count=1 -race`) and vet, backend Go tests (`-count=1`,
`-count=1 -race`) and vet with `$RYOFILES_TEST_LDFLAGS` and `umask 022`, all
43 Node tests, all eight style/mode combinations of
`tests/update-install-type.sh`, `tests/settings-and-menu.sh` and
`tests/session.sh`, private headless Weston Wayland checks for workspace and
installed files in `lithic/dark` and `material/dark`, and an installed launcher
smoke launch passed. The rebuilt package is
`/nix/store/zv2bbgzvjvvsa41xph5xrw22vpyi1naq-ryofiles-0.36.1`, linked from
`.nix-ryofiles` and `~/.local/bin/ryofiles`; its installed helper classifies
itself as `system_install` locally. `CHANGELOG.md`, `POLICIES.md`,
`SECURITY.md` and `REBASE.md` are updated; `BUG_REPORT.md` stays absent.
Committed locally; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

The installed build also includes a separate follow-up to `1a23a0f`,
committed locally on `rebase/on-ryoku-dev-unstable-dev`. That port could leave
Home empty when a visible thumbnail took priority over a folder cover.
`Backend.qml` now transfers the waiting callbacks with the request, and cache
refresh and clearing discard deleted image paths. The regression test failed
before the fix. See the
[Home and preview follow-up](REBASE.md#home-and-preview-follow-up-2026-12-26)
for the installed build and checks.

The local zoom port was approved and committed as `8e99627`, and upstream
`8d0be1d` (RF-QA-022) is committed locally as `26d6eb8`. Nothing was pushed.
The original fork already draws folder covers, text pages and thumbnails.
Only the shortcut badges and temporary drag images were empty with a minimal
theme. The shared icon resolver now uses three bundled SVGs as a last resort.
Both preview components remain unchanged.

`tests/icon-fallback.sh` failed on `8e99627` and passed in all eight style and
mode combinations on source and installed files, offscreen and on private
Wayland. The installed launcher opened the verified package. The backend,
race, isolation, updater, vet and 43 Node tests passed. See the
[`8d0be1d` entry in Wave D](REBASE.md#wave-d-previews-zoom-icons-updates-drag-selection-and-opening-files)
for the package and logs. The style gate passed with the test language
index. The two older test updates for the directory watch signal and the
Trash confirmation path list are a separate local change. The next upstream
change is `6f5b504`.

## Current state of the Ryoku fork, 2026-12-26

Upstream `ef3ef32` (zoom with Ctrl+wheel in long folders) is ported on
`rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval.
`quickshell/DetailsView.qml` adds `sizeWheelEnabled`, a `sizeWheel` signal and
a Ctrl+wheel `WheelHandler` on its scrolling `ListView`, wired in
`quickshell/MainWindow.qml` to the shared `listingPane.applySizeWheelDelta`
while keeping the existing listing-pane handler as fallback. A pre-port probe
confirmed the fork's custom `Board` (`Flickable`) already forwards Ctrl+wheel
in List, Grid and Days to that handler, so only Details needed the in-view
handler and the Board and Stage edits were dropped. New
`tests/CtrlWheelZoom.qml` and `tests/ctrl-wheel-zoom.sh` cover top, middle and
bottom positions, both directions, ordinary scrolling, the seven-step limits
and the one-item control across all four fork layouts, adapted to the `Config`
layout constants. `CHANGELOG.md`, `SECURITY.md` and `REBASE.md` are updated;
`BUG_REPORT.md` stays absent.

Verified with backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 42
Node test files, all eight style/mode combinations of
`tests/ctrl-wheel-zoom.sh` and `tests/scroll.sh`, and default
`tests/preview-pane.sh`, `tests/tabs.sh`, `tests/navigation.sh` and
`tests/settings-and-menu.sh`. The base commit fails the Details layout check
and passes List, Grid and Days; `tests/file-gestures.sh` fails at "Checking
layout 1" on both base and this change (pre-existing). Private headless Weston
Wayland runs of `tests/CtrlWheelZoom.qml` in `lithic/dark` and `material/dark`
passed for both workspace and installed files, plus an installed launcher
smoke launch. `./install.sh` rebuilt workspace binaries and the desktop entry;
`nix build "path:$PWD#ryofiles" --out-link .nix-ryofiles` built
`/nix/store/1nfglgaa4m7sjrzpjxy4jlqjg42xdyy0-ryofiles-0.36.1`. Uncommitted;
nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `a9575fe` (refresh previews when a file is replaced) is ported on
`rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval.
`backend/thumbnails.go` keys and validates cached previews with the full source
stat identity (size, nanosecond mtime and ctime, device and inode), rejects
legacy metadata without it, and invalidates every cached size for a refreshed
source. `quickshell/lib/urls.js` adds `versionedFileUrl`; `Backend.qml` tracks
per-key revisions and a reset epoch, keeps the fork's view-size cache and
fallback paths, delivers `(file, version)`, and emits explicit invalidation and
reset signals so listing tiles reload even when live refresh keeps identical
row metadata. `PreviewPane.qml` and `FilePreview.qml` load versioned URLs, and
`MainWindow.qml` reloads the open preview pane when Settings refreshes a
preview or clears the cache. `tests/thumbnail-replacement.sh` and
`tests/ThumbnailReplacement.qml` are adapted to the fork harness and cover
rendered pixels in the preview pane and listing tile for live replacement,
menu refresh, fresh process, individual refresh at the same cache path, cache
clear, reselection, the later-timestamp control and a same-path cached image
probe. `CHANGELOG.md`, `SECURITY.md`, `POLICIES.md`, `README.md` and `REBASE.md`
are updated; `BUG_REPORT.md` stays absent.

Verified with `gofmt`, focused and full backend Go tests (`-count=1`,
`-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
updater Go tests and vet, all 42 Node test files, all eight style/mode
combinations of `tests/thumbnail-replacement.sh`, and `tests/preview-pane.sh`,
`tests/settings-and-menu.sh`, `tests/live-refresh.sh` across all eight
style/mode combinations, plus `tests/tabs.sh`, `tests/navigation.sh`,
`tests/session.sh` and `tests/search.sh`. `./install.sh` rebuilt the workspace
binaries and desktop entry; `nix build "path:$PWD#ryofiles" --out-link
.nix-ryofiles` built
`/nix/store/icchvb78wfj9z5ya0pda0jvrnblxprpd-ryofiles-0.36.1`. Private headless
Weston Wayland runs of `tests/ThumbnailReplacement.qml` in `lithic/dark` and
`material/dark` passed for both workspace and installed files, plus an
installed `.nix-ryofiles/bin/ryofiles` smoke launch. Uncommitted; nothing
pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `b5aef7f` (hide /boot and /efi partitions from Devices) is ported on
`rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval. A pre-port
probe confirmed the fork did not already cover generic ext4 `/boot` or `/efi`
mounts, XBOOTLDR partitions, or removable drives carrying a hidden `/boot`
partition. `backend/devices.go` adds `bootMount(mount)` for `/boot`, `/efi` and
descendants (reused by `systemMount`), adds GPT XBOOTLDR and MBR `0xea` to
`bootPartition`, and excludes mounted boot mountpoints in `devicesFromTree`
while keeping the fork's `Free` (`FSAVAIL`) field, identity fields, and
multi-subvolume root `/` handling. `backend/device_actions.go` checks every
partition on the target removable drive in `ejectDeviceExpected` and refuses a
hidden system mount with `device_system_mount` before calling `udisksctl`,
while keeping `deviceActionMu`, `deviceExpected` validation, and
`removedMounts`. `backend/devices_test.go`, `backend/device_actions_test.go`,
new `tests/DeviceBootFilter.qml`, and `tests/device-boot-filter.sh` cover the
filter and safety checks; `POLICIES.md`, `CHANGELOG.md`, and `SECURITY.md` are
updated; `BUG_REPORT.md` stays absent.

Verified with `gofmt`, backend Go tests (`-count=1`, `-count=1 -race`,
`go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and
vet, all 42 Node test files, all eight offscreen style/mode runs of
`tests/device-boot-filter.sh`, and `tests/device-polling-overlap.sh`,
`tests/device-mount.sh`, `tests/devices-state.sh`, `tests/device-eject.sh`,
`tests/tabs.sh`, and `tests/navigation.sh`. `./install.sh` rebuilt the
workspace binaries and desktop entry; because this checkout lacks `/etc/NIXOS`,
`nix build "path:$PWD#ryofiles" --out-link .nix-ryofiles` rebuilt the package at
`/nix/store/2g9vqfbz72b6y0a7yr8apj5afr17n5ww-ryofiles-0.36.1` (`diff -rq`
matching `quickshell/`). Private headless Weston Wayland runs of
`tests/DeviceBootFilter.qml` in `lithic/dark` and `material/dark` passed for
both workspace and installed files, plus an installed
`.nix-ryofiles/bin/ryofiles` smoke launch. Uncommitted; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `d2036ed` (queue and revalidate device actions during polling) is
ported on `rebase/on-ryoku-dev-unstable-dev` and awaits maintainer approval.
`backend/devices.go` exposes `fsType`, `uuid`, `partUuid`, and `serial` from
`lsblk` while keeping the fork's `free` (`FSAVAIL`) field. `backend/protocol.go`
adds `DeviceIdentity` (`deviceExpected`), `backend/errors.go` adds
`errDeviceChanged`/`msgDeviceChanged`, `backend/handler.go` routes mount/unmount/eject
through `wrapDeviceActionReply`, and `backend/device_actions.go` serializes
device actions under `deviceActionMu`, validates `deviceExpected` against the
live block tree (preserving the root-mount check on eject), and returns
`device_changed`/`device_not_found` with the refreshed `devices` inventory on
error replies (`keepResultOnError`). `quickshell/lib/protocol.js`,
`quickshell/lib/devices.js`, `quickshell/Singletons/Backend.qml`,
`quickshell/Sidebar.qml`, and `quickshell/MainWindow.qml` split
`devicesScanning` from `deviceActionBusy`, queue overlapping actions during a
scan to revalidate via `Devices.revalidateAction`, sync open confirmations and
`deviceMenu` via `Devices.sameIdentity`, show pending refresh notes in
`mountConfirm`/`ejectConfirm`, keep post-mount `keepNotice` navigation, and
preserve the fork's paused-work unmount/eject notices. `POLICIES.md`,
`CHANGELOG.md`, `SECURITY.md`, `backend/devices_test.go`,
`backend/errors_test.go`, `backend/device_actions_test.go`,
`quickshell/lib/devices.test.mjs`, `quickshell/lib/protocol.test.mjs`,
`tests/DevicePollingOverlap.qml`, and `tests/device-polling-overlap.sh` are
updated; `BUG_REPORT.md` stays absent.

Verified with `gofmt`, `backend` (`go vet`, `-count=1`, `-count=1 -race` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`) and `updater` (`go vet`, `-count=1`)
Go suites, all 42 Node test files, all eight offscreen style/mode runs of
`tests/device-polling-overlap.sh`, `tests/device-mount.sh`,
`tests/devices-state.sh`, `tests/device-eject.sh`, `tests/pause.sh`, and
`tests/tabs.sh`, `./install.sh` at
`/nix/store/s9g3jy9spa7hlhyhid727pq652b98hsg-ryofiles-0.36.1` (`diff -rq`
matching `quickshell/`), and private headless Weston Wayland runs of
`tests/DevicePollingOverlap.qml` in `lithic/dark` and `material/dark` for both
workspace and installed files plus an installed `.nix-ryofiles/bin/ryofiles`
smoke launch. Uncommitted; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `15b66b2` (close sibling partitions and stale tabs on eject) is
ported using Option A on `rebase/on-ryoku-dev-unstable-dev` and awaits
maintainer approval. `backend/device_actions.go` and `backend/devices.go`
collect every non-root mount point on an unmounted partition or ejected drive
into `DeviceActionResult.RemovedMounts`, with unit tests in
`backend/device_actions_test.go`. `quickshell/lib/protocol.js` validates
optional `removedMounts`, and `quickshell/lib/devices.js` adds mount-path
matching plus a Policy P3 pre/post inventory diff fallback for older backends.
`quickshell/MainWindow.qml` adds `activeTabUnavailable`, per-tab
`unavailable`, `_handleRemovedMounts` (navigating affected active tabs Home,
discarding pending navigations into detached mounts, clearing and marking
affected inactive tabs unavailable, and recovering tabs on remount), and
disables creation, search, drops, and paste on unavailable tabs while
preserving `atBeside`/`workPath` actions, `searchPlace`, `leftSearch`,
`stage.turn`/`stage.land`, and paused-work eject guards. `quickshell/Spine.qml`
renders unavailable tab state (`opacity`, ink, accessible name, and drop guard)
in the fork's tab strip instead of restoring `TabBar.qml`. `POLICIES.md`,
`CHANGELOG.md`, `quickshell/lib/devices.test.mjs`,
`quickshell/lib/protocol.test.mjs`, `tests/DeviceEject.qml`, and
`tests/device-eject.sh` are updated and verified; `BUG_REPORT.md` stays absent.

Verified with `gofmt`, `backend` (`go vet`, `-count=1`, `-count=1 -race` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`) and `updater` (`go vet`, `-count=1`)
Go suites, all 42 Node test files, all eight offscreen style/mode runs of
`tests/device-eject.sh`, `tests/device-mount.sh`, `tests/devices-state.sh`,
`tests/tabs.sh`, and `tests/navigation.sh`, `./install.sh` at
`/nix/store/z8klc2lx01qdd3lks4pch81mmj5h9m4p-ryofiles-0.36.1` (`diff -rq`
matching `quickshell/`), and private headless Weston Wayland runs of
`tests/DeviceEject.qml` in `lithic/dark` and `material/dark` for both workspace
and installed files plus an installed `.nix-ryofiles/bin/ryofiles` smoke
launch. Also verified live on real plugged-in USB hardware (`/dev/sdb` multi-partition
`Ventoy` + `VTOYEFI` and `/dev/sdc` `PASSPORT`) against the installed
`.nix-ryofiles` build in private Weston Wayland (`material/dark`): mounting all
three partitions, unmounting `Ventoy` while keeping sibling `VTOYEFI` active,
remounting/recovering `Ventoy`, ejecting `/dev/sdb` (moving active `VTOYEFI`
Home and marking inactive `Ventoy` unavailable while keeping `PASSPORT` intact),
and ejecting `/dev/sdc` (`PASSPORT`). Uncommitted; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `c653a9b` (replace sample disks with honest device states) is ported
using Option A on `rebase/on-ryoku-dev-unstable-dev` and awaits maintainer
approval. `quickshell/lib/devices.js` tracks `loading`, `empty`, `ready`,
`unavailable`, and `stale` device states without falling back to sample drives.
`quickshell/MainWindow.qml` applies `_applyDevicesSuccess` and
`_applyDevicesFailure`, keeps the `4cc53b7` `JSON.stringify` equality guard so
2-second polling does not rebuild the rail, prevents `onFailed` from
overwriting device notices with generic errors, closes open confirmation dialogs
and disables `letGoDisk` and device actions when `devicesStale` is true, and
preserves the fork's paused-work messages. `quickshell/Sidebar.qml` keeps the
fork's `RailGroup`/`RailButton` icon rail and `Network` (`/mnt`) shortcut,
renders honest `devicesStatusRow` and dimmed stale `deviceRow` entries with
explicit status glyphs, skips disabled rows in `step()`, and disables clicks,
menus, drops, and keyboard menu actions when stale. `POLICIES.md`,
`CHANGELOG.md`, `quickshell/lib/devices.test.mjs`, `tests/DeviceMount.qml`,
`tests/DevicesState.qml`, and `tests/devices-state.sh` are updated and adapted
to the icon rail; `quickshell/nav/TreeRow.qml` and `BUG_REPORT.md` stay
absent.

Verified with `backend` (`go vet`, `-count=1`, `-count=1 -race` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`) and `updater` (`go vet`, `-count=1`)
Go suites, all 42 Node test files, all eight offscreen style/mode runs of
`tests/devices-state.sh` and `tests/device-mount.sh`, `tests/keyboard.sh` and
`tests/tabs.sh`, `./install.sh` at
`/nix/store/xldi27g0q911dhbdvs0k5dsn2cz0hh0n-ryofiles-0.36.1` (`diff -rq`
matching `quickshell/`), and private headless Weston Wayland runs of
`tests/DevicesState.qml` and `tests/DeviceMount.qml` in `lithic/dark` and
`material/dark` for both workspace and installed files plus an installed
`.nix-ryofiles/bin/ryofiles` smoke launch. Uncommitted; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `7695c97` (preserve active tab, history, and UTF-8 budget) is ported
using Option A on `rebase/on-ryoku-dev-unstable-dev` and awaits maintainer
approval. `quickshell/lib/session.js` measures serialized and parsed session
size with `utf8Bytes` under the 256 KiB cap, centers `normalizeHistory` around
`historyIndex` (100 entries) and `collectTabs` around `activeTabId` (64 tabs),
and trims selections, search state (clearing `searchPlace` alongside
`searchActive` and `searchFilters`), history depth, and distant inactive tabs
in order while keeping the fork's `searchPlace`, `workspace` ID, `fromDoc`,
`snapshot`, and workspace/shelf helpers intact. `quickshell/lib/session.test.mjs`,
`tests/Session.qml`, and `tests/session.sh` cover the centered history window,
65-tab active window, UTF-8 byte budget, and `searchPlace`/`workspace`
preservation during trimming.

Verified after the final code edit with `backend` (`go vet`, `-count=1`,
`-count=1 -race` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`) and `updater`
(`go vet`, `-count=1`) Go suites, all 41 Node test files, all eight offscreen
style/mode runs of `tests/session.sh`, `tests/tabs.sh`, `tests/navigation.sh`,
`tests/search.sh`, and `tests/kept.sh`, `./install.sh` at
`/nix/store/vwcy75l6jlhz65rdmkqvfcn0wkg6wwym-ryofiles-0.36.1` (`diff -rq`
matching `quickshell/`), and private headless Weston Wayland checks across all
nine phases of `tests/Session.qml` in `lithic/dark` and `material/dark` for both
workspace and installed files (`unicode_save` wrote 245,390 bytes) plus an
installed `.nix-ryofiles/bin/ryofiles` smoke launch. Uncommitted; nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Upstream `6427be3` (reattach directory watches after moves or deletion) is
ported and verified on `rebase/on-ryoku-dev-unstable-dev`. `backend/watch.go`
separates `IN_Q_OVERFLOW` from self-delete, self-move, unmount, and
`IN_IGNORED` events, emits `lost` with monotonic `watchId` and `beside` flags,
and stops the watcher goroutine so a moved-aside inode no longer emits events
for the old path. `backend/serve.go` serializes `watchDir`, `unwatchDir`, and
`watchBeside` on a dedicated `watches` worker and tags `beside` events on the
shared `dirChanged` stream. `quickshell/lib/protocol.js`,
`quickshell/Singletons/Backend.qml`, `quickshell/BesidePane.qml`, and
`quickshell/MainWindow.qml` invalidate lost or non-navigation failed watches
while ignoring stale `lost` events during pending `syncWatch` replacements,
preserve active watches during failed child visits and fork `_stepUp`
navigation, keep `BesidePane` and `MainWindow` sharing `dirChanged` without
cross-pane watch interference, and force watch reattachment on manual Refresh
(F5) including against backends without watch IDs.

Verified with `gofmt`, `backend` (`-count=1`, `-race`, `go vet`) and
`updater` (`-count=1`, `go vet`) Go suites, all 41 Node test files, all eight
offscreen style/mode runs of `tests/live-refresh.sh`, `tests/navigation.sh`,
`tests/backend-restart.sh`, and `tests/search.sh`, private headless Weston
Wayland (`tests/LiveRefresh.qml` across both workspace and installed files in
`lithic/dark` and `material/dark`), and `./install.sh` at
`/nix/store/gpjx5cjcm4kvcvlgpv25zl2pqifz8l3z-ryofiles-0.36.1` with a
launcher smoke check. Nothing pushed.

## Current state of the Ryoku fork, 2026-12-26

Preview now uses the same singular and plural labels for partial and
complete counts. A partial count keeps both numbers and the word “counted”.
The prior test expected “1 files”. The expanded Preview test checks four
combinations with real unreadable subfolders, along with empty, complete
and fully unreadable folders.

Backend and updater Go tests and vet, all 41 Node test files and all eight
offscreen Preview style and mode combinations passed. In Material and
Lithic dark, both source and installed files passed the full Preview test
under headless Sway and the folder count checks under headless Weston.
Weston did not activate the window for the full keyboard test. The launcher
opened the rebuilt package in private Wayland. The maintainer approved
the fix after checking “1 file, 0 folders counted” and “2 files, 1 folder
counted” in the installed app.

## Current state of the Ryoku fork, 2026-12-26

The Home follow-up to `7cc609b` is complete on
`rebase/on-ryoku-dev-unstable-dev`. Home ranks folders by readable bytes
and keeps up to four positive totals. Partial results show an unrounded
lower bound, with the cause available on hover and in the compact caption.
A failed request no longer stops the scan of later folders.

The Go suites and vet, backend race tests, all 41 Node files and all eight
style and mode combinations of `tests/home.sh` passed. Its two fixtures
run in both directions using a test language index. The isolated style
gate needs the same language index via `RYOKU_I18N_DIR` in its QML launcher.
The chart passed under private Weston in Lithic and Material dark in both
directions using source and installed files. The installed launcher at
`/nix/store/zk4rgsbm8zmq0aph6ggzkg9ixphyaf7d-ryofiles-0.36.1` passed its
smoke check. The directory watch port `6427be3` remains separate.

## Current state of the Ryoku fork, 2026-12-25

Upstream `c60207b` (keep failed folders out of navigation history) is ported
in the working tree on `rebase/on-ryoku-dev-unstable-dev` and awaits maintainer
hand testing before commit. `quickshell/MainWindow.qml` commits navigation
history updates and `historyIndex` inside `_showListing` only after `listDir`
or `listTrash` succeeds, adds `_takeListing`, `_discardListing`,
`_showListingError`, `_tabListingErrors`, `_noticeFromListing`, `stepHistory`,
`historyForListing`, `emptyTabView`, and deferred `refreshAfterFailure`, and
discards late replies from superseded or closed tabs while preserving all fork
navigation features (`leftSearch`, `stage.turn`/`stage.land`, `arrival`
selection across `showFile`/`goUp`/`climbTo`, `_stepUp`, date-sorted `listDir`,
`folderCounts`, `lookAgain()`, `_backendReadPending`, and the `opening` /
`_opens` slow-folder indicator). `quickshell/Singletons/Backend.qml` already
passes `id` on `failed()` and defers `listDir`/`listTrash` `request_too_large`
failures after returning the listing ID. `tests/Navigation.qml` and
`tests/navigation.sh` are added. Nothing was pushed.

Earlier on `rebase/on-ryoku-dev-unstable-dev`: upstream `7cc609b` (report
incomplete folder sizes) is committed at `fa3cd66`; upstream `7ea0232` (empty
Trash on exFAT and FAT drives) is committed at `242a693`; upstream `1254e70`
(cover the chosen Keep Both name after a clash) is committed at `d446714`;
upstream `b57eea9` (report only verified Empty Trash removals) is committed at
`5f62a77`; upstream `e2c27ad` (prune undo history for permanently deleted
Trash items) is committed at `18d9a49`; upstream `c6b525d` (replay Keep Both
names in Undo and Redo) is committed at `f781b3a`; upstream `e368b3d` (locate
and empty the configured home Trash) is committed at `94ed876`; upstream
`584f770` (preserve hard links in folder transfers) is committed at
`64750ac`; upstream `7eda6b3` (Undo and Redo replaced-file identity guard) is
committed at `63ed5c8`; upstream fixes RF-QA-016, RF-QA-017 and RF-QA-021 are
ported; RF-QA-020 (`091952f`) is at `4e778af` with
`tests/BackendExitRecovery.qml` and `tests/backend-exit-recovery.sh` adapted
to the fork's `Paper`/`FindBar` layout, leaving `stage`, its watch, the git
command guard and `saveText` intact.

Upstream records RF-QA-005 as fixed and verified on the installed 0.36.1
build by the `584f770` transfer rewrite: copy and move checks for free and
occupied chosen names passed, the running QML dialog passed both cases, and
the maintainer saw the expected outcomes. The fork carries that transfer code,
and permanent coverage already lives in `backend/conflict_test.go`,
`backend/history_test.go`, `backend/transfer_race_test.go`,
`tests/Conflict.qml` and `tests/conflict.sh`. `BUG_REPORT.md` stays absent, so
no report entry is added.

## Current state of the Ryoku fork, 2026-12-24

`Ryoku-dev/ryofiles`, branch `unstable-dev`, holds Clem's `v0.36.1` plus
Ryoku's own work. `clem612/ryofiles` is upstream: merge from it, never push.

- File jobs, 2026-12-26: `backend/job*.go` work out changes a helper asks for in words
  and keep them as plans. `docs/file-jobs.md` has the rules: tools only look or plan,
  `ask apply` belongs to the person's yes, everything can be put back. Documents are
  opened only after a yes the backend keeps (Settings, Ask). `lib/job.js`
  and the `_job…` functions of `MainWindow` draw a plan, `tests/job.sh` tests that. A
  plan is drawn in the window or listed in the bubble, never both (`drawnHere`). `tests/jobs.py BACKEND FOLDER` walks every tool from the command
  line in a home of its own, `tests/jobs-killed.py` kills jobs halfway. It waits on the
  words "still busy with this": change both. `tests/closing.sh` closes the window during a job
  and during a question, `tests/backend-restart.sh` kills its backend between jobs.
- The window shows first. Its code compiles at every start (0.4 s; Quickshell's own
  addresses are not cached by Qt), so `shell.qml` begins with `MainWindow` only when
  the window has all it needs, and `tests/launch.sh` holds that. Each file `MainWindow`
  names is compiled with it, also inside a `Loader`; the Settings are read when the menu
  opens (`warmSettings`). Anything heavy is built when it is first needed, so
  bindings that reach into a lazy part must wait for its items to exist.
- The frame, 2026-12-23: `Sidebar` is the rail of places, `Spine` the long line
  at the left with the other tabs, `PathStrip` the way to the open folder beside
  its tab, one line with a step for each folder and each a place to drop, `FindBar` the one bar at the
  foot and `Answer` the sheet it grows into. `lib/ask.js` reads what is typed.
  `lib/folio.js` holds every outline. The owner wants no panels, meters or
  lists at the left. The right-click menu lies over the bar on purpose.
- The files: `Stage` holds two `Paper`s (a `Sheet` with its tab, bay and
  `Board`) and moves one into or out of the folder that was drawn on the other.
  `Board` places `FileTile`s by `lib/board.js`: tiles, list and days are three
  plans for the same items, so a new view is a move. `Home` is the overview.
- All motion runs on `Clock`: `Clock.run(name, spring, step)`. It ends at once
  with reduced motion. Never animate a file with its own `Behavior` on x or y.
- `Print` fills an outline with a picture. Its `fillTransform` counts in screen
  pixels, so it multiplies by `Backend.pixelRatio`. Give it `asked`, the pixels
  asked for: the backend never enlarges, so a smaller answer is a small picture
  and is drawn at its own size.
- A folder opens once, in its order. `onListing` waits a moment for the shapes of
  pictures and for what the order needs; `listDir` brings the dates along when it
  is asked to (`dates`, `entry.modified`). `Board._fill` and its `surroundings`
  timer make tiles for a few milliseconds a frame, and a sheet that comes back
  keeps its own. A tile has one art size and is scaled to its row: a new size
  cuts every outline anew and loads its fonts. Words in it are `QtRendering`.
- The engine's `Array.sort` takes a second for some lists of thousands that are
  nearly in order. Sort a folder with `Details.inOrder`.
- Measure a pause as the longest gap between two frames (`FrameAnimation`), not as
  the time of a frame: a blocked window draws none.
- `outsideClickArea` in `MainWindow` decides a double click, because the panel
  moves the files after the first one. `tests/home.sh` covers it.
- `FilePreview` draws a file in every view; `rich` is the tile. A picture asks
  for `pictureSize`, and `Backend.pixelRatio` turns that into screen pixels.
- Qt's JavaScript engine searches `Map` and `Set` one entry at a time. Never
  look things up in one inside a sort or a loop over a folder; a plain object
  is fast. `tests/Keyboard.qml` times this in the real engine, Node hides it.
- Its `sort` is not stable: name every order you count on, down to the last one.
- Its `for (key in object)` skips entries of a long-lived object while the loop
  deletes from it. Loop over `Object.keys()` there; `lib/forin.test.mjs` checks.
- `FocusRing` has no size of its own: `anchors.fill: parent; anchors.margins:
  -outset`. Enter presses the button the ring is on (`MainWindow.fileKey`).
- What stays on screen keeps its place on a click and between folders: the way,
  the view buttons, the panel. `tests/layout.sh` holds that and every view at
  every window size, `tests/home.sh` that no words lie on words, also from right
  to left. Place things with anchors, never `x`, or they do not mirror.
- `PadScroll` with `lib/coast.js` moves a list by touchpad pixels; a wheel goes
  through `WheelScroll`. A small preview must not hold a wheel handler of its
  own, it takes the turn from the list. A real touchpad is untested.
- `FileScrollBar` with `lib/rail.js` says where the reader is. `lib/home.js`
  gives the tiles of Home their room.
- While something is dragged the list waits with its refresh. A drop on the same
  disk moves at once; `lib/drop.js` says when it asks.
- The drawer: `sidePane` in `MainWindow` is the panel and what grows out of it.
  `window.drawer` names what it shows, `openDrawer`, `lookAt` and `closeDrawer`
  change it, and all of them go through `textPane.leave()`, which asks about
  words that are not saved. `lookLarge` is for pictures only.
- `Editor` draws its own rows over a `TextEdit`. That field turns a hard blank
  into a plain one, so `editor.words` is put together from the old words and the
  change (`lib/editor.js`); never save `field.text`. A signal may not be named
  `left` nor a function `escape`, and a `new Array(n)` in a property is empty.
- Archives: `backend/archive.go` with `bsdtar` in the sandbox, `ArchivePane` in the
  drawer. `sandboxWith` takes limits and extra system calls; a new tool that dies
  with exit 159 lacks one (`gdb`, `catch syscall`). `progress` in the context
  tells the window how far a job is: set a total, add bytes. `lookInto` puts one
  file into the cache to be read, and `Backend.quit()` lets the backend clear that
  away: Quickshell kills its processes, so `Qt.quit()` alone would leave it there.
- Git: `Repository` is the state, `ChangesPane` the drawer, `BranchList` its page of
  branches and `Refusal` the words of git when it said no. `_applyGit` in `MainWindow`
  is what Undo and Redo do. A new command that can start programs of the
  repository has to be in `gitHooks` or the filter check of `backend/git.go`.
- The shelf: `Shelf` keeps the paths in `Config.shelf`, `lib/shelf.js` has the
  rules, `ShelfPane` stands in the panel's place with the panel's width. A drag
  out of it passes its paths to `FileDrag.begin` and sets `origin`, since those
  files are not the selection. `pruneClipboard` also takes paths off the shelf.
- The second folder: `BesidePane` has its own path, files and choice on a `Board`.
  `besideLeads` tells which side had the keyboard last; `chosenPaths`,
  `workPath` and `operationPaths` answer for that side, so keys, menus and
  dialogs need no second version. It reads with a callback of its own
  (`Backend.listDir(path, callback, onFailure)`) and is watched by `watchBeside`.
  `lib/beside.js` compares. `_back` brings it back after a look at a file.
- Many new names: `lib/names.js` works them out, `RenamePane` shows them and
  `renameAll` in the backend does them. `naming` in `MainWindow` is the list, in
  the shown order. A `rename` in the history with several items is one request.
- Recipes: `lib/recipe.js` reads a kept one tolerantly, works out what it does
  (`plan`, on a made-up disk) and does it (`execute`, the same flow with the real
  operations); `RecipeRun` sends them, `RecipePane` with `RecipeStep`, `RecipePick`
  and `RecipePlan` shows them. The draft lives in `MainWindow` (`recipeSteps`),
  not in the pane. A run is one history entry of kind `recipe` whose parts are the
  entries each step would have made; `_applyRecipe` takes them back last first
  and stops at the first that fails. `backend/shrink.go` makes the smaller picture.
- What is kept under a name: `Kept` holds searches, workspaces and recipes in
  `kept.json`, `lib/kept.js` has the rules and reads a damaged file tolerantly.
  `KeptShelf` with `KeptCard` shows them in the sheet of the bar, `Home` the
  searches as folders. A workspace opens through `_setWindow` like a session.
  A pane that takes keys belongs in `drawerHasKeys`: the window's shortcuts for
  Delete, F2 and Escape come before any `Keys` handler.
- The window never waits for the disk. What it keeps goes through `Singletons/Store.qml`,
  one write after the other: `session.json`, `kept.json` and `view.json`, the settings
  (`view.ini` is read once when there is no `view.json` yet, and then left as it was).
  `Settings` and a `FileView` with `blockWrites` flush the disk on the window's own
  thread, which is a second or more while gigabytes are written. `tests/disk.sh` counts
  such waits with a slow disk of its own. `settle()` is for a window that closes.
- A folder that is gone answers `no_folder`. `_stepUp` then opens the nearest one above
  it that is still there, and the way back forgets the lost one.
- While a recipe runs, the folder is not read again until it is through, and its row
  counts files, not steps (`RecipeRun.all`).
- Pause: `backend/pause.go` has a gate that every loop asks (`waitWhilePaused`) and stops
  the sandboxed tools as a group. A paused job gives its seat to the next one.
  `WorkRow` is one job, `OperationProgress` all of them, `lib/progress.js` the
  speed and the time left.
- The rail asks for the drives every two seconds: give each list its own rows
  (`RailGroup`), or all of it is built anew under the pointer.
- What fills a folder: `backend/space.go` adds up with eight walkers and tells two
  levels, `copies.go` walks the same way and then compares. `lib/space.js` turns
  the answer into fields, `SpacePane` draws them. Going in shows the parent's word
  for a folder (`Space.inside`, `early`) until it is measured. An id in QML may
  not be `layer`.
- The window mirrors anchors and rows by itself (`LayoutMirroring`). Only a plain
  `x` asks `I18n.rtl`; an anchor or `layoutDirection` that does is turned twice,
  and the style gate refuses it.
- A listing says nothing about size or time, so a file that only got other words
  leaves its tile as it is. `Backend.noteWritten` waits until the writing ends and
  `changed` tells every `FilePreview` to ask again.
- `drawerHasKeys` keeps Delete and the like from the files while a list in the
  drawer has the keyboard.
- Git: `backend/git.go` asks in the sandbox and writes outside of it, after the
  reader allowed the programs a repository names (`Config.trusted`). `Repository`
  asks and queues the writes, since git locks its index; `BranchChip`, `GitSign`
  and `ChangesPane` only draw. `lib/git.js` shapes the answers.
- `Backend` compares its version with the window's and starts the right one.
  Tests that build their own backend never meet an old one: `tests/old-backend.sh`.
- Tarball installs still update from Clem's releases, which lack this work,
  and `scripts/release.sh --push` targets that repo. Ryoku users get the
  package the desktop repo pins.
- CI runs on Clem's branch names, not on `unstable-dev`: run the suites here.

## Upstream state, 2026-12-16

`unstable` is the default branch and the target for development PRs. GitHub
requires a passing `test` check on an up-to-date branch. The protected
`main` is read-only at `bbc710e` (`v0.36.0`, the first public pre-alpha).
There is no stable release. Recheck live branch and tag state before release
work since this handoff is a snapshot.

Only a change to `VERSION` on `unstable` publishes a pre-release. The tag
stays numeric so existing tarball installs can find it. From `unstable`,
`scripts/release.sh VERSION --push` creates and pushes a release branch for
review. Before a stable promotion, separate the update channels, verify the
stable updater excludes pre-releases, and review the workflow on the target
branch before unlocking `main`.

PR #13 targets `unstable` for `v0.36.1`. It brings together the updater, the
shortcut and Lithic fixes, the Ink icons, and both documentation branches.
The two Go suites, 24 JS tests, 16 shell checks and workflow lint passed
locally. A disposable Quickshell test of the packaged UI exercised Ctrl+scroll
and tab cycling in light and dark modes for all four styles. The published
`v0.36.0` UI fails to load `MaterialShape` on this machine. Its updater can
still check releases. Users unable to start it can reinstall from the new
tarball.

The maintainer chose the four transparent Ink folders in
`assets/icons/`. The window sets `AppId ryofiles` to match its desktop entry.
The user installers select the current folder once. `--adaptive-icon` opts
into a systemd user path watch that also works while the app is closed.
The local desktop uses that watch and one pin. Its existing launch command
still points at the maintainer's original checkout.
At the maintainer's request the old gray user SVG was removed. The plain
`ryofiles.svg` name now links to the selected Ink folder. The helper only
retargets links to the four known files and preserves custom artwork.

The packaged window launched with Wayland app ID `ryofiles` under headless
Weston. One isolated Quickshell session picked up all four icon names on
settings changes. The real launcher also followed Material to Lithic.
The adaptive launcher is installed separately from the update tree.

Updater feedback in v0.36.1. Settings shows the cause of failed checks
and installations, clears the stale Ready status, and offers Retry update for
retryable install failures. The existing package install stays in place if
the download fails. The maintainer confirmed the version and source checkout
message in the running app. The retry regression passed with a local helper
fixture.
Shortcut polish on `feature/shortcut-polish`, based on
`fix/update-failure-feedback` at `df8f031`, hand-tested by the maintainer.
Ctrl+scroll in the file listing changes the shared item size, and Ctrl+Tab /
Ctrl+Shift+Tab switch folder tabs. The Settings shortcut guide includes the
Settings search and page shortcuts and describes the expanded undo/redo
history. README and the v1.0.0 hand-test checklist were updated. The sidebar
startup compatibility fix falls back to Lithic's semantic colours when the
installed build lacks `Lithic.tonal`; the maintainer relaunched and confirmed
the TypeError is gone. The shortcut commit is `35842af`.

Move failure hand tests, 2026-12-16. `docs/hand-test-v1.0.0.md` now covers a
destination that runs out of space and one that disconnects during the copy
phase of a move between filesystems. Both cases use a disposable destination
and verify the original by SHA-256. The cases are pending execution.

Release tarball and in-app updates, 2026-12-16, both package hand-tests
passed; the v0.36.0 archive installed in a scratch home, launched, and showed
the bumped version. PR #12 merged and GitHub published `v0.36.0` as the first
public pre-alpha. The downloaded archive passed its published SHA-256 check.
The README now links to both assets and shows which launcher to use when an
older Ryoku system package is already installed.
`package.sh --tarball` stages one `ryofiles-<version>/` tree (launcher, lock
helper, QML, backend, updater, `VERSION`, licenses, icon, `install.sh`) and
writes `dist/ryofiles-<version>-<arch>.tar.gz` plus `.sha256`;
`packaging/install.sh` installs to `${XDG_DATA_HOME:-~/.local/share}/ryofiles`,
links `~/.local/bin/ryofiles` and writes the desktop entry and icon. The
launcher exports `RYOFILES_INSTALL_ROOT` and no longer forces
`RYOFILES_AUTOUPDATE=0`. `.github/workflows/release.yml` runs Go and Node
tests on PRs into both branches and version changes on `unstable`. Every
testing build is a GitHub pre-release, titled `Ryofiles <version> (pre-alpha)`
for the 0.x series.
Both CI jobs use the pinned Ubuntu 24.04 LTS runner so the sandbox test and
release build share a stable environment. Isolation now passes there, but the
FFmpeg and FFprobe media tests found the read-only sandbox lacked
`/etc/alternatives`, required by Ubuntu's `libblas.so.3` dependency. The FHS
sandbox now binds that directory read-only; local full and race tests, `go vet`
and the focused isolation probe pass. The maintainer ran `./run.sh` and reports
the video check passed, with no media errors in the app log. CI on `c473df0`
resolved the library error but both media tests still exited 159 (`SIGSYS`).
The failure-only trace on `a92a600` identified `mlock` in both tools. The
filter now returns `ENOSYS` for that call without granting memory locking.
Local backend, race, isolation, and media tests pass, and the maintainer
confirmed the preview works with a fresh screen recording. CI passed on
`c59612a` in PR #12 and on `main`.
The same CI run reported surviving processes after the teardown test cancelled
on a command-line match. The test now waits for the child to signal from
inside the sandbox. Early cancellation during Bubblewrap startup is tracked
as OB-037.
At that release `VERSION` and `Config.qml` read `0.36.0`. The built
`dist/ryofiles-0.36.0-x86_64.tar.gz` checksum, scratch install, launch and
version display passed. The maintainer also checked and browsed the 0.13.0
tarball in a scratch home after standard place folders were added.
The system Quickshell warning about Qt 6.12.0 vs 6.12.1 is from the installed
Quickshell build, not a Ryofiles package failure. The updater
reads the release list and picks the highest version, because GitHub's
`/releases/latest` hides pre-releases. `scripts/release.sh` bumps `VERSION`
and `Config.qml`. The updater is rewritten
from git fast-forward to release mode: `updater/release.go`, `download.go`,
`unpack.go`, `swap.go`, `version.go` and `layout.go` replace the git and build
files, allow only https GitHub hosts, compare `vX.Y.Z`, verify size and
SHA-256, reject links, traversal, data-bearing directories and extra top
directories, cap the expanded archive at 528 MiB, verify the staged layout
and `VERSION`, and swap the whole install with two renames and rollback. New
codes are `source_build`, `nixos`, `system_install`,
`not_writable`, `no_runtime_dir`, `bad_install`, `network`, `bad_release`,
`checksum`, `unpack`, `install_failed`, `busy` and `bad_usage`. The swap is
refused unless the tree sits inside the running user's home or data directory
and is owned by them, so a distro package's `/usr` is never renamed away, even
by a root process. `Updater.qml` polls every
30 minutes, tracks `remoteVersion`, and reloads the shell after a successful
swap; `MainWindow.qml` and `SettingsWindow.qml` use version wording.
`quickshell/lib/update.js` validates the envelopes and `update.test.mjs`
covers them. An end-to-end upgrade from an older updater-enabled tarball
remains to be hand-tested. Backend and updater Go tests, `go vet`,
the Node tests, `./package.sh --tarball`, a real-archive unpack check, a
scratch-home `install.sh` run and all 14 `tests/*.sh` scripts pass.
`tests/licensing.sh` now removes the app's copied `LICENSE` for the missing
state, because the package ships a copy instead of a symlink so an update
archive never needs links.
Ryoku-dev's separate experimental package is currently `v0.13.0.r89`, built
from fork commit `5f29cee` with Go modules for Ryoku's package build. A release
on `clem612/ryofiles` does not update that system package; the Ryoku-dev fork
and package need a separate sync and release after testing.

Material style token update, 2026-12-15, hand-tested and committed.
Ryoku updated the Material style tokens and spec, so `Tone.qml` now reads the
style's hover and press alphas, tab measure and mark, field heights and
reveal, spatial, unfold and navigate motion, while the sidebar and Settings
sidebar keep their previous layout: icons on subrows and none on headers, the
travelling mark, dividers and `planes.side` background that matches the
toolbar. The sidebar icons are being ported one piece at a time: Material's
subrow icons now stand on the style's `MaterialShape` discs with the glyph
filled when selected (`Sidebar.qml` passes the hue, `TreeRow.qml` draws the
disc); Settings → View → Sidebar (`Config.sidebarIconColours`, default
`wallpaper`) chooses between the wallpaper's accent and Material's fixed
category hues, and the rows and headers stay unchanged. TabBar's hover wash
uses the rounded `nav` part rather than Material's square `tab` part. `TabBar.qml` uses the
style's tab height, label-width mark and
divider, with a state layer instead of a pill. `RyokuBrand.qml` and
`RailHead.qml` use the mixed-case `RyokuMark` outside Lithic, `RowTooltip.qml`
drops its custom enter animation, icon-only `Plaque`s across the window take
`part: "iconButton"`, `FileContextMenu.qml` adds the focus state layer,
`SidebarToggle.qml` uses the style's state fill, `SearchBar.qml` uses
`Segmented` for scope and `Filters` for active chips, and `SettingsWindow.qml`
plays `Reveal` per section once per page open or tab switch. `MainWindow.qml`
keeps the panes row at `tabBarTop` so the sidebar starts under the toolbar
while `fileColumn` alone moves down for the open tab strip. `Sidebar.qml`
anchors its place and device popovers to a zero-size cursor item at the click
point. `tests/Search.qml`
finds the scope choices through the `Segmented` control. All 13 `tests/*.sh`
pass in material dark and light, lithic, adwaita and fluent dark;
`go test -count=1 ./...`, `go vet ./...` and
`node --test quickshell/lib/*.test.mjs` pass.

Live refresh, 2026-12-15, hand-tested and committed. `backend/watch.go` adds
`dirWatcher` with a single inotify watch (`IN_NONBLOCK | IN_CLOEXEC`) over
create, delete, move, close-write, modify, attrib, self-delete, self-move,
unmount and queue-overflow events, replacing the previous watch on a new
`watchDir` and stopping cleanly on `unwatchDir` or shutdown. `serve.go` wraps
the handler for `watchDir`/`unwatchDir` and emits unsolicited `dirChanged`
lines (id 0, watched path, up to 128 touched names, `listing` and `content`
flags) through the reply output mutex. New pinned error `errWatch` /
`msgWatchFailed`; `trash:` is refused with `errBadPath`. `protocol.js`,
`Backend.qml` (`watchDir`, `unwatchDir`, `dirChanged`, `started`) and
`MainWindow.qml` watch the active local folder, forget touched thumbnails,
refresh selected stats and preview when the selection changed, debounce
listing or search refreshes by 150 ms, cancel a pending refresh when
navigating away, move the watch with navigation, and keep notices from being
cleared by background refreshes. `backend/watch_test.go`,
`tests/LiveRefresh.qml` and `tests/live-refresh.sh` cover the watcher and UI.

Recursive search, 2026-12-15, hand-tested and committed. `backend/search.go` adds
the cancellable `search` command walking with `filepath.WalkDir` without
following symlinks, skipping top-level virtual folders (`/proc`, `/sys`,
`/dev`, `/run`) when the root is `/`, skipping dot-named entries unless
`showHidden`, filtering by name substring, type, size range, modified range
and optional content substring, capping at 500 results and 200,000 visited
entries with `truncated`, and counting large skipped content files in
`contentSkipped`. Content reads go through `os.Root.OpenFile` with
`O_NOFOLLOW`, `O_NONBLOCK` and `O_CLOEXEC`, skip binary files and files over
8 MiB. `SearchResult` and `Entry.Relative` are in `backend/model.go`; new
pinned messages `msgSearchEmpty` and `msgBadSearch`. `quickshell/lib/search.js`
builds and validates requests and exposes `emptyFilters`/`hasFilters`.
`SearchBar.qml` is the Dolphin-style bar above the file list pane with the
search field, filter button, close button, Here / Everywhere scope buttons and
filter chips; `SearchFilterPopup.qml` collects content, size, type and
modified-date filters with inline validation and Clear filters; `Config.qml`
persists `searchScope`. The toolbar sort button is replaced by a search
button, Ctrl+F, Ctrl+Shift+F and `ViewMenu.qml`'s Search files item open the
bar, and `protocol.js`/`Backend.qml` add `search`/`cancel`. `MainWindow.qml`
keeps per-tab search bar open state, query, filters and results, debounces
typing by 500 ms, commits on Enter or Down, clears then closes on Escape,
shows status counts with truncation and skipped-file notices, and navigates
to folder results. `RailHead.qml` keeps only the compact-drawer brand and
collapse-all action, and `Sidebar.qml` drops its search field and starts the
tree at the top. `SearchDialog.qml` is removed. `backend/search_test.go`,
`tests/Search.qml`, `tests/search.sh`, `search.test.mjs`, `files.test.mjs`
and `protocol.test.mjs` cover it. See the 2026-12-15 entry in `SECURITY.md`.

Folder tabs, 2026-12-15, hand-tested and committed. `quickshell/TabBar.qml` draws the
tab strip once a second tab exists, aligned to the file list pane's left edge
and width, and adds a New Tab button; tabs reorder by dragging
with a drop marker, driven by a lightweight `{id, title}` model so snapshots
replaced by the window never reset the strip's layout under a click. `MainWindow.qml`
stores each tab's folder, history, listing, search bar state, selection and anchor
in `window.tabs`, writes the active tab's live properties back on change, and
routes each listing reply to the tab that requested it so an inactive reply
never overwrites the active tab. `FileContextMenu.qml` offers Open in New Tab
for folders and `MainWindow.startOperation` handles it with `newTab(path)`.
`Sidebar.qml` right-click menus offer Open in New Tab for places, pinned
folders and mounted devices through `newTabRequested`, wired to `MainWindow`
for both the inline rail and the compact drawer; both sidebar menus use
`placementSide: "right"` so they sit beside the rows instead of covering them,
and `contextMenuOpened` plus `MainWindow.closeAllMenus`/`closeOtherMenus` keep
only one menu open at a time. `ViewMenu.qml` adds New Tab
above Layout and keeps the Layout, View size and Sort submenu row offsets
aligned; `MainWindow` adds Ctrl+T and Ctrl+W (the last tab cannot be closed);
`SettingsWindow.qml` lists both shortcuts. `tests/Tabs.qml` and `tests/tabs.sh`
cover the menu entry, per-tab folder, history, search, selection, shortcuts,
closing, strip alignment, drag reordering and right-click Open in New Tab
across all four designs; `tests/DeviceMount.qml` covers the mounted device
menu entry.

v1.0.0 alpha hand-test checklist, 2026-12-15, hand-tested and committed.
`docs/hand-test-v1.0.0.md` replaces the stale v0.15.0 list with 204 unticked
checks covering install from the package, browse, views and sizing, selection
and drag, Create New, copy, move, conflicts, Trash, desktop clipboard, Undo
and Redo, Properties and permissions, devices, preview pane, Settings and
menu, previews, designs and the report footer. References in `README.md`,
`ROADMAP.md` and `AGENTS.md` point to the new file, and `CHANGELOG.md`
records it under Unreleased.

Known limitations doc, 2026-12-15, hand-tested and committed.
`docs/known-limitations.md` lists what Ryofiles does not do yet and where a
feature has a deliberate limit, covering refresh and outside changes,
navigation and search, file operations and Trash, viewing and previews,
devices, desktop and updates, and security and privacy. `README.md` links it
from the pre-alpha warning and the guide table, and `CHANGELOG.md` records it
under Unreleased.

Preview pane with metadata, 2026-12-15, hand-tested and committed.
`backend/media.go` adds the `mediaInfo`
command (`{cmd:"mediaInfo", path}` -> `path`, `width`, `height`, `duration`,
`exif{make,model,date,orientation}`), where zero values mean unknown and never
invented. Directories and non-media files succeed with zeros; only a bad source
(`msgBadSource`) or cancellation fails. Go still decoders read dimensions for
PNG, JPEG, GIF, BMP and static WebP in process under the existing caps, and
`backend/exif.go` now parses Make, Model, DateTime, DateTimeOriginal and
DateTimeDigitized through bounded IFD reads (orientation kept as a wrapper).
Video and audio duration, and image dimensions the Go probe cannot read, use
the pinned `ffprobe` in the bwrap sandbox through `sandboxCommand` with fixed
argv, no shell and no unsandboxed fallback, reading only the bounded JSON
output; dimensions and durations are clamped (`mediaMaxDimension`,
`mediaMaxDuration`). `tools.go` pins `ffprobeBin`, `decoderPath` allows
`ffprobe`, and `nix/package.nix` pins it from `ffmpeg-headless`.
`quickshell/lib/protocol.js` validates the result, `Backend.qml` adds
`mediaInfo`, and `MainWindow.qml` ignores `mediaInfo` failures in the global
error notice. `Config.qml` persists `showPreview` in `ryofiles/view.json` (off
by default); `ViewMenu.qml` adds Preview pane, `MainWindow.qml` wires Ctrl+I and
narrows the listing when the pane shows (hidden in compact windows), and
`SettingsWindow.qml` adds the View > Listing row and shortcut entry.
`PreviewPane.qml` and pure `quickshell/lib/preview.js` render the thumbnail or
icon, type, recursive size, modified time, folder counts and available media
rows (dimensions, duration, camera, capture date) with honest placeholders for
empty, unavailable and multi-selection states. `backend/media_test.go`,
`backend/exif_test.go`, `quickshell/lib/preview.test.mjs`,
`protocol.test.mjs`, `tests/PreviewPane.qml` and `tests/preview-pane.sh` cover
the backend, validators and UI. Rebuild `backend/ryofiles-backend` before
hand-testing. See the 2026-12-15 entry in `SECURITY.md`.

Conflict handling for copy and move, 2026-12-15, hand-tested and committed.
`Request` adds `conflict` with `skip`, `keep-both` and `replace`; the empty
default still refuses an occupied destination with `msgExists`. `name` is the
chosen keep-both name, validated and required free inside the pinned root
(empty auto-numbers). `backend/operations.go`
resolves the name inside the pinned destination root: skip changes nothing,
keep-both uses the chosen name or picks the first free `name (n).ext` within
`NAME_MAX` bytes and retries on a race, and replace moves the existing item to
Trash through `trashEntry` first and refuses when the source and destination
are the same item (`msgSameItem`). New pinned messages are `msgBadConflict`,
`msgNoFreeName` and `msgSameItem`. `quickshell/lib/conflict.js` identifies copy
and move name clashes and suggests the same numbered name, `ConflictDialog.qml`
asks Skip, Keep Both or Replace for each clash with an editable New name field
prefilled with the suggestion (empty lets the backend auto-number; an occupied
or invalid name reopens with the cause; closing it skips), and
`MainWindow.qml` queues clashes, keeps skipped cut
items in the clipboard, keeps the skipped notice visible across the refresh,
and records keep-both and replace results in Undo/Redo. `tests/Conflict.qml`
and `tests/conflict.sh` cover all three choices, chosen and automatic keep-both
names, occupied-name retry, clipboard retention, multiple
clashes and dismissing the dialog; `tests/FileGestures.qml` now chooses Skip
for its clash case. See the 2026-12-15 entry in `SECURITY.md`.

Trash Delete shortcut, 2026-12-15, hand-tested and committed. In Trash,
the Delete shortcut permanently deletes the selected items through
`deleteTrashItem` after confirmation, or opens Empty Trash when nothing is
selected; outside Trash it still moves selected items to Trash. The shortcut
uses `fileShortcutsEnabled`, so text fields, menus and dialogs keep their own
Delete behavior. `SettingsWindow.qml` updates the Keyboard shortcuts row.
`tests/UndoRedo.qml` and `tests/undo-redo.sh` cover permanent delete and Empty
Trash from the Delete shortcut in Trash.

Undo and Redo Phase 2, 2026-12-15, hand-tested and committed.
`quickshell/lib/history.js` adds `create`, `copy`, `link` and `permissions`
entries alongside rename, move, trash and restore. Undo of a created item,
copy or link moves the created path to Trash through the existing `trash`
command; redo recreates it with the original `createFile` / `createFolder` /
`createDocument`, `copy` or `link` command. Permission entries store each
item's previous and new `0o777` mode and undo/redo through the existing
`setPermissions` command. `CreateDialog.qml` reports the created path and
command; `MainWindow.qml` records successful creates, copies, links and
permission edits (using the Properties summary's previous mode), shows
Undo/Redo Create, Copy, Link and Permissions labels, and prunes only the
trashed created path from the clipboard. Permanent delete and Empty Trash stay
not undoable. `history.test.mjs`, `tests/UndoRedo.qml` and
`tests/undo-redo.sh` cover the new round-trips, clipboard retention and group
permission undo/redo. See the 2026-12-15 Undo and Redo Phase 2 entry in
`SECURITY.md`.

Trash restore and Trash undo, 2026-12-15, hand-tested and committed.
`backend/trash_info.go` reads `.trashinfo` records with bounded `O_NOFOLLOW`
reads and strict parsing: first line `[Trash Info]`, first `Path=` wins,
percent escapes decoded, relative paths resolved from the Trash directory's
parent, and `..`, root, NUL and paths inside Trash storage refused. `listTrash`
adds `originalPath` to entries; `protocol.js`, `files.js` and Properties carry
and show it, and older backends leave Restore disabled. `backend/trash_restore.go`
adds `restoreTrashItem` over pinned source and destination directories with a
real-directory check on the original folder, a free-name check plus
`RENAME_NOREPLACE`, the existing cross-device copy fallback, and removal of the
matching `.trashinfo` record; `trash` now returns the new Trash path found by
diffing Trash entries, and `deleteTrashItem` removes the matching record too.
New pinned errors: `errTrashInfo`, `msgTrashInfo` and `msgRestoreFolder`.
`FileContextMenu.qml` adds Restore for one item or a group in Trash;
`history.js` and `MainWindow.qml` add Undo/Redo Trash and Undo/Redo Restore
labels and actions, updating the Trash path after a redo or undo restore, while
permanent delete and Empty Trash stay not undoable. `progress.js` tracks
`restoreTrashItem`. Backend tests live in `backend/trash_restore_test.go`;
`tests/UndoRedo.qml` and `tests/undo-redo.sh` cover Trash undo/redo, Restore,
Undo/Redo Restore, permanent delete and Empty Trash. See the 2026-12-15 entry
in `SECURITY.md`.

Editable basic permissions in Properties, 2026-12-15, hand-tested and committed.
`backend/permissions.go` adds `setPermissions` using `openat2(RESOLVE_NO_SYMLINKS)`
and `openat(O_PATH | O_NOFOLLOW)` plus `Chmod` on `/proc/self/fd/<fd>` to edit
`0o777` access bits on regular files and directories while preserving `0o7000`
bits, refusing symlinks (`msgPermSymlink`), special files (`msgPermUnsupported`),
`trash:`, `/` and out-of-range modes (`msgInvalidPerm`), and never changing
ownership or elevating privileges. `backend/stat.go` and `backend/model.go`
report `mode` (`-1` on error rows; `protocol.js` defaults missing `mode` to `-1`
for P3 fallback). `quickshell/lib/properties.js`, `PropertiesDialog.qml` and
`MainWindow.qml` add interactive Owner/Group/Others Read/Write/Execute toggles
for files, folders and uniform-mode groups outside Trash, keeping symlinks,
Trash items and mixed-mode groups read-only with inline hints and errors. The
Access card always appears in Properties and names the reason when editing is
unavailable, including a stale backend or errored stats ("Permissions are not
available for this selection"). PropertiesDialog and PropertiesSection follow
the shared Dialog chrome (`title`, a gold Close action) and the Tone tokens:
mono proofs, letter spacing and the kanji gloss are gated on `Tone.engraved`,
so the round designs get plain label typography instead of engraved ornaments.
`tests/PermissionsEdit.qml` looks toggles up with a local `deepFind` (QtTest
`findChild` cannot enter the Popup's contentItem) and waits for the dialog to
finish hiding between sections.

Device mount and safe eject, 2026-12-15, hand-tested and committed on
`feature/device-mount-eject`. `backend/devices.go` lists unmounted filesystems
with a filesystem type on removable drives and secondary disks, keeps mounted
system partitions such as Ryoku visible (opening the root filesystem at `/`),
hides boot mounts and EFI/BIOS boot and swap partition types, kernel volume
filesystems (`linux_raid_member`, `LVM2_member`, `crypto_LUKS`, `swap`) and
unmounted partitions on the disk that hosts the operating system, and reports
`mounted`, `removable` and `unmountable` flags, propagating removability from
the parent drive. `backend/device_actions.go` adds `mountDevice`,
`unmountDevice` and `ejectDevice` over the pinned `/usr/bin/udisksctl` helper
(`udisksctlBin`, also pinned in `nix/package.nix`) with fixed argv, no shell
and a 15 s deadline. Mount, unmount and eject require a listed node; unmount
refuses system partitions and unmounted targets; eject refuses non-removable
drives, unmounts every mounted filesystem on the drive (including hidden boot
partitions), then powers off the drive node. New pinned messages in
`backend/errors.go`: `msgDeviceNotFound`, `msgDeviceNotMountable`,
`msgDeviceSystem`, `msgDeviceSystemMount`, `msgDeviceNotMounted`,
`msgDeviceNotRemovable`, `msgDeviceMountFailed`, `msgDeviceUnmountFailed` and
`msgDeviceEjectFailed`. `quickshell/lib/protocol.js` validates `mounted`,
`removable` and `unmountable` (old backends infer mounted from path and offer
no actions), plus the mount/unmount/eject action results. `Sidebar.qml` keeps
the running-system partition first and always shows each device's size, opens
a device menu with Mount, Unmount and Eject, and opens a mount prompt when an
unmounted row is clicked; unmounted rows show a clickable mount icon, mounted
user rows an unmount icon and removable rows an eject icon beside their size
(`TreeRow.qml` `mountable`, `unmountable` and `ejectable`), each with a hover
tooltip naming the action (`nav/RowTooltip.qml`). `MainWindow.qml` wires
`Confirm` for mount prompts and eject, blocks unmount and eject while app tasks
run, navigates away from an unmounted or ejected mount and refreshes devices on
focus and every two seconds while active.

Press and pace outside Lithic, 2026-12-15, hand-tested and committed on
`unstable-dev`, not pushed. A file item's `StateWash` takes its `FilePointer` as
`pressSource`: outside Lithic a held file shows the style's press layer and
ripple. `Tone.quick`, `move` and `unfold` take the style's own durations
outside Lithic. Properties, the rail head and the brand drop the spaced
capitals and rules outside Lithic. Run `tests/style-gate.sh`; on a machine
with Lithic under `~/.local`, point `RYOKU_QS` at a `qs` wrapper that sets
`QML_IMPORT_PATH`, because the test scripts clear the environment.

Desktop file clipboard, 2026-12-15, hand-tested and committed. `backend/clipboard.go` and
`backend/clipboard_wayland.go` add `setClipboard`, `getClipboard` and
`clearClipboard` over Wayland `ext_data_control_v1` / `zwlr_data_control_v1`
(`AF_UNIX`, zero `net` imports), publishing `text/uri-list`,
`x-special/gnome-copied-files`, `application/x-kde-cutselection` and `text/plain`
and parsing incoming local `file://` offers with strict caps and URI checks.
`quickshell/lib/protocol.js`, `Backend.qml`, `TransferDialog.qml` and
`MainWindow.qml` sync external clipboard updates, confirm incoming copy/cut
transfers in `TransferDialog` (with P3 fallback to the in-app clipboard when
unavailable or on older backends), and prune/clear the desktop selection on
consume or deletion. Drops from other apps open the same `FileDropMenu` as
in-app drags (Copy Here, Move Here, Link Here, Cancel) and confirm the sanitized
source list and destination in `TransferDialog` before running the chosen
backend operation; drags out of Ryofiles remain copy-only. File shortcuts
(`Ctrl+C`, `Ctrl+X`, `Ctrl+V`, `Ctrl+A`, `Ctrl+H`) are window-level shortcuts
guarded away from text fields, dialogs, menus and active drags so focus loss
does not disable them.

Three-dot menu, remembered view state and Settings window, 2026-12-15,
hand-tested and committed. `ViewMenu.qml` adds a Sort submenu, Show hidden
files (`Ctrl+H`), Refresh (`F5` / `Ctrl+R`), Keyboard shortcuts (`Ctrl+/`) and
Settings (`Ctrl+,`). `Config.qml` persists `viewSize`, `sortAscending`,
`showHidden` and `autoUpdate` in `ryofiles/view.json`. `SettingsWindow.qml` and
`quickshell/settings/` mirror Ryoku Settings (`Hub`): searchable sidebar with
travelling selection wash and section outline, `CutRect` pane with `RegSheet`,
`SettingsMasthead` (engraved masthead + tick ruler / non-engraved TopBar),
`SettingsFolio`, `SettingsColophon`, `ScrollRail`, `SettingsPageHeader` and
`Section` + `Slab` + `SettingRow` groups across View, Thumbnails, Updates and a
filterable Shortcuts page with `ShortcutCaps` keycaps. Uses `Confirm` dialogs for
`refreshThumbnail` and `clearThumbnailCache` in `backend/thumbnails.go`,
`backend/cacheindex.go` and `backend/handler.go` (with P3 fallback against older
backends), plus `Updater.checkNow()` and `autoUpdateEnabled` controls in
`Updater.qml`.

Undo and Redo (Phase 1), 2026-12-15, hand-tested and committed.
`quickshell/lib/history.js` keeps an in-memory session undo/redo stack (up to
50 entries) for renames and same-filesystem moves. `backend/operations.go`,
`backend/protocol.go` and `backend/handler.go` report `source` and
`crossDevice` on `move` replies while keeping `result` as a string, and honour
`noCrossDevice` on undo/redo moves with pinned `msgCrossDeviceMove` in
`backend/errors.go`. `ViewMenu.qml`, `FileContextMenu.qml` and `MainWindow.qml`
wire `Ctrl+Z` / `Ctrl+Shift+Z` (without overriding text fields) and descriptive
`Undo Rename` / `Undo Move` / `Redo Rename` / `Redo Move` items across the
three-dot and right-click menus, disabled when unavailable, and never mark
permanent delete or Empty Trash as undoable.

Sidebar headers and icon deduplication, 2026-12-15, hand-tested and committed. `Sidebar.qml`, `TreeRow.qml` and `Tone.qml` remove icons from all
collapsible section headers (`Places`, `Remote`, `Recent`, `Devices`), style
non-engraved headers with `"group"` typography, muted `fg3` ink, `Tone.navHeader`
height and `Tone.line` section dividers, and indent subrows by
`Tone.navSubIndent` while keeping `Lithic` (`Tone.engraved`) unchanged. Subrow
icons now avoid duplicates (`description` for Documents, `today` vs `history`
for Recent, and `storage`/`hard_drive` by device kind in `symbolFor`).

Material, Adwaita and Fluent token adaptation, 2026-12-15, hand-tested and
committed. `Tone.qml` reads `Lithic.style` and `Lithic.paint` roles
for design-specific surfaces, washes, selection ink, nav metrics, menu sizes
and scroll thumbs while keeping engraved ornaments gated on `Tone.engraved`.
`FileMasthead.qml`, `FileScrollBar.qml`, `FileContextMenu.qml`,
`FileSubmenu.qml`, `CreateNewMenu.qml`, `NewFileMenu.qml`, `ViewMenu.qml`,
`ViewSizePopup.qml`, `StateWash.qml`, `DetailsRow.qml`, `RailHead.qml`, `Sidebar.qml`,
`TreeRow.qml` and `MainWindow.qml` follow `Tone` instead of hardcoded Lithic
cuts or menu dimensions. `tests/FileCreation.qml`, `tests/file-gestures.sh`
and `tests/licensing.sh` pass across `lithic`, `material`, `adwaita` and
`fluent`.

Licensing and About, 2026-12-14, approved for delivery to `main`.
Ryofiles uses `GPL-3.0-only`. Keep `LICENSE` verbatim, add SPDX headers to
new source files and follow `docs/licensing.md` for third-party notices.
The three-dot menu opens `AboutDialog.qml`. Both packages link the local
license beside the QML directory for `LicenseView.qml`. Run `reuse lint`
and `tests/licensing.sh` before shipping.

File and folder creation, 2026-12-14, approved for commit on
`feature/create-file-folder`. Blank space targets the open folder, as does
Ctrl+Shift+N. A single folder's menu targets that folder. `CreateNewMenu.qml`
groups Folder and File. `NewFileMenu.qml` shows Text File, Empty File, Word,
Excel, Markdown and CSV. Show More switches to a scrollable list of extra
formats in the same seven rows. Closing resets the menu. `CreateDialog.qml`
selects just the base name and keeps the draft on failure. `backend/create.go`
pins the parent for `createFile`, `createFolder` and `createDocument`.
`backend/document.go` publishes complete blank Word and Excel files from
unnamed temporary files. Run `tests/file-creation.sh`. Undo and Redo are next.

File pane scrollbar, 2026-12-14, approved for delivery to `main`.
`FileScrollBar.qml` attaches to each listing and uses a separate track
on the right below the Details header. The pane checks for overflow at
full width so the scrollbar disappears when all items fit. The 10 px
selection gap stays available beside it.

File pane spacing, 2026-12-14, approved for delivery to `main`.
The 20 px trial was reverted. Grid, List and Details leave at least 10 px
between items and at both sides of the listing. Details uses the same gap
for its row highlight and hit area. The gesture test checks both edges at
all seven sizes.

File drag and selection, 2026-12-13, approved for delivery to `main`.
`FilePointer.qml` handles clicks and drags in all layouts. `SelectionBox.qml`
handles presses in blank space and gaps. `viewsize.js` keeps at least 10 px
between hit areas in every layout without changing the icon-to-name spacing.
Drag to select, hold Ctrl to toggle or Shift to add, and press Escape to
cancel. The box measures the visible hit areas as it scrolls and updates
the selection once on release. `FileDrag.qml` passes the tile's preview to
the desktop drag. Dropping on folders or Places opens `FileDropMenu.qml` for Copy Here,
Move Here, Link Here or Cancel. Ctrl at drop copies directly. The backend
`link` command creates an absolute symlink without replacing an existing
entry. Dropping one folder on the Places heading pins it. Desktop transfers
are copy-only and incoming copies use `TransferDialog.qml`. Run
`tests/file-gestures.sh` with QtTest and Quickshell installed.

Symlink awareness, 2026-12-13, hand-tested and committed. `listDir` reports a
link as `link` and adds a display-only `linkKind` from one stat per link, so
the tile draws the target's folder or file icon under a badge in the corner.
`stat` uses `Lstat` and returns the absolute `target` plus `targetKind`.
Double-clicking any item, or Enter, opens it: folders and links to folders
navigate, the rest goes through the guarded open, which never runs a
`.desktop` file. `properties.js` adds a Target row.

Custom Places, 2026-12-13, hand-tested and committed. Right-click blank space
in the file pane to pin the open folder, or right-click a folder to pin that
folder; a folder already in Places shows the entry disabled, and right-clicking
a pinned row removes it. Pins live in `ryofiles/view.json` as an absolute-path
list, and `places.js` parses and dedupes them. Pinned rows open through the
same navigate call as the built-ins, so the backend validates every path, and
they sit before Trash. Reordering pins stays backlog.

Standalone package prep, 2026-12-13, hand-tested. `VERSION` is the single
version source; `Config.qml` and `nix/package.nix` reflect it and
`version.test.mjs` guards the pair. `package.sh` stages a DESTDIR tree with
the launcher, lock helper, QML, backend, desktop entry and icon. The desktop
entry and launcher keep the singleton lock, pin qs and set
`RYOFILES_AUTOUPDATE=0`, so packaged installs update through the package
manager. The maintainer installed the
staged tree under `/usr` and launched it from there. The hand-test list is
`docs/hand-test-v1.0.0.md`; the review packet is
`docs/security-review-v0.15.0.md`, and the human review is still open.

View size controls, 2026-12-13, hand-tested and committed. `ViewSizePopup.qml` is a
popup with the current step, a slider and minus/plus buttons. The toolbar
size button opens it underneath, and the three-dot menu's View size row
opens the same panel beside the menu. Both read and write
`Config.setSizeStep`, which clamps one-based steps onto the seven view
modes in `viewsize.js`. Escape or an outside click closes the panel; the
toolbar popup leaves the file selection alone.

Item highlights, 2026-12-13, hand-tested and committed. `viewsize.js` sets the
inner padding from the preview size in all three layouts. The clickable
Grid highlight wraps the preview and both text lines,
and the row height follows the content as the column count changes.
List and Details still highlight the full row.

The toolbar layout button cycles through List, Grid and Details, returning
to the preferred List count. Its icon and accessible name describe the next
view. Use the Layout submenu to choose a specific List column count.

Details sizing, 2026-12-13, hand-tested and committed. All three views share one
seven-step ladder: `viewsize.js` has a `detailsMetrics` rung beside the list
and grid ones, and the Details preview, row height and text each take exactly
one step per mode, so the size button changes every view in the same order.
Details stays a table at every step, so its preview is a quarter of the shared
icon plus a menu-icon base rather than a full tile. The header keeps its 36 px
strip; only its label text follows the step.

Details resizing, 2026-12-13, hand-tested and committed. The header has a resize
target between each pair of columns. A drag redistributes their shared width.
`details.js` fits the saved widths to the pane without changing preferences
on window resize. Keep the outside-click overlay's cursor unset so the
horizontal resize cursor can appear above the dividers.

Details, 2026-12-13, hand-tested and committed. Choose Layout → Details for one
row per file. Name stays first. The other columns can be moved or hidden.
Drag a divider to resize. Right-click the header or use Choose columns for
Owner, Permissions and Reset columns. The chooser stays open across toggles
and resets. Press Escape, click outside or click the header button to close
it. Private view settings save the visible columns, order and widths.
`DetailsModel.qml` requests metadata in
batches, prioritises visible rows and ignores replies for old listings.
Size shows immediate item counts for folders. Recursive byte totals remain
in Properties and the selection footer. The launcher test now checks both
the backend and updater builds.

List rows, 2026-12-13, hand-tested and committed. All three List layouts show only
the icon or preview and the name inside the highlight. Details has a Type
column. Grid retains its captions.

List layouts, 2026-12-13, hand-tested and committed. The three-dot menu shows the
preference on a single Layout row. Click it to open the submenu to the left
(right in RTL) with Grid, List and Details choices. List defaults to two files across
and also offers one or three. Config saves
the view and preferred List count in `ryofiles/view.json` under the config home.
`viewsize.js` fits the pane without updating that preference. The rest of
the three-dot menu is still open.

Feature planning, 2026-12-07: `ROADMAP.md` and `BACKLOG.md` now spell out the
planned one-, two- and three-column List layouts, a separate resizable Details
table, Places and file drag-and-drop behavior, desktop file clipboard support,
context-menu creation, Undo/Redo surfaces, mounting unmounted devices, and
basic permission editing. This records planned behavior only; no app features
were implemented in this documentation update.

The standalone history starts with snapshot commit `9e12b91`; older commit
IDs in `FIXES.md` belong to the private Ryoku worktree. Check `git log` and
`git status` before acting; this section goes stale.

v0.8.0 phase 3 added UI cancellation in `serve.go` and `Backend.qml`. Cancel is
registered when a request is queued, so leaving a folder stops both running
and queued decoders.

v0.9.0 frame polish added `Sidebar.qml` and `RailHead.qml`. The toggle closes
the tree fully in Wide and Medium, Compact opens it as an overlay drawer, and
`backend/devices.go` supplies mounted disks and partitions.

The fast-scroll bug: any backend failure used to emit `failed` without a kind,
and the main window replaced the listing with the static mockup. Thumbnail
failures and queue overflow during fast scrolling triggered it. The failure
signal now carries a kind. Since the 2026-12-03 start-folder fix no failure
draws the mockup at all: a failed read leaves the listing empty and shows the
notice. Verified with 285 files in `/mnt/storage/Pictures/Wallpaper &
PFP/ReZero`: a simulated thumbnail failure kept all 285 files.

Start folder, 2026-12-03: issue #10, a machine without `~/Documents` started
on a failed listing that showed the static mockup rows as if they were real
files. `backend/userdirs.go` adds a `startPath` command (XDG
`XDG_DOCUMENTS_DIR`, then `~/Documents`, `~/Pictures`, `~/Downloads`, then
home, first existing directory wins) and `MainWindow.qml` asks for it at
startup instead of hardcoding a guess. No failure draws the mockup: a failed
read leaves the pane empty and shows "This folder cannot be opened" (or, since
2026-12-23, "There is no folder at that path") in the
pane and the status strip, and the next good listing clears the notice. A
`startPath` failure, for example an installed backend older than the command,
silently falls back to listing the default folder, so new QML never dies
against a stale binary; the menu launcher runs the binary built at install
time, which is why the README tells testers to re-run `./install.sh` after
updating. The `staticFiles` block stays only as the sentinel-path fixture the
backend test guards.

Session restore and home cold start, 2026-12-15: the app remembers the tabs
it had open. `MainWindow.qml` writes `~/.config/ryofiles/session.json`
(debounced 500 ms after changes, on window close and at destruction) holding
each tab's folder, history, index, search bar state, filters and selection,
the tab order and the active tab. `quickshell/lib/session.js` (pure JS with
Node tests) validates the file on read: 256 KB max, 64 tabs, 100 history
entries, 500 selected paths, only absolute paths, `~` forms and the `trash:`
sentinel, no NUL, text fields capped, filter values normalized against a
fixed allowlist, duplicate ids reassigned, and any structural failure yields
null so the app falls back to `startPath`. It also expands `~` against HOME
so history entries match the backend's resolved paths. A saved session is
only navigation hints: the backend validates every path again when it lists
or acts, and a restored search reruns rather than trusting saved results.
`startPath` now answers home always, so cold boot opens `~` instead of
Documents and the XDG user-dirs parsing from 2026-12-03 is gone;
`backend/userdirs.go` is a few lines again. `tests/session.sh` drives three
launches against one disposable home: cold boot lands on home, a built
session restores (order, active tab, history, rerun search, per-tab
selection), and the close-time save is what the third launch reads. Every
other QML test seeds a session pointing at its scratch Documents folder,
because the old tests assumed the app starts there.

Thumbnail lifetime: decoded paths now live in `Backend.thumbnails`, a map
that lasts until the folder changes, instead of in each tile.
`Backend.earlier` keeps what a folder last showed as a stand-in until each file
is checked again, and `Board` makes one screen and a bit of tiles. This stops scrolling from re-requesting
previews and stops tiles that flash past from losing their thumbnail.
Verified with a probe that a rendered path survives toggling grid view off
and on.

Thumbnail refresh, 2026-12-03: issue #9, an edited image kept its old
preview for the rest of the session. The QML map survived navigation, and
the backend cache name ignored the source mtime, so even a re-render served
the same URL and Qt's per-URL image cache kept the old pixels.
`thumbnailKey` now folds the source mtime nanoseconds into the entry name,
and `Backend.resetThumbnails()` drops the resolved QML entries on navigate,
goBack and goForward. Known limit: an edit noticed while staying in one
folder refreshes only after a navigation; live invalidation landed later with
the v0.34.0 live refresh watch.

File operations, 2026-12-03: four reported bugs fixed. Move falls back to
copy-then-remove on EXDEV, with an fd-pinned removal that never follows
symlinks, honest cancel semantics and `move` added to the cancelable
commands. Operation failures carry distinct pinned messages per cause
(write-denied, no-space, source-gone) instead of one "Operation failed".
The clipboard is pruned when a trash, permanent delete, rename or Empty
Trash succeeds, pasting into the Trash is refused, and cutting into the
folder the items already live in says so. The Trash view is a merged
`listTrash` over the home trash plus gated per-mount `.Trash-$uid` roots
(`backend/trash_roots.go`), addressed by the `trash:` sentinel path; the
`trashPath` command was removed with its only consumer. See the 2026-12-03
entries in `SECURITY.md`.

Auto-update, 2026-12-04, awaiting the maintainer's hand-test: the app
watches the origin's `main` once a minute and updates itself
transactionally. `updater/` is its own Go module and the only component
that talks to the network, so the backend keeps hard rule 1. An apply
gates (https-only remote, clean tree, fast-forward only, NixOS refused,
runtime lock), builds both binaries in a scratch worktree, swaps them
atomically with rollback copies, and only then fast-forwards; the shell
live-reloads the QML, and the detached apply reports through a 0600 state
file that whichever frontend instance survives reads and acknowledges.
`Updater.qml` polls once a minute; instead of applying silently the window
prompts "Update now / Later" (the temporary shape until the settings window
grows its updates section), Later snoozes only until the next launch, apply
waits for running operations, and every failure code maps to a notice that
names the cause (POLICIES.md P5). The commit-signature gate exists and
ships off. See the 2026-12-04 entry in `SECURITY.md`.

Thumbnail performance, 2026-12-01, uncommitted until hand-tested: small stills
(PNG, JPEG, GIF, BMP, static WebP) decode in process with Go's `image`
packages under fixed caps (64 MiB, 2 MP, JPEG 1 MP), while AVIF, video, PDF,
animated WebP and oversized stills stay in the sandbox with no fallback.
Thumbnails have their own visible-first queue (1024 jobs, 8 workers, 6 Go and
6 sandbox slots) and a bulk cancel. Cache hits stream the PNG metadata with
`O_NOFOLLOW`, and eviction uses an in-memory LRU and byte index instead of
scanning the directory. Measured cold at 128 px: 1456 wallpapers in 44 to 52 s,
1833 small pins in 18 to 21 s, first 60 wallpapers in 1.3 to 1.8 s, warm
protocol hits 0.06 ms. Dolphin's Qt decoder path is still faster per large
image; the persistent decoder worker remains the next step. See the 2026-12-01
entry in `SECURITY.md`.

Predictive prefetch, 2026-12-01, uncommitted until hand-tested: the listing
warms a view-driven window three screens ahead and one behind the viewport on
a 100 ms throttle, nearest rows first, and a visible request promotes a queued
prefetch job for the same path. Prefetch skips a file that is already ready or
pending. Scheduling hardening (stale generation, reserved slots, preemption,
busy retry) and larger in-process still caps stay deferred in `ROADMAP.md`.

Backend correctness pass, 2026-11-29: the seed audit set in `OPEN-BUGS.md` is
clear, with OB-001 through OB-020 and OB-021 through OB-025 recorded in
`FIXES.md`. Path checks pin directories and symlinks, protocol replies carry
safe messages, cancel and timeouts are honest, the launcher lock is per-user,
trusted binaries are pinned by absolute path and both sandbox tmpfs mounts are
capped. The Lithic XHR flag and the `ryoku-summon` PATH lookup remain as
documented residuals. Check `git log` for the commit chain; this section goes
stale.

Pentest, 2026-11-29: OB-026 (actions reached selected files a search filter
hid), OB-027 (the Open guard missed `.kdelnk` desktop entries; it now also
asks GIO for the content type) and OB-028 (decoder output was read through
symlinks) were fixed in their own changes with tests. OB-029, a partial tree
left by a failed copy, is open.
NixOS support, branch `nixos-flake`, uncommitted until hand-tested:
`flake.nix` and `nix/package.nix` build the app with every helper tool
pinned to a store path at link time (`backend/tools.go`). The decoder sandbox
binds only the decoders' store closure (`backend/sandbox_closure.go`). Seccomp
answers `get_mempolicy` with ENOSYS, which the Nix ffmpeg needs. `nix build`
runs the full suite, sandbox probes included. On NixOS run the tests with
`nix develop`, then `go test -ldflags "$RYOFILES_TEST_LDFLAGS" ./...`. A plain
`go test` there fails on the `/usr/bin` defaults. Only x86_64 is built. See
the dated SECURITY.md entry.

Open security work: a persistent decoder worker for speed, the two residuals
above, and a human security review before any upstream PR.
v0.8.0 phase 1 added `backend/orphan_test.go` to prove a cancelled decoder
leaves no children. Phase 2 added a cBPF syscall allowlist in
`backend/seccomp.go` plus two arch files, passed to bwrap with
`--add-seccomp-fd`, with a second filter that kills TIOCSTI and TIOCSCTTY.
Both phases pass all tests and are committed in `c787ea530`.

## Handoff to Rashin

Rashin can index this standalone repo as `ryofiles` and project memories under
the `projects` scope. The vault map is at
`/home/clem/.local/share/ryoku/vault/AGENTS.md`; durable notes live in
`memory/ryofiles-security.md` and `memory/ryofiles-project.md`, and the dated
work is in `journal/YYYY-MM-DD.md`. If the index is missing, run
`rashin index add /home/clem/Projects/ryofiles-app --name ryofiles`.

To resume: read the five files listed above, check `git status`, run
`cd backend && go test -count=1 ./...`, then pick the next item from the road
map or the open security list. Never infer that work was committed from this
file alone.

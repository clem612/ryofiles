# Rebase and port progress

Last updated: 2026-12-27

- Fork target branch: `ryoku-dev/unstable-dev` at `76a9e0a`
- Port branch: `feature/ryoku-port` in `/home/ryoku/Projects/ryofiles-app-port` (renamed from `rebase/on-ryoku-dev-unstable-dev` and `/home/ryoku/Projects/ryofiles-app-rebase`)
- Port branch state: all 54 port commits rebased and committed locally at `98867c6` on top of `76a9e0a`; the handoff docs commit follows on the same branch, and the topic split is recorded below
- Topic branches: 12 local branches split the 48 code and tooling commits by topic; see `Topic branch split, 2026-12-27` below
- Worktrees: `/home/ryoku/Projects/ryofiles-app` (`fix/bug-findings` at `d93dd15`) and `/home/ryoku/Projects/ryofiles-app-port` (`feature/ryoku-port`), the single combined split-work worktree
- Backup branches: `backup/rebase-20261227-before-fork-76a9e0a` at `c5f4448` (untouched); `backup/rebase-20261226-before-fork-2efd426` untouched; `backup/phone-storage-20261227-pre-split` at `88c9db6` preserves the old phone branch
- Conflict log: `/tmp/opencode/rebase-76a9e0a-conflicts.md`
- Common ancestor for all tracked branches: `9b8983d`
- Nothing pushed. Commit only after maintainer approval.

## Topic branch split, 2026-12-27

The combined port branch `feature/ryoku-port` stays intact as
the integration branch and keeps all 54 port commits (48 code and tooling
commits plus six docs-only commits) and the complete handoff record, with the
final handoff docs commit on top. For testing and review, the 48 code and
tooling commits were copied into topic branches stacked in dependency order.
The topic commits keep their authors, dates, subjects and bodies; markdown
handoff changes were stripped from those copies so the topics do not conflict
over `AGENTS.md`, `CHANGELOG.md`, `REBASE.md`, `SECURITY.md`, `POLICIES.md`,
`FIXES.md`, `OPEN-BUGS.md` or feature docs. The six docs-only commits remain
on the integration branch.

Main code stack:

| Branch | Parent | Commits | Head | Topic |
|---|---|---:|---|---|
| `fix/search` | `76a9e0a` | 3 | `2947810` | search truncation, zero maximum size, Office files in Documents search |
| `fix/recovery` | `fix/search` | 1 | `69428c0` | backend exit recovery and restart backoff |
| `fix/transfers-trash` | `fix/recovery` | 8 | `f0625ed` | transfer staging, hard links, Trash roots, Undo/Redo identity and pruning, Empty Trash, exFAT/FAT Trash |
| `fix/views-navigation` | `fix/transfers-trash` | 6 | `884cde0` | incomplete folder sizes, navigation history guards, Home sizes, Preview counts, watch reattach and session budget |
| `fix/devices` | `fix/views-navigation` | 4 | `200a363` | honest device states, eject cleanup, polling revalidation, boot and EFI filtering |
| `fix/previews-styles` | `fix/devices` | 5 | `f802e5c` | preview replacement, Ctrl+wheel zoom, icon fallback, Home tile visibility and stale UI tests |
| `fix/selection-files` | `fix/previews-styles` | 3 | `16f63f6` | drag-selected group actions, empty-file desktop handlers, invalid UTF-8 refusal |
| `fix/security-protocol` | `fix/selection-files` | 3 | `704e6f9` | ACL guard, escaped confirmation paths and shared list/search validation |
| `fix/regressions` | `fix/security-protocol` | 2 | `1a378d5` | Qt.quit removal from QML tests and file preservation coverage |
| `feature/phone-storage` | `fix/regressions` | 7 | `00f476a` | MTP phone rows, permanent phone deletion, phone copy/move, streaming transfers, microSD checks and PTP/AFC support |

Build and tooling stack, separate from the main code stack:

| Branch | Parent | Commits | Head | Topic |
|---|---|---:|---|---|
| `fix/updater` | `76a9e0a` | 1 | `ba481da` | package-managed updater state |
| `chore/build-tooling` | `fix/updater` | 5 | `7bdec70` | Ryoku runtime lock, Go toolchain and dependencies, PIE builds, packaging and NixOS desktop build, snapshot helper |

The old pre-rebase phone branch was preserved as
`backup/phone-storage-20261227-pre-split` at `88c9db6` before the new
`feature/phone-storage` branch was created. Its uncommitted RF-QA-029 work
remains in `stash@{0}`. `feature/phone-storage` is a local branch ref at
`00f476a`; it has no separate worktree. All topic branch refs, including
`feature/phone-storage`, share the repo with
`/home/ryoku/Projects/ryofiles-app-port` and can be inspected or checked out
from there. The combined `feature/ryoku-port` branch already contains the
work from all of them.

Verification of the split:

- Every topic branch passed backend compile (`go test -count=1 -run '^$'` with
  `$RYOFILES_TEST_LDFLAGS`), `go vet`, all 44 Node test files and the updater
  Go tests.
- `feature/phone-storage` passed the full backend Go suite, `go vet`, all 44
  Node test files, updater Go tests, and offscreen `tests/device-gvfs.sh` and
  `tests/device-polling-overlap.sh` QML runs. Logs are under
  `/tmp/opencode/topic-phone-*.log`.
- The integration branch retains its earlier full matrix and installed-build
  verification recorded in the section below. Nothing was rebuilt or
  reinstalled for the topic split; the existing package still points at the
  integration worktree.

## Single-pass rebase onto fork tip 76a9e0a, 2026-12-27

All 54 port commits were replayed onto `ryoku-dev/unstable-dev` at
`76a9e0ae77313b0066f030d35300ca87e6be2d72` in one pass. The branch is
`feature/ryoku-port` in
`/home/ryoku/Projects/ryofiles-app-port`, and the rebased source commits
are locally committed at `98867c6`. The backup branch
`backup/rebase-20261227-before-fork-76a9e0a` was created at `c5f4448` and
left untouched; `backup/rebase-20261226-before-fork-2efd426` was not changed.
Nothing was pushed.

The fork update added 15 commits after the previous target `2efd426`:
`d1c6068` and `6091e94` cover restart click handling and old job event
delivery, and `8b271b1` through `76a9e0a` add job tool path and name
confinement, place resolution, drive ownership and wildcard handling. The
rebased branch contains exactly 54 port commits after `76a9e0a`; none were
skipped or dropped.

One textual conflict occurred at `4e778af` in
`quickshell/Singletons/Backend.qml`, beside the `jobChanged` declarations:
the fork adds `property var _jobsHeard: ({})` and the port adds
`signal recovered()` and `signal restartExhausted()`. The resolution keeps
all three declarations; no behavior is dropped. Other overlapping files
auto-merged. `backend/job.go` keeps the ported phone and camera storage guard
in `jobPlaceWhy` beside the fork's new path and name resolution.
`git range-diff` shows all 54 patch IDs in order, matching authors and
messages; context flags at `4e778af` and `4924e72` reflect the conflict
resolution and surrounding changes. The tree matches the dry run
`71739700e3a2f7083c5bb1453a2db07377c66470`. Details are in
`/tmp/opencode/rebase-76a9e0a-conflicts.md`.

Verification completed with the pinned environment and `umask 022`:

- Backend Go tests (`-count=1`, `-count=1 -race` in 435 s with no race,
  `go vet` with `$RYOFILES_TEST_LDFLAGS`), updater Go tests and vet, and all
  44 Node test files passed. Formatting, shell syntax and whitespace checks
  passed.
- Offscreen QML matrix: 376 entries across 47 suites and all eight style and
  mode combinations completed; 370 passed and six failed. The six were
  `live-refresh` (Lithic dark), `device-gvfs` (Material light and Fluent
  dark), `file-creation` (Material light) and `search` (Adwaita light and
  dark). The two Adwaita `search` runs also failed on the original port
  build, and the other four failed on baseline or passed on repeat; no
  rebase regression was found. Matrix logs are under
  `/tmp/opencode/rebase-76a9e0a.4h7eat/`.
- Private headless Weston checks passed for restart, exit recovery and
  navigation. Headless Sway keyboard-focus checks passed on the installed
  package for the focus-sensitive suites; source-tree and one package
  `live-refresh` runs had pre-existing dark-mode timing misses that passed on
  repeat. `release.sh`, `archive.sh`, `package-release.sh`, launcher,
  low-space and `transfer-storage.sh` NixOS branch checks passed with pinned
  `bsdtar` and tools.
- Nix package built at
  `/nix/store/m2s1g4j400y3wq8zbfb6xw2n7gh38ymz-ryofiles-0.36.1`;
  `.nix-ryofiles` and `~/.local/bin/ryofiles` point to it and
  `diff -rq quickshell/` matches the packaged QML.
- Mixed-version frontend and backend checks passed in both directions
  (new frontend with old backend and old frontend with new backend): each side
  showed two Undo entries before and after, restored names and bytes, and
  reported success. Evidence is
  `/tmp/opencode/rebase-76a9e0a.4h7eat/mixed-result.txt`.
- Live visible installed-build test passed on the maintainer's native Wayland
  desktop with the installed package, an isolated temporary config and cache,
  and a disposable fixture: open folder, preview, rename, recovery after
  isolated helper restart, Undo and second-launch selection. Screenshots
  `01-open.png` through `06-second-launch.png` and logs are in
  `/tmp/opencode/rebase-76a9e0a.4h7eat/live-pkg3/` and `live-pkg3.log`
  (`STOCK PASS`). The test window closed, the fixture and isolated profile
  were removed, and the desktop returned to workspace `ws-28`.

## Pre-existing findings observed during the rebase, 2026-12-27

These were reproduced on the rebased candidate and on the original port or
fork build; they were not fixed in the rebase. The open items are recorded
as OB-040 through OB-043 in [OPEN-BUGS.md](OPEN-BUGS.md).

- OB-040: With the backend exiting during navigation, opening `/B` lost the
  previous history entry (`["/B"]`), Back duplicated the destination
  (`["Documents","/B","/B"]`), and Forward after restart produced
  `["/B","/B"]`. Evidence: `probe-results.txt`.
- OB-041: When the backend exited after a rename whose plan preview had not
  been drawn, the files were renamed and job undo restored them, but the
  window kept no Undo entry. With the preview drawn, the Undo entry was
  present. Reproduced on candidate, pre-rebase port and fork. Evidence:
  `completion.log` and `completion2.log`.
- OB-042: Writing a file before the pending directory watch is confirmed
  could miss its `dirChanged` event on candidate and pre-rebase port; waiting
  for watch confirmation made both pass. Evidence: `watch-summary.log`.
- OB-043: The automated About harness could pass both assertions and then
  crash Quickshell at shutdown; one Material dark port run and one candidate
  run exited 143 or 99, while the other candidate runs passed. Evidence:
  `real-license/port-material-dark.log` and
  `licensing-rest/licensing-material-dark.log`.

Environment and fixture notes:

- On this NixOS host, `tests/style-gate.sh` and `tests/open-folder.sh` fail
  in the same way on the fork and port baselines; `transfer-storage.sh` takes
  its FHS branch unless forced to the NixOS branch. Candidate NixOS branch
  runs passed with pinned tools.
- `tests/licensing.sh` needs `RYOKU_FLOCK` set to the pinned `flock` because
  `/usr/bin/flock` is absent on NixOS. Candidate basic and real-license runs
  passed; the shutdown crash above affected one additional Material dark
  run.
- Flaky pre-existing suites (`device-gvfs` Material light and Fluent dark,
  `file-creation` Material light, `search` Adwaita light and dark,
  `live-refresh` Lithic dark) failed in the 376-run matrix and passed on
  repeat or on the fork/port baseline; no rebase regression was found.

## Single-pass rebase onto fork tip 2efd426, 2026-12-26

All 32 port commits were replayed onto `2efd426` in one pass. The conflict log
records every textual conflict and semantic conflict, including the later
semantic fixes. The branch has exactly 32 port commits after the follow-up
`tests/DragSelectionActions.qml` adaptation was folded into the drag-selection
commit (`83fbe75`). The backup branch was not modified.

Semantic resolutions:

- Kept the fork's `gsBin` pin alongside the ported `terminalExecBin` pin in
  `backend/tools.go`.
- Routed `gio` through `runGioCommand` while preserving the fork's `gioLock`
  file descriptor handoff via `ExtraFiles` and pinning `XDG_DATA_HOME` for
  `gio trash`.
- Renamed the ported `openTarget` struct to `openTargetInfo` because the fork
  has `openTarget(ctx, path)` in `backend/job_ask.go`.
- Renamed the ported fd-based `stampAt` helper to `transferStampAt` so the
  fork's job `stampAt(path)` helper stays intact.
- Kept the fork's on-demand Trash identity (`OriginalPath` through `stat` and
  `statPaths`) and adapted `backend/trash_data_home_test.go`,
  `backend/filename_identity_test.go` and the final `tests/DragSelectionActions.qml`
  changes to it instead of restoring per-entry Trash record reads.
- Preserved fork file jobs, recipes, shelves, drawer, mount Trash discovery,
  on-demand properties identity and multi-step history operations while
  extending the ported guards to them.
- Dropped upstream `BUG_REPORT.md` changes throughout.

Verification passed on the rebased tree with the pinned environment and
`umask 022`: backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS`), updater Go tests and vet, all 44 Node test files,
the offscreen QML suite (including all eight style and mode combinations for
the UI-heavy suites), `tests/release.sh`, `tests/archive.sh` with pinned
`bsdtar`, and `tests/transfer-storage.sh` with its NixOS branch forced under
pinned tools. Logs are saved at `/tmp/opencode/rebase-2efd426-full-go.log`,
`/tmp/opencode/rebase-2efd426-race-vet.log`,
`/tmp/opencode/rebase-2efd426-updater-node.log` and
`/tmp/opencode/rebase-qml-*.log`.

Environment and baseline notes:

- `tests/style-gate.sh` fails at `lithic dark` identically on untouched
  `2efd426`: its isolated home does not seed `langs.json`, so the Arabic
  mirroring fixture cannot switch `I18n.rtl`. This is a pre-existing fork test
  fixture gap, not a rebase regression.
- `tests/licensing.sh` and `tests/open-folder.sh` fail on this NixOS host
  because they take their FHS branch (no `/etc/NIXOS`) and call `/usr/bin/flock`.
- `tests/transfer-storage.sh` fails unchanged on this host for the same branch
  reason (`bwrap` cannot exec `/bin/bash`), but its NixOS branch passes in a
  temporary copy under pinned `bwrap` and coreutils.
- After the rebase, the Nix package was rebuilt at
  `/nix/store/azis4yiqnmzxkkwqgmmf5ankih6fdfyc-ryofiles-0.36.1` and linked
  from `.nix-ryofiles` and `~/.local/bin/ryofiles`; `diff -rq quickshell/`
  against the packaged QML is clean. Installed backend probes passed for
  empty-file opening and UTF-8 path identity
  (`/tmp/opencode/rebase-installed-empty-probe.log`,
  `/tmp/opencode/rebase-installed-utf8-probe.log`). Private headless Weston
  runs passed for the installed launcher smoke launch, `double-click-open`
  and `live-refresh` for both workspace and installed QML in `lithic/dark`
  and `material/dark`, and installed `drag-selection-actions` in both designs
  with direct action calls replacing the four shortcut presses because
  headless Weston does not activate windows (the offscreen run keeps the
  shortcut checks). Logs are saved as
  `/tmp/opencode/rebase-installed-wayland-smoke.log`,
  `/tmp/opencode/rebase-wayland-double-click.log`,
  `/tmp/opencode/rebase-wayland-live-refresh.log` and
  `/tmp/opencode/rebase-wayland-dsa-installed-*.log`.

## 9eb8dae open empty files with desktop handlers, 2026-12-26

Approved by the maintainer and committed locally on 2026-12-26. The fork
already opens regular and empty files on double-click
through `MainWindow.activateEntry`, so upstream's `Files.activates(kind)` gate
fix from the RF-QA-028 work was not added. `tests/DoubleClickOpen.qml` and
`tests/double-click-open.sh` are adapted to the fork with
`Config.setOpenHere(false)` so they exercise the guarded backend open path;
`tests/keyboard.sh` now uses a non-empty `notes.txt` fixture because its mock
`gio open` test does not cover the new zero-size handler path. `BUG_REPORT.md`
stays absent.

Verification: backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
`$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 43
Node test files, all eight offscreen style/mode runs of
`tests/double-click-open.sh`, and the broader offscreen QML batch passed;
`tests/archive.sh` could not run because `bsdtar` is not installed. Private
headless Weston Wayland runs passed in `lithic/dark` and `material/dark` for
workspace and installed QML
(`/tmp/opencode/wayland-9eb8dae-dco-{ws,inst}-{lithic,material}-dark.log`).
The rebuilt package at
`/nix/store/bbz39hnk25wrm36fpjkxw9q2cjafji8m-ryofiles-0.36.1` passed its
package checks (`diff -rq` clean against `quickshell/`), an installed-backend
wire probe opened an empty file through an `application/x-zerosize` fixture
and a non-empty file through `text/plain`, and an installed launcher smoke
launch passed under private Wayland
(`/tmp/opencode/wayland-installed-9eb8dae-smoke.log`). The desktop entry and
`~/.local/bin/ryofiles` point at the package launcher. No premade hand-test
folder was created per the 2026-12-25 maintainer request.

## Home and preview follow-up, 2026-12-26

This local correction to `1a23a0f` is separate from upstream `8d0be1d`.
The layout fixture showed four folders on Home at `e62f68c` and `d537ff3`,
then zero at `1a23a0f`, `8e99627` and with the icon port alone. A visible
request for the same picture took priority over the folder cover. Ignoring
the earlier reply also stranded four callbacks, leaving Home waiting.

The new request now takes those callbacks. Only its reply can publish a
preview, and cancelling it releases all waiting views once. This keeps the
fork's priority queue and the stale reply guard. [Nautilus collects
callbacks for the same image](https://github.com/GNOME/nautilus/blob/main/src/nautilus-thumbnails.c#L517-L547)
and [Dolphin checks that the preview job is running and the item is still listed](https://github.com/KDE/dolphin/blob/master/src/kitemviews/kfileitemmodelrolesupdater.cpp#L556-L573).
Ryofiles tracks the current request separately for each path and size.

The old thumbnail test logs also showed two reads of deleted images during
refresh and cache clearing. On a successful refresh, `Backend.qml` now
discards older images for that path. Clearing the cache discards them all.
Ordinary navigation and live edits can still reuse temporary images.

The new checks in `tests/ThumbnailReplacement.qml` reproduced both problems
before correction. All eight style and mode combinations passed after it.
`tests/layout.sh` passed at scales 1 and 1.6. The four Home folders, preview
replacement and restart passed on private Wayland in Material and Lithic
dark with both source and installed files. The missing-image warnings are
gone. After the tests finish, the existing QML shutdown warnings match
the earlier builds. The icon tests passed all eight combinations on both
builds, offscreen and on private Wayland.

One concurrent `tests/live-refresh.sh` run stopped after the missing-folder
messages. All eight isolated style and mode runs passed. The cause of the
single failure remains unconfirmed. The test corrections for gestures and
split view are a separate local change.

`./install.sh` installed the combined build at
`/nix/store/za3bjkb15xxsv5rv87262xcpy5nxv305-ryofiles-0.36.1`.
The desktop entry and local launcher resolve to it. The launcher opened
the packaged QML in private Weston. Logs are in
`/tmp/ryofiles-8d0be1d.kuNgUhNw/final/`. The follow-up is committed locally on
`rebase/on-ryoku-dev-unstable-dev`.

## Local Preview follow-up, 2026-12-26

The partial count wording fix is separate from the upstream queue.
The updated Preview test reproduced “1 files” before the fix and passed
all eight style and mode combinations after it. Source and installed
checks passed on private Wayland in Material and Lithic dark, with Sway
for keyboard focus and Weston for the folder counts. The installed launcher
opened `/nix/store/2c3zrra28yjs1nacp6y8vfia0n2qxwk0-ryofiles-0.36.1`.
Verified live and committed locally at `f1081a2`. The next upstream port remains `6427be3`.

## Tracked source branches

| Source branch | Tip | Unique work to port | State |
|---|---|---|---|
| `fix/bug-findings` | `d93dd15` | All 28 commits after the common ancestor are committed on the port branch. The source RF-QA-028 commit is covered by the fork's existing `MainWindow.activateEntry` path and the adapted `1dca2d7` tests. | Complete |
| `fix/preservation-and-packaging` | `dad9009` | 10 unique commits after shared `e2c27ad`; the shared first 5 commits are in the `fix/bug-findings` Wave A plan | Complete |
| `feature/phone-storage` | `88c9db6` | RF-QA-025 commit `88c9db6` plus RF-QA-029 changes ported from its worktree | Complete |
| `feature/experimental-snapshot-helper` | `d2b3e3a` | 1 commit on top of `e62f68c` adding the experimental release helper; neither upstream nor the fork contains it | Complete |

- No tracked branch is an ancestor of `ryoku-dev/unstable-dev`.
- `fix/transfer-and-release-safety` has 0 unique commits: its tip is
  `9b8983d`, the same as `unstable` and the common ancestor, with no worktree.
  Nothing to port unless that branch is updated.
- The duplicate backup branches are stashed under hidden refs in
  `refs/stash-backup/` (not deleted), so they do not appear in `git branch`.
  Ignore them for porting; list them with
  `git for-each-ref refs/stash-backup`. Only the active branches above and
  the port records below matter.
- Suggested port order: `fix/preservation-and-packaging`, then
  `feature/phone-storage`, then cherry-pick
  `feature/experimental-snapshot-helper`. The `fix/bug-findings` chain is
  complete, including the local RF-QA-028 source commit `d93dd15`. The phone
  branch is based on `fix/bug-findings` at `9eb8dae`, before `d93dd15`; the
  preservation branch shares the first 5 commits of the `fix/bug-findings`
  Wave A chain, and the snapshot-helper branch is based directly on the fork
  without the port commits, so it must be cherry-picked rather than merged.
  Re-run the conflict pre-check after each port because later ports change the
  head these branches will land on.

## Rules for every port

These are the maintainer's rules, agreed 2026-12-25 and updated 2026-12-26
after the maintainer asked for a live desktop hand test on every port. Each
upstream commit gets its own multistep port in this order. Do not batch two
upstream commits into one port or skip a stage.

1. **Report as you go.** Before each step or tool call, tell the maintainer in
   plain language what you are about to do and why. After it finishes, report
   what happened, including failures, conflicts and unexpected changes. Keep
   the updates readable while the work is happening, not only at the end.
2. **Check conflicts against the fork first.** Read the upstream commit's diff
   and compare every changed file and behavior with `ryoku-dev/unstable-dev`.
   Run a dry-run merge against the current port head before editing. Where the
   fork and upstream both changed the same behavior, decide which side is
   stronger and safer, keep the stronger behavior, and report the decision to
   the maintainer. Never blindly take "ours" or "theirs".
3. **Port one commit and its tests and docs.** Apply the code on top of the
   previous upstream port, adapt its tests to the fork harness, and update the
   fork docs. Do not restore deleted fork components or add upstream
   `BUG_REPORT.md`. One concern per file, small files with tests.
4. **Run the automated checks.** Run the relevant Go tests (including race
   and vet where applicable), Node tests, and offscreen shell tests. Run all
   eight style and mode combinations where the change is user-visible. Fix
   failures before moving on.
5. **Test in a private Wayland window.** Run the port and the installed build in
   a private headless Weston compositor with `QT_QPA_PLATFORM=wayland`, not
   only offscreen. Save the log and check for QML errors.
6. **Install a working app.** Build and install the port through `./install.sh`
   so the maintainer can open it from the app menu or `~/.local/bin/ryofiles`.
   Record the installed store path here, verify the packaged QML matches the
   workspace, and smoke launch the installed package under private Wayland.
7. **Hand test on the maintainer's real desktop screen.** After the private
   Wayland run and install pass, open the installed build on the maintainer's
   actual Ryoku desktop and exercise the user-visible change with real pointer
   and keyboard input, the way the maintainer would. Use a disposable fixture
   and isolated temporary `XDG_CONFIG_HOME` and `XDG_CACHE_HOME` so the
   maintainer's real session and files stay untouched. Check the visible
   dialogs, labels and results in screenshots and check the on-disk results.
   Save the screenshots and relevant log excerpts, then close the test app,
   remove the fixture and restore anything temporary such as the clipboard.
   Report the live test result in plain language and ask for approval to
   commit. (Per maintainer request on 2026-12-25, skip creating manual
   `Ryofiles-Port-*` hand-test folders when automated, private Wayland,
   installed verification and the live desktop hand test all pass.)
8. **Respect the commit gate.** Do not commit or push until the maintainer has
   approved the change after the live hand test (or explicitly asks to
   commit). Keep each port as one logical commit with a `Note:` trailer, and
   update `CHANGELOG.md`, `SECURITY.md` when security-relevant, `AGENTS.md`,
   and this file. Never use `--no-verify`. Do not push until asked.
9. **Report compromises after every commit.** After each port and commit,
   state plainly whether any compromise was made while porting or rebasing,
   including functional tradeoffs, dropped upstream changes, testing shortcuts
   and compatibility fallbacks, or say that there were none.

## Per-port checklist

Every upstream commit follows this multistep checklist:

- [ ] Run the conflict pre-check and write the fork-vs-upstream decision here.
- [ ] Port the one commit sequentially on top of the previous upstream port.
- [ ] Adapt tests and docs to the fork:
  - Do not add upstream `BUG_REPORT.md`; record user-facing notes in
    `CHANGELOG.md`, security notes in `SECURITY.md`, and state in `AGENTS.md`.
  - Keep fork QML names and layout (`Stage`, `Paper`, `FindBar`, tabs inside
    `MainWindow.qml`, sidebar rows in `Sidebar.qml`, `SettingsWindow.qml`).
  - Adapt upstream tests to the fork harness rather than restoring deleted
    fork components.
- [ ] Run relevant Go tests, Node tests, and offscreen shell tests, including
  all eight style and mode combinations for user-visible changes.
- [ ] Run the port in a private Wayland window and keep the log.
- [ ] Run `./install.sh`, record the installed store path, verify packaged QML
  and smoke launch the installed package under private Wayland.
- [ ] Run the live hand test on the maintainer's real desktop screen with the
  installed build, a disposable fixture and isolated temporary config and
  cache. Verify the visible change and on-disk results, save screenshots and
  log evidence, then close the test app, remove the fixture and restore any
  temporary state such as the clipboard.
- [ ] Report the live test result in plain language, update this file and
  request approval. Commit only after approval.
- [ ] Report after the commit whether any compromise was made while porting or
  rebasing.

## Fork-specific findings from the advance check

- The fork is 110 commits ahead of the common ancestor and rewrote much of the
  UI. Upstream patches frequently conflict in `quickshell/MainWindow.qml`,
  `quickshell/Singletons/Backend.qml`, QML test harnesses and the docs.
- The fork does not carry `BUG_REPORT.md`. Drop that file from upstream ports
  and move any needed facts into the fork's own docs.
- The fork replaced/removed `quickshell/TabBar.qml` (tab strip logic now lives
  inside `MainWindow.qml`) and `quickshell/nav/TreeRow.qml` (sidebar rows live
  in `Sidebar.qml`). Do not restore those components blindly; adapt the device
  and tab changes to the fork's layout.
- Most other upstream-only files (`backend/history.go`,
  `backend/transfer_*.go`, `backend/trash_empty.go`,
  `quickshell/lib/devices.js`, `quickshell/lib/icons.js`,
  `updater/info.go`, etc.) are new files from earlier commits in the upstream
  chain. Porting in upstream order brings them in with the introducing commit;
  re-run the dry run after each port so prerequisite files are present.
- Current dry-run result: all 22 remaining commits conflict somewhere against
  the current head (docs at minimum, plus the code hotspots listed below).
  No remaining commit is being skipped.

## fix/bug-findings ported commits

| Upstream | Fork port | Upstream title | Notes |
|---|---|---|---|
| `deb76f5` | `af63c86` | only mark search truncated with an extra match | Ported before these rules. |
| `19ab616` | `7ad3b88` | pin a Ryoku runtime with RyokuMark | Ported before these rules; fork port updates `flake.lock`. |
| `9b5ed89` | `b6acdef` | honor a zero maximum search size | Ported before these rules. |
| `51b6385` | `eb40aa4` | include Office files in Documents search | Ported before these rules. |
| `091952f` | `b3b47b5` | recover safely after backend exits | Ported before these rules. Offscreen checks passed: `tests/backend-restart.sh`, `tests/old-backend.sh`, `tests/live-refresh.sh`, `tests/launch.sh`. Premade folder exists at `/home/ryoku/Ryofiles-RF-QA-020` with `TEST-STEPS.md`. Private Wayland and `./install.sh` verification were not separately recorded. |

Earlier ports predate rules 2 and 3; do not treat those checks as done for new
ports. Revisit them if the maintainer asks for a combined hand test.

## RF-QA-028 source commit on fix/bug-findings

Source: `/home/ryoku/Projects/ryofiles-app`, branch `fix/bug-findings` at
`9eb8dae`, plus local commit `d93dd15` on 2026-12-26. The source worktree was
clean after the commit.

- Commit: `d93dd15` `[ryoku] ryofiles: open regular files on double-click`.
- Modified: `AGENTS.md`, `BUG_REPORT.md`, `CHANGELOG.md`, `SECURITY.md`,
  `quickshell/lib/files.js`, `quickshell/lib/files.test.mjs`.
- New: `tests/DoubleClickOpen.qml`, `tests/double-click-open.sh`.
- Change: `files.js` `activates(kind)` accepts every non-empty listed kind, so
  double-clicking a regular or empty file reaches the existing guarded
  `stat`/`open` path instead of only folders and links.
- Verification on the source worktree: `quickshell/lib/files.test.mjs` and
  `tests/double-click-open.sh` passed before the commit. Maintainer hand
  testing is still pending.
- Fork port status: the adapted `tests/DoubleClickOpen.qml` and
  `tests/double-click-open.sh` are in the verified `9eb8dae` port at `1dca2d7`
  above. The `files.js` change is not needed in the fork because it has no
  `activates(kind)` gate; `MainWindow.activateEntry` already handles regular
  and empty files. `BUG_REPORT.md` stays absent.

## fix/bug-findings remaining plan (upstream chronological order)

Port in this order because later upstream commits modify files introduced by
earlier ones. Waves are for reporting and hand testing, not permission to skip
the per-commit checklist.

### Wave A: transfers, Trash, Undo and Redo

- [x] `7eda6b3` guard Undo and Redo against replaced files (ported at `50cd2f0`)
  - Adds: `backend/history.go`, `backend/history_test.go`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/{create,document,errors,handler,link,operations,permissions,protocol,serve,trash_restore}.go`,
    `docs/hand-test-v1.0.0.md`, `docs/known-limitations.md`,
    `quickshell/CreateDialog.qml`, `quickshell/MainWindow.qml`,
    `quickshell/Singletons/Backend.qml`, `quickshell/lib/history.js`,
    `quickshell/lib/history.test.mjs`, `quickshell/lib/protocol.js`,
    `quickshell/lib/protocol.test.mjs`, `tests/UndoRedo.qml`.
  - Fork-vs-upstream decision: kept the fork's `copyLog` move cleanup,
    `renameAll`, `extract`, `compress`, `shrink`, `recipe` multi-step history,
    and git commit/branch undo entries, while adopting upstream's stronger
    `statx` (`STATX_INO | STATX_TYPE | STATX_BTIME`) `historyGuard` + `history`
    wire command across all file mutations and extending it to `renameAll`,
    `extract`, `compress`, `shrink`, and `recipe` steps. In `_applyRecipe`,
    Redo propagates newly returned `historyId`s from earlier steps in the same
    recipe run (such as `shrink` -> `move`) while still enforcing stored
    identities for untouched files. Dropped upstream `BUG_REPORT.md` changes.
  - Verification: `backend` Go tests (`-count=1`, `-count=1 -race`, `go vet`),
    `updater` Go tests (`-count=1`, `go vet`), all 41 Node tests, all 8
    style/mode combinations of `tests/undo-redo.sh`, plus `tests/recipe.sh`,
    `tests/names.sh`, `tests/archive.sh`, `tests/conflict.sh`,
    `tests/permissions-edit.sh`, `tests/file-creation.sh`, and
    `tests/old-backend.sh` offscreen (zero QML errors). Private headless Weston
    Wayland (`QT_QPA_PLATFORM=wayland`) passed `WaylandUndoCheck`
    (`/tmp/opencode/wayland-7eda6b3.log`) and an installed launcher smoke launch
    (`/tmp/opencode/wayland-installed-7eda6b3.log`).
  - Installed store path: `/nix/store/a0x8zmwpdkzcw8qdp7cb4pxp5w6rshz9-ryofiles-0.36.1`
    (linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`).
  - Premade hand-test folder: `/home/ryoku/Ryofiles-Port-7eda6b3/` with
    `/home/ryoku/Ryofiles-Port-7eda6b3/TEST-STEPS.md`.

- [x] `584f770` preserve hard links in folder transfers (ported at `4db3506`)
  - Adds: `backend/acl.go`, `backend/copy_metadata.go`, `backend/copy_tree.go`,
    `backend/move_cleanup.go`, `backend/transfer*.go`, transfer tests,
    `tests/transfer-storage.sh`.
  - Depends on `7eda6b3` for `backend/history.go`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `SECURITY.md`,
    `backend/{dataloss_test,errors,errors_test,handler,movedev_test,ob004_test,operations,serve,trash_restore}.go`,
    `docs/hand-test-v1.0.0.md`, `docs/known-limitations.md`,
    `tests/{Pause.qml,pause.sh}`.
  - Fork-vs-upstream decision: adopted upstream's staged transfer pipeline
    (`transfer*.go`, `copy_tree.go`, `copy_metadata.go`, `move_cleanup.go`,
    `transfer_hardlink.go`) and non-cancellable publication boundary
    (`beginPublication` in `serve.go` and `trash_restore.go`), which are
    stronger than the fork's un-staged `copyPathAt`/`copyLog` walker.
    Preserved the fork's `waitWhilePaused` checks (in `transferEntry` before
    inspecting replacements, `copyAt`, `copyChildren`, `copyWithContext`),
    `measure` byte-progress tracking, `staysInFolder` undo destination names in
    `selectDestination`, and `msgReplaceHoldsSource` for replacing an ancestor
    folder that contains the source. Updated `backend/dataloss_test.go`,
    `backend/transfer_failure_test.go`, `backend/transfer_cancel_test.go` (to
    drain `id: 0` progress events), and `tests/Pause.qml` / `tests/pause.sh`
    (to observe the staging dir during copy and use 1,000 files for ~3s timing
    under per-file `fsync`).
  - Verification: `backend` Go tests (`-count=1`, `-count=1 -race`, `go vet`),
    `updater` Go tests (`-count=1`, `go vet`), `tests/transfer-storage.sh`,
    all 41 Node tests, `tests/undo-redo.sh`, `tests/conflict.sh`,
    `tests/pause.sh`, `tests/file-gestures.sh`, `tests/recipe.sh` offscreen
    (zero QML errors), `WaylandTransferCheck` on private headless Weston
    (`QT_QPA_PLATFORM=wayland`, `/tmp/opencode/wayland-584f770.log`), and an
    installed launcher smoke launch (`/tmp/opencode/wayland-installed-584f770.log`).
  - Installed store path: `/nix/store/ndclnx2rzg4mlg088vqb4zdph6pc3sff-ryofiles-0.36.1`
    (linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`).
  - Premade hand-test folder: `/home/ryoku/Ryofiles-Port-584f770/` with
    `/home/ryoku/Ryofiles-Port-584f770/TEST-STEPS.md`.

- [x] `e368b3d` locate and empty the configured home Trash
  - Adds: `backend/trash_data_home_test.go`, `backend/trash_empty.go`,
    `backend/trash_empty_test.go`, `quickshell/ConfirmationPaths.qml`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/{errors,errors_test,list,model,obf12_test,orphan_test,search,trash,trash_item,trash_item_test,trash_roots,trash_test}.go`,
    `docs/hand-test-v1.0.0.md`, `docs/known-limitations.md`,
    `quickshell/FileContextMenu.qml`, `quickshell/MainWindow.qml`,
    `quickshell/OperationDialog.qml`, `quickshell/Singletons/Backend.qml`,
    `quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
    `tests/undo-redo.sh`.
  - Fork-vs-upstream decision: kept fork's `ListResult.Dated`, `OperationDialog`
    `undoable`/`taken`/`secret`/`help`/`selected` parameters, and `Stage`/`Paper`
    layout (`unsupportedNamesLabel` sits above `listingPane` without modifying
    `Paper.qml`), while adopting upstream's strict `XDG_DATA_HOME` Trash
    resolution, `gio trash` env pinning, safe `trash_empty.go` deletion,
    `unsupportedNames` checks, unmapped Trash path handling, and
    `ConfirmationPaths.qml`. Dropped `BUG_REPORT.md` changes.
  - Verification: `backend` and `updater` Go tests (`-count=1`, `-count=1 -race`,
    `go vet`), all 41 Node tests, `tests/undo-redo.sh`, `tests/keyboard.sh`,
    `tests/file-gestures.sh`, `tests/search.sh`, `tests/conflict.sh` offscreen
    (zero QML errors), `WaylandTrashCheck` on private headless Weston in
    `lithic/dark` and `material/dark` (`/tmp/opencode/wayland-e368b3d-*.log`),
    and an installed launcher smoke launch
    (`/tmp/opencode/wayland-installed-e368b3d.log`).
  - Installed store path: `/nix/store/5ik6l31x2k3adgjmlsvyrixfq9a1gqnq-ryofiles-0.36.1`
    (linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`).

- [x] `c6b525d` replay Keep Both names in Undo and Redo
  - Depends on `7eda6b3` (`backend/history.go`) and `584f770`
    (`backend/transfer_destination.go`).
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/protocol.go`, `docs/hand-test-v1.0.0.md`,
    `docs/known-limitations.md`, `quickshell/lib/history.js`,
    `quickshell/lib/history.test.mjs`, `tests/Conflict.qml`,
    `tests/conflict.sh`.
  - Decision: kept `staysInFolder` for `conflictRefuse` alongside
    `copyNamed`/`moveNamed` + `historyName` (`conflictKeepBoth` + `validNewName`),
    so both the fork's named move/copy contract and Keep Both Undo/Redo replay
    work without overwriting; dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `-race`, `go vet`), 41 Node
    tests, 8-way `tests/conflict.sh`, `tests/undo-redo.sh`, private headless
    Weston (`tests/Conflict.qml` in `lithic/dark` & `material/dark`),
    `./install.sh` (`/nix/store/5829yh1d1n6zv9xprsvs54jqag5r3x61-ryofiles-0.36.1`)
    + smoke check.

- [x] `e2c27ad` prune undo history for permanently deleted Trash items
  - Fork overlap: `CHANGELOG.md`, `quickshell/MainWindow.qml`,
    `quickshell/lib/history.js`, `quickshell/lib/history.test.mjs`,
    `tests/UndoRedo.qml`.
  - Decision: adapted `pruneDeleted` to recurse into fork-only `recipe` entries
    (preserving `name` and surviving parts) and treat `shrink`/`extract`/
    `compress` on Redo and `commit`/`branch` uniformly alongside upstream kinds;
    numbered the new QML test block as section 11 after the fork's section 10
    permissions test; dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `go vet`), 41 Node tests,
    8-way `tests/undo-redo.sh`, private headless Weston (`lithic/dark` &
    `material/dark`), `./install.sh`
    (`/nix/store/dj97wmgl8na5n0alnd0i587g8kvvjdm5-ryofiles-0.36.1`) + smoke
    check.

- [x] `b57eea9` report only verified Empty Trash removals
  - Depends on `e368b3d` (`backend/trash_empty.go`).
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/{clipboard,clipboard_test,clipboard_wayland,clipboard_wayland_test,errors,errors_test,handler,protocol,protocol_test,trash_item,trash_test}.go`,
    `quickshell/MainWindow.qml`, `quickshell/Singletons/Backend.qml`,
    `quickshell/lib/clipboard.js`, `quickshell/lib/clipboard.test.mjs`,
    `quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
    `tests/DesktopClipboard.qml`, `tests/desktop-clipboard.sh`.
  - Decision: kept fork `shelf.take(consumed)` + `pruneCarried` split inside
    `pruneClipboard` alongside `ifOwned` / `_clipboardGeneration` /
    `applyEmptyTrashResult`, returning structured removed paths even on partial
    error (`resultOnError`) and adding `msgTrashRemaining`/`msgTrashScanFailed`
    entries to `errors_test.go`; dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `-race`, `go vet`), 41 Node
    tests, 8-way `tests/desktop-clipboard.sh`, `tests/undo-redo.sh`, private
    headless Weston (`lithic/dark` & `material/dark`), `./install.sh`
    (`/nix/store/nyc7dbi0wfh0j6qwdhxpf8vikpgccm3q-ryofiles-0.36.1`) + smoke
    check.

- [x] `1254e70` cover the chosen Keep Both name after a clash
  - Depends on `584f770` (`backend/transfer_race_test.go`).
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/conflict_test.go`, `tests/Conflict.qml`, `tests/conflict.sh`.
  - Decision: kept fork `more-a`/`more-b` fixtures alongside `vanish`/`vanish-move`/
    `taken` fixtures, set `when: main.files.length === 12` and numbered test
    cases 17 and 18 in `tests/Conflict.qml`, and kept late-claim race coverage;
    dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `-race`, `go vet`), 41 Node
    tests, 8-way `tests/conflict.sh`, private headless Weston (`lithic/dark` &
    `material/dark`), `./install.sh`
    (`/nix/store/ip81f2cg5n9zwnqs35vkz5qbkxjjyr33-ryofiles-0.36.1`) + smoke
    check.

- [x] `7ea0232` empty Trash on exFAT and FAT drives
  - Depends on `e368b3d` (`backend/trash_empty_test.go`).
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/trash_roots.go`, `backend/trash_roots_test.go`,
    `docs/known-limitations.md`.
  - Decision: all code, test, and doc files auto-merged cleanly;
    `mountTrashModeAllowed` restricts relaxed owner-rwx / no-group-or-other-write
    root checks strictly to `exfatSuperMagic` (`0x2011BAB0`) and
    `msdosSuperMagic` (`0x4d44`), preserving exact `0700` checks elsewhere and
    on redirected home Trash; dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `-race`, `go vet`), 41 Node
    tests, `tests/undo-redo.sh`, `tests/desktop-clipboard.sh`, private headless
    Weston (`lithic/dark` & `material/dark`), `./install.sh`
    (`/nix/store/gjxjdcij9nnjhribymz06ap9plcimwcd-ryofiles-0.36.1`) + smoke
    check.

### Wave B: folder sizes, navigation, live watch and session

- [x] `7cc609b` report incomplete folder sizes
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `SECURITY.md`,
    `backend/{errors,errors_test,model,size,size_test,stat}.go`,
    `quickshell/MainWindow.qml`, `quickshell/PreviewPane.qml`,
    `quickshell/PropertiesDialog.qml`, `quickshell/PropertiesSection.qml`,
    `quickshell/Singletons/Backend.qml`, `quickshell/lib/files.js`,
    `quickshell/lib/properties.js`, `quickshell/lib/properties.test.mjs`,
    `quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
    `tests/PreviewPane.qml`, `tests/preview-pane.sh`.
  - Decision: kept fork `FileStat.Type`/`Disk`, Japanese section glosses,
    `Tone.engraved` typography, `Files.when` relative dates, exact pluralized
    `Contains`, `POLICIES.md` `RF-QA-017`/`RF-QA-021` rules, and `PreviewPane.qml`
    reader drawer tests (adjusting alphabetical step `2b` key count for the
    new `partial` folder). Replaced unused `mergeSizes` with `itemTotal` and
    added `valid`/partial/unavailable reporting; per maintainer split plan, kept
    `Home.qml` Option A untouched here (`if (got && !got.error)`) with Option B
    deferred to a separate follow-up commit; dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `-race`, `go vet`), 41 Node
    tests, 8-way `tests/preview-pane.sh`, private headless Weston (`lithic/dark`
    & `material/dark`), `./install.sh`
    (`/nix/store/3vfa5r4a90zf5kl7b46kmahia7yp2jic-ryofiles-0.36.1`) + smoke
    check.

- [x] `c60207b` keep failed folders out of navigation history
  - Adds: `tests/Navigation.qml`, `tests/navigation.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `quickshell/MainWindow.qml`,
    `quickshell/Singletons/Backend.qml`.
  - Decision: kept all fork navigation and listing behavior (`leftSearch`
    search-back restore, `stage.turn`/`stage.land`, `arrival` selection for
    `showFile`/`goUp`/`climbTo`, `_stepUp`, `folderCounts`, `lookAgain()`,
    date-sorted `listDir`, and `_backendReadPending` recovery) alongside
    reply-time `history`/`historyIndex` updates and per-tab pending/error
    bookkeeping; adapted `tests/Navigation.qml` for the fork's pinned
    `"There is no folder at that path"` message and `Protocol.maxRequestCodeUnits`;
    dropped `BUG_REPORT.md`.
  - Verified: `backend` & `updater` Go (`-count=1`, `go vet`), 41 Node tests,
    8-way `tests/navigation.sh`, `tests/tabs.sh`, `tests/live-refresh.sh`,
    `tests/session.sh`, `tests/keyboard.sh`, `tests/backend-restart.sh`,
    `tests/search.sh`, private headless Weston (`tests/navigation.sh` in
    `lithic/dark` & `material/dark`), `./install.sh`
    (`/nix/store/a3jnp3pkis3gxsynj014j6ligzwbwxli-ryofiles-0.36.1`) + smoke
    check.

- [x] Home Option B follow-up to `7cc609b`, local commit `b494efc`
  - Retains the four largest measured folders by positive byte count. Identifies
    partial folders and gives a lower bound with the reason on hover or in the
    compact caption. The scan continues after failed requests.
  - Passed Go tests and vet, backend race, 41 Node files, all 32 Home cases,
    and the separate style gate with a test language index. The isolated
    runtime defaults to English without that index. The tests check both
    directions without testing translation coverage.
  - Private Weston chart tests passed in Lithic and Material dark in both
    directions before and after installation. Launcher smoke check passed
    at `/nix/store/zk4rgsbm8zmq0aph6ggzkg9ixphyaf7d-ryofiles-0.36.1`.
    This fork-only follow-up does not change the upstream port count.

- [x] `6427be3` reattach directory watches after moves or deletion
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `backend/serve.go`,
    `backend/watch.go`, `backend/watch_test.go`, `quickshell/BesidePane.qml`,
    `quickshell/MainWindow.qml`, `quickshell/Singletons/Backend.qml`,
    `quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`,
    `tests/LiveRefresh.qml`.
  - Decision: kept fork `_stepUp` parent fallback, repository Git refresh,
    and shared `dirChanged` stream across `MainWindow` and `BesidePane` (per
    maintainer approval), tagging `beside` watch events so neither pane
    invalidates the other's watch and adding `reattachWatch` to
    `BesidePane.load()`. Serialized `watchDir`/`unwatchDir`/`watchBeside` on a
    dedicated `watches` worker in `backend/serve.go`, added `lost`/`watchId`
    tracking and F5/Refresh reattachment (with legacy-backend fallback),
    cleared watches on non-navigation listing failures inside `listDir`, and
    dropped `BUG_REPORT.md`.
  - Verified: `gofmt`, `backend` & `updater` Go (`-count=1`, `-race`,
    `go vet`), 41 Node tests, 8-way `tests/live-refresh.sh`, `navigation.sh`,
    `backend-restart.sh`, `search.sh`, private headless Weston (`lithic/dark`
    & `material/dark` on workspace and installed files), and `./install.sh`
    (`/nix/store/gpjx5cjcm4kvcvlgpv25zl2pqifz8l3z-ryofiles-0.36.1`) + smoke
    check.

- [x] `7695c97` preserve active tab, history, and UTF-8 budget (ported at `d524f20`)
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `quickshell/lib/session.js`,
    `quickshell/lib/session.test.mjs`, `tests/Session.qml`,
    `tests/session.sh`.
  - Fork-vs-upstream decision (Option A): merged upstream's `utf8Bytes`,
    `windowSlice`, `normalizeHistory` centered around `historyIndex`,
    `collectTabs` active-tab 64-tab windowing, and step-by-step `fitToBudget`
    trimming into the fork's `fromDoc`/`snapshot`/`serialize`/`parse` layout,
    preserving `searchPlace` (cleared inside `clearSearch` alongside
    `searchActive`/`searchFilters` when trimming runs), `workspace` ID, and
    `workspace`/`readWorkspace`/`sameWorkspace` helpers. Dropped `BUG_REPORT.md`.
  - Verified: `backend` (`go vet`, `-count=1`, `-count=1 -race`) and `updater`
    (`go vet`, `-count=1`) Go suites, all 41 Node tests, 8-way offscreen
    `tests/session.sh`, `tests/tabs.sh`, `tests/navigation.sh`,
    `tests/search.sh`, `tests/kept.sh`, `./install.sh`
    (`/nix/store/vwcy75l6jlhz65rdmkqvfcn0wkg6wwym-ryofiles-0.36.1`, `diff -rq`
    clean against `quickshell/`), and private headless Weston Wayland
    (`tests/Session.qml` all 9 phases in `lithic/dark` and `material/dark` for
    both workspace and installed files, `unicode_save` 245,390 bytes; plus
    installed `.nix-ryofiles/bin/ryofiles` smoke launch).

### Wave C: devices

- [x] `c653a9b` replace sample disks with honest device states (ported at `093fb3b`)
  - Adds: `quickshell/lib/devices.js`, `quickshell/lib/devices.test.mjs`,
    `tests/DevicesState.qml`, `tests/devices-state.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`,
    `quickshell/MainWindow.qml`, `quickshell/Sidebar.qml`,
    `tests/DeviceMount.qml`.
  - Fork-deleted file in upstream diff: `quickshell/nav/TreeRow.qml` (kept
    deleted); `BUG_REPORT.md` dropped.
  - Fork-vs-upstream decision (Option A): kept the fork's `RailGroup` /
    `RailButton` icon rail, `Network` (`/mnt`) shortcut, `4cc53b7`
    `JSON.stringify` polling equality guard, `letGoDisk` toolbar action
    (disabled when `devicesStale`), and paused-work unmount/eject notices,
    while adopting `devices.js` state transitions (`loading`, `empty`, `ready`,
    `unavailable`, `stale`), `onFailed` device-error suppression, stale action
    and dialog guards, explicit glyphs for status rows so `RailButton` does
    not render 2-letter monograms, `step()` skipping disabled rows, and
    disabled right/middle-click/drop handlers on status and stale rows.
    Adapted `tests/DeviceMount.qml` and `tests/DevicesState.qml` to `RailButton`
    properties (`name`, `note`, `enabled`, `deviceMenu`, `sidebar.step`,
    `place-/mnt`).
  - Verified: `backend` (`go vet`, `-count=1`, `-count=1 -race`) and `updater`
    (`go vet`, `-count=1`) Go suites, all 42 Node tests, 8-way offscreen
    `tests/devices-state.sh` and `tests/device-mount.sh`, `tests/keyboard.sh`,
    `tests/tabs.sh`, `./install.sh`
    (`/nix/store/xldi27g0q911dhbdvs0k5dsn2cz0hh0n-ryofiles-0.36.1`, `diff -rq`
    clean against `quickshell/`), and private headless Weston Wayland
    (`tests/DevicesState.qml` and `tests/DeviceMount.qml` in `lithic/dark` and
    `material/dark` for both workspace and installed files, plus installed
    `.nix-ryofiles/bin/ryofiles` smoke launch).

- [x] `15b66b2` close sibling partitions and stale tabs on eject (ported at `60b53ee`)
  - Depends on `c653a9b` (`quickshell/lib/devices.js`).
  - Adds: `tests/DeviceEject.qml`, `tests/device-eject.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`,
    `backend/{device_actions,device_actions_test,devices}.go`,
    `quickshell/MainWindow.qml`, `quickshell/lib/protocol.js`,
    `quickshell/lib/protocol.test.mjs`, plus `quickshell/lib/devices.{js,test.mjs}`.
  - Fork-deleted file in upstream diff: `quickshell/TabBar.qml` (kept deleted);
    `BUG_REPORT.md` dropped.
  - Fork-vs-upstream decision (Option A): adapted unavailable tab styling and
    drop blocking into `quickshell/Spine.qml` (`wanted`, `leaf` opacity/ink,
    `Accessible.name`, `FileDropArea`) instead of restoring `TabBar.qml`. Kept
    fork `searchPlace`, `leftSearch`, `stage.turn`/`stage.land`, `arrival`,
    `atBeside`/`workPath` create/paste/menu behavior when only the main pane is
    unavailable, and added the paused-work guard in `ejectDevice`. In
    `tests/DeviceEject.qml` Phase 2, waited for `mountDevice` navigation to
    settle at `usbMount` and navigated `siblingTabId` back to `otherPhotos` so
    async `listDir(usbMount)` cannot race `selectTab(siblingTabId)`.
  - Verified: `gofmt`, `backend` (`go vet`, `-count=1`, `-count=1 -race`) and
    `updater` (`go vet`, `-count=1`) Go suites, all 42 Node tests, 8-way
    offscreen `tests/device-eject.sh`, `tests/device-mount.sh`,
    `tests/devices-state.sh`, `tests/tabs.sh`, `tests/navigation.sh`,
    `./install.sh` (`/nix/store/z8klc2lx01qdd3lks4pch81mmj5h9m4p-ryofiles-0.36.1`,
    `diff -rq` clean against `quickshell/`), private headless Weston Wayland
    (`tests/DeviceEject.qml` in `lithic/dark` and `material/dark` for both
    workspace and installed files, plus installed `.nix-ryofiles/bin/ryofiles`
    smoke launch), and live hardware Weston Wayland verification on `/dev/sdb`
    (`Ventoy` + `VTOYEFI`) and `/dev/sdc` (`PASSPORT`) using the installed
    `.nix-ryofiles` build.

- [x] `d2036ed` queue and revalidate device actions during polling (ported at `83a7cf2`)
  - Depends on `c653a9b` (`quickshell/lib/devices.js`).
  - Adds: `tests/DevicePollingOverlap.qml`,
    `tests/device-polling-overlap.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `SECURITY.md`,
    `backend/{device_actions,device_actions_test,devices,devices_test,errors,errors_test,handler,protocol}.go`,
    `quickshell/MainWindow.qml`, `quickshell/Sidebar.qml`,
    `quickshell/Singletons/Backend.qml`, `quickshell/lib/protocol.js`,
    `quickshell/lib/protocol.test.mjs`, `quickshell/lib/devices.{js,test.mjs}`.
  - Fork-vs-upstream decision: kept `Free`/`FSAVAIL` in `backend/devices.go`
    and `free` in `quickshell/lib/protocol.{js,test.mjs}` alongside
    `FSType`/`UUID`/`PartUUID`/`Serial` and `model`; kept the root-mount check
    in `ejectDeviceExpected` (`backend/device_actions.go`); kept all fork
    fields/messages in `backend/protocol.go` and `backend/errors_test.go`;
    kept `backend_exit` in `Backend.qml`; kept `4cc53b7` equality guards,
    `keepNotice = true` post-mount navigation, and the fork's paused-work
    unmount/eject notices inside `_prepareDeviceAction` and
    `requestEjectDevice` in `MainWindow.qml`; dropped `BUG_REPORT.md`.
  - Verified: `gofmt`, `backend` (`go vet`, `-count=1`, `-count=1 -race`) and
    `updater` (`go vet`, `-count=1`) Go suites, all 42 Node tests, 8-way
    offscreen `tests/device-polling-overlap.sh`, `tests/device-mount.sh`,
    `tests/devices-state.sh`, `tests/device-eject.sh`, `tests/pause.sh`,
    `tests/tabs.sh`, `./install.sh`
    (`/nix/store/s9g3jy9spa7hlhyhid727pq652b98hsg-ryofiles-0.36.1`, `diff -rq`
    clean against `quickshell/`), and private headless Weston Wayland
    (`tests/DevicePollingOverlap.qml` in `lithic/dark` and `material/dark` for
    both workspace and installed files, plus installed
    `.nix-ryofiles/bin/ryofiles` smoke launch).

- [x] `b5aef7f` hide /boot and /efi partitions from Devices (ported at `d537ff3`)
  - Adds: `tests/DeviceBootFilter.qml`, `tests/device-boot-filter.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `SECURITY.md`,
    `backend/{device_actions,device_actions_test,devices,devices_test}.go`.
  - Fork-vs-upstream decision: a pre-port wire probe confirmed the fork did not
    already cover generic ext4 `/boot` or `/efi` mounts, XBOOTLDR partitions,
    or removable drives carrying a hidden `/boot` partition, so `b5aef7f` was
    not skipped. Applied upstream `bootMount`, GPT/MBR XBOOTLDR partition
    types, mounted boot filtering in `devicesFromTree`, and full-drive
    `node.system` refusal in `ejectDeviceExpected` while keeping the fork's
    `Free`/`FSAVAIL` field, identity fields, `deviceActionMu`,
    `deviceExpected` validation, `removedMounts`, multi-subvolume root
    handling, and full partition tree in `blockDeviceNodes`. Adapted the QML
    test to fork `RailButton.place.path` and compared rendered sidebar rows
    directly with the filtered inventory; dropped `BUG_REPORT.md`.
  - Verified: `gofmt`, backend Go tests (`-count=1`, `-count=1 -race`,
    `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests
    and vet, all 42 Node test files, all eight offscreen style/mode runs of
    `tests/device-boot-filter.sh`, `tests/device-polling-overlap.sh`,
    `tests/device-mount.sh`, `tests/devices-state.sh`, `tests/device-eject.sh`,
    `tests/tabs.sh`, and `tests/navigation.sh`. `./install.sh` rebuilt
    workspace binaries/desktop entry; because this checkout lacks `/etc/NIXOS`,
    `nix build "path:$PWD#ryofiles" --out-link .nix-ryofiles` built the package
    at `/nix/store/2g9vqfbz72b6y0a7yr8apj5afr17n5ww-ryofiles-0.36.1` (`diff -rq`
    clean against `quickshell/`). Private headless Weston Wayland runs of
    `tests/DeviceBootFilter.qml` in `lithic/dark` and `material/dark` passed for
    both workspace and installed files (`/tmp/opencode/wayland-b5aef7f-*.log`),
    plus an installed `.nix-ryofiles/bin/ryofiles` smoke launch
    (`/tmp/opencode/wayland-installed-b5aef7f.log`). No premade hand-test folder
    per the 2026-12-25 request.

### Wave D: previews, zoom, icons, updates, drag selection and opening files

- [x] `a9575fe` refresh previews when a file is replaced
  - Adds: `tests/ThumbnailReplacement.qml`,
    `tests/thumbnail-replacement.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `README.md`,
    `SECURITY.md`, `backend/thumbnails.go`, `backend/thumbnails_test.go`,
    `quickshell/FilePreview.qml`, `quickshell/MainWindow.qml`,
    `quickshell/PreviewPane.qml`, `quickshell/Singletons/Backend.qml`,
    `quickshell/lib/urls.js`, `quickshell/lib/urls.test.mjs`.
  - Fork-vs-upstream decision: adopted upstream full source identity (size,
    nanosecond mtime and ctime, device and inode), legacy metadata rejection,
    full-size cache invalidation on refresh, per-key URL revisions and reset
    epoch, explicit thumbnail invalidation/reset signals, and preview pane
    reload on Settings refresh/cache clear. Preserved the fork's view-size
    cache entries and fallback paths, adapted the new QML test to the fork
    harness and Settings navigation, and dropped `BUG_REPORT.md`.
  - Verified: `gofmt`, focused and full backend Go tests (`-count=1`,
    `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`),
    updater Go tests and vet, all 42 Node test files, all eight style/mode
    combinations of `tests/thumbnail-replacement.sh`, plus eight-way
    `tests/preview-pane.sh`, `tests/settings-and-menu.sh` and
    `tests/live-refresh.sh`, and default `tests/tabs.sh`,
    `tests/navigation.sh`, `tests/session.sh` and `tests/search.sh`. The new
    test passed private headless Weston Wayland (`QT_QPA_PLATFORM=wayland`) in
    `lithic/dark` and `material/dark` for both workspace and installed files
    (`/tmp/opencode/wayland-a9575fe-*.log`), and an installed
    `.nix-ryofiles/bin/ryofiles` smoke launch
    (`/tmp/opencode/wayland-installed-a9575fe.log`) passed with
    `Configuration Loaded`.
  - Installed store path:
    `/nix/store/icchvb78wfj9z5ya0pda0jvrnblxprpd-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`). No premade hand-test folder
    per the 2026-12-25 maintainer request.

- [x] `ef3ef32` zoom with Ctrl+wheel in long folders (ported at `8e99627`)
  - Adds: `tests/CtrlWheelZoom.qml`, `tests/ctrl-wheel-zoom.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `quickshell/DetailsView.qml`, `quickshell/MainWindow.qml`.
  - Fork-vs-upstream decision: adopted the upstream DetailsView
    `sizeWheelEnabled`/`sizeWheel` signal and `WheelHandler` plus the
    MainWindow wiring and shared `applySizeWheelDelta`, and kept the existing
    listing-pane fallback handler. Fork `Board` is a plain `Flickable`, not
    upstream's GridView, and a pre-port run showed List, Grid and Days already
    zoom through the listing-pane handler while only the Details `ListView`
    swallowed Ctrl+wheel. Dropped the proposed Board and Stage forwarding and
    `BUG_REPORT.md`; adapted the test to fork layouts (`Config.listLayout`,
    `tilesLayout`, `daysLayout`, `detailsLayout`) and frame-settled
    scroll/anchor assertions.
  - Verified: backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 42
    Node test files, all eight style/mode combinations of
    `tests/ctrl-wheel-zoom.sh` and `tests/scroll.sh`, and default
    `tests/preview-pane.sh`, `tests/tabs.sh`, `tests/navigation.sh` and
    `tests/settings-and-menu.sh`. The pre-port base failed the Details layout
    check and passed List, Grid and Days; `tests/file-gestures.sh` fails at
    "Checking layout 1" on both base and this change (pre-existing). Private
    headless Weston Wayland (`QT_QPA_PLATFORM=wayland`) runs of
    `tests/CtrlWheelZoom.qml` in `lithic/dark` and `material/dark` passed for
    both workspace and installed files
    (`/tmp/opencode/wayland-ef3ef32-*.log`), plus an installed
    `.nix-ryofiles/bin/ryofiles` smoke launch
    (`/tmp/opencode/wayland-installed-ef3ef32.log`).
  - Installed store path:
    `/nix/store/1nfglgaa4m7sjrzpjxy4jlqjg42xdyy0-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`). No premade hand-test folder
    per the 2026-12-25 maintainer request.

- [x] `8d0be1d` draw neutral glyphs when theme icons are missing (RF-QA-022)
  - Committed locally as `26d6eb8`. The dry run against `8e99627` conflicted
    in `AGENTS.md`, `CHANGELOG.md`, the absent `BUG_REPORT.md`, `FilePreview.qml`
    and `PreviewPane.qml`. Upstream added test names to older image controls.
    The fork uses `FolderArt`, text pages and `Print` instead. Both components
    stay unchanged. The test uses the existing artwork and Preview objects.
  - An empty theme on `8e99627` left valid and broken shortcuts without badges
    and gave drags an empty image until a snapshot arrived. `Icons.qml` now
    shares lookup with `lib/icons.js`. Explicit paths, theme hits and named
    fallbacks take precedence over the three project SVGs in `quickshell/icons`.
    `REUSE.toml` covers the artwork. The availability check excludes built-ins.
    This follows [Nautilus's last-resort artwork](https://github.com/GNOME/nautilus/blob/main/src/nautilus-icon-info.c#L19-L65)
    and [Dolphin's preview priority](https://github.com/KDE/dolphin/blob/master/src/kitemviews/kstandarditemlistwidget.cpp#L1030-L1064).
  - `tests/icon-fallback.sh` failed on `8e99627`. It passed all four
    layouts, both directions of theme switching, drag snapshots and thumbnail
    pixel checks in all eight style and mode combinations, on source and
    installed QML both offscreen and under private Weston. With the desktop's
    current icon paths, both shortcut badge captures matched the old build
    byte for byte. Logs are in `/tmp/ryofiles-8d0be1d.kuNgUhNw/`.
  - Backend tests with pinned tools (including isolation and race), updater
    tests, both vet checks, 43 Node suites, app icon, Preview, thumbnail
    replacement, Home, scroll, session, tabs, navigation, search, settings
    and live refresh passed. The relocated licensing test passed with the
    Nix `flock` mounted at `/usr/bin/flock` inside a disposable sandbox.
  - The style gate passed all eight combinations on both builds with the
    English and Arabic test language index. Without that fixture the Arabic
    layout check timed out. Archive tests passed with `bsdtar` on `PATH`.
  - Two tests missed earlier port changes. `tests/FileGestures.qml:240`
    still passes four arguments to `dirChanged`. Commit `62cded9` added
    three more. `tests/Beside.qml:118` looks for the filename in the
    prompt. Since `4e161c8` the dialog shows the full path in a list.
    Both tests failed unchanged on `8e99627` and this port. Both passed all
    eight style and mode combinations in disposable copies after supplying
    the three watch arguments and checking the visible path. With
    `A/a.txt` selected on the left, the confirmation showed only the focused
    right pane's `B/c.txt`. Those test changes are separate from the icon port.
  - The first installation of the icon port used
    `/nix/store/8acg8qbdy20agw1wjp18by79pqif1pxf-ryofiles-0.36.1`.
    The desktop entry and `~/.local/bin/ryofiles` resolved to that build.
    The launcher loaded the packaged QML and opened a Wayland window with
    app ID `ryofiles`. No manual test folder was created.

- [x] `6f5b504` distinguish package-managed updates from opt-out
  - Adds: `tests/UpdateInstallType.qml`, `tests/update-install-type.sh`,
    `updater/info.go`, `updater/info_test.go`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `POLICIES.md`, `SECURITY.md`,
    `package.sh`, `quickshell/SettingsWindow.qml`,
    `quickshell/Singletons/Updater.qml`, `quickshell/lib/update.js`,
    `quickshell/lib/update.test.mjs`, `updater/main.go`, `updater/update.go`.
  - Watch-out: compare fork Settings updater states and updater safety gates;
    keep package-managed and explicit opt-out distinct without network checks
    before classification.
  - Approved and committed locally on 2026-12-26. The fork's lazy Settings
    window required adapting `tests/UpdateInstallType.qml` to call
    `main.openSettings(2)` and read `main.settingsWindow`. The fork's
    `reloads()` helper and test in `quickshell/lib/update.js` and
    `quickshell/lib/update.test.mjs` are preserved beside
    `validateInfoResult`. `BUG_REPORT.md` stays absent.
  - Verified on 2026-12-26: updater Go tests (`-count=1`,
    `-count=1 -race`) and vet, backend Go tests (`-count=1`,
    `-count=1 -race`) and vet with `$RYOFILES_TEST_LDFLAGS` and `umask 022`,
    all 43 Node test files, and all eight style/mode combinations of
    `tests/update-install-type.sh`, `tests/settings-and-menu.sh` and
    `tests/session.sh` passed. Private headless Weston Wayland
    (`QT_QPA_PLATFORM=wayland`) runs of `tests/UpdateInstallType.qml` and the
    Settings flow in `lithic/dark` and `material/dark` passed for both
    workspace and installed files
    (`/tmp/opencode/wayland-6f5b504-*.log`). The installed helper reports
    `system_install` locally (`status=1`), and an installed
    `.nix-ryofiles/bin/ryofiles` smoke launch passed with
    `Configuration Loaded` (`/tmp/opencode/wayland-installed-6f5b504.log`).
  - No functional or security compromise was made. Fork adaptations were the
    lazy Settings test hook, opening Settings directly in the Wayland test
    where headless Weston does not activate windows, preserving `reloads()`,
    and omitting the fork-absent `BUG_REPORT.md`.
  - Installed store path:
    `/nix/store/zv2bbgzvjvvsa41xph5xrw22vpyi1naq-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`). No premade hand-test folder
    per the 2026-12-25 maintainer request.

- [x] `e745941` act on every drag-selected item
  - Adds: `tests/DragSelectionActions.qml`,
    `tests/drag-selection-actions.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `quickshell/FileDrag.qml`, `quickshell/FileDropMenu.qml`,
    `quickshell/MainWindow.qml`, `quickshell/TransferDialog.qml`,
    `quickshell/lib/{clipboard,conflict,drop,operations,selection}.js`,
    and their `quickshell/lib/*.test.mjs` tests.
  - Watch-out: normalize array-like QML selection lists at property and
    signal boundaries; preserve fork drag/drop and clipboard behavior.
  - Approved and committed locally on 2026-12-26. The fork's QML
    boundaries extend beyond upstream: `BesidePane.qml` chosen, carried and
    drag lists and MainWindow shelf, recipe, preview, rename, permission and
    beside paths normalize through `Selection.toArray`. The JS helper changes
    match upstream. `tests/DragSelectionActions.qml` keeps the fork's one-disk
    direct drag-drop move without a drop menu and chooses List for adjacent
    move rows and Details for deterministic Trash rows. `BUG_REPORT.md` stays
    absent.
  - Verified on 2026-12-26: all 43 Node test files, backend Go tests
    (`-count=1`, `-count=1 -race`) and vet with `$RYOFILES_TEST_LDFLAGS` and
    `umask 022`, updater Go tests and vet, all eight style/mode combinations
    of `tests/drag-selection-actions.sh`, and offscreen QML tests
    (`file-gestures`, `conflict`, `undo-redo`, `desktop-clipboard`,
    `permissions-edit`, `beside`, `shelf`, `space`, `recipe`, `preview-pane`,
    `session`, `tabs`, `navigation`, `kept`, `names`, `live-refresh`) passed.
    Private headless Weston Wayland (`QT_QPA_PLATFORM=wayland`) runs passed in
    `lithic/dark` and `material/dark` for workspace and installed files
    (`/tmp/opencode/wayland-e745941-{ws,inst}-{lithic,material}-dark.log`);
    the private Wayland harness replaced the four shortcut key presses with
    direct action calls because headless Weston does not activate windows,
    while the offscreen run kept the shortcut checks. An installed
    `.nix-ryofiles/bin/ryofiles` smoke launch passed with
    `Configuration Loaded` (`/tmp/opencode/wayland-installed-e745941-smoke.log`).
  - No functional or security compromise was made. Fork adaptations were
    additional boundary normalization for fork-only panes, fork drag-drop and
    layout choices in the new test, direct action calls in the private Wayland
    harness, and omitting the fork-absent `BUG_REPORT.md`.
  - Installed store path:
    `/nix/store/in1kxck5764avyjzpa7ks96pqxn8bxa1-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`; the desktop entry targets that
    launcher because `/etc/NIXOS` is absent and `./install.sh` took its
    non-NixOS branch). No premade hand-test folder per the 2026-12-25
    maintainer request.

- [x] `9eb8dae` open empty files with desktop handlers
  - Adds: `backend/gio_command.go`, `backend/gio_command_test.go`,
    `backend/mime_glob.go`, `backend/mime_glob_test.go`,
    `backend/open_app.go`, `backend/open_app_test.go`,
    `backend/xdg_data.go`, `backend/xdg_data_test.go`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/{errors,errors_test,operations,tools,trash}.go`,
    `docs/known-limitations.md`, `nix/package.nix`.
  - Watch-out: compare fork file-open/stat guards and pinned tools; keep
    sandboxed decoders, bounded mime lookups, GIO content-type checks and
    desktop-entry guards.
  - Approved and committed locally on 2026-12-26. Added the backend files
    above and updated backend errors,
    tools, trash, `nix/package.nix` and `docs/known-limitations.md`.
    `tests/DoubleClickOpen.qml` and `tests/double-click-open.sh` were adapted
    to the fork with `Config.setOpenHere(false)`; `tests/keyboard.sh` uses a
    non-empty `notes.txt`. The fork already opens regular and empty files on
    double-click through `MainWindow.activateEntry`, so the RF-QA-028
    `Files.activates(kind)` fix was not ported.
  - Verified on 2026-12-26: backend Go tests (`-count=1`, `-count=1 -race`,
    `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests
    and vet, all 43 Node test files, all eight style/mode combinations of
    `tests/double-click-open.sh`, the broader offscreen QML batch (`keyboard`
    passed after the fixture change; `archive.sh` could not run because
    `bsdtar` is not installed), private headless Weston Wayland runs in
    `lithic/dark` and `material/dark` for workspace and installed QML
    (`/tmp/opencode/wayland-9eb8dae-dco-{ws,inst}-{lithic,material}-dark.log`),
    an installed-backend wire probe for empty and non-empty files, and an
    installed launcher smoke launch
    (`/tmp/opencode/wayland-installed-9eb8dae-smoke.log`).
  - No functional or security compromise was made. Fork adaptations were the
    existing `MainWindow.activateEntry` double-click path, the adapted
    double-click and keyboard tests, and omitting the fork-absent
    `BUG_REPORT.md`.
  - Installed store path:
    `/nix/store/bbz39hnk25wrm36fpjkxw9q2cjafji8m-ryofiles-0.36.1` (linked
    from `.nix-ryofiles` and `~/.local/bin/ryofiles`; the desktop entry
    targets that launcher because `/etc/NIXOS` is absent and `./install.sh`
    took its non-NixOS branch). No premade hand-test folder per the 2026-12-25
    maintainer request.

## fix/preservation-and-packaging plan

Branch tip `dad9009`, based on the common ancestor `9b8983d`. It shares the
first 5 commits listed in the `fix/bug-findings` Wave A plan (`7eda6b3`,
`584f770`, `e368b3d`, `c6b525d`, `e2c27ad`) and then adds 10 unique commits
after `e2c27ad`. It does not include the later `fix/bug-findings` commits
`b57eea9` through `d93dd15`. Port this branch next after the completed
`fix/bug-findings` chain, re-running the dry-run pre-check for each commit
first because the fork head will have changed. Each commit below follows the
multistep port routine in Rules for every port, including the private Wayland
run, install and live desktop hand test before approval.

- [x] `88e1adf` reject non-UTF-8 names in backend paths and JSON
  - Adds: `backend/filename_identity_test.go`, `backend/json_unicode.go`,
    `backend/json_unicode_test.go`.
  - Fork overlap: `backend/devices.go`, `backend/operations.go`,
    `backend/paths.go`, `backend/protocol.go`, `backend/stat.go`,
    `backend/thumbnails.go`, `backend/watch.go`. Also touches
    `backend/fuzz_test.go`, `backend/trash_info.go`, `backend/userdirs.go`.
  - Dry-run against current head: clean. Watch-out: compare how the fork
    handles paths names and JSON replies across these files; add the shared
    UTF-8 check without dropping any fork-specific path guards.
  - Committed locally on 2026-12-26; maintainer hand testing pending. Added
    `backend/json_unicode.go` and its tests plus `backend/filename_identity_test.go`,
    and updated the backend path, protocol, operation, stat, thumbnail, Trash,
    userdir and watcher files. The fork's existing U+FFFD refusal in
    `expandPath` and resolved-target UTF-8 checks remain intact. The new
    listing test uses `listDir(dir, false)` and the Trash restore assertion
    expects the fork's `errBadPath` / `msgUnreadableName` guard for U+FFFD
    paths. No functional or security compromise was made; `BUG_REPORT.md`
    stays absent.
  - Verified on 2026-12-26: backend Go tests (`-count=1`, `-count=1 -race`,
    `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests
    and vet, all 43 Node test files, offscreen QML tests (`navigation`,
    `search`, `live-refresh`, `undo-redo`, `desktop-clipboard`, `names`,
    `file-creation`, `device-mount`), private headless Weston Wayland runs of
    `tests/live-refresh.sh` in `lithic/dark` and `material/dark` for workspace
    and installed QML
    (`/tmp/opencode/wayland-88e1adf-live-refresh-{ws,inst}-{lithic,material}-dark.log`),
    an installed-backend wire probe for valid Unicode listing, skipped invalid
    names, raw invalid UTF-8 and unpaired surrogate rejection, and valid
    surrogate pairs (`/tmp/opencode/port-88e1adf-installed-probe.log`), and an
    installed launcher smoke launch
    (`/tmp/opencode/wayland-installed-88e1adf-smoke.log`).
  - Installed store path:
    `/nix/store/cash5bxr2mhy0npwdffsn5nck49nkp34-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`; the desktop entry targets that
    launcher because `/etc/NIXOS` is absent and `./install.sh` took its
    non-NixOS branch). No premade hand-test folder per the 2026-12-25
    maintainer request.

- [x] `ddc3673` expose ACL state and block permission edits
  - Depends on `584f770` for `backend/acl.go`. Adds
    `backend/copy_metadata_test.go`.
  - Fork overlap: `backend/model.go`, `backend/stat.go`,
    `quickshell/PropertiesDialog.qml`, plus `backend/permissions.go`,
    `quickshell/lib/properties.js` and `properties.test.mjs`.
  - Dry-run against current head: clean after the prerequisite ports; the old
    conflict note no longer applies. Fork-vs-upstream decision: adopted the
    upstream ACL state and refusal behavior while keeping the fork's
    permission editor symlink and Trash guards. Restored the pinned
    `msgACLProtected` and `msgACLUnknown` messages and their contract entries
    dropped by the earlier `e368b3d` fork port, and added `hasACL` and
    `aclUnknown` to `quickshell/lib/protocol.js` validation with tests so the
    QML boundary does not strip them. No functional or security compromise.
  - Committed locally on 2026-12-26 after maintainer approval. Verified
    with backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, all 44
    Node test files, all eight offscreen style and mode combinations of
    `tests/permissions-edit.sh`, private headless Weston Wayland runs of
    `PermissionsEdit` with a real ACL hint in `lithic/dark` and `material/dark`
    for workspace and installed QML
    (`/tmp/opencode/wayland-ddc3673-perm-{ws,inst}-{lithic,material}-dark.log`),
    an installed-backend ACL probe
    (`/tmp/opencode/port-ddc3673-installed-probe.log`), and an installed
    launcher smoke launch. Installed store path:
    `/nix/store/8wvzz91c8qy742jyvl1y8nxp312ijhs9-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`). No premade hand-test folder per the 2026-12-25 maintainer
    request. Committed locally; nothing was pushed.

- [x] `1cf7937` keep literal escape text distinct in path display
  - Fork overlap: `quickshell/ConflictDialog.qml`, `quickshell/lib/drop.js`,
    `quickshell/lib/drop.test.mjs`. Also touches `quickshell/TransferDialog.qml`.
  - Dry-run against current head: `drop.js` merges cleanly; conflicts in
    `ConflictDialog.qml`, `TransferDialog.qml` and `drop.test.mjs`.
  - Fork-vs-upstream decision: adopted the upstream escaping and
    `ConfirmationPaths` rendering while keeping the fork's side-by-side
    conflict preview, wordings, for-all handling and undo behavior. Added the
    whitespace-preservation regression to `tests/Conflict.qml` and
    `tests/conflict.sh`. No functional or security compromise.
  - Committed locally on 2026-12-26 after maintainer approval. Verified with
    all 44 Node test files, backend Go tests (`-count=1`, `-count=1 -race`,
    `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests
    and vet, all eight offscreen style and mode combinations of
    `tests/conflict.sh` and `tests/desktop-clipboard.sh`, private headless
    Weston Wayland runs of conflict and transfer-dialog paths in `lithic/dark`
    and `material/dark` for workspace and installed QML
    (`/tmp/opencode/wayland-1cf7937-{conflict,transfer}-{ws,inst}-{lithic,material}-dark.log`),
    and an installed launcher smoke launch
    (`/tmp/opencode/wayland-installed-1cf7937-smoke.log`). Installed store
    path: `/nix/store/s3b0ps9razi0lrpmsfb5pg7k4660a3hf-ryofiles-0.36.1`
    (linked from `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML
    matching `quickshell/`). Live hand testing of the installed build on the
    Ryoku desktop with isolated temporary config and cache verified that
    ConflictDialog kept a chosen `  spaced copy.txt  ` Keep Both name with its
    leading and trailing spaces and that TransferDialog showed
    `literal\\u202e.txt` and `literal\u202e.txt` distinctly, then copied both
    files with exact names. The test app closed cleanly, the disposable
    fixture was removed and the previous desktop clipboard was restored. No
    premade hand-test folder per the 2026-12-25 maintainer request. Committed
    locally; nothing was pushed.

- [x] `46cacf1` share entry validation for list and search
  - Fork overlap: `quickshell/lib/protocol.js`.
  - Dry-run against current head: conflict in `protocol.js`.
  - Fork-vs-upstream decision: reused `validateListResult` inside
    `validateSearchResult` and added the optional `relative` field to shared
    entry validation while keeping the fork's protocol-skew behavior:
    `linkKind`, default `relative`, `unsupportedNames`, optional `dated`
    modified values, entry rejection and the absence of list `originalPath`
    (the fork reads Trash identity on demand). Added a list `relative`
    assertion to `quickshell/lib/protocol.test.mjs`; existing search
    rejection and skew assertions already cover the shared path. No
    functional or security compromise.
  - Verified on 2026-12-26: all 44 Node test files, backend Go tests
    (`-count=1`, `-count=1 -race`, `go vet` with `$RYOFILES_TEST_LDFLAGS`
    and `umask 022`), updater Go tests and vet, all eight style and mode
    combinations of `tests/navigation.sh`, six of eight of `tests/search.sh`
    (`lithic`, `material` and `fluent` in `dark` and `light`; `adwaita` dark
    and light fail identically on untouched parent `ca10a4d` in this
    environment because style warnings time out without a pass marker), and
    offscreen `tests/live-refresh.sh`, `tests/tabs.sh`, `tests/session.sh`
    and `tests/names.sh`. Private headless Weston Wayland runs of `Search`
    passed in `lithic/dark` and `material/dark` for workspace and installed
    QML
    (`/tmp/opencode/port-46cacf1-wayland-search-{ws,inst}-{lithic,material}-dark.log`),
    and an installed launcher smoke launch passed
    (`/tmp/opencode/port-46cacf1-wayland-installed-smoke.log`). Installed
    store path:
    `/nix/store/lvwpchd3v388lf5ifgg4hn0v76bzjg25-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`). Live hand testing of the installed build on the Ryoku
    desktop with isolated temporary config and cache confirmed the fixture
    listing and recursive search for `report` returned `deep-report.md` and
    `top-report.txt` with no QML errors. The test app closed cleanly, the
    disposable fixture was removed and the previous desktop clipboard was
    restored. Targeted live hand test on 2026-12-26
    (`/tmp/opencode/port-46cacf1-targeted-live.sh`) with isolated temporary
    config and cache searched the fixture for `target`, found both root
    `root-target.txt` and nested `alpha/beta/deep-target.txt`, and confirmed
    the nested result shows relative folder `alpha/beta` in both Tiles
    (`/tmp/opencode/port-46cacf1-targeted-grid.png`) and List
    (`/tmp/opencode/port-46cacf1-targeted-list.png`), then closed cleanly
    with a clean log (`/tmp/opencode/port-46cacf1-targeted.log`). No premade
    hand-test folder per the 2026-12-25 maintainer request. Committed locally
    on 2026-12-26 after maintainer approval; nothing was pushed.

- [x] `39d54b1` update Go toolchain and module dependencies
  - Touches `backend/go.mod` and `backend/go.sum`; also needed the fork's
    pinned `nix/package.nix`.
  - Dry-run against current head: clean in `backend/go.mod` and
    `backend/go.sum`; no source overlap.
  - Fork-vs-upstream decision: adopted upstream's Go 1.26.0 directive and
    newer `golang.org/x/sys` v0.51.0 and `golang.org/x/image` v0.49.0
    (all upgrades over the fork's 1.25, v0.27.0 and v0.30.0; no downgrade).
    Left `updater/go.mod` at Go 1.25 as upstream did. Updated the fork's
    pinned Nix `vendorHash` to
    `sha256-MEUaQvpi1fapdqp7DH+VQEm5+dgGyi1aJmx07A4cnPI=` so the Nix package
    builds with the new module graph. No functional or security compromise.
  - Verified on 2026-12-26: `go mod verify`, all 44 Node test files, backend
    Go tests (`-count=1`, `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`) on Go 1.27.3 and Go 1.26.10,
    updater Go tests and vet, and offscreen `tests/thumbnail-replacement.sh`
    and `tests/preview-pane.sh`. The Nix package built with Go 1.26.10 and
    passed its backend Go and Node checks at
    `/nix/store/3x6qid991xcd4rhaa1n5hj082mm59f98-ryofiles-0.36.1` (linked
    from `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`). Private headless Weston Wayland runs of `Search` passed
    in `lithic/dark` and `material/dark` for workspace and installed QML
    (`/tmp/opencode/port-39d54b1-wayland-search-{ws,inst}-{lithic,material}-dark.log`),
    and an installed launcher smoke launch passed
    (`/tmp/opencode/port-39d54b1-wayland-installed-smoke.log`). Live hand
    testing of the installed build on the Ryoku desktop with isolated
    temporary config and cache confirmed the fixture listing showed the
    `sample.png` orange/blue thumbnail, wrote a 256x192 cached PNG with the
    expected pixel colours, and recursive search found the nested file with
    no QML errors. Screenshots and log:
    `/tmp/opencode/port-39d54b1-live-{listing,thumbnail,search}.png` and
    `/tmp/opencode/port-39d54b1-live.log`. The test app closed cleanly, the
    disposable fixture was removed and the real session stayed untouched.
    Targeted live hand test on 2026-12-26
    (`/tmp/opencode/port-39d54b1-targeted-live.sh`) confirmed the packaged
    backend reports `go1.26.10`, `golang.org/x/image v0.49.0` and
    `golang.org/x/sys v0.51.0`; on the desktop with isolated state the
    lossless WebP fixture decoded to a 256x256 cached PNG with the expected
    orange top and blue bottom (7,443 orange and 7,415 blue pixels in the
    window screenshot `/tmp/opencode/port-39d54b1-targeted-listing.png`), and
    an externally created `zebra-refresh.txt` appeared through inotify live
    refresh (`/tmp/opencode/port-39d54b1-targeted-refresh.png`). Evidence:
    `/tmp/opencode/port-39d54b1-targeted-{backend,updater}-buildinfo.txt` and
    `/tmp/opencode/port-39d54b1-targeted.log`. The app closed cleanly and the
    fixture was cleaned. No premade hand-test folder per the 2026-12-25
    maintainer request. Committed locally on 2026-12-26 after maintainer
    approval; nothing was pushed.

- [x] `1b06e83` build local binaries as PIE with trimpath
  - Touches `backend/ob016_test.go` and `run.sh`; no fork overlap.
  - Fork-vs-upstream decision: applied upstream's `-buildmode=pie -trimpath`
    to both local builds in `run.sh` and updated the Go argument assertion in
    `backend/ob016_test.go`. The fork's `install.sh` FHS branch and pinned
    `nix/package.nix` build flags were left unchanged; NixOS installs use the
    package's own pinned build. No functional or security compromise.
  - Verified on 2026-12-26: `go test -count=1`, `go vet`,
    `go test -count=1 -race` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`,
    updater Go tests and vet, all 44 Node test files, and all eight style and
    mode combinations of offscreen `tests/launch.sh`. A direct build with the
    same flags produced DYN (PIE) binaries for both modules with no absolute
    checkout path. The Nix package rebuilt at
    `/nix/store/7n53gaip7cz2va8r7ydzfq89rkvf13iz-ryofiles-0.36.1` (linked
    from `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`). Private headless Weston Wayland runs of `Search` passed
    in `lithic/dark` and `material/dark` for workspace and installed QML
    (`/tmp/opencode/port-1b06e83-wayland-search-{ws,inst}-{lithic,material}-dark.log`),
    and an installed launcher smoke launch passed
    (`/tmp/opencode/port-1b06e83-wayland-installed-smoke.log`). Live hand
    testing of the installed build on the Ryoku desktop with isolated
    temporary config and cache confirmed the fixture listing showed
    `notes.txt`, the orange/blue `sample.png` thumbnail and `sub`, wrote a
    128x96 cached PNG with expected pixel colours, and search for `deep`
    found `deep.txt` with no QML errors. Screenshots and log:
    `/tmp/opencode/port-1b06e83-live-{listing,search}.png` and
    `/tmp/opencode/port-1b06e83-live.log`. The test app closed cleanly, the
    disposable fixture was removed and the real session stayed untouched.
    Targeted live hand test on 2026-12-26
    (`/tmp/opencode/port-1b06e83-targeted-live.sh`) launched the checkout
    through `run.sh` with isolated state and confirmed both rebuilt local
    binaries (`backend/ryofiles-backend` and `updater/ryofiles-updater`) are
    DYN PIE executables with `build -buildmode=pie` and
    `build -trimpath=true`, and contain no checkout or `/home/ryoku` path in
    `strings`. The running window was served by the checkout's
    `backend/ryofiles-backend` executable, listed the fixture
    (`/tmp/opencode/port-1b06e83-targeted-listing.png`) and found `deep-local`
    through the search bar
    (`/tmp/opencode/port-1b06e83-targeted-search.png`), then closed cleanly
    with a clean log (`/tmp/opencode/port-1b06e83-targeted.log`). No premade
    hand-test folder per the 2026-12-25 maintainer request. Committed locally
    on 2026-12-26 after maintainer approval; nothing was pushed.

- [x] `3c974bb` split packaging and add the NixOS desktop build
  - Adds: `nix/build-desktop.sh`, `nix/desktop.nix`,
    `packaging/build-release.sh`, `packaging/make-source.sh`,
    `packaging/staging.sh`, `tests/nix-desktop.sh`,
    `tests/package-release.sh`.
  - Fork overlap: `.github/workflows/release.yml`, `README.md`, `install.sh`,
    `nix/package.nix`, `package.sh`. Also touches `tests/licensing.sh`.
  - Dry-run against current head: conflict in `nix/package.nix` and
    `package.sh`. Watch-out: the fork already has its own NixOS `install.sh`
    and pinned `nix/package.nix`; compare both packaging flows and keep the
    stronger pinned one without breaking the fork's launcher and desktop entry.
  - Fork-vs-upstream decision: kept the fork's pinned tools, decoder closure,
    `nix/package.nix` `--ask` wrapper, desktop `Exec` substitution and
    `RYOFILES_AUTOUPDATE=0`, the fork's `package.sh` `--ask` fast path and
    `--` launcher arguments, the workflow's `libarchive-tools` install, and
    the fork's icon fallback files. Added the upstream packaging split,
    staging checks, vendored offline release build, PIE flags, `qsBin`
    override, source archive workflow asset, and NixOS desktop build.
    Adapted `nix/build-desktop.sh` to copy the checkout's `flake.nix` and
    `flake.lock` into the scratch source so the fork's locked nixpkgs and
    Ryoku inputs are reused instead of planning an unrelated desktop rebuild.
    `tests/licensing.sh` adds `RYOKU_FLOCK` so it passes on this NixOS host.
    The first installed launcher smoke test exposed a real regression:
    pinning the running generation's system Quickshell 0.3.0 (Qt 6.11) fails
    on `RecipeStep.qml`'s `Accessible.expanded`, which only the locked
    Quickshell 0.3.2 (Qt 6.12) provides. The strongest safe adaptation keeps
    the checkout's locked Quickshell and pins only the running generation's
    Ryoku QML runtime, so the installed app loads cleanly without changing
    fork QML or weakening the build guard. README.md records this. No
    functional or security compromise.
  - Approved by the maintainer and committed locally on 2026-12-26 after live
    hand testing; nothing was pushed. `tests/nix-desktop.sh`,
    `tests/release.sh`,
    `tests/app-icon.sh`, `tests/package-release.sh`, `tests/licensing.sh`
    with `RYOKU_FLOCK=$(command -v flock)`, `./nix/build-desktop.sh --dry-run`
    and `./nix/build-desktop.sh` passed. The built package
    `/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` (linked from
    `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`, DYN PIE backend and updater) passed the installed launcher
    smoke launch under private Wayland, and private Wayland `Search` runs
    passed in `lithic/dark` and `material/dark` for workspace and installed
    QML. `./install.sh` completed its FHS build and wrote the desktop entry.
    Live hand testing of the installed build on the Ryoku desktop with
    isolated temporary config and cache confirmed the fixture listing showed
    `notes.txt`, the orange/blue `sample.png` thumbnail and `sub`, wrote a
    128x96 cached PNG with expected pixel colours, and search for `deep`
    found `deep.txt` with no QML errors. Screenshots and log:
    `/tmp/opencode/port-3c974bb-live-{listing,search}.png` and
    `/tmp/opencode/port-3c974bb-live.log`. The app closed cleanly, the
    disposable fixture was removed and the real session stayed untouched.
    Targeted live hand test on 2026-12-26
    (`/tmp/opencode/port-3c974bb-targeted-live.sh`) passed the
    `./nix/build-desktop.sh --dry-run` guard (already built), confirmed
    packaged QML matches `quickshell/` and packaged backend and updater are
    DYN PIE, and staged `./package.sh --destdir ... --prefix /opt/ryofiles`
    with launcher, desktop entry, licenses, QML and PIE binaries.
    `./install.sh` in a scratch `HOME`/`XDG_DATA_HOME` wrote the FHS
    lock-helper symlink and desktop entry without changing the real
    `~/.local/bin/ryofiles` or real desktop entry. The staged package launcher
    ran on the desktop with isolated config and cache (pinned `RYOKU_QS` and
    `RYOKU_FLOCK`), loaded its packaged QML, listed the fixture with a 256x256
    thumbnail (`/tmp/opencode/port-3c974bb-targeted-listing.png`) and found
    `deep-file` by search
    (`/tmp/opencode/port-3c974bb-targeted-search.png`), then closed cleanly
    with a clean log (`/tmp/opencode/port-3c974bb-targeted.log`). No premade
    hand-test folder per the 2026-12-25 maintainer request.

- [x] `2afd863` update docs for unsupported names and ACL rules
  - Fork overlap: `AGENTS.md`, `POLICIES.md`.
  - Dry-run against current head: conflict in both docs. Watch-out: adapt the
    rules to the fork's docs and current-state sections; do not restore
    `BUG_REPORT.md`.
  - Fork-vs-upstream decision: documentation only. Applied the upstream P2
    filename identity/confirmation bullet and the P4 staged transfer,
    publication cutoff, source retirement, recorded cleanup and ACL/metadata
    bullets to the fork's existing policies. Adapted the enforcement list to
    the fork's `transfer*_test.go`, `copy_metadata_test.go` and
    `tests/transfer-storage.sh`, keeping all fork-specific entries and
    omitting not-yet-ported `tests/file-preservation.sh`. Added the upstream
    RF-QA-005 handoff note in `AGENTS.md` without restoring `BUG_REPORT.md`,
    pointing to the fork's permanent conflict/history/race coverage. No
    source, test or behavior change; no CHANGELOG entry.
  - Approved by the maintainer and committed locally on 2026-12-26 as
    `5484e61`, with the targeted live test evidence recorded in `8b0600b`;
    nothing was pushed. Backend Go tests (`-count=1`, `-count=1 -race`,
    `go vet` with `$RYOFILES_TEST_LDFLAGS` and `umask 022`), focused
    transfer/ACL/name/Trash
    tests, updater Go tests and vet, all 44 Node tests, offscreen
    `tests/names.sh`, `./nix/build-desktop.sh --dry-run` and
    `./nix/build-desktop.sh` (already built at
    `/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1`), and
    `./install.sh` passed. Packaged QML matched `quickshell/`; both packaged
    binaries remained DYN PIE. Private headless Weston Wayland
    `tests/Search.qml` passed in `lithic/dark` and `material/dark` for
    workspace and installed QML, and the installed launcher smoke test loaded
    cleanly. The live desktop check with isolated config and cache showed the
    fixture listing and search with no QML errors
    (`/tmp/opencode/port-2afd863-live-{listing,search}.png` and
    `/tmp/opencode/port-2afd863-live.log`); the app closed cleanly and the
    disposable fixture was removed. A targeted live hand test on 2026-12-26
    (`/tmp/opencode/port-2afd863-targeted-live.sh`) drove the installed app on
    the Ryoku desktop with isolated temporary config and cache: a raw non-UTF-8
    filename was omitted from the listing with the skipped-entry warning
    (`/tmp/opencode/port-2afd863-targeted-warning.png`); an ACL-protected
    file's Properties stayed read-only and named the ACL cause
    (`/tmp/opencode/port-2afd863-targeted-acl-properties.png`); Rename showed
    distinct titles for a literal `L\u200b.txt` and a filename containing a
    real U+200B zero-width space, and each renamed to the exact typed name on
    disk
    (`/tmp/opencode/port-2afd863-targeted-rename-{literal,real}-dialog.png`,
    `/tmp/opencode/port-2afd863-targeted-after-real-rename.png`); and Trash
    containing an unsupported name showed the warning while disabled toolbar
    and context-menu Empty Trash clicks did nothing and left Trash unchanged
    (`/tmp/opencode/port-2afd863-targeted-trash*.png`). The app closed cleanly
    with a clean log (`/tmp/opencode/port-2afd863-targeted.log`).

- [x] `937c0bd` drop Qt.quit from the QML tests
  - Fork overlap/touched tests: `tests/Conflict.qml`,
    `tests/DesktopClipboard.qml`, `tests/DeviceMount.qml`,
    `tests/LiveRefresh.qml`, `tests/PreviewPane.qml`, `tests/Search.qml`,
    `tests/SettingsAndMenu.qml`, `tests/Tabs.qml`, plus
    `tests/PermissionsEdit.qml` and `tests/Session.qml`.
  - Dry-run against current head: clean. Watch-out: keep the fork's test
    harness cleanup and silent-exit behavior intact.
  - Fork-vs-upstream decision: applied the upstream commit with
    `git cherry-pick --no-commit 937c0bd`, removing its 13 `Qt.quit()` calls
    from the nine touched tests. The fork adds six `Qt.quit()` calls in
    `tests/Session.qml` for its history, 65-tab and Unicode phases; this port
    removes those as well, for 19 deletions across the ten files, so every
    modified test lets its `TestCase` finish and exit on its own. No source,
    production QML or protocol code changed, and the fork's test cleanup and
    silent-exit behavior stay intact. Test-only change: no
    user-visible or security behavior change, so no `CHANGELOG.md` entry.
  - Approved by the maintainer and committed locally on 2026-12-26 as
    `ccf0ae4`; nothing was pushed. Backend Go tests (`-count=1`,
    `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, and
    all 44 Node tests passed. All ten touched suites passed offscreen in
    `lithic/dark` (`/tmp/opencode/port-937c0bd-<test>.log`), and their 80-run
    eight style/mode matrix (`/tmp/opencode/port-937c0bd-matrix.summary`)
    passed for every suite and mode except `tests/search.sh` in `adwaita`
    `dark` and `light`, which fails with the same 7,002 style warnings on the
    untouched parent `8b0600b` (pre-existing environment issue); the one
    parallel-matrix `live-refresh` `adwaita/light` failure passed when rerun
    in isolation. Private headless Weston Wayland runs of all nine
    `tests/Session.qml` phases passed in `lithic/dark` and `material/dark`
    for both workspace and installed QML
    (`/tmp/opencode/port-937c0bd-wayland-session-{ws,inst}-{lithic,material}-dark.log`),
    and the installed launcher smoke launch passed
    (`/tmp/opencode/port-937c0bd-wayland-installed-smoke.log`).
    `./nix/build-desktop.sh --dry-run` and `./nix/build-desktop.sh` reported
    the package already built at
    `/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1` (linked
    from `.nix-ryofiles` and `~/.local/bin/ryofiles`, packaged QML matching
    `quickshell/`, packaged backend and updater DYN PIE); `./install.sh`
    completed its FHS build and wrote the desktop entry
    (`/tmp/opencode/port-937c0bd-install.log`). Live hand testing of the
    installed launcher on the Ryoku desktop with a disposable fixture and
    isolated temporary config and cache opened one window, showed
    `notes.txt`, `sample.png` and `sub` via OCR, logged no QML errors
    (`/tmp/opencode/port-937c0bd-live-listing.png`,
    `/tmp/opencode/port-937c0bd-live.log`), and closed cleanly on TERM. The
    changed `tests/Search.qml` also ran on the real display against the
    installed package QML and backend with isolated state and exited on its
    own with `rc=0` after printing `Search passed` in 17 seconds
    (`/tmp/opencode/port-937c0bd-live-run-search.log`), confirming the tests
    need no `Qt.quit()`. Real `~/.config/ryofiles` and
    `~/.cache/ryofiles` stayed unchanged, the fixture was removed and no
    process remained.

- [x] `dad9009` cover file preservation and shared move modes
  - Adds: `backend/transfer_permissions_test.go`, `tests/FilePreservation.qml`,
    `tests/file-preservation.sh`.
  - Dry-run against current head: clean; no fork overlap. Watch-out: run this
    after the transfer/permission ports and adapt the new tests to the fork
    harness; verify preservation modes and hard links on the installed app.
  - Fork-vs-upstream decision: applied the upstream commit with
    `git cherry-pick --no-commit dad9009`. Test-only change: no production
    code, protocol or QML behavior changed, and no `CHANGELOG.md` entry. Two
    fork adaptations were needed. `tests/FilePreservation.qml` now waits for
    `main.currentPath` to become `root + "/target"` after `main.newTab`, since
    the fork loads the new tab asynchronously and keeps the old listing
    visible until the listing reply arrives; the added
    `tryCompare(main, "currentPath", root + "/target")` replaces no existing
    assertion. `tests/file-preservation.sh` keeps its optional ACL fixture
    working on hosts where `setfacl -m u:65534:r--` is refused: it falls back
    to the current user and removes `acl.txt` when that also fails, so the
    script still exercises the ACL guard where the host permits it.
  - Committed locally on 2026-12-26 as `d888e4f`; nothing was pushed.
    `TestMovePreservesSharedPermissions` (`sticky` and `setgid`
    EXDEV moves, `/tmp/opencode/port-dad9009-gofocused.log`) and
    `tests/file-preservation.sh`
    (`/tmp/opencode/port-dad9009-file-preservation.log`) passed. Backend Go
    tests (`-count=1`, `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`;
    `/tmp/opencode/port-dad9009-{go,go-race,vet}.log`), updater Go tests and
    vet (`/tmp/opencode/port-dad9009-updater{,-vet}.log`) and all 44 Node
    tests (`/tmp/opencode/port-dad9009-node.log`) passed. All eight
    style/mode combinations of `tests/file-preservation.sh` passed
    (`/tmp/opencode/port-dad9009-matrix.summary`), as did the related
    offscreen suites `conflict`, `permissions-edit`, `search`, `undo-redo`,
    `file-gestures` and `names`
    (`/tmp/opencode/port-dad9009-<test>.log`). Private headless Weston
    Wayland runs of `FilePreservation.qml` passed in `lithic/dark` and
    `material/dark` for workspace and installed QML
    (`/tmp/opencode/port-dad9009-wayland-fp-{ws,inst}-{lithic,material}-dark.log`).
    `./nix/build-desktop.sh --dry-run` and `./install.sh` completed
    (`/tmp/opencode/port-dad9009-{desktop-dry,install}.log`); `.nix-ryofiles`
    still links `/nix/store/0qnqvxh8hdkpnp6f9xm1w0f1rbqgn45w-ryofiles-0.36.1`,
    packaged QML matches `quickshell/`, and the installed launcher smoke
    launch passed (`/tmp/opencode/port-dad9009-wayland-installed-smoke.log`).
    The live desktop check with a disposable fixture and isolated temporary
    config and cache verified the installed app listing through OCR
    (`/tmp/opencode/port-dad9009-live-listing.png`,
    `/tmp/opencode/port-dad9009-live.log`), ran `FilePreservation.qml` on the
    real display against the installed package QML and backend where it exited
    on its own with `rc=0` after `FilePreservation passed`
    (`/tmp/opencode/port-dad9009-live-run-fp.log`), left real
    `~/.config/ryofiles` and `~/.cache/ryofiles` unchanged, removed the
    fixture and left no process running. A second live check on the Material
    light desktop used real pointer and keyboard input in the installed app
    to verify the skipped non-UTF-8 filename warning, read-only ACL hint in
    Properties, search result with the unsupported-name warning, conflict
    Replace moving the old copy to Trash, and disabled Empty Trash toolbar
    and context-menu actions while an unsupported Trash name exists
    (`/tmp/opencode/port-dad9009-targeted-*.png`,
    `/tmp/opencode/port-dad9009-targeted.log`); its app log was clean and real
    config and cache stayed unchanged. A separate Material light real-display
    `FilePreservation.qml` run against installed package QML and backend
    exited with `rc=0` after `FilePreservation passed`
    (`/tmp/opencode/port-dad9009-live-run-fp-light.log`), left real config and
    cache unchanged, removed the fixture and left no process running. Nothing
    was pushed.

## feature/phone-storage plan

Branch tip `88c9db6`, based on `fix/bug-findings` at `9eb8dae`. It contains
the first 27 `fix/bug-findings` commits plus phone storage work, and does not
include the later RF-QA-028 source commit `d93dd15`. Port it after the
completed `fix/bug-findings` chain and `fix/preservation-and-packaging`.

- [x] `88c9db6` show and auto-mount phone storage in Devices (RF-QA-025)
  - Adds: `backend/gvfs_devices.go`, `backend/gvfs_devices_test.go`,
    `backend/gvfs_monitor.go`, `backend/gvfs_monitor_test.go`,
    `backend/gvfs_volumes.go`, `backend/gvfs_volumes_test.go`,
    `tests/DeviceGvfs.qml`, `tests/device-gvfs.sh`.
  - Fork overlap: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
    `backend/device_actions.go`, `backend/devices.go`,
    `backend/devices_test.go`, `backend/serve.go`,
    `docs/hand-test-v1.0.0.md`, `docs/known-limitations.md`,
    `quickshell/MainWindow.qml`, `quickshell/Sidebar.qml`,
    `quickshell/Singletons/Backend.qml`, `quickshell/lib/protocol.js`,
    `quickshell/lib/protocol.test.mjs`. Also modifies
    `quickshell/lib/devices.test.mjs` and `BUG_REPORT.md`.
  - Depends on the Wave C device ports: `c653a9b`, `15b66b2`, `d2036ed` and
    `b5aef7f`.
  - Watch-out: phone rows are read-only and must never offer block mount or
    eject actions; adapt the Monitor/refresh flow to the fork's
    `MainWindow.qml`, `Sidebar.qml` and `Backend.qml`. Drop the
    `BUG_REPORT.md` changes; keep the pinned `gio` helper and bounded scans.
  - Fork-vs-upstream decision: applied the upstream commit with
    `git cherry-pick --no-commit 88c9db6` and dropped its `BUG_REPORT.md`
    changes because the fork has no such file. Kept the fork's `AGENTS.md`,
    `SECURITY.md` and `Sidebar.qml` structure. `quickshell/Sidebar.qml` sets
    the phone glyph in its existing `drives` row `glyph` expression rather
    than adding upstream's `deviceSymbols` map, and its phone rows offer only
    Open in New Tab with no block actions.
    `quickshell/lib/protocol.test.mjs` supplies the fork's `free` field, and
    `tests/DeviceGvfs.qml` walks `deviceRow` children, checks
    `drives[].glyph` and `deviceMenuItems()` and omits `Qt.quit()` to match
    the fork test-cleanup rule. `backend/testmain_test.go` keeps the fork's
    temporary state directory while disabling GVfs fixtures for tests.
    `tests/DevicePollingOverlap.qml` writes its fake `state` and `delay`
    fixtures through a synchronous `Process` instead of asynchronous
    `FileView.setText()`, so a delayed fixture write cannot race the next fake
    `lsblk` scan under parallel load.
  - Committed locally as `1434841` after the maintainer unplugged and replugged
    the realme phone and asked to commit. The installed app showed the
    disconnect, removed the phone row and restored it automatically after
    reconnect. Backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
    `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, and
    all 44 Node tests (`/tmp/opencode/port-88c9db6-node.log`) passed.
    `tests/device-gvfs.sh` passed all eight style/mode combinations offscreen
    (`/tmp/opencode/port-88c9db6-matrix.summary`), as did the related
    offscreen suites `devices-state`, `device-mount`, `device-eject`,
    `device-boot-filter` and `device-polling-overlap` across all 48 style/mode
    runs with zero failures (`/tmp/opencode/device-matrix/`), including 24/24
    parallel Fluent dark `device-polling-overlap` stress runs
    (`/tmp/opencode/poll-fix-stress/`).
    Private headless Weston Wayland runs of `DeviceGvfs.qml` passed in
    `lithic/dark` and `material/dark` for workspace and installed QML
    (`/tmp/opencode/port-88c9db6-wayland-gvfs-{ws,inst}-{lithic,material}-dark.log`).
    After Nix store GC removed cached dependencies, 17 store paths were
    prefetched from `cache.nixos.org` without building from source and
    `./nix/build-desktop.sh` built only the four expected Ryofiles
    derivations (`/tmp/opencode/port-88c9db6-{desktop-dry3,nix-fetch,nix-helpers,nix-build}.log`).
    `./install.sh` completed its FHS build and wrote the desktop entry
    (`/tmp/opencode/port-88c9db6-install.log`); `.nix-ryofiles` links
    `/nix/store/sl4vyf3w0wjs402qqz3x17jn22yip8qs-ryofiles-0.36.1`, packaged
    QML matches `quickshell/`, and the installed launcher smoke launch passed
    (`/tmp/opencode/port-88c9db6-wayland-installed-smoke.log`). On the live
    Ryoku desktop with the connected realme RMX3636 phone (`22d9:2764`), the
    installed backend probe auto-mounted
    `mtp://realme_RMX3636_69SCXGNNPJWO6LCQ/` within about 1.5 s and returned
    one ready row, `Internal shared storage` at `223.9G`, with
    `phoneScanComplete: true`
    (`/tmp/opencode/port-88c9db6-installed-live-probe.log`). The installed
    app showed the phone row and opened its storage on the live desktop
    (`/tmp/opencode/port-88c9db6-live-desktop.png`); the pre-existing
    `.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` folder on the phone was left
    untouched. Nothing was pushed.

- [x] RF-QA-029 phone permanent delete
  - Source: `/home/ryoku/Projects/ryofiles-app-phone-storage` working tree;
    the source branch tip is `88c9db6` and the original changes remain in its
    working tree.
  - New files: `backend/gvfs_phone_path.go`, `backend/phone_delete.go`,
    `backend/phone_delete_test.go`.
  - Modified backend: `backend/errors.go`, `backend/errors_test.go`,
    `backend/handler.go`, `backend/ob011_test.go`, `backend/obf1_test.go`,
    `backend/operations.go`, `backend/serve.go`, `backend/trash.go`.
  - Modified QML/tests: `quickshell/FileContextMenu.qml`,
    `quickshell/MainWindow.qml`, `quickshell/OperationProgress.qml`,
    `quickshell/lib/devices.js`, `devices.test.mjs`, `operations.js`,
    `operations.test.mjs`, `progress.js`, `progress.test.mjs`,
    `tests/DeviceGvfs.qml`, `tests/device-gvfs.sh`.
  - Modified docs: `AGENTS.md`, `BUG_REPORT.md`, `CHANGELOG.md`,
    `SECURITY.md`, `docs/known-limitations.md`.
  - Watch-out: preserve this uncommitted work before touching the phone
    worktree, port it after `88c9db6`, and drop `BUG_REPORT.md`. It adds
    permanent delete with explicit confirmation, refuses ordinary Trash with
    `trash_unsupported`, maps GIO's system-internal-mount refusal to the same
    cause, verifies paths inside the phone storage root, prunes the clipboard
    and never records Undo. Compare with the fork's delete confirmation,
    clipboard pruning and operation progress code before porting.
  - Ported on top of `1434841`. The source snapshot is preserved outside this
    branch. A clean-index patch check found overlap in backend dispatch and
    cancellation, the file window and work panel, and the port notes. The
    port uses the fork's confirmation dialog, whole visible
    selection, split-pane refresh and work panel. Protocol 8 follows the
    fork's version rule for a new command. The backend checks the pinned
    storage identity, refuses symlinked parents and applies the fork's late
    cancel rule. Stopping a batch also drops its queued items. `BUG_REPORT.md`
    stays absent.
  - Backend Go tests, race tests and vet, updater Go tests and vet, all 44
    JavaScript test files, all 48 runs of the six device suites across the
    eight styles and modes, and private Wayland `DeviceGvfs` in Lithic light
    and Material dark passed. `old-backend`, `beside`, `undo-redo`,
    `slow-trash`, `drag-selection-actions` and `desktop-clipboard` passed.
    The phone fixture now leaves the active folder before cleaning it up.
    The polling overlap test drives its scans explicitly so a later poll
    cannot replace the expected identity-change notice. `live-refresh`
    passed repeated runs but also exited without its pass marker during
    concurrent checks.
  - `./install.sh` built the package at
    `/nix/store/z3xsjhvsimbvqj1qbkd95w96zg61m2r9-ryofiles-0.36.1` using a
    temporary desktop-entry destination. The existing source-launcher entry
    was switched to the verified package link while retaining its icon.
    Packaged QML matched `quickshell/`. The installed command smoke-launched
    under private Wayland, and installed QML passed `DeviceGvfs` in Material
    dark. The installed backend refused a local disposable file with
    `bad_target`, and the previous backend refused the new command with
    `unknown_command`. The file was verified intact in both probes.
  - A visible run on the maintainer's desktop used the installed QML and
    backend with isolated config and disposable realme MTP storage files.
    Ordinary Trash was refused, Cancel kept the file, confirmation deleted
    a file and a folder with a nested file, and the control file stayed
    intact. The fixture and window were closed and cleaned up. Evidence is
    in `/tmp/opencode/rf029.ZNZzc4/live-phone.log` and
    `/tmp/opencode/rf029.ZNZzc4/live-phone-confirm.png`. The maintainer approved
    the commit after this run.

## Phone transfer repair (OB-038, OB-039)

Fixed and committed locally on `rebase/on-ryoku-dev-unstable-dev` against
`aec227b`; nothing pushed. The maintainer approved the commit after the
installed-window transfer matrix passed. Live MTP transfer testing on the
installed package found two bugs:

- OB-038: phone copies failed because GVfs MTP rejects `fchmod` and
  `fsetxattr` with `EOPNOTSUPP`; failed folder cleanup also retried `fchmod`
  and left hidden `.ryofiles-copy-*` stages. All 72 originals stayed intact.
- OB-039: moving a folder from the phone copied and verified all bytes, then
  stopped after the source staging rename because GVfs reported a new root
  mtime. The originals stayed under a hidden `.ryofiles-move-*` name.

Changed in this worktree:

- New: `backend/phone_transfer.go`, `backend/phone_transfer_verify.go`,
  `backend/phone_transfer_test.go`, `quickshell/PhoneCopyDialog.qml`,
  `docs/phone-transfer-plan.md`.
- Backend: `backend/copy_tree.go`, `backend/errors.go`, `backend/handler.go`,
  `backend/history.go`, `backend/model.go`, `backend/move_cleanup.go`,
  `backend/phone_delete.go`, `backend/protocol.go`, `backend/transfer.go`,
  `backend/transfer_publish.go`, `backend/transfer_stage.go`, plus
  `backend/conflict_test.go`, `backend/errors_test.go`,
  `backend/transfer_hardlink_test.go`.
- QML and JS: `quickshell/ConflictDialog.qml`, `quickshell/FindBar.qml`,
  `quickshell/MainWindow.qml`, `quickshell/Singletons/Backend.qml`,
  `quickshell/lib/protocol.js`, `quickshell/lib/protocol.test.mjs`.
- Docs: `AGENTS.md`, `CHANGELOG.md`, `FIXES.md`, `OPEN-BUGS.md`,
  `SECURITY.md`, `docs/known-limitations.md`, `docs/hand-test-v1.0.0.md`.

Behavior and safety properties are recorded in
[docs/phone-transfer-plan.md](docs/phone-transfer-plan.md) and the 2026-12-27
entry in `SECURITY.md`. Protocol 9 adds `phone_copy_metadata` and structured
partial transfer details without adding a command; older helpers keep their
existing behavior and update notice. `BUG_REPORT.md` stays absent.

Verification before the installed-window matrix:

- Backend Go tests (`-count=1`, `-count=1 -race`, `go vet` with
  `$RYOFILES_TEST_LDFLAGS` and `umask 022`), updater Go tests and vet, and all
  44 Node test files passed.
- Backend wire matrix passed 18/18 cases and repeated real-phone stress
  passed 36/36 cases; no hidden stages remained on success and failures kept
  all sources.
- Focused QML checks passed: `device-gvfs`, `conflict`, `undo-redo`, `beside`,
  `old-backend`, `pause`.
- The Nix package at
  `/nix/store/1dgxpf4laybwky29mfhga9x0cflg8sdi-ryofiles-0.36.1` has QML
  matching the worktree. Its visible-window transfer matrix on native Wayland
  with the realme RMX3636 passed all 12/12 cases: the 72-file paste and return
  copy, large file move to phone, nested folder copy and move to phone, group
  copy and file/nested move from phone, Keep Both, contents-only Cancel and
  Confirm, and attribute-move refusal. Every source and destination snapshot
  matched, clipboard and Undo expectations held, no new hidden stage remained,
  and both disposable trees were removed (`live-installed-results.json`,
  `live-installed.log`, `live-paste-72-fixed.png`). The 72-file paste showed
  338 seconds in the work panel; reducing repeated per-file MTP verification
  round trips is left for the next commit.
- Evidence directory: `/tmp/opencode/ryofiles-phone-fix.2UEmwT/`.

## Phone transfer speed follow-up

Committed locally on `rebase/on-ryoku-dev-unstable-dev` after the phone
transfer repair; nothing pushed. Diagnosis of the 338-second 72-file paste
showed that queued copy requests did path and destination checks on MTP
before waiting for the serialized phone gate, and that each phone operation
set off `devicesChanged` scans and live listing refreshes on the same single
MTP session. A sequential backend copy measured about 0.6 seconds per tiny
file and four concurrent requests waited 2.4 to 23 seconds as the session
serialized them.

Changed:

- `backend/transfer.go` takes the phone gate before source, destination and
  symlink checks whenever a cleaned source or target path is lexically on an
  MTP mount, keeps the post-resolution gate for symlinked endpoints, and
  releases it once on every return path.
- `quickshell/MainWindow.qml` tracks active phone batches, defers device
  polls, monitor-event scans and manual refreshes while phone work runs,
  stops the live-refresh timer during phone work and resumes it afterwards,
  and schedules one device refresh when the last phone batch ends.
- `quickshell/lib/operations.js` runs phone batches one item at a time while
  keeping local batches at four.
- `backend/phone_transfer_test.go` and `tests/DeviceGvfs.qml` cover early
  gate waiting, phone endpoint detection, deferred scans and refreshes and
  their resumption. `quickshell/lib/operations.test.mjs` covers phone batch
  concurrency.

Verification: backend Go tests passed with `-count=1`, focused `-race` phone
and transfer tests and `go vet` passed, and `quickshell/lib/operations.test.mjs`
passed with the QML suites `device-gvfs`, `device-polling-overlap`,
`live-refresh`, `pause` and `conflict`. The rebuilt package at
`/nix/store/g8sbkbav46mdmg0fbb09wivm7zxdfx7s-ryofiles-0.36.1` matches
`quickshell/` and its backend passed the visible installed-window matrix on
native Wayland with the realme RMX3636: all 12/12 cases, matching structure
and SHA-256 digests, no new hidden stage and both disposable trees removed.
The 72-file paste took 44.25 seconds instead of 338 seconds; the 72-file
return copy took 3.04 seconds. Evidence is in `/tmp/opencode/ryofiles-speed-qa/`.

## Very large payload follow-up

Committed locally on `rebase/on-ryoku-dev-unstable-dev` as `f73d7a9` after
`43dec97`; nothing pushed. This covers large files and honest progress
before moving to microSD, PTP/AFC and mid-transfer unplugging.

Changed:

- `backend/operations.go` copies through a pooled 1 MiB buffer, checking
  pause and cancellation between chunks.
- `backend/transfer.go` sets a single regular file's total from the source
  stamp instead of running a second `measure` walk that reaches MTP.
- `backend/progress.go`, `backend/phone_transfer_verify.go` and
  `backend/serve.go` emit an optional `phase: "verifying"` progress event
  during phone read-back checks. `backend/model.go` and
  `quickshell/lib/protocol.js` raise protocol 9 to 10. Unknown phases are
  ignored by the window.
- Post-publication phone verification and `backend/move_cleanup.go` source
  cleanup use the job's pause-aware context. Cleanup keeps
  `context.WithoutCancel` so a late stop cannot interrupt a committed move,
  and `serve.go` releases a pause gate on shutdown so paused cleanup finishes.
- `quickshell/lib/progress.js`, `protocol.js`, `Backend.qml`,
  `MainWindow.qml` and `WorkRow.qml` carry the phase into the work row, show
  **Verifying** (including while paused), hide the copy speed during
  verification and aggregate phases across active requests.
- Tests: `backend/large_payload_test.go` covers 1 MiB streaming, a synthetic
  count past 4 GiB, single-file totals, pausing one large file, verifying
  phase events, pause during publication verification and pause during move
  source cleanup. Node tests cover GB/TB formatting, progress past 4 GiB,
  phase parsing and protocol 10.

Verification: full backend Go tests (`-count=1`, 73.827s), focused `-race`
tests, `go vet`, all 44 Node test files, `tests/pause.sh` and
`tests/device-gvfs.sh` passed. The rebuilt package at
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` matches
`quickshell/` and passed a visible installed-window run on native Wayland
with the realme RMX3636 using disposable 64 MiB files: copy to phone 14.98 s
with Pause during **Verifying**, copy from phone 6.45 s with Pause holding
bytes steady, move from phone 15.43 s with Pause during **Verifying** and an
empty source folder. All SHA-256 digests matched, no hidden stages remained
and the disposable trees were removed. Evidence:
`/tmp/opencode/ryofiles-large-qa/`.

## MicroSD phone storage verification

Verified on `rebase/on-ryoku-dev-unstable-dev` after `f73d7a9`; nothing
pushed. No transfer or delete code changed: the existing per-storage-root
logic already handles a second MTP storage, and GVfs reports the SD card's
own capacity. Added fixture coverage only.

Changed:

- `backend/phone_transfer_test.go` covers Copy between internal storage and
  `SD card` and Move back from `SD card`.
- `backend/phone_delete_test.go` covers permanent deletion of an SD-card file
  and nested folder and refuses deletion of the SD card root.
- `tests/DeviceGvfs.qml` requires an SD card size, treats SD-card paths as
  phone storage and detects cross-storage phone work.

Verification: full backend Go tests (`-count=1`, pinned flags, umask 022,
61.532s), focused `-race` phone tests, `go vet`, all 44 Node test files and
`tests/device-gvfs.sh` passed. On the connected realme RMX3636 with the
microSD card mounted, the installed package
`/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1` listed
Internal shared storage at 223.9G and SD card at 29.1G. A real-card wire
probe passed all 22 disposable cases (Copy and Move of files, empty files
and folders between desktop and SD card; Copy and Move between internal
storage and SD card both ways; Keep Both; permanent deletion of a file and
folder on the card; refusal to delete the card root), with no hidden
stages. A visible installed-window run on native Wayland passed four
transfer cases and a 3-item permanent delete through the confirmation
dialog, with matching SHA-256 and structure snapshots. Evidence:
`/tmp/opencode/ryofiles-sd-qa/`. The only hidden phone folder is the older
pre-existing `.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` from 25 December,
left untouched.

## PTP and AFC phone coverage

Committed locally as `a5080ef` on `rebase/on-ryoku-dev-unstable-dev` after
`2c3c365`; nothing was pushed. This pass implements safe PTP/gphoto2 and AFC
behavior while leaving device writes refused until a verified no-replace
publish exists.

Changed:

- `backend/gvfs_devices.go` and `backend/gvfs_phone_path.go` distinguish
  mount-root transports (gphoto2 and ordinary AFC) from child-storage mounts
  (MTP and AFC house-arrest `port=3`).
- `backend/phone_transfer.go`, `backend/transfer.go` and
  `backend/move_cleanup.go` share the verified phone pipeline for PTP/AFC
  sources, retire move sources with guarded in-place deletion instead of a
  device-side rename, and skip synthetic source metadata for local copies.
- `backend/create.go`, `backend/edit.go`, `backend/git.go`, `backend/job.go`,
  `backend/link.go`, `backend/names.go`, `backend/operations.go`,
  `backend/permissions.go` and `backend/errors.go` refuse PTP/AFC writes with
  the pinned `msgPhoneWriteUnsupported` message. `backend/errors_test.go`
  pins it.
- `backend/gvfs_volumes.go` and `backend/gvfs_devices.go` read validated
  friendly display names from `gio mount -li` for phone mounts, and
  `backend/gvfs_phone_path.go` protects synthetic PTP `store_*` roots from
  copy, move and deletion while keeping items inside them usable.
- Tests: new `backend/phone_ptp_afc_test.go`, `backend/gvfs_devices_test.go`
  updates for scheme-aware device rows, `gvfsPhoneHasStorageDirs` and mount
  labels.
- Docs: `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`,
  `docs/known-limitations.md`, `docs/hand-test-v1.0.0.md` and
  [docs/phone-transfer-plan.md](docs/phone-transfer-plan.md#ptp-and-afc-coverage-2026-12-27),
  which records the deferred work: PTP/AFC writes, AFC real hardware
  verification, metadata preservation, atomic moves, PTP/AFC conflict
  Replace/Trash, capability-dependent deletion and UI follow-up.

Live PTP verification on the realme RMX3636 in Picture transfer mode passed on
2026-12-27 with the installed package: one `RMX3636` device row at 223.9G
across `store_00010001` and `store_00020001`, browse and refresh, Copy and
Move of test images with matching SHA-256 and private `0600` local modes,
confirmed permanent delete, and every write and mount/store-root refusal left
the device unchanged. No iPhone/iPad was available, so AFC remains
fixture-only.

Verification: final backend Go tests (`-count=1`, pinned flags, umask 022,
49.002s), focused `-race` phone/GVFS/delete tests (2.945s), `go vet`, updater
Go tests and vet, and all 44 Node tests passed. Committed locally as `a5080ef`
after the maintainer approved the live verification; nothing was pushed.

## feature/experimental-snapshot-helper plan

Branch tip `d2b3e3a`, parent `e62f68c` (the fork tip). It is 1 commit ahead of
the fork and does not exist in `fix/bug-findings`, the preservation branch, or
the phone branch. Because it was based directly on the fork and not on the
port branch, port it by cherry-pick after the other chains; merging it would
roll back the port commits. Do not run its hand test until it is cherry-picked.

- [x] `d2b3e3a` add experimental fork-style snapshot helper
  - Adds: `scripts/experimental-release.sh`, `tests/experimental-release.sh`.
  - Modified docs: `CHANGELOG.md`, `README.md`.
  - Behavior: builds `dist/ryofiles-<VERSION>.r<N>.tar.gz` with a `REVISION`
    file and vendored Go modules without changing `VERSION`; `--push` creates
    the `.rN` tag and a GitHub pre-release that the normal updater ignores.
  - The pre-check against `c73fc96` found only a changelog conflict. The
    port adds the snapshot entry alongside the existing entries.
  - The helper assigns the next revision from local archives and tags,
    protects existing archives with an atomic publish step, and reads the
    version from the commit being packaged. Snapshots and normal releases
    share verified vendoring. Publishing uses the selected push remote and
    asks GitHub CLI to require the tag.
  - Hand-test guide exists at
    `/home/ryoku/Projects/ryofiles-hand-tests/README.md` under
    `d2b3e3a Experimental snapshot helper (separate branch)`. That file is
    documentation only, not separate source work.
  - Watch-out: test the script against a disposable remote and stub `gh` with
    `tests/experimental-release.sh`; never push tags or releases unless the
    maintainer asks. Preserve `VERSION` and the normal updater's ignoring of
    `.rN` tags.
  - Verified `tests/experimental-release.sh` with a local bare remote and
    stub `gh`, `tests/release.sh`, `tests/package-release.sh`, and updater Go
    tests and vet, including an explicit experimental tag in the update
    check. A disposable real checkout built `ryofiles-0.36.1.r233.tar.gz`
    offline. The archive's `REVISION` matched the selected commit, its
    vendored tree built the app, and the resulting launcher opened the
    disposable test folder on the maintainer's native Wayland desktop.
  - Committed locally as `aec227b`; nothing was pushed.

## Conflict pre-check commands

Run before each port and save the decision in the entry above:

```sh
base=$(git merge-base ryoku-dev/unstable-dev fix/bug-findings)
git diff --name-only "$base"..ryoku-dev/unstable-dev | sort -u > /tmp/opencode/fork-files.txt
git diff-tree --no-commit-id --name-status -r <upstream-sha>
git merge-tree --write-tree --merge-base=<upstream-sha>^ HEAD <upstream-sha>
```

The dry run exits non-zero on conflict and prints the conflicted paths. Repeat
it after each port so newly introduced prerequisite files are present for the
next commit.

## Private Wayland, install and environment notes

- Private Wayland check at the time of writing:
  - Headless Weston path used previously:
    `/nix/store/gdwnms70r3rnpl3q3qxqicl3413yhi1m-weston-16.0.0/bin/weston`
  - Start with a scratch runtime directory, for example
    `weston --backend=headless --renderer=pixman --no-config --socket=wayland-port`,
    then run the copied QML test or installed app with
    `XDG_RUNTIME_DIR=<scratch> WAYLAND_DISPLAY=wayland-port QT_QPA_PLATFORM=wayland`
    and `QT_QUICK_BACKEND=software`. Keep the log and check it does not say
    `QT_QPA_PLATFORM is "offscreen"` and does contain the test's `passed` line.
  - Fork runtime `RYOKU_QS` used for private runs:
    `/nix/store/45zi170iry3a4m8jwhs87y7301zn242f-ryofiles-qs/bin/ryofiles-qs`.
- Installed app: run `./install.sh` from the port worktree. On NixOS it builds
  the flake package, updates `.nix-ryofiles` and the desktop entry;
  `~/.local/bin/ryofiles` points at `.nix-ryofiles/bin/ryofiles`.
- Go toolchain at the time of writing:
  `/nix/store/1fng2iqlx5y8rqvhjp9203mymzyny6cz-go-1.27.3/bin` is not in the
  default `PATH`; prepend it for `go test`/`go vet`.
- Tests that need pinned `gio` can pass
  `-X main.gioBin=/nix/store/cmzn9jsqdrm1y9ff9b2j65iy1dqzk7if-glib-2.88.3-bin/bin/gio`
  through the test ldflags when the package pins are not already set.
- Existing premade hand-test folders must not be removed without maintainer
  approval. Use a new `/home/ryoku/Ryofiles-Port-<short>/` for each port.

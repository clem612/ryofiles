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
JSON over stdin and stdout. The source of truth is this directory in the
worktree `/home/clem/Projects/ryofiles`, branch `ryofiles-app`. Nothing is pushed.

The app is local and has one user. It is still private and unreviewed. The
maintainer said a file manager "must never break" and warned that a decoder bug
reached by a crafted image can become code execution. Treat security as a hard
requirement, not a final pass.

## Read first, in this order

1. `SECURITY.md` threat model, hard rules, research and dated change log.
2. `ROADMAP.md` for the version plan and what is deferred.
3. `README.md` for layout, private run steps and checks.
4. This file for who does what and where work stands.
5. The role file in `agents/` for the task you are about to do.

## Non-negotiable rules

- No commit or push until the user has hand-tested the change and said it is
  good. Prepare changes, leave them uncommitted, and report what you did.
- No network code in the backend. No shell built from a path or name.
- Every decoder runs in the bwrap sandbox. Never fall back to an unsandboxed
  decoder. `go test -count=1 ./...` must pass, including the isolation test.
- Never overwrite by default. Trash before delete. Confirm destructive
  actions. A thumbnail failure must never replace the directory listing.
- One concern per file. Small files with tests. A reviewer must be able to
  read the code quickly.
- When you finish, write a dated entry in `SECURITY.md` if security changed,
  and update the "current state" section below.

## Agent roster

The roles are prompt contracts, not installed binaries. Any agent can adopt
one by reading its file. Use the matching role for the task; do not mix roles.

| Role | File | Owns |
|---|---|---|
| security-reviewer | `agents/security-reviewer.md` | adversarial review, findings only, never edits |
| backend | `agents/backend.md` | protocol, paths, operations, serve loop |
| thumbnails | `agents/thumbnails.md` | sandbox, cache, decoder pipeline |
| frontend | `agents/frontend.md` | QML, responsive frames, listing fallback |
| handoff | `agents/handoff.md` | docs, vault memory, Rashin memory and index |
| user-liaison | `agents/user-liaison.md` | hand tests, plain-language reports, commit gate |

## Commit and PR rules

These are the Ryoku repo rules from `CONTRIBUTING.md`, `docs/development.md`
and `.githooks/`. Follow them from now on, even though earlier Ryofiles commits
did not.

- Subject: `[area] scope: imperative summary`, 72 characters or fewer, no
  trailing period. Areas are `global`, `installation`, `system`, `ryoku`,
  `docs`, `test`, `tooling`, `release`. For this app use `[ryoku] apps:` or
  `[ryoku] ryofiles:`.
- No em-dash anywhere in text. No authorship or attribution trailers. No AI or
  bot co-author trailers. No filler.
- One logical change per commit. Update the matching `CHANGELOG.md`: for this
  app that is `ryoku/apps/CHANGELOG.md`, under `## Unreleased`.
- User-visible changes need a plain-language trailer:
  `Note: New: ...`, `Note: Fixed: ...` or `Note: Removed: ...`, optionally with
  ` | <media path>`. Write it the way you would tell a friend.
- Never use `--no-verify`. All hooks must pass. This includes no em-dash in
  staged text, valid shell syntax, no duplicated QML property or handler,
  gofmt on added Go lines, and the delivery check.
- A PR branches off the current development branch (`unstable-dev`), carries
  one focused change plus its changelog entry, is verified on a running
  system, and describes what changed and how it was tested. `main` is changed
  only by the release flow, through a pull request and a merge commit, never
  by a direct push or a squash.
- Pushing to `unstable-dev` starts the Testing gate. Do not push until the
  maintainer says to. Any other branch can be pushed freely.

## Current state, 2026-11-29

Recent commits include `c787ea530` security isolation, `1633aa5e5` agents and
request handling, `f82f98cf3` security pass, `6189d2252` i18n and shortcuts,
`0f360ffd5` search and thumbnails, `0c5a355d6` file operations, `651229c2d`
selection, `1b513e160` roadmap, `357de5fcd` backend and navigation, and
`4016c587c` frontend. Check `git log` and `git status` before acting; this
section goes stale.

v0.8.0 phase 3 added UI cancellation in `serve.go` and `Backend.qml`. Cancel is
registered when a request is queued, so leaving a folder stops both running
and queued decoders.

v0.9.0 frame polish added `Sidebar.qml` and `RailHead.qml`. The toggle closes
the tree fully in Wide and Medium, Compact opens it as an overlay drawer, and
`backend/devices.go` supplies mounted disks and partitions.

The fast-scroll bug: any backend failure used to emit `failed` without a kind,
and the main window replaced the listing with the static mockup. Thumbnail
failures and queue overflow during fast scrolling triggered it. The failure
signal now carries a kind, and only an early directory read failure can show
the mockup. Verified with 285 files in `/mnt/storage/Pictures/Wallpaper &
PFP/ReZero`: a simulated thumbnail failure kept all 285 files.

Thumbnail lifetime: decoded paths now live in `Backend.thumbnails`, a session
wide map, instead of in each grid delegate. `FileGridItem` reads from that map
and `GridView` keeps one screen of tiles cached above and below the viewport.
This stops scrolling from re-requesting previews and stops tiles that flash
past from losing their thumbnail. Verified with a probe that a rendered path
survives toggling grid view off and on.

Backend correctness pass, 2026-11-29: the seed audit set in `OPEN-BUGS.md` is
clear, with OB-001 through OB-020 and OB-021 through OB-025 recorded in
`FIXES.md`. Path checks pin directories and symlinks, protocol replies carry
safe messages, cancel and timeouts are honest, the launcher lock is per-user,
trusted binaries are pinned by absolute path and both sandbox tmpfs mounts are
capped. The Lithic XHR flag and the `ryoku-summon` PATH lookup remain as
documented residuals. Check `git log` for the commit chain; this section goes
stale.

Open security work: inotify invalidation, a persistent decoder worker for
speed, the two residuals above, and a human security review before any upstream
PR.
v0.8.0 phase 1 added `backend/orphan_test.go` to prove a cancelled decoder
leaves no children. Phase 2 added a cBPF syscall allowlist in
`backend/seccomp.go` plus two arch files, passed to bwrap with
`--add-seccomp-fd`, with a second filter that kills TIOCSTI and TIOCSCTTY.
Both phases pass all tests and are committed in `c787ea530`.

## Handoff to Rashin

Rashin has this worktree indexed as `ryofiles` and project memories under the
`projects` scope. The vault map is at
`/home/clem/.local/share/ryoku/vault/AGENTS.md`; durable notes live in
`memory/ryofiles-security.md` and `memory/ryofiles-project.md`, and the dated
work is in `journal/YYYY-MM-DD.md`. If the index is missing, run
`rashin index add /home/clem/Projects/ryofiles --name ryofiles`.

To resume: read the five files listed above, check `git status`, run
`cd backend && go test -count=1 ./...`, then pick the next item from the road
map or the open security list. Never infer that work was committed from this
file alone.

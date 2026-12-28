# Ryofiles policies

Rules that outlive the change that produced them. `AGENTS.md` carries the
workflow non-negotiables, `SECURITY.md` the security hard rules and their
research. This file carries the engineering policies for how the app behaves
and how it talks to its user. Each policy names its enforcement. A change
that touches behavior a policy covers must update the policy in the same
change, and a new policy needs a concrete precedent, not a preference.

## P1 Every user-visible error names its cause

One vague "Operation failed" for every outcome turned three distinct bugs
(a cross-device move, a write-protected destination, a stale clipboard
path) into one apparently random failure. The user can only report what the
message tells them.

- A failure uses the most specific pinned message its situation allows. The
  generic message is reserved for genuinely unclassified failures.
- Every wire message is a constant in `backend/errors.go`, pinned by
  `TestErrorMessageContract`. A new message means a new constant and a new
  contract entry in the same commit.
- Messages stay safe: no paths, no raw system error text, no command output
  (OB-009). Specificity comes from choosing a pinned sentence, never from
  interpolating runtime data.
- Cause mapping happens where the errno is still known (`classifyOpError`
  for filesystem operations), not by stringifying errors deeper in a stack.
- When a specific message cannot be had, because a helper like gio exits
  without a reliable errno, the generic message stays and a code comment
  records why the cause cannot be named. Guessing is worse than vagueness.
- A recoverable fallback is not an error: fall back silently and log to the
  console (precedent: `startPath` against an older backend). What the user
  sees is reserved for what the user must know or act on.
- A successful listing clears a stale error notice. The refresh for a
  partially successful transfer keeps that transfer's failure visible.

Enforcement: `TestErrorMessageContract`, the per-class message tests in
`operrors_test.go`, and review against this policy.

## P2 The UI never presents fiction as data

The static mockup rows rendered on a failed read looked real and hid the
error underneath (issue #10). Placeholders, samples and stale values are
lies the user has no way to detect.

- A failure leaves the last honest state: an empty pane with a notice, or
  the previous good listing. Never invented rows.
- Design fixtures may exist in code but must not render as content. When a
  fixture must stay, for example because a test guards its shape, a comment
  says why it is dead.
- A cached value that outlives its source's truth is fiction too. Cache
  keys and session maps either include the source's state (its full stat
  identity: size, nanosecond mtime and ctime, device and inode) or are
  invalidated whenever the source can change (precedent: the thumbnail
  refresh fix, issue #9, and the same-size same-mtime replacement fix,
  RF-QA-018). A regenerated image must also get a new frontend URL even when
  its backend cache path stayed the same.
- Shortcuts keep their link badge even when the theme lacks an emblem.
  Reloading the theme may change that badge and the temporary drag icon.
  The folder cover, text page and valid thumbnail keep their own artwork
  (RF-QA-022).
- Details discards metadata when the listing changes. A reply belongs to
  its original listing and path. Unreadable entries keep their names and
  show unavailable metadata. Folder item counts and file byte sizes sort
  separately.
- Never substitute a different filename when a byte string cannot survive
  JSON. Report omitted names and block Empty Trash while it contains such
  names. Escape ambiguous characters for confirmation, keeping the original
  path for the operation.
- Search results say they are incomplete only when an additional matching
  entry was found beyond the 500-result cap or the visited-entry cap stopped
  the walk. Reaching the result cap exactly is a complete result
  (RF-QA-021).
- Recursive folder totals come from the completed walk. A partial walk can
  show a lower bound and its cause. An unavailable total carries its cause
  with no size or recursive counts.
- A directory moved away from its displayed path stops supplying change
  events for that path. Refresh checks the path again and can attach a
  watch to the replacement.
- Device inventory shows distinct loading, empty, ready, and unavailable
  states instead of sample drives. A failed scan after a prior success marks
  retained rows as stale and disables all device actions until a fresh scan
  succeeds.

Enforcement: `obf1_test.go`, the thumbnail key tests,
`tests/thumbnail-replacement.sh`, `tests/icon-fallback.sh`, `details.test.mjs`,
`properties.test.mjs`, `devices.test.mjs`, `tests/preview-pane.sh`,
`backend/search_test.go`, `tests/search.sh`, `tests/devices-state.sh`, review.

## P3 The frontend survives an older backend

The menu launcher runs the binary built at install time against the live
checkout's QML, so version skew is a normal state, not an edge case. A
stuck "unknown command" notice was the founding bug of this policy.

- New QML degrades against a backend that does not know the new command:
  it falls back to the previous behavior, never to a dead pane.
  When an older backend rejects `link`, tell the user to update it and
  leave the files alone. Copy and move remain available.
- A protocol command is removed together with its last consumer. No dead
  commands, validators or dispatch branches.
- Sentinel locations such as `trash:` are protocol tokens, never filesystem
  paths, and both sides keep the identical constant (`protocol.js` and the
  Go constant).
- New replies reuse an existing validator wherever the shape allows
  (`listTrash` answers as a listing).
- Older `search` backends ignore `maxSizeSet`, so an explicit zero maximum
  cannot cap results there: a query search remains uncapped and a filter-only
  zero search is refused as an empty request. Requests without a maximum keep
  the old `maxSize: 0` shape without the new flag, so older frontends continue
  to search uncapped against new backends.
- Older `folderSize` rows with no validity flag use their row error to
  distinguish completed and failed walks. Request failures resolve to an
  unavailable total with a cause.
- Directory change events without watch IDs still refresh by path. Manual
  Refresh explicitly requests a fresh watch, including against older
  backends that cannot report a lost watch.
- Older `unmountDevice` and `ejectDevice` replies that omit `removedMounts`
  fall back to diffing mounted paths known before the action against the
  post-action device list.
- Older `mountDevice`, `unmountDevice` and `ejectDevice` backends that omit
  device identity fields or omit `devices` on error replies degrade to
  frontend identity revalidation and trigger a fresh device scan after
  state-mismatch errors.
- An older backend that rejects `deletePhoneItem` leaves the selection
  intact and asks the user to update the helper. Ordinary `trash` and other
  removal commands are never retried as permanent phone deletion.
- Older thumbnail backends key their cache only on path and nanosecond mtime,
  so a same-size replacement with the preserved mtime can still return the old
  cache entry on an ordinary or live refresh. Explicit preview refresh and
  cache clear regenerate the PNG, and the frontend reloads it through a new
  URL revision even when its path did not change. New backends identify the
  source by size, mtime, ctime, device and inode and give a replacement a new
  entry name.

Enforcement: the protocol node tests, and a wire probe against the built
binary, including the previous release's binary when a command changes.

## P4 Destructive phases are honest and pinned

A cross-device move copies, then removes. Removal is the most dangerous
moment in the app's day, so it gets the strictest rules.

- Removals walk pinned directory descriptors (`unlinkat`, `os.Root`), never
  re-resolved path strings, and never follow symlinks.
- Phone storage without desktop Trash requires explicit permanent-delete
  confirmation for the selected paths. `trash` reports `trash_unsupported`.
  `deletePhoneItem` verifies and pins the storage and target's parent,
  refuses storage roots and linked ancestors, and removes one confirmed item
  at a time. Stop skips queued items. Once an item's removal begins, a late
  cancel cannot stop that item. Refresh after a failure reveals any partial
  result. Only successfully removed paths are pruned from the clipboard,
  and the operation creates no Undo entry (RF-QA-029).
- A QML list boundary delivers array-like lists, not always JavaScript arrays.
  Path lists are copied with bounded index access before an action, and actions
  act on the complete visible selection instead of falling back to one path
  (founding precedent: drag-selected groups, `e745941`).
- A drop moves originals at once only when they and the folder lie on one disk,
  where a move is a rename and one Undo takes it back (the owner, 2026-12-23).
  To another disk, or with Alt held, the user chooses Move Here first. A name
  that is taken is always asked about. Drops from another app show the same menu and confirm every source path and
  destination before running; the drag protocol from other apps is accepted as
  copy-only, and drags out of Ryofiles offer copy only.
- Copy and cross-device Move finish staging, checking metadata and syncing
  the copy before displacing a replacement. Check the destination again
  before Trash and never overwrite a new claimant during rollback.
- Preserve hard links within a single staged tree, including Restore.
  Refuse publication when the destination cannot preserve that relationship.
  Check the pinned inode and exact change in link count after creating or
  removing a shared name. Use the observed change time for the next check.
- Accept cancellation before publication. Once Trash or the final rename
  begins, a late cancel reports `stopped: false`. A failed rename that did
  nothing can return to cancellable copying or retry a free name.
- Sync the published directory entry before removing a move source. Recheck
  both trees and remove only entries recorded during copying. Report a
  partial move or recovery location when safe removal cannot finish.
- Failed transfers clean up only their own recorded staging entries (OB-029).
  Leave unfamiliar entries alone and report incomplete cleanup.
- Refuse a transfer when required permissions or metadata cannot be
  preserved. The basic permission editor cannot change ACL masks or act
  when ACL status is unknown.
- Saving a text replaces it whole or not at all, and only if the file is still
  the one that was opened. If another program changed or removed it, the reader
  decides. A text that would not come back byte for byte is shown, never saved.
- An archive is unpacked in a folder of its own and gets its name when it is
  whole. It never lands on something that is there. Packing fails as a whole if
  one file cannot be read: an archive that lacks something without a word is
  worse than none. Undo puts the result in the Trash and touches nothing else.
- Reading a file inside an archive writes nothing beside it. The copy lies in
  the cache, cannot be written to, and goes when the window closes. The window
  says which archive the file is in, and "Extract" is a button of its own.
- The shelf holds paths, never files. Nothing on it moves until the reader
  presses Move or Copy there or drags one out, and then it is an ordinary move
  or copy with the same questions and the same Undo. It takes only what this
  window drags. A file that is gone stays listed as gone and is left out.
- With two folders side by side every action says where it goes: the foot names
  the folder and points to it. A key or a menu acts on the side that has the
  keyboard, never on what is chosen on the other one. What was sent is not
  chosen on arrival, so a second press cannot send it back.
- Many new names are all given or none is. Each one is shown before, a name that
  is taken or wanted twice holds back the button, and the disk is asked again when
  it happens. If it changed halfway, the names already given are taken back.
- A recipe is only the steps the window already has, one after another, and never
  a program: what a kept recipe says is read tolerantly and a step nobody
  understands is dropped and said so. It shows what will happen before it runs.
  Every step keeps both when a name is taken, moves stay on one disk, and a
  smaller picture is a new file beside the first. The first step that fails ends
  it and says which, and one Undo takes back all that was done, last step first.
  After a run the button waits for a new choice: it never runs on its own results.
- When a name is taken the reader sees both files before anything is written, and
  the answer is Skip, Keep Both or Replace. One answer for all of them counts only
  when a button gave it: closing the question skips that one file.
- Two files are called the same when size and time agree. What cannot be read
  counts as different, and folders both sides have are left without a word.
- Two files are called copies only when every byte was read and is the same.
  Hidden folders and those that programs fill are not searched. "Keep the oldest"
  asks first, uses the Trash and has the same Undo. Nothing is chosen for the
  reader, and nothing is ever deleted for good from there.
- A sum of sizes says when it is not whole: folders that would not open and other
  disks in there are named under it.
- Git: a tick changes only what goes into the next commit, never a file. Undo
  takes back the last commit alone, only while nothing came after it and no
  server has it, and its files wait ticked. Going to another branch is git's own
  `switch`, which refuses before it would overwrite a change. There is no way in
  here to throw changes away, to delete a branch, to push or to fetch.
- What a repository can start by itself (hooks, filters, signing) runs only
  after the reader said yes to that repository, and the question names it. The
  words of a check that refused are shown as its words, not as ours.
- Words that are not saved stay on screen until the reader saves them or gives
  them up. Another file, another folder and closing the window all ask.
- Mount, unmount and eject act only on devices shown in Devices; hidden boot,
  swap and kernel volume partitions are refused. Unmount is offered only for
  mounted user filesystems, refuses system partitions, and waits while the app
  has running work. Safe eject asks for confirmation, refuses non-removable
  drives, refuses when any partition on the drive holds a system mount, and
  unmounts every mounted filesystem on the drive (including hidden non-system
  boot partitions) before powering it off. Running work in the app blocks
  eject, and the backend checks the drive again before running the pinned
  `udisksctl` helper. Inventory polling
  never drops a requested or confirmed device action: scans and actions stay
  separate, queued actions revalidate the target's identity against the fresh
  scan before running, and the backend checks `deviceExpected` under a lock
  so a swapped or changed block device is refused without touching
  `udisksctl`. After unmount or eject, active tabs on any detached mountpoint
  (including nested folders) navigate Home and affected inactive tabs clear
  cached listings and enter an unavailable state until remounted or navigated
  away.
- Paused work is still work. A paused copy, move, extract or compress keeps its
  half-written files and holds no place in the worker pool. Stop always gets
  through and cleans up; a paused move across disks has removed nothing at the
  source; closing the backend ends paused jobs like stopped ones. Unmount,
  eject and updates wait for it like for running work.

Enforcement: `pause_test.go`, `large_payload_test.go`, `tests/pause.sh`, `movedev_test.go`, `ob029_test.go`, `transfer*_test.go`, `copy_metadata_test.go`, `edit_test.go`, `archive_test.go`, `git_test.go`,
`tests/file-gestures.sh`, `tests/transfer-storage.sh`, `selection.test.mjs`, `tests/drag-selection-actions.sh`, `tests/text-editor.sh`, `tests/archive.sh`, `tests/git.sh`, `tests/shelf.sh`, `tests/kept.sh`,
`tests/beside.sh`, `names_test.go`, `tests/names.sh`, `shrink_test.go`, `tests/recipe.sh`, `space_test.go`, `copies_test.go`, `tests/space.sh`,
the sandbox isolation test and the race suite.

## P5 Updates are transactional or they do not happen

The auto-updater combines network access with code execution, so it gets
the strictest failure posture in the app (founding precedent: the
2026-12-04 updater).

- Only a verified per-user release tree can be replaced. Check the install,
  release, artifact size, SHA-256, extracted layout and version before
  moving the old tree. A checkout is never an update target.
- Stage beside the installed tree, swap by rename on the same filesystem
  and keep the previous tree for rollback until verification succeeds.
- Only the updater talks to the release service. The backend stays offline
  (hard rule 1).
- A tarball update must match the updater's compiled channel, the local and
  staged channel files, and GitHub's explicit publication flags. Refuse
  drafts, snapshots and downgrades. A stable build accepts only full
  releases. An unstable build accepts only prereleases. Check the swapped
  tree before discarding the previous one. See [release channels](docs/release-channels.md).
- Every skip and failure carries its own code, and the UI names the cause
  (P1). An update that cannot proceed says so instead of retrying
  silently forever.
- The install type is classified locally before any network check: a
  package-managed copy and a user-requested `RYOFILES_AUTOUPDATE=0` opt-out are
  named separately, and neither starts a check. An older helper without the
  local `info` command falls back to the previous startup behavior.
- A detached update reports through state, and the frontend acknowledges
  it; no handshake may depend on the survival of the process that started
  it.

Enforcement: `updater/updater_test.go` (gates and both rollback
promises), `updater/info_test.go`, `updater/channel_test.go`,
`tests/release-channels.sh`, `update.test.mjs` and `tests/update-install-type.sh`.

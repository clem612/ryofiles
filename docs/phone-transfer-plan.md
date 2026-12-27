# Phone transfer findings and repair plan

## Live verification, 2026-12-27

Tested the installed Ryofiles 0.36.1 package
`z3xsjhvsimbvqj1qbkd95w96zg61m2r9` on native Wayland with the realme RMX3636
mounted over MTP. The computer side was ext4. The desktop used GVfs 1.60.3
and GIO 2.88.3. The visible Ryofiles window used the installed QML and
backend with a separate profile and its internal file clipboard. All writes,
copies and deletions were confined to uniquely named disposable folders.
Successful copies were checked against the original directory structure and
SHA-256 file digests. Failed transfers were checked for published files,
unchanged source contents and staging folders. Both fixture trees were
removed after verification.

### Reproduction and results

1. Create separate source and destination folders under the disposable
   desktop and phone roots. Use plain files first, then a nested folder with
   Unicode and empty entries.
2. In Ryofiles, select the source items, Copy or Cut, open the destination
   and click **Paste here**. Wait for the work panel to finish and check both
   sides. Repeat in the other direction with fresh items.
3. Repeat Copy to the phone with 72 small files to match the reported
   selection size. Run the same backend operations on fresh fixtures under
   a syscall trace to identify where the transfers stop.

| Operation | Live result |
|---|---|
| Computer to phone, Copy | The 72-file paste showed “Cannot preserve the file's permissions or extended attributes.” All 72 originals were byte-for-byte intact and zero files were published. A plain file, an empty file and a mode/attribute fixture also failed in the backend tests. Copying a folder left a hidden `.ryofiles-copy-*` directory on the phone. |
| Computer to phone, Move | A plain file hit the same permissions error, and its source was intact. Moving a folder failed before publication and left a hidden `.ryofiles-copy-*` directory. The original folder was intact. |
| Phone to computer, Copy | Passed for a three-item group containing a plain file, an empty file and a nested folder. The local copies matched and the phone originals were intact. |
| Phone to computer, Move | A plain file moved successfully. The local copy matched and the phone original was gone. Four of eight folder moves completed. The other four produced a verified local copy and retained the complete phone folder in `.ryofiles-move-*`. After the phone listing settled, the original name was absent in those cases. |

The two occupied-name controls returned `exists` and preserved the existing
destination and source. The 72-file failure left the selection on the
clipboard for retry. The failed folder move from the phone also left its
original path on the internal clipboard, even though the folder was then
under the hidden source staging path.

### Causes

**OB-038. Permission preservation and cleanup fail on the phone.** The
installed backend called `fchmod` on a staged plain file that already had the
requested `0600` mode. GVfs returned `EOPNOTSUPP`. A file with a `user.*`
attribute failed at `fsetxattr` with the same errno. For folders, metadata
application and the cleanup routine both call `fchmod`. The cleanup call
returned `EOPNOTSUPP` even on a verified `0700` staging folder, so the cleanup
notice replaced the first error and the hidden folder remained. On this mount
the disposable capability probe accepted `mkdir`, `fsync` and a same-parent
`RENAME_NOREPLACE`. The probe confirmed rejection of `chmod` and user
extended attributes. [Metadata](../backend/copy_metadata.go#L108)
[Stage cleanup](../backend/transfer_stage.go#L65)
[GVfs FUSE mode handling](https://github.com/GNOME/gvfs/blob/1.60.3/client/gvfsfusedaemon.c#L2154-L2172)

**OB-039. Moving a folder off the phone can stop after copying.** Ryofiles
published and synced the local copy, then successfully renamed the phone
folder into its private source stage. In two focused failed traces the inode
stayed the same and the folder's `mtime` and `ctime` advanced by one second.
`afterRename` allows a `ctime` change and requires `mtime` to match, so the
guard stopped before deleting children. The immediate rollback returned
`EEXIST`. A later listing showed the complete source under the hidden stage
and no public folder at the old name. Both a simple nested folder and a tree
with empty and Unicode entries reproduced the failure. The reason for the
transient rollback collision still needs investigation.
[Identity check](../backend/transfer_stamp.go#L42)
[Source retirement](../backend/move_cleanup.go#L82)

### Official implementations and transport controls

With the installed GVfs GIO module loaded, GIO copied and moved ordinary
files both ways using the native MTP URI. All four destination files matched
and each successful Move removed its disposable source. Both GIO CLI folder
moves returned “Can’t recursively copy directory.” A GIO writable-attribute
query for the test storage exposed the `metadata` namespace. These controls
show what this device can do through the native transport.

- GVfs FUSE translates a POSIX mode update into the GIO `unix::mode`
  attribute. It implements `RENAME_NOREPLACE` through GIO Move with the
  overwrite flag cleared. The MTP backend uses `LIBMTP_Move_Object` for a
  change of parent. Ryofiles needs a post-transfer identity check for this
  path even when the rename syscall succeeds.
  [GVfs FUSE rename](https://github.com/GNOME/gvfs/blob/1.60.3/client/gvfsfusedaemon.c#L1558-L1602)
  [GVfs MTP move](https://github.com/GNOME/gvfs/blob/1.60.3/daemon/gvfsbackendmtp.c#L2933-L2950)
- GIO documents a limited default metadata set, destination-default
  permissions and copy/delete fallback for files. Nautilus uses these flags
  and handles recursive work in its operation job. Ryofiles can use a
  documented portable metadata policy and keep its own staging and guarded
  source cleanup in charge of folder transfers.
  [GIO copy flags](https://docs.gtk.org/gio/flags.FileCopyFlags.html)
  [GIO Move](https://docs.gtk.org/gio/method.File.move.html)
  [Nautilus operations](https://github.com/GNOME/nautilus/blob/main/src/nautilus-file-operations.c#L3674-L3700)
- Dolphin sends Paste to a KIO job. KIO's MTP worker branches on the source
  and destination schemes and transfers data through the device worker.
  That supports choosing a transfer policy from a verified storage endpoint
  in Ryofiles, shared by Paste, drag and drop, and split-view actions.
  [Dolphin paste](https://github.com/KDE/dolphin/blob/master/src/views/dolphinview.cpp#L2632-L2641)
  [KDE MTP worker](https://github.com/KDE/kio-extras/blob/master/mtp/kio_mtp.cpp#L577-L659)

## Repair sequence

1. **Fix owned-stage cleanup and report the actual outcome.** Skip redundant
   `chmod` on a pinned directory whose owner access already suffices. Keep
   descriptor and identity checks, and remove only recorded entries. Carry the
   original failure and staging cleanup result separately. Return validated
   structured results for a copy that published but could not retire its
   source, including the exact verified recovery path when available. Let
   the UI show completed, failed and partial items and drop a clipboard path
   only when its source was removed. Test the older-backend fallback.
2. **Add a verified MTP transfer policy.** Classify each endpoint in the Go
   backend using the owner-only GVfs root, mounted storage identity and MTP
   scheme. Keep strict POSIX preservation on ordinary filesystems. On MTP,
   use the destination's representable defaults and skip a metadata write
   when its observed value already satisfies the policy. Report actual
   metadata differences once per action. Offer Copy File Contents with
   explicit confirmation if a source restriction, ACL or attribute cannot
   carry over. Preserve the source if a Move cannot meet the confirmed
   policy. Keep the rules for symlinks, hard links, special files, executable
   privileges and existing targets explicit. Start with MTP and qualify
   other transports individually.
3. **Make publication an independently verified step.** Stage under a
   verified, app-owned destination path, serialize work to one phone session,
   check the final write and close, reopen the staged file and verify its
   bytes before publishing. Validate the complete tree, including empty
   directories and names. Require a verified no-replace publication and
   recheck the published target before any source removal. Offer Skip and
   Keep Both on phone conflicts. A verified Trash implementation is needed
   to offer Replace on that storage. Separate transport completion from
   guarantees about persistence after the phone loses power.
   [GIO stream close](https://docs.gtk.org/gio/method.OutputStream.close.html)
   [Linux no-replace semantics](https://man7.org/linux/man-pages/man2/renameat.2.html)
4. **Retire phone sources with a transport-aware identity check.** Use a
   pinned directory/object identity after the app's own staging rename.
   Where tests demonstrate a rename-induced root timestamp change, allow
   that limited change only after verifying the complete staged source and
   the published tree. Check descendants and bytes independently and retain
   new or changed entries. If the mount disconnects, identity becomes
   ambiguous or the restoration name is occupied, keep the recoverable
   contents and return the partial result. Pilot a typed local GIO helper
   only if the mounted path cannot provide the required guarantees. Keep the
   helper confined to validated local phone endpoints and preserve the Go
   backend's no-network rule.
5. **Gate delivery on regression and real-device tests.** Inject unsupported
   `chmod` and xattrs, write/close errors, root `mtime` changes during rename,
   changed children, destination replacement, cleanup collisions and
   cancellation before the commit point. Keep existing local ACL, xattr,
   hardlink, conflict and Undo tests. On the installed build repeat all four
   Copy/Move directions with files, empty files, nested folders, the 72-file
   selection and a verified round trip. Test disconnect/reconnect only with
   disposable fixtures. Require matching bytes, an honest result, preservation
   of every source on a pre-publication failure and no hidden staging residue
   on success. Record actual device and transport coverage and reinstall and
   smoke-launch each verified fix.

The smallest safe change is to avoid a redundant permission write and let
cleanup proceed for a still-private, writable stage. The recommended repair
includes the endpoint policy, data verification and guarded retirement so
both transfer directions have predictable results. The large-payload follow-up
below covers streaming, pause and the verification phase; microSD storage is
verified against a real card. PTP has live verification on a realme phone in
Picture transfer mode described below, while real AFC hardware and unplugging
during an active transfer remain untested.

## Repair implementation

OB-038 and OB-039 were committed locally as `751ff87` on
`rebase/on-ryoku-dev-unstable-dev`; nothing was pushed.

- **Endpoint policy and consent.** `backend/phone_transfer.go` recognizes a
  local MTP endpoint from the owner-only GVfs root, mounted storage identity
  and `mtp` scheme. Ordinary filesystems keep strict POSIX metadata handling.
  On MTP, Ryofiles uses the phone's `0600`/`0700` defaults and dates, skips
  redundant `chmod` and attribute writes the transport rejects, and reports
  actual metadata differences once per action. Executable bits, restrictive
  modes, ACLs or extra attributes require explicit confirmation to copy file
  contents only. Moves refuse instead and keep the original. Symbolic links
  and Replace on phone storage are refused; Skip and Keep Both remain.
  `quickshell/PhoneCopyDialog.qml` asks for contents-only consent, while
  `quickshell/MainWindow.qml` and `quickshell/ConflictDialog.qml` show the
  limited phone conflict choices. Phone operations share one gate so queued
  work stays cancellable.
- **Verified publication and retirement.** `backend/copy_tree.go`,
  `backend/transfer.go` and `backend/move_cleanup.go` stage phone writes at an
  app-owned sibling, close and reopen each file to verify byte count and
  SHA-256, check the complete tree and empty directories, publish without
  replacement, and compare the published tree again. A Move verifies both
  trees before removing any source entry; `backend/phone_transfer_verify.go`
  allows a GVfs root time update after the app's own staging rename only when
  identity and complete tree bytes still match, and rechecks before each
  unlink. Cleanup removes writable private stages without redundant `chmod`.
  If retirement cannot finish, the backend attempts to restore the public
  name without overwriting a new item and returns structured partial details
  including a validated hidden recovery path. `quickshell/MainWindow.qml`
  keeps the notice honest, preserves failed clipboard paths, records no Undo
  for phone arrivals and reports the partial result. Protocol 9 adds
  `phone_copy_metadata` and the structured transfer fields; older backends
  keep their previous refusals.

### Automated and device verification

- Backend Go tests (`-count=1`, `-count=1 -race`, `go vet`) and updater Go
  tests and vet passed after the fix, including
  `backend/phone_transfer_test.go` (endpoint policy, metadata consent, damaged
  stage, writable stage cleanup without `chmod`, disconnected destination,
  tree changes after source rename, refused Replace and links, cancelled
  gate wait) and protocol contract tests. All 44 JavaScript test files passed.
- A wire matrix against the reusable installed package backend passed 18/18
  cases for Copy, Move, empty files, folders, metadata consent/refusal,
  conflicts, sources kept on failures and no hidden stages (`wire-retest.jsonl`).
  A repeated real-phone stress matrix passed 36/36 cases with matching
  structure and bytes, source cleanup only after verification and no leftover
  stages (`stress.jsonl`).
- Focused QML checks passed for phone device rows, conflicts, Undo/Redo,
  beside view, old-backend fallback and paused work: `device-gvfs`,
  `conflict`, `undo-redo`, `beside`, `old-backend` and `pause`.
- The rebuilt Nix package at
  `/nix/store/1dgxpf4laybwky29mfhga9x0cflg8sdi-ryofiles-0.36.1` has QML
  matching the worktree and its backend passed the installed wire probes.
  On native Wayland with the realme RMX3636, the visible installed window
  passed all 12/12 transfer cases: the 72-file paste to phone, large file move
  to phone, nested folder copy and move to phone, group copy and file/nested
  move from phone, 72-file return copy, phone Keep Both, contents-only Cancel
  and Confirm, and attribute-move refusal. Every source and destination
  snapshot matched the expected structure and SHA-256 digests; the Keep Both
  control survived, phone conflicts offered no Replace, phone arrivals
  recorded no Undo, and the attribute Move kept its source. No new hidden
  stage remained and the test removed both disposable trees. The work panel
  showed `Copying 72/72 338 s` during the 72-file paste, about 4.7 seconds per
  tiny file. Evidence: `live-installed-results.json`, `live-installed.log`
  and `live-paste-72-fixed.png`.
- The only hidden folder left on the phone is the pre-existing
  `.ryofiles-copy-6O4DCWDXRRPLLX67YYLF72SN32` from the 25 December RF-QA-025
  check, not created by this run.

### Speed follow-up

The 338-second paste came from three overlapping costs. Raw MTP round trips
are slow (a sequential backend copy took about 0.6 seconds per tiny file),
parallel copy requests each performed pre-lock path checks on the phone
before queuing behind the serialized phone gate, and every phone operation
set off `devicesChanged` scans and live listing refreshes on the same MTP
session. Four concurrent backend copies timed out in order at 2.4, 4.5, 7.0
and 9.6 seconds, and monitor events fired several device scans during a
single copy.

The speed fix keeps every safety check:

- `backend/transfer.go` takes the phone gate before source, destination or
  symlink checks when the cleaned endpoint is lexically on an MTP mount, with
  the post-resolution gate retained for symlinked endpoints.
- `quickshell/lib/operations.js` runs phone-related batches one request at a
  time.
- `quickshell/MainWindow.qml` defers device polling, monitor-triggered scans,
  manual device refreshes and live-folder refreshes while any phone batch is
  active, then resumes them once the last batch ends.

The rebuilt package
`/nix/store/g8sbkbav46mdmg0fbb09wivm7zxdfx7s-ryofiles-0.36.1` matches the
worktree QML and passed the visible installed-window 12-case matrix on the
realme RMX3636 again. The 72-file paste took 44.25 seconds (about 0.61
seconds per file) and the 72-file return copy took 3.04 seconds. Every source
and destination structure and SHA-256 digest matched, conflicts and
contents-only consent behaved the same, no new hidden stage remained and both
disposable trees were removed. Evidence is in
`/tmp/opencode/ryofiles-speed-qa/`.

### Large payload follow-up

The next pass covered large streaming copies without transferring a multi-GiB
file to the phone.

- `backend/operations.go` copies through a pooled 1 MiB buffer and still
  checks pause and cancellation between chunks.
- `backend/transfer.go` sets a single regular file's total from the source
  stamp instead of launching a second `measure` walk that reaches MTP.
- `backend/phone_transfer_verify.go`, `backend/progress.go` and
  `backend/serve.go` send the optional `phase: "verifying"` progress event
  while phone read-backs run. Protocol 10 adds the field on both sides.
- Post-publication verification and `backend/move_cleanup.go` source cleanup
  use the job's pause-aware context. Cleanup keeps `context.WithoutCancel` so
  a late stop cannot interrupt a committed move, and backend shutdown releases
  a pause gate so paused cleanup can finish.
- `quickshell/lib/progress.js`, `protocol.js`, `Backend.qml`,
  `MainWindow.qml` and `WorkRow.qml` carry the phase into the task row, show
  **Verifying**, keep the paused label honest, and hide the copy speed while
  a read-back runs. Older replies without the field still work.

Verification: full backend Go tests (`-count=1`), focused `-race` tests,
`go vet`, all 44 Node tests, `tests/pause.sh` and `tests/device-gvfs.sh`
passed. `backend/large_payload_test.go` adds a synthetic count past 4 GiB,
large-chunk streaming, single-file totals, verifying phase events, and pause
during publication verification and move source cleanup. On the rebuilt
package `/nix/store/4gcf1vjqxd6wp6zx4k7l27grnid17plz-ryofiles-0.36.1`, a
visible installed window on native Wayland with the realme RMX3636 passed
three disposable 64 MiB cases: copy to phone with Pause while **Verifying**
(14.98 s, phone metadata notice), copy from phone with Pause holding bytes
steady (6.45 s), and move from phone with Pause while **Verifying** (15.43 s,
empty source folder). Every SHA-256 matched, no hidden stages remained, and
the desktop and phone test trees were removed. Evidence:
`/tmp/opencode/ryofiles-large-qa/` (`live-large.log`,
`live-large-results.json`, `LargeLive.qml`, `live-large.py`).

### MicroSD storage verification

The second MTP storage root (`SD card`) already uses the same validated
per-storage-root path as internal storage: GVfs reports each root's own
capacity, and transfer, move, permanent-delete, phone-gate and containment
checks all key off the storage root. No app code changed in this pass.
`backend/phone_transfer_test.go` now covers Copy and Move between internal
storage and the SD card root, `backend/phone_delete_test.go` covers
permanent deletion of SD-card files and nested folders and refusal to delete
the card root, and `tests/DeviceGvfs.qml` requires an SD card size, SD-card
path recognition and cross-storage phone-work detection.

Verification: full backend Go tests (`-count=1`, pinned flags, umask 022),
focused `-race` phone tests, `go vet`, all 44 Node tests and
`tests/device-gvfs.sh` passed. On the connected realme RMX3636 with the
microSD card mounted, the installed package listed Internal shared storage
at 223.9G and SD card at 29.1G, and the installed backend passed all 22
disposable real-card cases: Copy and Move of files, empty files and folders
between desktop and SD card; Copy and Move between internal storage and SD
card both ways; Keep Both; permanent deletion of a card file and folder;
and refusal to delete the card root. A visible installed-window run on
native Wayland passed four transfer cases and a 3-item permanent delete
through the confirmation dialog with matching snapshots. No new hidden
stage remained; the pre-existing 25 December hidden folder was untouched.
Evidence: `/tmp/opencode/ryofiles-sd-qa/`.

Local evidence directories: `/tmp/opencode/ryofiles-transfer-qa.YTsInw/`
for the original reproduction and `/tmp/opencode/ryofiles-phone-fix.2UEmwT/`
for the repair checks. The original concise results are
`wire-results.json`, `ui-disk-results.json`, `move-shapes.json`,
`native-gio-results.json` and `live-ui.log`.

## PTP and AFC coverage, 2026-12-27

This pass adds the safe PTP (`gphoto2:`) and AFC (`afc:`) behavior that fits
without a verified device-write implementation. GVfs 1.60.3 and GIO 2.88.3
source checks showed that neither transport supports POSIX `chmod` or xattrs,
that PTP rename is a download, upload and delete sequence which cannot
guarantee no-overwrite and does not support non-empty folder or
cross-directory renames, and that AFC reports synthetic `0700` permissions
and unproven `afc_rename_path` overwrite/no-replace behavior. AFC house-arrest
mounts (`afc:host=...,port=3`) expose app folders as storage roots and
restrict moves within one app. Ordinary AFC mounts and gphoto2 mounts use the
mount itself as the storage root; MTP and AFC house-arrest keep child storage
roots.

Committed locally as `a5080ef` on `rebase/on-ryoku-dev-unstable-dev`;
nothing was pushed:

- **Scheme-aware device rows and storage roots.** `backend/gvfs_devices.go`
  creates one device row at the mount root for PTP/gphoto2 and ordinary AFC,
  and keeps child storage/app rows for MTP and AFC house-arrest mounts.
  `backend/gvfs_phone_path.go` classifies root files and nested folders for
  both shapes while protecting the mount and storage roots from deletion.
- **Copy and Move from PTP/AFC to local storage.** Copy and Move reuse the
  existing verified transfer pipeline: staged private publication, complete
  tree checks, byte verification and guarded source removal. A PTP/AFC Move
  retires its source with guarded in-place deletion after publication
  verification (`retireInPlace`) instead of a device-side staging rename, so
  it never creates a hidden `.ryofiles-move-*` name on the device and never
  relocates the source first. This is intentionally non-atomic: an
  interruption during cleanup can leave a verified local copy and part of the
  source on the device, and a partial result is returned.
- **Private local defaults for synthetic source metadata.** PTP/AFC copies
  skip `copyMetadata` and create local files as `0600` and folders as `0700`
  so AFC's synthetic executable bits and transport-dependent modes do not
  reach the computer. Timestamps and attributes are not preserved for these
  sources.
- **All PTP/AFC writes refused.** The pinned `unsupported` code with
  `msgPhoneWriteUnsupported` refuses Copy/Move to PTP/AFC storage, Create
  New, rename and renameAll, Link, Set Permissions, text save, archive
  extract/compress, shrink, Trash restore, git mutations and job plans.
  Ordinary Trash already refused phone storage. Permanent delete of files and
  folders inside PTP/AFC storage remains available after confirmation and
  refuses the mount or storage root.
- **Friendly device labels and PTP store-root protection.**
  `backend/gvfs_volumes.go` and `backend/gvfs_devices.go` read display names
  from top-level `Mount(N): Name -> uri` lines of `gio mount -li`, validate
  and cache them with a bounded size, and fall back to the decoded mount
  spec. PTP mounts expose synthetic `store_*` directories below the mount;
  `backend/gvfs_phone_path.go` treats those as storage roots so Copy, Move
  and permanent deletion refuse the mount and `store_*` roots while items
  inside them still work.
- **Tests and docs.** `backend/phone_ptp_afc_test.go` covers mount-root path
  classification, gphoto2, ordinary AFC and AFC house-arrest Copy and Move
  from device, changed-source preservation, mount-root and PTP store-root
  refusal, every guarded write refusal, and permanent deletion with root
  protection. `backend/gvfs_devices_test.go` covers scheme-aware device rows,
  `gvfsPhoneHasStorageDirs` and friendly mount labels;
  `backend/errors_test.go` pins the refusal message. Final backend Go tests
  (`-count=1`, pinned flags, umask 022, 49.002s), focused `-race`
  phone/GVFS/delete tests (2.945s), `go vet`, updater Go tests and vet, and
  all 44 Node tests passed.

### Live PTP verification, 2026-12-27

The realme RMX3636 was switched to Picture transfer mode and mounted through
GVfs as `gphoto2:`. The installed package showed one PTP device row labelled
`RMX3636` at 223.9G across stores `store_00010001` and `store_00020001`, and
browsing and Refresh worked. In the live desktop window:

- Copy and Move of disposable test images from PTP storage to the computer
  matched SHA-256 and private `0600` local modes, and Move removed the phone
  source only after verification with no hidden stage left.
- Confirmed permanent delete of one image removed it from the phone, while
  mount-root and `store_00010001` deletion were refused with no device
  changes.
- Copy and Move to PTP, create file/folder/document, rename, renameAll, Link,
  Set Permissions, text save, compress and git add were refused with
  `msgPhoneWriteUnsupported` and the phone files stayed unchanged.

No iPhone/iPad was available, so ordinary AFC and AFC house-arrest mounts
remain fixture-only. Real AFC hardware verification, transport-native write
support, metadata policy and atomic moves stay deferred below.

### Deferred PTP and AFC work

Keep these items open until implemented and tested on real hardware:

- [ ] **Writes to PTP/AFC storage.** Add Copy/Move to, Create New, rename,
  renameAll, Link, Set Permissions and text/archive/git writes only after a
  verified no-replace publish and atomic rename design exists for each
  transport. PTP rename cannot guarantee no-overwrite and AFC semantics are
  unproven, so all of these stay refused with `msgPhoneWriteUnsupported` for
  now.
- [ ] **AFC hardware verification.** Test an ordinary AFC iPhone/iPad and an
  AFC house-arrest app mount for device rows, capacity reporting, browsing,
  Copy and Move from device, permanent delete of files and folders,
  storage-root protection, disconnect/reconnect, and connection loss during
  move cleanup. PTP was verified on a realme phone in PTP mode on 2026-12-27
  (see above); a dedicated PTP camera and real AFC hardware remain untested,
  and real mounts may expose mount specs or capabilities that differ from the
  fixtures.
- [ ] **Metadata and permission preservation for PTP/AFC.** PTP/AFC sources
  currently use local `0600`/`0700` defaults and skip timestamps and
  attributes. Decide and test a transport-specific metadata policy and any
  explicit consent flow before preserving more, and confirm whether PTP also
  needs the MTP metadata policy.
- [ ] **Atomic PTP/AFC moves.** Current Move is copy, verify, then guarded
  in-place delete. Revisit an atomic or recoverable retirement once rename
  semantics are proven on hardware, or keep documenting the partial-cleanup
  risk if no safe rename exists.
- [ ] **Conflict Replace and Trash on PTP/AFC.** Replace remains refused
  because these mounts have no verified Trash; Skip and Keep Both remain the
  supported conflict choices. Test capability-dependent permanent deletion
  and empty-folder removal on real devices.
- [ ] **UI follow-up when writes are added.** Today the generic refusal notice
  explains that writing to cameras and iPhones is unsupported. Add explicit
  write affordances, metadata consent and conflict handling only together
  with the backend publish path.
- [ ] **Hand-test coverage.** The PTP/AFC checklist items added to
  `docs/hand-test-v1.0.0.md` still need real hardware execution.

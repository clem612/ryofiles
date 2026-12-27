# Ryofiles open bugs

This file holds known bugs that are not fixed yet. It starts here, at the point
the record was requested. Older git history is not backfilled.

A bug gets one stable `OB-###` ID here. When it is fixed, move it to `FIXES.md`,
keep the ID, and leave the short reason comment in the code. Security bugs also
live in `SECURITY.md`; user-visible changes also go in `CHANGELOG.md`.

This is a seed set, not a full copy of the 41 audit findings. The full report
stays at `/home/clem/Documents/FINAL-REPORT.md`.

All seed bugs are recorded in `FIXES.md`: OB-001 through OB-011, OB-013 through
OB-020 and OB-021 through OB-025. OB-012 was stale; its narrow remaining gap
was OB-020. OB-015 is a documented constraint with a guard, not a removal.
IDs are never reused.

Evidence baseline for this seed: Ryofiles 0.10.0 private, commit `1808c761d`.

## OB-037: Decoder cancellation during sandbox startup can leave processes running

On the Ubuntu CI runner at `a92a600`, the teardown test could cancel as soon as
the launcher appeared. That run still found Bubblewrap and the probe shells
after cancellation. The exact point of cancellation was not recorded.
[Bubblewrap issue #633](https://github.com/containers/bubblewrap/issues/633)
documents a startup window where `--die-with-parent` can miss the launcher's
exit. The teardown test now checks cancellation after the child signals ready.
Startup cancellation still needs separate coverage and a fix.

## OB-040: Backend exit during navigation can lose or duplicate history

When the backend exits during a folder listing and restarts, the window can
lose the folder it came from or duplicate the destination in history. On the
rebased candidate and the pre-rebase port, a probe that made the backend exit
while listing `/B` produced these histories:

- opening `/B`: `["/B"]` instead of `["Documents","/B"]`;
- Back to `Documents` and Back again: `["Documents","/B","/B"]`;
- Forward after a restart: `["/B","/B"]`.

The probe and logs are in `/tmp/opencode/rebase-76a9e0a.4h7eat/probes/` and
`probe-results.txt`.

## OB-041: Backend exit after a rename can lose the window Undo entry

When a file job completes after the backend restarts and its plan preview was
never drawn in the window, the window has no Undo entry for the job even
though the files were renamed and the saved job can still be undone by the
backend. A control run with the plan preview drawn keeps the Undo entry. The
probe reproduced this on the rebased candidate, the pre-rebase port and the
fork build (`completion.log` and `completion2.log` in
`/tmp/opencode/rebase-76a9e0a.4h7eat/`).

## OB-042: Live refresh can miss a file created before watch confirmation

After opening a folder, a file created while the directory watch request is
still pending can miss its `dirChanged` event, leaving the listing stale
until a manual refresh. The probe wrote `kept-watch.txt` before the watch was
confirmed and missed the event in three of four runs on the rebased candidate
and three of four runs on the pre-rebase port. Waiting for watch confirmation
made the same probe pass in all four runs on both builds. The log is
`watch-summary.log` under `/tmp/opencode/rebase-76a9e0a.4h7eat/`.

## OB-043: Automated About harness can crash Quickshell at shutdown

The licensing script's About harness can pass both `About passed present`
and `About passed missing` assertions and then crash Quickshell with a
segmentation fault during shutdown (`Quickshell has crashed`). One
pre-rebase port Material dark run exited 99 and one repeat candidate Material
dark run exited 143 after both assertions passed, while the other candidate
and port runs passed. This was not seen in normal window sessions or the
live test. Logs are `real-license/port-material-dark.log` and
`licensing-rest/licensing-material-dark.log` under
`/tmp/opencode/rebase-76a9e0a.4h7eat/`.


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

No open bugs are recorded in this seed set.


# Stable and unstable releases

For the short decision guide on snapshots, tester bumps and stable releases,
see [release rules](release-rules.md).

Ryofiles uses one repository. Development and tester builds stay on
`unstable`. Reserve `main` for reviewed stable releases. The current
`main` is still the original pre-alpha. Keep it locked and leave
`unstable` as the default until a stable promotion is approved.

| Target | Source marker | Release action | Updates accepted by a new tarball |
| --- | --- | --- | --- |
| `unstable` | `unstable` | A merged version bump publishes a GitHub prerelease after checks | Highest newer numeric prerelease on the first page of up to 100 releases |
| `main` | `stable` | A manual run prepares a draft for separate publication | GitHub's latest full release if its numeric version is newer |

Both channels require a unique `vMAJOR.MINOR.PATCH` tag. Keep each tag
on its original commit. Choose a fresh version when promoting a tested
candidate. Do not relabel a prerelease as stable or upload one channel's
tarball to the other. Numbered `.rN` snapshots stay outside both feeds.

## Before the first stable release

1. Ship the channel-aware updater to testers in a new prerelease. Tell
   existing testers to install it and verify that the version row says
   **unstable**. The already published 0.36.0 and 0.36.1 helpers consider
   both prereleases and full releases. Anyone skipping the transition may
   still be offered a newer stable build.
2. Complete the [roadmap](../ROADMAP.md#current-state) review and
   [hand tests](hand-test-v1.0.0.md#release-tarball-and-in-app-update).
   Test an upgrade from an earlier installed tarball on a supported host,
   including a failed download and a retry. Confirm each channel stays
   selected after relaunch. Keep a verified previous package for recovery.
3. Resolve blocking issues and outstanding reviews. Check both protected
   branches, including the required up-to-date `test` check. Review changes
   to workflow permissions, release scripts, the updater and install
   instructions. Get maintainer approval for the candidate and the branch
   policy change separately.

## Prepare a tester build

From a clean, current `unstable`, use `./scripts/release.sh X.Y.Z` with
the intended new version. Check `VERSION`, `Config.qml` and the
changelog. Follow the printed commands to send the version bump for
review. With `--push` the helper creates a release branch from
`unstable`, or uses the current topic branch. Target the PR at
`unstable`. An ordinary feature merge leaves the version unchanged.

After the tests pass, the version bump builds a source archive and a
binary from that source. The release job verifies the commit, version,
channel and local checksums. It checks the uploaded SHA-256 digests of
both archives and their two checksum files before publishing the
prerelease. A failed upload stays in draft. A retry can add missing
files to a matching unstable draft for the same commit. Any unexpected
asset or incorrect digest stops the retry and preserves the draft.

## Prepare a stable build

1. Start from the reviewed candidate on a clean `unstable` or topic
   branch. Check the version against existing tags on GitHub. Run
   `./scripts/release.sh X.Y.Z --stable` with the fresh version. It
   creates `release/stable-vX.Y.Z` locally and updates `updater/CHANNEL`,
   `VERSION` and `Config.qml`. Review the diff and changelog before
   committing. Adding `--push` explicitly commits and pushes that topic.
2. Open a PR to `main`. The PR must include the stable marker, the
   channel-aware workflow and current install instructions. The maintainer
   must allow the reviewed merge through the branch lock while keeping
   PR and test requirements. Restore the lock after the merge. A push
   to `main` with this workflow does not publish.
3. For the reviewed commit, run the **Release** workflow manually on
   `main`. Enter the exact value of `VERSION`, without the leading
   `v`. The workflow must already exist on the default branch. Verify
   the run used the intended commit and passed its tests. A successful
   run leaves a stable **draft**. If a draft exists, inspect its target
   and assets before taking any action. The workflow will not replace it.
4. Review the notes and download all four assets from the draft. In a
   clean directory run `sha256sum --check --strict ./*.sha256`. Check
   the source `REVISION`, both channel files and the installed version.
   Hand-test the unpacked build in a disposable profile. For a bad draft,
   keep it unpublished and investigate. Never move a published tag.
5. After explicit maintainer approval, publish the verified draft as a
   full release and mark it latest. Check the public release, download
   checksums, stable update offer and continued prerelease isolation.
   Only then consider making `main` the default. Continue targeting
   feature and fix PRs at `unstable` explicitly.

## Installation and recovery

The updater embeds `updater/CHANNEL` and checks it against
`share/ryofiles/CHANNEL` in the installed and downloaded trees. A missing
or incorrect marker stops that update. A valid checksum alone cannot
authorize a change of channel. To switch deliberately, install a verified
tarball of the other channel using its installer. Editing the marker
cannot switch channels. Source checkouts, NixOS and system packages keep
their existing update owners.

If a public release is faulty, stop promoting it, notify users and prepare
a corrected release with a higher version on that channel. The updater
does not downgrade. A manual rollback requires a known-good tarball.
Checksums detect corruption. The release account remains trusted.

## Verification

- `(cd updater && go test -count=1 ./... && go test -race -count=1 ./... && go vet ./...)`
- `node --test quickshell/lib/*.test.mjs` and `bash tests/update-install-type.sh`
- `tests/release.sh`, `tests/release-channels.sh` and `tests/experimental-release.sh`
  use disposable remotes or simulated GitHub commands.
- `tests/package-release.sh` builds the same commit twice and checks
  the source and binary SHA-256 values for reproducibility.
- `tests/update-install-type.sh` checks the update panel and settings
  shutdown log. Live upgrade checks on disposable private feeds cover
  stable and unstable reloading once and keeping saved tabs.
- `actionlint .github/workflows/release.yml` checks the workflow syntax.

GitHub documents the [latest release and prerelease fields](https://docs.github.com/en/rest/releases/releases),
[asset digests](https://docs.github.com/en/rest/releases/assets),
[manual workflow dispatch](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch)
and [draft creation](https://cli.github.com/manual/gh_release_create).

# Release rules

One question decides every release: **who should receive it?**

| Who should get it | What to make | Version | Tag | Updater sees it |
| --- | --- | --- | --- | --- |
| One tester, or a checkpoint | Experimental snapshot | unchanged | `vX.Y.Z.rN` | No |
| Tester installs on `unstable` | Tester pre-release | bumped to a new `X.Y.Z` | `vX.Y.Z` | Yes, unstable channel |
| Stable installs | Stable release | fresh `X.Y.Z` | `vX.Y.Z` | Yes, stable channel |

## The universal rule

1. **An experimental snapshot never changes the version.** It packages an
   existing `VERSION` at one commit with the next `.rN` label. It cannot update
   anyone's install, so it is always the safe choice when you just want a build
   to share.
2. **A version bump changes what users receive.** Bumping `VERSION` on
   `unstable` makes CI publish a tester pre-release. Bumping with `--stable`
   and promoting to `main` makes a stable release. Nothing else publishes to
   an update channel.
3. **When unsure, make an experimental snapshot.** It does not touch `VERSION`,
   `main`, the updater or any existing release.

## Experimental snapshot

```sh
./scripts/experimental-release.sh
./scripts/experimental-release.sh --push
```

- Writes `dist/ryofiles-<VERSION>.r<N>.tar.gz` and creates tag
  `v<VERSION>.r<N>`.
- The revision counter is per `VERSION` and picks the next free number above
  local tags, `dist/` archives and, with `--push`, remote tags.
- Without `--push` nothing in Git or GitHub changes. With `--push` it pushes
  only the tag and creates a GitHub pre-release marked not latest.
- The regular updater ignores `.rN` tags on purpose. Use a tester release when
  testers should be offered the change.
- `--commit REV` packages an earlier commit. Use `--revision N` only when
  deliberately choosing a new free number.

## Tester pre-release

```sh
./scripts/release.sh 0.36.2
```

Then commit the version bump and open a PR into `unstable`.

- Requires a clean checkout, an `unstable` channel marker, a version higher
  than the current `VERSION`, and a tag that does not exist yet.
- Updates `VERSION`, `Config.qml` and the changelog.
- Merging the bump into `unstable` triggers CI. CI runs the tests, builds the
  source and binary archives, verifies their checksums, and publishes a GitHub
  pre-release.
- Installs on the unstable channel are offered the new version.
- Every version tag is unique. After `0.36.2`, the next tester release is
  `0.36.3` or later, never a reused tag.

## Stable release

```sh
./scripts/release.sh X.Y.Z --stable
```

Then open a PR into `main`, merge after review, and manually run the Release
workflow on `main` with the exact `VERSION` value.

- Creates a `release/stable-vX.Y.Z` branch and sets `updater/CHANNEL` to
  `stable`.
- A merge to `main` does not publish anything.
- The manual workflow run prepares a draft. Check its commit, download and
  verify all assets, and hand-test the build before publishing it as a full
  release and marking it latest.
- Use a fresh version that has not been used for a tester pre-release.
- Stable installs are offered only the latest full release, not prereleases.

## Snapshot habits

- Snapshot after every tested commit worth sharing. Snapshots are cheap and
  never change what existing installs run.
- Make each snapshot self-contained: record the commit in `REVISION` and
  include vendored Go modules so a downstream package can build the same bytes
  offline.
- Give every snapshot a new tag on its exact commit. Never move or reuse one.
- Keep package snapshots separate from updater releases. The updater follows
  only version bumps on the stable and unstable channels.

## Permanent rules

- Never move, delete or replace a published tag or release. Fix a bad release
  with a higher version on the same channel.
- Never reuse a version or tag for a different commit or channel.
- Never publish stable from `unstable`, and never relabel a pre-release as
  stable. Promote a reviewed candidate to `main` with a fresh version.
- Never edit `updater/CHANNEL` by hand. Only `--stable` or installing a
  verified tarball of the other channel changes channels.
- Publish only from a tested, clean commit. Ordinary feature and fix PRs
  target `unstable`; `main` stays locked until a stable promotion is approved.
- If the choice is unclear, use an experimental snapshot.

See [release channels](release-channels.md) for the full channel, migration,
verification and publication procedures.

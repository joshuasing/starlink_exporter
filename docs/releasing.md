# Releasing

Major and minor releases are tagged on the `main` branch. Patch releases are tagged on a `release/X.Y` branch, to which
fixes are backported from `main`. Backports follow a similar process to [Go](https://go.dev/wiki/MinorReleases), where
each fix is cherry-picked in its own pull request.

Pushing a tag runs the [release workflow](../.github/workflows/release.yml), which builds the release and publishes it
as a draft.

## Major and minor releases

1. Prepare the release:
   1. Move the `[Unreleased]` entries in [CHANGELOG.md](../CHANGELOG.md) under a new version heading.
   2. Update the compare links at the bottom of the changelog.
   3. Bump the version in the [README.md](../README.md) examples.
   4. Commit as `version: prepare to release vX.Y.0`, and open a pull request.

2. Once the prepare pull request is merged, tag the merged commit:
   ```shell
   git fetch origin
   git tag -s -m vX.Y.0 vX.Y.0 origin/main
   git push origin vX.Y.0
   ```

3. Once the release workflow finishes, copy the changelog section into the draft release, then check and publish the
   release.

The release branch isn't created until the first patch release needs it.

## Patch releases

1. Merge the fix(es) to the `main` branch as usual, with changelog entries under `[Unreleased]`.

2. If the `release/X.Y` branch doesn't exist yet, create it from the `vX.Y.0` tag:
   ```shell
   git push origin 'vX.Y.0^{commit}:refs/heads/release/X.Y'
   ```

3. Backport commits from `main`:
   ```shell
   ./scripts/backport.sh X.Y <commit>...
   ```
   The script opens a pull request into `release/X.Y` for each commit, and asks before opening each one. Review each
   pull request, then merge it with **Rebase and merge** once CI passes.

4. Prepare the release:
   1. Move the changelog entries for the backported fixes under a new version heading.
   2. Update the compare links at the bottom of the changelog.
   3. If this is the latest release, bump the version in the README examples.
   4. Commit as `version: prepare to release vX.Y.Z`, and open a pull request to `main`.
   5. Squash-merge it, then backport it too (see step 3).

5. Once the prepare commit has been backported, tag the release branch:
   ```shell
   git fetch origin
   git tag -s -m vX.Y.Z vX.Y.Z origin/release/X.Y
   git push origin vX.Y.Z
   ```

6. Once the release workflow finishes, copy the changelog section into the draft release, then check and publish the
   release.

### Conflicts

If a cherry-pick conflicts, the script stops and prints what to run once you've resolved it. Running the same command
again picks up where it left off, skipping commits that are already backported or have an open pull request.

A backport that depends on another, like the prepare commit, won't apply until the earlier one is merged.

### Release-only and urgent fixes

If a fix only applies to the release branch, make it there directly. Branch from `release/X.Y`, prefix the commit
subject with `[release/X.Y]`, and open a pull request against the release branch. Add the changelog entry to the prepare
commit on `main`, not the fix pull request.

If a fix belongs on `main` but needs to be released first, such as an urgent security fix, the script can backport it
from its pull request branch once that branch is pushed to `origin`. Merge the fix to `main` afterwards.

## Immutable releases

Tags and published releases cannot be modified or deleted. If a release is wrong, fix it and release the next patch.

## Repository settings

Rulesets protect `main` and `release/**`, and nothing can bypass them. Both require pull requests, linear history and
passing checks. `main` only allows squash merges and requires signed commits.

Release branches only allow rebase merges, so each backport lands as its own commit. GitHub can't sign the commits a
rebase merge creates, so release branches don't require signed commits. Releases are verified by the signed tag and the
build provenance attestation instead.

Only admins can create release branches and tags.

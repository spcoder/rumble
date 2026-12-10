# Releasing

A version is a git tag. Once the Go module proxy has fetched a tag, it keeps that version forever, so check everything before pushing one. A bad version can only be retracted in a later release, not removed.

## Every release

1. Make sure CI passes on `main`.
2. Move the changes into a section for the new version in `CHANGELOG.md`, dated today, and commit it.
3. Tag the commit, push the tag, and ask the module proxy to fetch it:

   ```bash
   git tag v0.11.0
   git push origin v0.11.0
   ./release.sh v0.11.0
   ```

4. Create a GitHub release from the tag, with the changelog section as its notes.
5. Check that the version and its documentation show up on [pkg.go.dev](https://pkg.go.dev/github.com/spcoder/rumble).

## Before v1.0.0

v0.11.0 is the release candidate. Leave time for feedback on it, then:

1. Make any last API changes. After v1.0.0, breaking changes need a `/v2` import path.
2. In `README.md`, replace the release candidate note under the introduction with a stability promise, e.g. "rumble follows semantic versioning, so v1 won't have breaking changes."
3. Add a v1.0.0 section to `CHANGELOG.md`.
4. Release as above, with `v1.0.0`.

## Repository settings

These are set on GitHub, not in the code:

- The repository must be public, or the module proxy can't fetch it and pkg.go.dev can't show it.
- Private vulnerability reporting must be on, because `SECURITY.md` relies on it. It's only available on public repositories:

  ```bash
  gh api -X PUT repos/spcoder/rumble/private-vulnerability-reporting
  ```

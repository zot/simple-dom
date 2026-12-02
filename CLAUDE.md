# simple-dom

## Releases

A release is a tag on `main`, pushed to origin. Nothing else.

- **Plain tags.** `git tag vX.Y.Z <commit>`: no annotation, no message. There is no
  version file and no version-bump commit; the tag is the version.
- **No GitHub release page.** Go consumers resolve the tag directly
  (`go get github.com/zot/simple-dom@vX.Y.Z`).
- **Check first.** `go vet ./...` and `go test ./...` must be clean on the commit
  being tagged.
- **Bill picks the version.** Propose one using semver (a new capability bumps
  the minor version, a fix bumps the patch) and wait for his answer.
- **Push both.** `git push origin main vX.Y.Z`, then confirm the tag is on the remote
  with `git ls-remote --tags origin vX.Y.Z`.

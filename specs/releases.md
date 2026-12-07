# Releases

The supported release is a standalone Windows amd64 executable, not an MSI.
There is no auto-update or release-channel manifest. GoReleaser names the asset
`traymark-windows-amd64.exe` and attaches `SHA256SUMS` with its digest.

## Preparing and pushing a version

1. Verify the application changes and commit them. Review the worktree including
   untracked files; release preparation requires a clean checkout. Ensure the
   GitHub `production` environment for this repository supplies `SIGNING_SERVER`
   through its secrets configuration. Do not store its value in source or logs.
2. Use `ppackage version patch`, `ppackage version minor`, or an approved
   explicit version. `ppackage` updates the `go.mod` version marker and creates
   the version commit and lightweight `vX.Y.Z` tag. Review both; do not create
   tags by hand.
3. Push the branch and **the exact tag** (replace `vX.Y.Z` with the actual value):

   ```sh
   git push origin main
   git push origin refs/tags/vX.Y.Z
   ```

   `--follow-tags` does not push the lightweight tag created by `ppackage`.
   A tag on GitHub is not by itself a release.

## CI and signing

[GitHub Actions](../.github/workflows/release.yml) runs the `release` workflow on
`v*` tag pushes. It checks out the tag with history, runs Linux tests and vet
plus Windows vet, checks `SIGNING_SERVER`, and checks out `131/gh-actions@v1`
into the ignored `.gh-actions/` directory. That checkout must not dirty the tree
seen by GoReleaser. The job uses `production` for signing configuration; it does
not represent a separate distribution channel.

[GoReleaser](../.goreleaser.yaml) builds Windows amd64 with CGO disabled and the
`production` build tag. It links the Git tag into `main.version`, shown in the
editor title bar and by `-version`. This is an application version stamp, not a
Windows resource version or proof of signing. The post-build hook sends the
binary to the shared signing service. The release job stops before publication
if the secret is absent or the sign hook fails. The plain executable and
checksums are published only on a successful release path.

## Verifying the release

- Confirm the tag points to the reviewed commit and the tag workflow succeeded.
- Download `traymark-windows-amd64.exe` and `SHA256SUMS` from that release; compare
  the published SHA-256 with `Get-FileHash -Algorithm SHA256` or `sha256sum`.
- On Windows, inspect `Get-AuthenticodeSignature` for `Valid` status, the expected
  signer, and the timestamp certificate. Check the executable's `-version`
  and perform a smoke test using a fixture, not the user's saved YAML.
- If publishing fails for missing signing configuration, provision the secret
  in `production` through the authorised GitHub settings, then rerun the failed
  workflow on the same tag. An operational retry does not require another tag.
  If a source or workflow fix must be included in the tagged checkout, create
  a new version with `ppackage` rather than moving an already pushed tag.
  Do not publish an unsigned fallback.

A local inspection with `goreleaser check` validates the configuration, not
release readiness. A dry build with `goreleaser release --clean --skip=publish`
still runs configured build hooks, including the signer; use only in an
appropriate release checkout and do not assume `--skip=publish` skips signing.

# Maintainer release checklist

Pull requests and pushes to main run validation. Publishing requires an explicit **Build**
workflow dispatch on main with the reviewed tag, such as `v3.3.0`. The tag must match the
package metadata. Run the [workflow](.github/workflows/go.yml) from the reviewed checkout.
Do not create a tag before the workflow runs.

## Rehearse locally

Use a clean checkout on Linux. Keep `dist/` local. It contains private build and
pilot artifacts and the release check rejects tracked contents. The publishing workflow
builds its own assets in a fresh directory. The npm package includes only the installer,
launcher, checksums, license, package metadata and README. It links to the tagged tour.

Each command that stages files expects a new output directory. Review the
[media checks](docs/RECORDING.md#review-the-outputs) before publication.

```sh
go mod download
python3 scripts/check-release.py v3.3.0
python3 scripts/record-demo.py --verify
python3 scripts/test-go-install.py
go vet ./...
go test ./...
go test -race ./...
node --test scripts/installer.test.js
node scripts/release-markdown.js
scripts/build-release.sh v3.3.0 dist/release-3.3.0
scripts/scan-release.sh dist/release-3.3.0
dist/release-3.3.0/ssh-x-term-linux-amd64 --version
dist/release-3.3.0/ssh-x-term-linux-amd64 -F docs/review.sshconfig -G reader@app
```

Review the five checksums. Rehearse the packaging steps in disposable directories.

```sh
node scripts/prepare-npm.js v3.3.0 dist/npm-3.3.0 dist/release-3.3.0/SHA256SUMS
(cd dist/npm-3.3.0 && npm pack --ignore-scripts)
scripts/render-formula.sh 3.3.0 dist/release-3.3.0 > dist/ssh-x-term.rb
ruby -c dist/ssh-x-term.rb
bash chocolatey/test-package.sh 3.3.0 dist/release-3.3.0/ssh-x-term-windows-amd64.exe
```

Review the [release checklist](docs/RELEASE_CHECKLIST.md), including real
login flows and recovery from interrupted transfers. Follow the [migration guide](MIGRATION.md)
with disposable data. Keep private user data out of release artifacts.

## Vulnerability scans

Use the latest patch of the Go 1.26 series to match CI. The module declares the minimum
compiler version. The build jobs independently request the current patch. Before tagging,
`scripts/scan-release.sh` runs govulncheck against the source and each compiled executable.
Review any findings, including the Go standard library. A scanner failure also stops publication.

Check the Chocolatey page after publishing. Package approval, installation testing and
malware scans have separate results. Compare the reported file hashes with the release
and package artifacts and investigate any detections. See the [Windows guide](chocolatey/README.md).

## Dispatch v3.3.0

Merge the reviewed PR first and wait for **Build** to pass on the merged commit.
Check that `main` contains the new manual release workflow. The previous workflow used
different release rules. Confirm that GitHub, npm and Chocolatey have no v3.3.0 release
and that the [package channels](README_PUBLISHING.md) are configured.

The following command starts **public publication** from the current tip of `main`.
Run it once, after approval. Do not push a tag separately.

```sh
gh workflow run go.yml --repo eugeniofciuvasile/ssh-x-term --ref main -f manual_version=v3.3.0
```

Open the run URL or use `gh run list --workflow go.yml --event workflow_dispatch --limit 3`
in the checkout. Verify the run SHA, then use `gh run watch RUN_ID --exit-status`.
Homebrew and Chocolatey run separately. Follow each workflow through completion.

## Publish and verify

1. Check that the release job built and attested all five binaries and the manifest.
2. Check that the generated notes contain only the latest release. Keep previous entries
   in `CHANGELOG.md` under their own `# SSH-X-Term X.Y.Z` headings.
   Confirm that the published tag points to the reviewed SHA and the release notes link
   to the versioned upgrade guide and workspace tour.
3. Check GitHub attestations against the reviewed commit. Download the matching assets and
   manifest into a clean directory. See [distribution verification](DISTRIBUTION.md).
4. Confirm the Homebrew, Chocolatey and npm jobs all completed. Test real clean installs on
   their target platforms. Verify the Go module version through the public module proxy.
5. Check `sxt --version`, `sxt --help`, `sxt -i` and offline alias resolution. Confirm the
   package pages render their documentation and link to the intended release.

## Release diagnostics

The [release event summary](.github/workflows/debug-release.yml) uses no repository
token permissions. It reads the local event file with jq. Check that the summary
contains only the event action, repository name, release ID, tag, draft and prerelease
flags, and creation and publication dates. Leave free-form titles, notes and the
full event payload out of the logs. The publishing workflow has separate permissions.

## Partial releases and rollback

If publishing stops after a tag push, inspect the existing tag, commit, assets and registry
versions before retrying. Never move a published tag. The Homebrew and Chocolatey workflows
accept an existing verified release as input. For npm recovery use the exact tagged checkout
and its verified manifest. Publish a new version if any binary needs changing.

Keep the previous binary until the candidate is verified. Test both against the same sample
configuration in a temporary home. Roll back by closing the candidate and launching the last
reviewed binary. Review changes before restoring configuration data. Repository branches
capture source files and cannot restore a user's SSH config, keyring or remote writes.

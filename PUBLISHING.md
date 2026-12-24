# Maintainer release checklist

The [build workflow](.github/workflows/go.yml) runs checks on pull requests, pushes to main and manual dispatch. A successful push to main or a manual dispatch on main can publish a release. Use a pull request for validation without publishing.

## Before publishing

1. Confirm the intended commit, supported Go version, pending migrations and any changes to keybindings or settings. Review the [compatibility guide](docs/OPENSSH_COMPATIBILITY.md) and [contributor checks](CONTRIBUTING.md).
2. Review Linux, Windows and macOS results and the Linux race run. Exercise native SSH, the system keyring and Bitwarden using disposable test accounts. Check behavior with a missing CLI, missing trust entry, a busy port and a canceled transfer.
3. Confirm repository and registry access in [channel setup](README_PUBLISHING.md). Check for an existing tag or registry version before dispatch. Manual versions use `vX.Y.Z`. Automatic runs increment the latest matching patch tag.
4. Run `scripts/build-release.sh vX.Y.Z /path/to/new-directory` on Linux using the intended patch version. The script refuses to reuse an output directory. Run `node --test scripts/installer.test.js` to check staging and failed downloads.
5. The release job builds the tested commit, checks the five assets, runs offline CLI smoke checks and requests [GitHub build attestations](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations) before pushing its tag. The npm version is applied in the packaging job only. The repository package.json version may therefore differ from the latest published version.

## After publishing

- Check that the release contains the five binaries listed in [distribution](DISTRIBUTION.md) and the checksum manifest. Download the manifest and desired assets into a fresh directory. Run `bash /path/to/repo/scripts/verify-release.sh eugeniofciuvasile/ssh-x-term EXPECTED_COMMIT ssh-x-term-linux-amd64` with the full reviewed commit ID. This requires an authenticated GitHub CLI. Releases predating the attestation workflow cannot pass this check.
- Check the separate Homebrew and Chocolatey jobs and the npm publication job. Downstream dispatch success alone does not establish that a package was published.
- Install from a clean environment and check `sxt -v`, `sxt -h`, `sxt -i` and offline alias resolution. Confirm the installed version and architecture match the release.

## Partial releases

If publication stops after a tag push, inspect the existing tag, commit, assets and registry versions before retrying. Avoid rerunning the automatic version increment merely to recover one failed downstream job. Homebrew and Chocolatey support a manual version input for an existing GitHub release. Resolve npm publication failures against the original tagged source and verified manifest. If a binary needs changing, publish a corrected version and document the reason. Keep previous installers available for rollback and review the SSH migration caveats first.

## Rollback rehearsal

Keep the previous binary until the new one has been verified and smoke-tested. Build or unpack the candidate into a separate directory. Run its version and offline inspection commands with a disposable HOME. Test the previous binary the same way. To roll back, close the candidate and launch the previously reviewed binary. Keep profile and SSH backups separate from application binaries. Review individual configuration changes before restoring any data. Git branches only capture repository files.

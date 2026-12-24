# Maintainer release checklist

The [build workflow](.github/workflows/go.yml) runs checks on pull requests, pushes to main and manual dispatch. A successful push to main or a manual dispatch can publish a release. Use a pull request for validation without publishing.

## Before publishing

1. Confirm the intended commit, supported Go version, pending migrations and any changes to keybindings or settings. Review the [compatibility guide](docs/OPENSSH_COMPATIBILITY.md) and [contributor checks](CONTRIBUTING.md).
2. Review Linux, Windows and macOS results and the Linux race run. Exercise native SSH, the system keyring and Bitwarden using disposable test accounts. Check behavior with a missing CLI, missing trust entry, a busy port and a canceled transfer.
3. Confirm repository and registry access in [channel setup](README_PUBLISHING.md). Check for an existing tag or registry version before dispatch. Manual versions use `vX.Y.Z`. Automatic runs increment the latest matching patch tag.
4. Review the release job carefully. It commits the npm version to main, creates a tag, builds binaries, generates checksums and publishes a GitHub release. The version and tag steps currently precede the binary build.

## After publishing

- Check that the release contains the five binaries listed in [distribution](DISTRIBUTION.md) and the checksum manifest. Verify the downloaded assets against that manifest.
- Check the separate Homebrew and Chocolatey jobs and the npm publication job. Downstream dispatch success alone does not establish that a package was published.
- Install from a clean environment and check `sxt -v`, `sxt -h`, `sxt -i` and offline alias resolution. Confirm the installed version and architecture match the release.

## Partial releases

If publication stops after a tag or version commit, inspect the existing tag, commit, assets and registry versions before retrying. Avoid rerunning the automatic version increment merely to recover one failed downstream job. Homebrew and Chocolatey support a manual version input for an existing GitHub release. Resolve npm publication failures against the original tagged package. If a binary needs changing, publish a corrected version and document the reason. Keep previous installers available for rollback and review the SSH migration caveats first.

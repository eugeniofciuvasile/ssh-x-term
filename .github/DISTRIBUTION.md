# Release workflow entry points

- [Build](workflows/go.yml) validates pull requests and pushes to main. An explicit dispatch
  from main with the reviewed version can build, attest, tag and publish.
- [Homebrew](workflows/homebrew.yml) verifies four assets and updates the external tap.
- [Chocolatey](workflows/chocolatey.yml) verifies and packages the Windows executable.
- The npm job publishes the staged tarball with its checksum manifest.
- Go installs use the release tag and the v3 module path.

See the [distribution matrix](../DISTRIBUTION.md), [channel setup](../README_PUBLISHING.md)
and [maintainer checklist](../PUBLISHING.md).

# Release workflow entry points

- [Build](workflows/go.yml) tests pull requests. After checks, a main-branch push or manual dispatch on main can build, attest, tag and publish.
- [Homebrew](workflows/homebrew.yml) accepts a release version and updates the external tap.
- [Chocolatey](workflows/chocolatey.yml) accepts a release version and publishes the Windows package.
- npm publication runs as a dependent job in the build workflow.

See the [distribution matrix](../DISTRIBUTION.md), [channel setup](../README_PUBLISHING.md) and [maintainer release checklist](../PUBLISHING.md).

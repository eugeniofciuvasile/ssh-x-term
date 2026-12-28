## ADDED Requirements

### Requirement: Scan release executables

The release workflow SHALL use a patched Go toolchain and scan the source and
all five binaries with govulncheck before publishing the release tag.

Guide `PUBLISHING.md#vulnerability-scans` · Check `scripts/scan-release.sh`

#### Scenario: An executable contains a flagged standard library symbol
- **WHEN** govulncheck returns a finding for a release executable
- **THEN** the release job stops before creating a tag

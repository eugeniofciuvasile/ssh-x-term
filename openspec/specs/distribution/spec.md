# Release distribution

## Purpose

Distribute the same reviewed version through standalone binaries and package managers.

## Requirements

### Requirement: Verified npm installation

The npm installer SHALL verify the complete asset against the packaged checksum before
making the executable available.

Guide `README.md#npm` · Check `scripts/installer.test.js`

#### Scenario: Download fails verification
- **WHEN** a downloaded file does not match the manifest
- **THEN** the installer fails without replacing a working installation

### Requirement: Major version module path

The versioned Go installation SHALL build the v3 command from its public module path.

Guide `README.md#go-install` · Check `scripts/test-go-install.py`

#### Scenario: Versioned installation rehearsal
- **WHEN** a local proxy serves the candidate version
- **THEN** installing the documented command yields a binary reporting that version

### Requirement: Consistent package metadata

Package metadata SHALL agree on the reviewed release version before publication.

Guide `PUBLISHING.md#rehearse-locally` · Check `scripts/check-release.py`

#### Scenario: Unreviewed version
- **WHEN** a requested tag differs from the package version
- **THEN** release validation rejects the request before creating a tag

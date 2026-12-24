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

### Requirement: Local review artifacts

The release checks SHALL reject tracked files under the root dist directory and keep
generated review files outside the npm package.

Guide `PUBLISHING.md#rehearse-locally` · Check `scripts/check-release.py`

#### Scenario: An operator stages a release candidate
- **WHEN** a private review build and report exist in dist
- **THEN** the package contains only the approved distribution files

### Requirement: Workspace showcase

The README SHALL offer a short looping GIF and a linked chaptered MP4 captured with
fictional hosts. Both assets SHALL be recorded using the actual terminal workspace.

Guide `README.md#workspace-tour` · Check `manual:docs/RECORDING.md#review-the-outputs`

#### Scenario: A reader opens the video
- **WHEN** a reader follows the preview link
- **THEN** the video shows the recorded workspace including transfers and animated tunnels

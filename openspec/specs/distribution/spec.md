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
The source build instructions SHALL state the minimum Go version from go.mod.

Guide `PUBLISHING.md#rehearse-locally` · Check `scripts/check-release.py`

#### Scenario: Unreviewed version
- **WHEN** a requested tag differs from the package version
- **THEN** release validation rejects the request before creating a tag

#### Scenario: A dependency update changes the minimum Go version
- **WHEN** the README or contribution guide still refers to an older toolchain
- **THEN** release validation reports the outdated instructions

### Requirement: Local review artifacts

The release checks SHALL reject tracked files under the root dist directory and keep
generated review files outside the npm package.

Guide `PUBLISHING.md#rehearse-locally` · Check `scripts/check-release.py`

#### Scenario: An operator stages a release candidate
- **WHEN** a private review build and report exist in dist
- **THEN** the package contains only the approved distribution files

### Requirement: Workspace showcase

The README SHALL show a static poster, load the animated tours only on request and
preserve the release, package, build and download badges. The tour SHALL use the actual
terminal workspace with fictional hosts.

Guide `README.md#workspace-tour` · Check `scripts/installer.test.js`

#### Scenario: A reader opens the tour on a phone
- **WHEN** a reader taps the dashboard poster or its short-tour link
- **THEN** the compact GIF opens

#### Scenario: A reader opens the tour on a desktop
- **WHEN** a reader follows the wide or full tour link
- **THEN** the selected GIF opens without preloading the other recordings

#### Scenario: A reader opens the video
- **WHEN** a reader chooses the chaptered video in the recording guide
- **THEN** the original MP4 remains available separately from the README GIFs

### Requirement: Versioned release notes

Public release notes SHALL contain only the current changelog entry and link to
the documentation and media for the selected version.

Guide `PUBLISHING.md#publish-and-verify` · Check `scripts/installer.test.js`

#### Scenario: Release notes appear outside the source tree
- **WHEN** a reader follows a guide or video link on the release page
- **THEN** it resolves against the published tag

#### Scenario: The changelog contains several releases
- **WHEN** the current release is rendered
- **THEN** the preceding release remains in the source changelog and is excluded from the output

### Requirement: Clean release staging

The build script SHALL create missing parent directories and refuse to reuse an output directory.

Guide `PUBLISHING.md#rehearse-locally` · Check `manual:PUBLISHING.md#rehearse-locally`

#### Scenario: A maintainer repeats the build
- **WHEN** the requested output directory already exists
- **THEN** the build stops before replacing an artifact

### Requirement: Release event diagnostics

The release diagnostics job SHALL run without repository token permissions and
record only selected release metadata.

Guide `PUBLISHING.md#release-diagnostics` · Check `manual:PUBLISHING.md#release-diagnostics`

#### Scenario: A release event includes free-form notes
- **WHEN** the workflow summarizes the event
- **THEN** its output excludes the notes, release title and full event payload

### Requirement: Scan release executables

The release workflow SHALL use a patched Go toolchain and scan the source and
all five binaries with govulncheck before publishing the release tag.

Guide `PUBLISHING.md#vulnerability-scans` · Check `scripts/scan-release.sh`

#### Scenario: An executable contains a flagged standard library symbol
- **WHEN** govulncheck returns a finding for a release executable
- **THEN** the release job stops before creating a tag

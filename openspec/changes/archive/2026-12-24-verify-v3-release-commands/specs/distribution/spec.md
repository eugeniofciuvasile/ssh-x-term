## ADDED Requirements

### Requirement: Versioned release notes

Public release notes SHALL link to the documentation and media for the selected version.

Guide `PUBLISHING.md#publish-and-verify` · Check `scripts/installer.test.js`

#### Scenario: Release notes appear outside the source tree
- **WHEN** a reader follows a guide or video link on the release page
- **THEN** it resolves against the published tag

### Requirement: Clean release staging

The build script SHALL create missing parent directories and refuse to reuse an output directory.

Guide `PUBLISHING.md#rehearse-locally` · Check `manual:PUBLISHING.md#rehearse-locally`

#### Scenario: A maintainer repeats the build
- **WHEN** the requested output directory already exists
- **THEN** the build stops before replacing an artifact

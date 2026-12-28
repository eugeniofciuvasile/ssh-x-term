## MODIFIED Requirements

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

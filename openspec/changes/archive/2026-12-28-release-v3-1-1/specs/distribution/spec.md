## MODIFIED Requirements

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

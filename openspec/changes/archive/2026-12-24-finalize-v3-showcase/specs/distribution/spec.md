## ADDED Requirements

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

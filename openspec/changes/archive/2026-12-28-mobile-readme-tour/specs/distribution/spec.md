## MODIFIED Requirements

### Requirement: Workspace showcase

The README SHALL display a looping GIF, link directly to the full GIF and preserve
the release, package, build and download badges. The previews SHALL use the actual
terminal workspace with fictional hosts.

Guide `README.md#workspace-tour` · Check `scripts/installer.test.js`

#### Scenario: A reader opens the tour on a phone
- **WHEN** a narrow screen or client without responsive image support renders the README
- **THEN** the compact preview and full tour link both use GIFs

#### Scenario: A reader opens the tour on a desktop
- **WHEN** a wide screen supports responsive images
- **THEN** the existing wide GIF appears without loading the complete tour

#### Scenario: A reader opens the video
- **WHEN** a reader chooses the chaptered video in the recording guide
- **THEN** the original MP4 remains available separately from the README GIFs

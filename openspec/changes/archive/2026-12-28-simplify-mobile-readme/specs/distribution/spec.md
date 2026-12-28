## MODIFIED Requirements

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

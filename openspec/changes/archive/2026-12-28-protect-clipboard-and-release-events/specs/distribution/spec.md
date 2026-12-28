## ADDED Requirements

### Requirement: Release event diagnostics

The release diagnostics job SHALL run without repository token permissions and
record only selected release metadata.

Guide `PUBLISHING.md#release-diagnostics` · Check `manual:PUBLISHING.md#release-diagnostics`

#### Scenario: A release event includes free-form notes
- **WHEN** the workflow summarizes the event
- **THEN** its output excludes the notes, release title and full event payload

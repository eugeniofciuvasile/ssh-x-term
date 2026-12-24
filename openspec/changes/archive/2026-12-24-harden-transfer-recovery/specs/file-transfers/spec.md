## ADDED Requirements

### Requirement: Interrupted upload recovery

SXT SHALL report the staged path for review when it cannot confirm cleanup following an
interrupted transfer. A cancellation with uncertain cleanup SHALL remain visible as a warning.

Guide `docs/CONTROLS.md#transfer-recovery` · Check `TestDiskTransferRecovery`

#### Scenario: An upload loses its transport
- **WHEN** the connection drops during a staged write and cleanup cannot complete
- **THEN** the operator can identify the staging file and check the destination before retrying

#### Scenario: A competing writer publishes first
- **WHEN** the server refuses a rename and both paths still exist
- **THEN** SXT reports a conflict and removes its own staging file

### Requirement: Queue details

The queue SHALL show the selected job's paths and complete sanitized failure message in a
scrollable view.

Guide `docs/CONTROLS.md#transfer-recovery` · Check `TestTransferReviewDetails`

#### Scenario: A warning is longer than the row
- **WHEN** the operator opens details and scrolls to the end
- **THEN** the full warning is available without leaving the queue

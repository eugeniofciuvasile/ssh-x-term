# SFTP and transfers

## Purpose

Browse local and remote directories and manage queued copies.

## Requirements

### Requirement: Responsive file panes

File rows SHALL fit their pane in terminal cells as the window changes size.

Guide `README.md#background-transfers` · Check `TestFilePanesRespectCellBudget`

#### Scenario: The window narrows around a long filename
- **WHEN** the window narrows around a long filename
- **THEN** optional details yield space and the row stays inside the pane

### Requirement: Background ownership

A running copy SHALL retain its SFTP transport after the browser closes.

Guide `README.md#background-transfers` · Check `TestBackgroundTransferKeepsLease`

#### Scenario: The operator leaves Files during a transfer
- **WHEN** the operator leaves Files during a transfer
- **THEN** the job keeps its connection until completion or cancellation

### Requirement: Transfer controls

Operators SHALL be able to pause, resume and cancel copies.

Guide `docs/CONTROLS.md#cancel-pause-and-exit` · Check `TestPausedCopyResumesOrCancels`

#### Scenario: A paused transfer is canceled
- **WHEN** a paused transfer is canceled
- **THEN** the worker exits without waiting for a resume command

### Requirement: Safe publication

Downloads SHALL preserve a destination created concurrently with the copy.

Guide `README.md#background-transfers` · Check `TestInterruptedDownloadAndConcurrentDestination`

#### Scenario: A different writer creates the final path before completion
- **WHEN** a different writer creates the final path before completion
- **THEN** the download reports a conflict without replacing that file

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

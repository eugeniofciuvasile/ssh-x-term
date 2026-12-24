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

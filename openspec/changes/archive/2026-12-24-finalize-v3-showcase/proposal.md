## Why

The current tour predates the SSH inspector and job details. The full-length GIF repeats
the video, making it slow to browse the README. A review build also needs a clear boundary
between the assets shown publicly and local verification files.

## What Changes

- Refresh the recorded demo, README and maintainer guide.
- Protect local artifacts and check Go documentation, formatting and maintainability.
- Share scrolling logic for terminal screen edits and test cursor positioning.

## Capabilities

### Modified Capabilities

- `distribution` covers the public tour and private build directory.
- `terminal-workspace` covers screen scrolling in interactive shells.

## Impact

The Go app, local demo fixtures and release validation change. Installation and persistent
profile formats remain unchanged.

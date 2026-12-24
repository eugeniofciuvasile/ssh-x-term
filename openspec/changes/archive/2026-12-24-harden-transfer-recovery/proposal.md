## Why

A failed copy can leave a staging file if the connection drops. The queue currently loses
cleanup errors and can report a clean cancellation. An upload also needs to distinguish an
existing destination from a generic remote rename failure.

## What Changes

Show a review state for uncertain cleanup, identify the staged path, and provide readable
details from the transfer queue. Exercise competing writes and interrupted I/O on disk.

## Capabilities

### Modified Capabilities

- `file-transfers` reports conflicts and cleanup failures after interruption.

## Impact

SFTP transfers, queue feedback, tests and the controls guide change. Existing jobs stay in
memory and releases keep the same storage format.

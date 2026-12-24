## Context

The terminal and its demo use the production Bubble Tea code. The local dist directory
contains review executables, package rehearsals and private notes.

## Goals / Non-Goals

Show the actual interface using fictional hosts on a private display. Keep the candidate
local. Changing account data, tagging or publishing the project is outside this change.

## Decisions

Capture a single session for both outputs. Mark preview excerpts and chapter starts in
the scripted navigation sequence. Make chapter titles seekable in the MP4. Validate
the media before replacing the README files. Keep only the intended assets in media.
Use a tracked-file check plus the existing npm allowlist to keep dist private.

## Risks / Trade-offs

Rendering times depend on the machine. Wait for the expected screen at transitions and
inspect the output. A failed recording should leave the existing preview usable. Previous
versions of the media and code remain recoverable from the local commit history.

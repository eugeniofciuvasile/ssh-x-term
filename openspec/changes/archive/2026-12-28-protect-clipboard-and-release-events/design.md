## Context

The clipboard provider has separate read and write operations. Each timer carries a
generation number. Release diagnostics can read the runner's event file locally.

## Goals / Non-Goals

Preserve the clipboard expiry options, vault locking and release diagnostics.
The release jobs that actually publish assets retain their existing permissions.

## Decisions

For timed copies, derive a temporary verifier with the existing Go crypto module.
Use a random salt for each copy. Serialize clipboard operations and re-read the
clipboard immediately before clearing it to catch changes during the comparison.
Discard comparison data when it expires or is superseded. Report provider errors.
The diagnostics job uses the local event JSON and an explicit empty permissions map.

## Risks / Trade-offs

The comparison adds bounded work when copying a credential and at expiry. Clearing
is still best effort because the OS clipboard lacks atomic compare-and-clear.
Clipboard managers may keep history. No persistent data migration or rollback is needed.

## Context

Imported aliases can depend on ordered declarations, includes and shared settings.
A failed handshake may belong to a gateway, a background pane or an alternate login.

## Goals / Non-Goals

Allow deliberate, narrow edits and verified first use. Preserve strict verification,
existing keyring IDs on unchanged profiles and read-only inventory. Exclude general SSH
file formatting, shared file writes, automated trust and changes to vault storage.

## Decisions

- Patch an unambiguous personal block in memory. Resolve the candidate with the same Go
  rules and reject conflicts. Verify source digests again before applying a reviewed edit.
- Keep a private backup outside the SSH directory. Stage an atomic replacement. Scope
  credential references after a route or identity change. Roll back failed writes.
- Only a failed verification with no matching record can offer first use. Save the exact
  presented public key under a hashed name. Retry the requesting foreground shell or Files
  connection through ordinary verification. History and tunnels require manual reconnect.

## Risks / Trade-offs

A separate editor need not honor SXT locks. Snapshot checks reduce conflicts and backups
permit recovery. The file and OS keyring have no shared crash transaction. The first-use
decision depends on a trusted independent fingerprint. Prompts cannot override revocations,
profile pin mismatches or explicit strict mode for unknown hosts.

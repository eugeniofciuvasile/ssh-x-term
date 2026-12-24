## Context

The resolver indexes literal aliases for fast discovery. An SSH client configuration can also
contain global directives, conditional blocks and paths to shared host keys.

## Goals / Non-Goals

Support explicit layered resolution and offline review. Automatic system configuration discovery,
system file editing and launching configuration-supplied commands are outside this change.

## Decisions

- Apply the user file first and the selected system file second using one first-value map.
  Resolve each source's includes relative to its own root. Only user files supply inventory
  metadata. Preserve the selected absolute system path in new windows.
- Keep SSH policy tags separate from personal presentation tags. Include global host key files
  in the trust snapshot and keep mixed-source records out of the rotation writer.
- Share non-secret inspection fields between the CLI and TUI. Compare fixed synthetic cases
  with OpenSSH offline in CI. No user-provided files enter the comparison.

## Risks / Trade-offs

Unsupported system policies can block hosts. Report affected directives before a connection.
A required file that cannot be read fails the load. Omit the option to restore the prior
single-file behavior. No storage migration is needed.

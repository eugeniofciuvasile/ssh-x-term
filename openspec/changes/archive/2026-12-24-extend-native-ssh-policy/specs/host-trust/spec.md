## ADDED Requirements

### Requirement: Shared host keys

Explicit GlobalKnownHostsFile entries SHALL contribute to endpoint verification and remain
outside the workspace's host key rotation writer.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestGlobalHostTrust`

#### Scenario: Shared host key changes
- **WHEN** the server presents a different key from the global record
- **THEN** the connection fails without offering to replace that record

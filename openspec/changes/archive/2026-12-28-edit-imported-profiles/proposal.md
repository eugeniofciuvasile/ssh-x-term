## Why

The workspace blocked every edit on an imported alias, including password changes.
A first connection to an unknown host required leaving the workspace to add trust.

## What Changes

- Restore Edit, keep credentials in the keyring and preview personal SSH file writes.
- Offer an explicit decision on an unknown host key before any retry.

## Capabilities

### Modified Capabilities

- `host-inventory` supports reviewed personal config edits.
- `host-trust` supports verified first use in the workspace.

## Impact

The native resolver, keyring lookup, connection form, SSH and SFTP retries and tunnel
notifications change. Discovery stays read-only and direct commands do not update trust.

## Why

People upgrading from 2.1.4 need a clear account of which commands changed. The build
instructions also need to work in a fresh checkout, and links in release notes must work
when read outside the repository.

## What Changes

Exercise CLI entry points with demo fixtures, restore the tunnel manager back key,
document the upgrade and manual dispatch, and render versioned links before tagging.

## Capabilities

### Modified Capabilities

- `distribution` covers release-note links and clean checkout builds.
- `tunnel-routes` preserves both documented keys for leaving the manager.

## Impact

These changes affect local rehearsals and the manual release workflow. The tests use
only synthetic profiles. The changes require no profile or keyring migration.

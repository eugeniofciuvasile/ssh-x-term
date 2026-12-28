## Why

The terminal and SSH dependency updates require Go 1.26. People installing from
source need the updated minimum version in the same places as the install command.

## What Changes

Publish the dependency updates as 3.1.1 and document the new build requirement.
Use explicit principals in the certificate fixtures and keep live verification unchanged.

## Capabilities

### Modified Capabilities

- `distribution` checks source build instructions against the module's Go version.

## Impact

Source builds require Go 1.26. Standalone binaries, package names, user settings
and the public v3 module path stay the same.

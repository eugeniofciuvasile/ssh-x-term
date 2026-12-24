## Why

Operators need to evaluate shared client configuration alongside personal SSH aliases.
They also need to see effective routing and unsupported options before starting a session.

## What Changes

- Allow an explicit second, read-only configuration source for SSH aliases in every entry point.
- Resolve SSH configuration tags and explicitly configured global host key files.
- Show a scrollable offline inspection card and compare supported rules with inert fixtures in CI.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ssh-config` gains ordered system settings, configuration tags and workspace inspection.
- `host-trust` gains an explicit read-only global database.

## Impact

These changes affect the native resolver, CLI, workspace and trust loader. Existing installations
keep the current defaults. The product never invokes an external SSH connection engine.

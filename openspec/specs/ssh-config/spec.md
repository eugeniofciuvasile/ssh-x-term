# Native SSH configuration

## Purpose

Resolve aliases for the Go transport and expose unsupported settings before connecting.

## Requirements

### Requirement: Ordered resolution

The resolver SHALL apply matched directives in order, keep the first scalar value and accumulate identities.

Guide `docs/OPENSSH_COMPATIBILITY.md#native-support-in-this-review-build` · Check `TestNativeRules`

#### Scenario: A user override matches a conditional block on an alias with a jump host
- **WHEN** a user override matches a conditional block on an alias with a jump host
- **THEN** the destination uses the matching port and the gateway keeps its own login

### Requirement: Unsupported routes

SXT SHALL block an affected route when a required proxy or condition cannot be interpreted safely.

Guide `docs/OPENSSH_COMPATIBILITY.md#review-without-connecting` · Check `TestUnsupportedRoutesBlocked`

#### Scenario: A matching block specifies a proxy command
- **WHEN** a matching block specifies a proxy command
- **THEN** SXT reports the blocked route without executing the command or dialing directly

### Requirement: Bounded includes

The resolver SHALL limit recursion through included configuration files.

Guide `docs/OPENSSH_COMPATIBILITY.md#native-support-in-this-review-build` · Check `TestIncludeCycle`

#### Scenario: Two files include each other
- **WHEN** two files include each other
- **THEN** loading stops with an error before publishing a partial inventory

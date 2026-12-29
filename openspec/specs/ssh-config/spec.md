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

### Requirement: Explicit shared SSH configuration

An explicit system configuration SHALL contribute defaults after the user's SSH file,
including for jump hosts, without adding inventory entries or importing SXT metadata.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestLayeredSSHConfig`

#### Scenario: An administrator supplies defaults
- **WHEN** a personal alias sets a port and the shared file sets a different port and a user
- **THEN** the personal port and shared user apply

#### Scenario: The requested file cannot be read
- **WHEN** an explicit system configuration is missing
- **THEN** loading fails without silently falling back to the user file

### Requirement: SSH configuration tags

The resolver SHALL apply the first matching Tag to subsequent Match tagged rules independently
of the workspace's host categories.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestSSHConfigTagMatching`

#### Scenario: A tag controls an identity
- **WHEN** a matching block sets a tag and a subsequent Match tagged rule selects it
- **THEN** the identity from that rule appears in the resolved configuration

### Requirement: Offline workspace inspection

The workspace SHALL display resolved SSH settings, blocked directives and ignored options
without reading credentials or starting a connection.

Guide `docs/CONTROLS.md#inspect-ssh-settings` · Check `TestInspectSSHSettings`

#### Scenario: Review a blocked host
- **WHEN** an operator opens the inspector on an unsupported route
- **THEN** the reason appears and closing the card preserves the selection

### Requirement: Reusable upstream proxy profiles

SXT SHALL store reusable proxy settings and per-profile assignments locally and
keep proxy passwords in separate OS keyring entries. It SHALL refuse insecure
credential use outside loopback and prevent deletion of an assigned proxy.

Guide `docs/UPSTREAM.md#manage-profiles` · Check `TestUpstreamProfiles`

#### Scenario: An operator assigns one profile to two hosts
- **WHEN** the operator changes the proxy display name
- **THEN** both hosts retain the same proxy identity and the credential remains available

### Requirement: Native upstream routing

The native transport SHALL use the chosen SOCKS5 or HTTP CONNECT proxy for the
first hop and retain SSH verification. A failed or conflicting route SHALL stop.

Guide `docs/UPSTREAM.md#routing-and-dns` · Check `TestUpstreamRouting`

#### Scenario: A configured proxy refuses the destination
- **WHEN** the proxy returns an error
- **THEN** the destination is not contacted directly

#### Scenario: A route includes a jump host
- **WHEN** an upstream profile applies to a ProxyJump route
- **THEN** the proxy opens the connection to the first jump host only

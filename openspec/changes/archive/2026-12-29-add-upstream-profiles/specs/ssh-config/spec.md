## ADDED Requirements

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

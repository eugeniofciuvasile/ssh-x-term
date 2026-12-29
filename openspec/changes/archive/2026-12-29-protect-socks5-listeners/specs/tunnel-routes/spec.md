## MODIFIED Requirements

### Requirement: SOCKS5 method and request validation

A dynamic listener SHALL accept only its configured authentication method and a valid
TCP CONNECT request. It SHALL open destinations through its SSH gateway only.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestSOCKS5Negotiation`

#### Scenario: No supported method is offered
- **WHEN** a client offers only unsupported authentication methods
- **THEN** the listener replies with no acceptable methods and opens no destination

#### Scenario: A client supplies a hostname
- **WHEN** a valid client requests a TCP connection by domain name
- **THEN** the gateway receives the hostname without a local DNS lookup

## ADDED Requirements

### Requirement: Protected proxy access

A protected proxy SHALL verify the configured login before opening a destination.
An unavailable keyring credential SHALL prevent startup.

Guide `docs/TUNNELS.md#proxy-access` · Check `TestProtectedProxy`

#### Scenario: An anonymous client connects to a password-protected listener
- **WHEN** the client offers only anonymous authentication
- **THEN** the listener rejects it before opening any SSH channel

### Requirement: Bounded proxy admissions

A configured limit SHALL include both handshakes and established connections.

Guide `docs/TUNNELS.md#proxy-access` · Check `TestProxyAdmissionLimit`

#### Scenario: The listener reaches capacity
- **WHEN** a new client arrives at the limit
- **THEN** the listener refuses that client and keeps current connections open

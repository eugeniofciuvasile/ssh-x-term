## ADDED Requirements

### Requirement: SOCKS5 method and request validation

A dynamic listener SHALL accept only a client offering no authentication and a valid TCP
CONNECT request. It SHALL open destinations through its SSH gateway only.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestSOCKS5Negotiation`

#### Scenario: No supported method is offered
- **WHEN** a client offers only unsupported authentication methods
- **THEN** the listener replies with no acceptable methods and opens no destination

#### Scenario: A client supplies a hostname
- **WHEN** a valid client requests a TCP connection by domain name
- **THEN** the gateway receives the hostname without a local DNS lookup

### Requirement: Bounded SOCKS5 setup

SXT SHALL limit SOCKS5 connection setup to 15 seconds, remove the deadline on success
and close pending and established client connections when the listener stops.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestDynamicListenerLifecycle`

#### Scenario: A listener stops while clients are negotiating
- **WHEN** the operator stops the listener or the SSH gateway disconnects
- **THEN** waiting and established clients close and the listening port becomes available

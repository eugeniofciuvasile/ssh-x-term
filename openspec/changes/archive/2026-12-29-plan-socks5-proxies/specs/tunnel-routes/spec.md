## ADDED Requirements

### Requirement: Plan a dynamic proxy

SXT SHALL offer a local SOCKS5 draft from Tunnels and the route planner, keeping
auto-start off for new routes and leaving destination selection to the client.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestPlanDynamicRoute`

#### Scenario: An operator chooses a dynamic destination
- **WHEN** a local listener and gateway are selected and the operator chooses SOCKS5
- **THEN** the form has no fixed service and the draft starts no listener

### Requirement: Copy the running proxy address

SXT SHALL copy only a matching, active loopback SOCKS5 listener address.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestProxyAddress`

#### Scenario: A selected route has stopped
- **WHEN** the operator invokes copy on a stopped proxy
- **THEN** the clipboard is left untouched

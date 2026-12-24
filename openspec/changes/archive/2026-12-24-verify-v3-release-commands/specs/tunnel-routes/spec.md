## ADDED Requirements

### Requirement: Leave the tunnel manager

With default shortcuts, the tunnel manager SHALL return to Hosts on either Esc or q
when no confirmation dialog is open.

Guide `README.md#tunnel-manager` · Check `TestTunnelManagerBackKeys`

#### Scenario: Return to the host list
- **WHEN** the operator presses q while browsing saved tunnels
- **THEN** the workspace displays Hosts without quitting SXT

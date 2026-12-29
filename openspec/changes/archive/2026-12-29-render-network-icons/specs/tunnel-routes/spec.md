## ADDED Requirements

### Requirement: Network icon rendering

The network views SHALL default to flat role icons and retain a selectable
3D style. Neither style SHALL animate traffic on an idle lane.

Guide `docs/TUNNELS.md#network-center` · Check `TestNetworkIcons`

#### Scenario: An operator chooses a route style
- **WHEN** a style preference is saved and SXT opens again
- **THEN** the selected style is applied without changing any saved route

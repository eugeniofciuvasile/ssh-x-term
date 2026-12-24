# Host inventory

## Purpose

Organize local and imported profiles without changing the original files.

## Requirements

### Requirement: Read-only discovery

Loading profiles SHALL preserve SSH configuration, includes and legacy JSON byte for byte.

Guide `README.md#first-run` · Check `TestLegacySourcesStayReadOnly`

#### Scenario: An operator opens the host list for the first time
- **WHEN** an operator opens the host list for the first time
- **THEN** existing IDs remain available and no migration runs

### Requirement: Search and favorites

The host list SHALL filter by search text and favorite status.

Guide `README.md#host-controls` · Check `TestHostSearchAndFavoriteView`

#### Scenario: An operator marks a host as a favorite and selects Favorites
- **WHEN** an operator marks a host as a favorite and selects Favorites
- **THEN** the marked host remains discoverable without duplicating it

### Requirement: Independent tag ordering

SXT SHALL store categories and tag numbers separately from names and manual ranks.

Guide `docs/CONTROLS.md#host-tags` · Check `TestTagOrderPreservesManualRanks`

#### Scenario: An operator switches from tag order back to manual order
- **WHEN** an operator switches from tag order back to manual order
- **THEN** the prior manual ranks are preserved

### Requirement: Compact selector

The compact selector SHALL use the same local tags and sort preferences as Hosts.

Guide `README.md#command-line` · Check `TestQuickPickerUsesTagsAndSort`

#### Scenario: An operator opens the quick picker with tag sorting selected
- **WHEN** an operator opens the quick picker with tag sorting selected
- **THEN** the selector presents hosts in tag order

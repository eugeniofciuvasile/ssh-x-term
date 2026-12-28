# Host inventory

## Purpose

Keep discovery read-only and require consent before editing a personal SSH alias.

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

### Requirement: Edit imported profiles

SXT SHALL allow keyring changes without rewriting SSH config. Editing a personal alias
SHALL require a visible review, explicit consent and a private backup before replacement.

Guide `docs/CONTROLS.md#edit-imported-profiles` · Check `TestImportedProfileEdits`

#### Scenario: An operator changes a key file
- **WHEN** an operator approves a reviewed identity path for a literal personal alias
- **THEN** the original file is backed up and the resolver uses the new identity

#### Scenario: The source changes after review
- **WHEN** another writer changes the source before confirmation
- **THEN** the edit stops and preserves that writer's changes

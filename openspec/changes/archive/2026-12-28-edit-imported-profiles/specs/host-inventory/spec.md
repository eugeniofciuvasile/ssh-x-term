## ADDED Requirements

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

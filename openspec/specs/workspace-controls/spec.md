# Workspace controls

## Purpose

Keep preferences, navigation, notifications and credential handling predictable.

## Requirements

### Requirement: Persistent appearance

Settings SHALL preview and save the selected palette independently of host data.

Guide `README.md#workspace-and-appearance` · Check `TestSettingsPreviewAndPersistence`

#### Scenario: The user saves appearance preferences and reopens the workspace
- **WHEN** the user saves appearance preferences and reopens the workspace
- **THEN** the saved palette is selected

### Requirement: Optional pointer input

Mouse support SHALL be fully disableable and the preference persistent.

Guide `docs/CONTROLS.md#pointer-behavior` · Check `TestMouseOffPersists`

#### Scenario: The workspace starts with pointer input disabled
- **WHEN** the workspace starts with pointer input disabled
- **THEN** mouse events leave the current selection unchanged

### Requirement: Input precedence

Custom actions SHALL respect active text fields.

Guide `docs/CONTROLS.md#custom-shortcuts` · Check `TestShortcutCaptureAndTextInputs`

#### Scenario: An operator types a remapped shortcut in a text field
- **WHEN** an operator types a remapped shortcut in a text field
- **THEN** the field receives the input without triggering the host action

### Requirement: Notification history

A dismissed popup SHALL remain available for review until history is cleared.

Guide `docs/CONTROLS.md#notifications` · Check `TestNotificationLifecycle`

#### Scenario: A popup expires while the operator is working
- **WHEN** a popup expires while the operator is working
- **THEN** opening the inbox shows the message

### Requirement: Clipboard expiry

Credential expiration SHALL avoid clearing newer clipboard data. Timed copies SHALL
use independent, temporary comparison data and discard it after expiry or replacement.

Guide `docs/CONTROLS.md#notifications` · Check `TestCredentialExpiryPreservesNewClipboard`

#### Scenario: The user copies new text before a credential timer expires
- **WHEN** the user copies new text before a credential timer expires
- **THEN** expiration preserves the newer text

#### Scenario: A clipboard provider changes during comparison
- **WHEN** the clipboard holds a different value on the final read
- **THEN** SXT leaves that value untouched and retires the previous comparison data

## MODIFIED Requirements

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

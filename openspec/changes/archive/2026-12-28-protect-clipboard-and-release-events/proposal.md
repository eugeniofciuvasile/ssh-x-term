## Why

Clipboard expiry must recognize the latest copied credential while preserving newer
clipboard contents. The release diagnostics job only needs a small event summary.

## What Changes

Use a fresh salt and a short-lived Argon2id verifier for each timed credential copy.
Recheck the clipboard after comparison. Give release diagnostics no repository token
permissions and print only selected event fields.

## Capabilities

### Modified Capabilities

- `workspace-controls` keeps expiring clipboard comparisons local to a single copy.
- `distribution` limits release diagnostics to a fixed summary.

## Impact

No new Go dependencies or changes to configuration files, package publishing or
authentication are required.

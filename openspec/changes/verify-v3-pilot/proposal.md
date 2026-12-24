## Why

Synthetic tests establish repeatable behavior, while native platform, identity provider and
deployment checks require separate evidence. Maintainers need to see which work remains open
after a successful local build.

## What Changes

Track the v3 pilot in OpenSpec and record sanitized results using the release testing
guide. Keep approval for broad deployment separate from building a candidate.

## Capabilities

### Modified Capabilities

- `distribution` gains a manual evidence requirement for broad deployment.

## Impact

This change tracks verification. It grants no permission to contact production services,
use credentials, publish packages or claim certification.

## Why

An operator needs to distinguish an inaccessible proxy or gateway from a rejected
host key or SSH login before starting a session.

## What Changes

Add an explicit, cancelable connection test on Hosts and a non-interactive CLI test.
Use the normal transport and display per-stage timings with a suggested next step.

## Capabilities

### Modified Capabilities

- `ssh-login` reports the outcome of an explicit native SSH authentication test.

## Impact

A confirmed test makes a real network and login attempt. Ordinary connects,
offline inspection, stored settings and listener behavior remain unchanged.

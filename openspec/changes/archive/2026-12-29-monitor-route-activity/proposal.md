## Why

Switching views loses the traffic graph. Animated links can imply network activity
when the listener is idle, and the dashboard lacks gateway round-trip times.

## What Changes

Show a selected listener's recent rates and gateway timing. Let users switch the
overview charts between all listeners and one route, set history retention, turn
off timing and reveal a fixed destination for the selected route.

## Capabilities

### Modified Capabilities

- `tunnel-routes` adds short-lived measurements and separate visual cues for activity.

## Impact

Only display preferences persist. The selected active listener can exchange a
keepalive with its existing SSH gateway. No profile, trust or keyring changes.

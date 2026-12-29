## Why

The current overview shows a single route. Operators need to compare listeners
and see which connections share a gateway without opening each tunnel in turn.

## What Changes

Add a Network Center with route, proxy, gateway and activity views. Render
projected terminal models in the planner and topology, with a compact fallback.

## Capabilities

### Modified Capabilities

- `tunnel-routes` gains a network map and controls scoped to the selected route.

## Impact

Keep the native SSH engine, listener approval rules, privacy defaults and file
formats. Use synthetic traffic in the local preview.

## Context

Route IDs are scoped by the source and profile. A filtered index cannot
identify a saved tunnel or a running proxy by itself.

## Decisions

Keep the scoped key and original profile index on every visible row. Reuse
the existing start, stop, edit and client actions. Keep activity in memory.
Project solid models onto cells with two vertical pixels per cell. Preserve
the compact labels, ASCII mode and static reduced-motion views.

## Risks / Trade-offs

The terminal has a finite cell budget. Window the map and table around the
selection. Keep gateway timings scoped to real observations. Never probe
all saved endpoints or inspect payloads to draw the scene.

## Context

The full video uses a wide desktop terminal. Scaling that whole frame down makes
the host list and commands hard to read on small screens.

## Goals / Non-Goals

Provide a smaller preview with close views and a full GIF on request. Leave the app,
the existing badges, the desktop animation and the source recording intact.

## Decisions

Use the mobile GIF as the image fallback and select the wide version on larger
screens. Generate both new GIFs from the fictional tour. Keep the longer file behind
a separate link so it is only downloaded on request. Resolve the same paths for npm.

## Risks / Trade-offs

Some renderers ignore responsive sources. The fallback and explicit link must work
independently. Compare both sizes in a browser and keep the original MP4 available
in the recording guide for readers who want chapter navigation.

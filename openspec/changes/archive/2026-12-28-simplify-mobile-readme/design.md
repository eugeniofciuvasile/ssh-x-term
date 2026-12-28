## Context

The public GIF URLs work. A browser layout check cannot reproduce native app failures.

## Goals / Non-Goals

Load only static local images when reading the page. Preserve all recordings and badges.
Playback opens in the reader's image viewer or browser.

## Decisions

Use Markdown image links and a small PNG logo. Render the play label into a single
frame of the original tour and link to the compact GIF. Provide separate text links.
Keep the existing anchor names and move the reference tables to a separate guide.

## Risks / Trade-offs

The app controls GIF playback and caching. Browser and link checks need follow-up
confirmation on the affected device. No script runs in the README.

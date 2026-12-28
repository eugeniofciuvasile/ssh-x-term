## Context

The release workflow renders GitHub notes from the repository changelog. That file
now holds more than one release.

## Goals / Non-Goals

Preserve earlier documentation while keeping public release notes specific to a tag.
Use the existing release workflow and keep local staging artifacts private.

## Decisions

Start each release with a level-one version heading. Validate the first heading against
package metadata before rendering the first section with versioned links.

## Risks / Trade-offs

Reject mismatched headings before tagging. Leave earlier tags untouched. If a package
channel needs recovery, follow the versioned maintainer guide.

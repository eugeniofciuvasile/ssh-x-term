## Context

The old README described initial migration and tmux startup. The current CLI reads local
files directly. The quick picker and direct modes need a terminal for interactive testing.

## Goals / Non-Goals

Verify the documented entry points, preserve navigation and make the release rehearsable
locally. Do not tag, merge or publish during the review.

## Decisions

Use the recorder's private tmux server for interactive smoke tests. Compare the synthetic
configuration before and after the checks. Use the same Markdown link renderer on the
registry README and GitHub release notes. Create missing build parent directories and
continue to refuse a reused output directory.

## Risks / Trade-offs

The terminal rehearsal requires the recorder dependencies. Normal CI still tests the Go
models and offline CLI independently. Reverting the release tooling requires no data changes.

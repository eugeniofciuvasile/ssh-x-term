## Context

The compiler version used for a release determines which standard library is linked.
A clean source scan with a newer local toolchain does not cover an older published binary.

## Goals / Non-Goals

Scan the published targets before tagging. Keep package signatures and provenance
checks in place. Malware scanner verdicts require separate investigation.

## Decisions

Use the current Go 1.26 patch in test and build jobs. Install a pinned govulncheck
tool into a temporary directory, then check the source and each executable.
Use the same script locally and in the manual release workflow.

## Risks / Trade-offs

A database outage can delay publication. Binary analysis can report symbols that
are not reachable at runtime. Review findings before retrying a release.

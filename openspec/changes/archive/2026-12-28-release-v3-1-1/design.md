## Context

The terminal update also appears in the SSH dependency's module graph. Both
updates require the same minimum Go version.

## Goals / Non-Goals

Keep one tested module graph across five release binaries. Keep the existing
command line and configuration formats.

## Decisions

Test both updates together and use the newer SSH library's certificate signing
requirements for synthetic credentials. Verify the documented toolchain version
when checking release metadata.

## Risks / Trade-offs

Source builders may need a toolchain update. Existing packaged installations can
upgrade without changing Go. The 3.1.0 artifacts remain available for rollback.

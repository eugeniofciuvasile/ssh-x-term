## Context

The local suite uses disposable profiles, a simulated CLI and loopback transports.
Platform signing, live identity providers and independent review require different checks.

## Goals / Non-Goals

Keep one task list and a reusable guide for recording pilot results. Leave publication and
third-party review under maintainer control.

## Decisions

Use the task list for status. Keep test instructions and the evidence format in the guide.
Attach only sanitized outcomes or private review references. Keep credentials, hostnames,
raw logs and recordings out of the repository.

## Risks / Trade-offs

A passing CI run could be mistaken for production approval. Each external task stays open
until a reviewer records the outcome. A failed trial should include a rollback decision.
Repeat affected checks if the candidate changes.

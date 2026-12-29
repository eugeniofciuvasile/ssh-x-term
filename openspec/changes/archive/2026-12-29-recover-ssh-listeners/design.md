## Context

Every running listener owns an SSH transport, a cancellation context and its
accepted streams. A stopped generation must never reclaim a reused route ID.

## Goals / Non-Goals

Restore explicitly selected loopback listeners after network loss. Preserve
listener approval, proxy policy and the ability to cancel at every step.
Do not replay client data or restart shells, SFTP transfers or failed logins.

## Decisions

Retire each listener and its clients before scheduling a fresh generation.
Keep its logical binding reserved during backoff. Check ownership while replacing
the generation. Retry at most five times, with jitter and a cap. A full minute
of healthy operation resets the budget. A manual retry consumes the next attempt.

Reload local profiles or consult the existing unlocked vault scope. Compare the
saved listener, endpoint and SSH policy. Enforce the original upstream identity
inside the native dial path. Never retain a prompt, password or private key in
the retry plan. Recheck host trust and read the current keyring credentials.

## Risks / Trade-offs

A lost stream cannot be restored. An exposed bind always needs a new review.
Interactive authentication, a changed route or a bind failure requires a manual
start. Closing SXT cancels waiting and active work.

## Context

Files are staged beside their destination. Local publication uses a hard link. Uploads use
SFTP rename, whose failure response can be generic.

## Goals / Non-Goals

Preserve the other writer's data. Surface uncertain cleanup and allow inspection after a
popup expires. Reconnecting, resuming after restart and automatic deletion on another
connection are outside this change.

## Decisions

Remove only the temporary path owned by this copy. Preserve the original cause and report
a cleanup error separately. Give that warning priority over cancellation. Only classify a
generic failed upload rename as a conflict if both staged and final files are observed.
Exercise SFTP operations over a delayed local transport backed by temporary directories.

## Risks / Trade-offs

A connection can fail after the server commits a rename. Report uncertainty, avoid a second
publication attempt and let the operator check the remote directory. The old client can
still read existing files and requires no data rollback.

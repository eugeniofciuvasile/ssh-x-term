# Developer architecture

Start at [cmd/sxt](cmd/sxt/main.go). The terminal UI, CLI, configuration adapters, protocol
clients and tunnel engine are separate Go packages. SXT uses native Go SSH for every connection.
It never invokes a system SSH client for resolution or fallback.

The module path for version 3 is `github.com/eugeniofciuvasile/ssh-x-term/v3`. The command
lives at `cmd/sxt`. Only `pkg/sshutil` is intended for use by external Go consumers.

## Package boundaries

| Package | Owns |
| --- | --- |
| [internal/cli](internal/cli) | Compact selector and native direct connections |
| [internal/config](internal/config) | SSH rules, local profile snapshots, Bitwarden, preferences and workspace files |
| [internal/ssh](internal/ssh) | Host verification, authentication, jump chains, PTY sessions, SFTP and staged transfers |
| [internal/tunnel](internal/tunnel) | Forwarding lifecycle, listeners, counters and bounded inspection |
| [internal/ui](internal/ui) | Root model, typed event routing, commands, overlay priority, tabs, queue and workspaces |
| [internal/ui/components](internal/ui/components) | List and form models, browser, virtual terminal, topology and pointer hit testing |
| [internal/ui/theme](internal/ui/theme) | Appearance, cell budgets, glyph policies and reusable controls |
| [pkg/sshutil](pkg/sshutil) | Basic key helpers and local identity file candidates |

## Working on a feature

### Hosts and data

[Discovery](internal/config/sshconfig.go) indexes literal aliases and preserves rule order.
[Resolution](internal/config/resolve.go) handles defaults, matching and independent jump
settings. [Local storage](internal/config/config.go) merges immutable sources with per-ID
overrides. [Publication](internal/config/local_store.go) checks the previous snapshot and stages
writes. Keyring updates have best-effort rollback. Test source preservation with
[configuration fixtures](internal/config/sshconfig_test.go).

[Local tags](internal/config/tags.go) store the numbered catalog, primary-first assignment lists
and view order outside both providers. The [tag editor](internal/ui/tags.go) isolates a draft
until save. The host table and compact picker apply stable grouping after the existing manual
and pin sort.

[Account selection](internal/config/bitwarden_profile.go) uses an atomic, versioned snapshot
with a server and email. [Setup](internal/ui/vault_setup.go) can be entered independently or
during authentication. The CLI adapter isolates configured accounts with per-account data
directories. Vault replies carry the adapter instance so late responses from another account
cannot replace the current list.

The optional Bitwarden adapter splits
[process and authentication](internal/config/bitwarden.go),
[item parsing](internal/config/bitwarden_read.go),
[mutations](internal/config/bitwarden_write.go) and
[private layout preferences](internal/config/vault_preferences.go). Both personal and
organization items use the same decoder. The writer merges SXT fields into the current login and
checks the loaded revision when available. It cannot provide a transactional compare-and-swap
with the server. Avoid putting raw CLI output or secret material in errors.

### SSH and terminal sessions

[NewClientContext](internal/ssh/client.go) dials every hop with a context, applies per-hop
timeouts and verifies keys through [trust.go](internal/ssh/trust.go).
[Authentication](internal/ssh/auth.go) separates login passwords, key passphrases and agent
signers. [session.go](internal/ssh/session.go) owns PTY setup for both Windows and Unix. Direct
interactive I/O is platform-specific.

[Session routing](internal/ui/sessions.go) tracks focus and routes output by component identity.
Each tab holds up to nine independently authenticated transports.
[Tile geometry](internal/ui/tile_layout.go) drives PTY sizes, drawing, directional navigation
and pointer hit testing. The current terminal size determines the visible grid.
[Shell controls](internal/ui/shell_keys.go) route prefix actions, tile mode, the
[pane list](internal/ui/pane_list.go) and [local commands](internal/ui/shell_commands.go) before
forwarding ordinary input. Pane IDs are session-local and remain stable across moves. Saved
layouts use ordered profile references with optional grid or stacked flags. Restoring a layout
checks every reference before scheduling a connection. It cannot recover server-side processes.

The virtual terminal separates byte decoding, escape sequences, cell mutation, attributes,
scrollback and rendering into the `vterm*.go` files. It implements a subset of terminal
behavior. Indexed colors and semicolon-separated RGB values share the same cell attributes.
Screen edits shift row references and give exposed rows independent storage so scrollback
cannot change with the active screen. Rendering reads a snapshot under a read lock.
Preserve tests for cursor visibility, scrolling, colors, resizes and input forwarding.

### Files and forwarding

The SFTP browser separates input, navigation, mutation, search, job creation and rendering into
`file_*.go`, `files_view.go` and `scp_manager.go`. The latter retains its historical name.
Transfer operations use SFTP. [The queue](internal/ui/transfers.go) owns status transitions,
cancellation, progress and scheduling. [Copy routines](internal/ssh/transfer.go) stage regular
files and share [pause control](internal/ssh/transfer_control.go) across recursive calls. A
running paused job holds the worker. A queued paused job is skipped. Test the actual data path
with [loopback integration tests](internal/ui/sessions_test.go).

[Tunnel events](internal/ui/tunnel_events.go) initiate asynchronous changes. The engine
publishes runtime snapshots, and [topology.go](internal/ui/components/topology.go) derives
directional rates from successive byte counts. The animated tracer represents routing.
[Payload samples](internal/tunnel/inspection.go) are limited to the selected inspector and must
never enter notifications or diagnostics.

### Extending input and feedback

1. Give an action a stable ID and scope in [shortcuts.go](internal/ui/shortcuts.go). Choose an
   available default. Keep recovery and direct clipboard controls reserved.
2. Handle the canonical key in the owning reducer. Update [actions](internal/ui/actions.go) and
   [hints](internal/ui/hints.go). Reuse the same action for pointer dispatch.
3. Report the result with a short, safe message and a source. The
   [inbox](internal/ui/notifications.go) retains at most 50 entries. The
   [popup](internal/ui/popup.go) owns timing, icons and geometry. A view must never clear a
   message as a rendering side effect.
4. Add tests for cancellation, resizing, stale replies, an unavailable provider and non-default
   bindings. Read [FLOW.md](FLOW.md) for the routing and ownership model.

## Compatibility and operations

See [SSH directives and file ownership](docs/OPENSSH_COMPATIBILITY.md),
[keyboard and pointer controls](docs/CONTROLS.md), [contributor checks](CONTRIBUTING.md) and
[release automation](PUBLISHING.md). The proposals under docs describe historical observations
and future work. The user guide and regression tests define current behavior.


### System overview and route planning

[Dashboard events](internal/ui/dashboard.go) use owner-scoped ticks. The
[overview](internal/ui/components/tunnel_overview.go) aggregates counters across SXT
listeners and starts new baselines when listeners restart. The
[route picker](internal/ui/components/route_picker.go) projects profiles to display data.
Only the chosen SSH profile owns a tunnel. The service supplies an address and the operator
sets its port. The [scene renderer](internal/ui/components/route_city.go) shares the same
node model across the planner, overview and individual graph. Motion is illustrative.

## Release safeguards

[Listener admission](internal/tunnel/listener.go) reserves a normalized socket before SSH
startup. Runtime handles are scoped by provider, account, profile and tunnel ID. A saved
listener outside loopback needs [one-time confirmation](internal/ui/listener.go).
Shutdown cancels delayed starts, closes listener transports and releases SFTP job leases.

The [vault idle clock](internal/ui/vault_lock.go) tracks user actions separately from
rendering and asynchronous messages. Locking disposes of the adapter and ignores replies
from that instance. The [clipboard timer](internal/ui/credential_clipboard.go) tracks
a generation number. Each expiring copy uses a fresh 16-byte salt and a temporary
Argon2id verifier. The clipboard owner clears that data after a replacement or expiry
attempt. A final read checks for changes during comparison. The clipboard provider
offers no atomic compare-and-clear operation. Clipboard history remains outside SXT.

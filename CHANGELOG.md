# SSH-X-Term 3.3.0

## Network Center

- Press **T** on Hosts to see the route map, tunnels, SOCKS5 proxies, gateways and
  recent activity. Follow traffic in both directions and check gateway latency.
  Compact line icons are the default. Choose 3D under **Settings → Route style**.
- Plan a loopback SOCKS5 proxy, copy its address and inspect connected clients.
  Pause new connections or disconnect one client while other streams stay open.
- Enable [listener recovery](docs/TUNNELS.md#listener-recovery) for selected
  loopback routes. After an interruption, clients must reconnect.

## Proxy access and connection tests

- Set client limits and optional keyring-backed logins for SOCKS5 listeners.
  SOCKS5 authentication alone does not encrypt the connection. Keep listeners
  on loopback unless you have reviewed the exposure.
- Press **Ctrl+P** on Hosts to choose an [upstream proxy](docs/UPSTREAM.md)
  for SSH, SFTP and tunnels. Saved SOCKS5 and HTTP CONNECT profiles work with
  SSH jump hosts. A failed proxy connection stops the attempt.
- Use **Ctrl+G** or `sxt -test app` to [test a connection](docs/CONTROLS.md#test-a-connection)
  and see which stage failed. The test contacts the server and attempts login.
- SOCKS5 listeners now reject incompatible authentication methods and malformed
  requests, time out incomplete handshakes and close pending streams on stop.

Read the [upgrade and rollback notes](MIGRATION.md#from-320) before using a
required proxy. Older versions can bypass upstream settings.
[Watch the workspace tour](media/tour-full.gif?raw=true).

# SSH-X-Term 3.2.0

## Connection editor

- Press **e** to edit an imported connection. Use **Ctrl+P** to switch authentication,
  **Ctrl+K** to browse key files and **Ctrl+S** to save. The centered editor supports
  keyboard navigation, mouse input and terminal resizing.
- Review changes to a personal SSH alias before approving a private backup and update.
  SXT preserves surrounding directives and refuses ambiguous or stale edits. Passwords
  and passphrases stay in the system keyring. See [editing and recovery](docs/CONTROLS.md#edit-imported-profiles).

## Host verification and release checks

- Review an [unknown host key](docs/CONTROLS.md#unknown-host-keys) in the workspace.
  Verify the full fingerprint independently before trusting the key. SSH and SFTP retry
  after approval. Changed keys retain a separate confirmation and revoked keys stay blocked.
- Build standalone binaries with a patched Go toolchain and scan the source and all five
  executables for known vulnerabilities before publishing.

Upgrade through your existing package manager. No automatic migration runs.
See the [upgrade guide](MIGRATION.md) or [watch the workspace tour](media/tour-full.gif?raw=true).

# SSH-X-Term 3.1.1

This maintenance release updates the native SSH and terminal dependencies. Your
saved hosts, keyring entries, shortcuts and workspaces carry over from 3.1.0.

## Changes

- Update `golang.org/x/crypto` to v0.62.0 and `golang.org/x/term` to v0.49.0,
  together with `x/sys` v0.51.0 and `x/text` v0.45.0.
- Give the test certificates explicit user and host principals so the updated SSH
  library can sign them. SXT continues to verify host keys on each connection.

## Upgrade

Use your existing package manager or download the binary for your platform.
**Source builds now require Go 1.26 or newer.** To install with Go, run
`go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.1.1`.

Run `sxt --version` to verify the update. See the [upgrade guide](MIGRATION.md)
or [watch the workspace tour](media/tour-full.gif?raw=true).

# SSH-X-Term 3.1.0

This release improves credential clipboard expiry and makes the workspace tour easier
to read on phones. Upgrading from 3.0.0 keeps your profiles, keyring and preferences.

## Clipboard and security

- SXT checks the clipboard again before clearing an expired credential, so a newer copy
  made during the comparison is preserved. Each timed copy uses a fresh salt and a
  short-lived Argon2id verifier. The [clipboard settings](docs/CONTROLS.md#notifications)
  and 30-second default are unchanged.
- Release diagnostics now run without repository token permissions and log only selected
  release metadata.

## Workspace tour

- The README now loads a [static dashboard image](README.md#workspace-tour).
  Tap it to open the [20-second GIF](media/tour-mobile.gif?raw=true) or choose
  the [full GIF](media/tour-full.gif?raw=true) for all 13 chapters. The short
  tour stacks two shells and keeps the entire terminal in view.
- The [workspace reference](docs/WORKSPACE.md) collects the detailed shortcut tables
  and settings in one place.
- The [recording guide](docs/RECORDING.md) includes the chaptered video, playback checks
  and instructions for regenerating the GIFs.

## Upgrade

Use your existing package manager or install the Go command with
`go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.1.0`.
Run `sxt --version` to confirm the update. If you use v2, read the
[upgrade guide](MIGRATION.md) before switching.

# SSH-X-Term 3.0.0

Open a second shell beside the first, start an SFTP transfer, and check a tunnel without
leaving the terminal. The [workspace tour](media/tour.mp4) walks through these changes
with fictional hosts.

## Before upgrading

- Back up your SSH config, included files and SXT data. Run `sxt -i` to count profiles
  and `sxt -G alias` to check a connection offline. See the [upgrade guide](MIGRATION.md).
- Verify the host keys for the destination and each jump host independently. A changed
  key stops the connection until you review it.
- The Go install path now includes `/v3`. Install the command with
  `go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.0.0`.

## New features

- **SSH workspaces.** Open tabs with up to nine panes each. Press **F12** or **Ctrl+]**
  before workspace commands. Move panes with Vim keys and save layouts by profile ID.
  Restoring a layout opens fresh sessions.
- **Alternate logins.** Press **u** to choose a saved user or connect once over SSH or
  SFTP. Each saved login can have its own password in the system keyring.
- **Background SFTP.** Leave Files while a copy runs. Open **Q** to pause, resume or
  cancel a job. Press **Enter** to inspect paths and errors. Jobs end when SXT exits.
- **Tunnels.** Press **T** for live traffic across saved routes or **t** for one host.
  Plan a route using saved hosts and preview where connections arrive.
- **Bitwarden.** Configure separate CLI profiles and press **Ctrl+O** on the sign-in
  screen to start browser SSO.

## Interface and navigation

- Filter hosts by tags, favorites or pins. Switch between manual order, tag name and
  tag number without changing saved names.
- Choose a palette, reduce motion, disable the mouse or remap shortcuts in Settings.
  Press **F8** to review notifications after they disappear.
- Press **I** on an imported alias to inspect its SSH settings without connecting.
  Use **Tab** to review each jump host.
- Shell panes display RGB text and backgrounds. File panes hide optional columns as
  the terminal narrows so long names stay on one row.

## Security and connection behavior

- SXT reads existing SSH configuration without rewriting it. Profile edits and
  display preferences live in SXT-owned files.
- The native SSH client verifies and authenticates each hop separately. It supports
  OpenSSH user certificates and keyboard-interactive challenges on the same connection.
- Personal rules take precedence over shared defaults supplied with `-system-config`.
  See [SSH compatibility](docs/OPENSSH_COMPATIBILITY.md) for supported settings and limits.
- Listeners outside loopback require confirmation on every start. SXT skips their
  automatic startup. See the [listener rules](docs/TUNNELS.md#listener-approval-and-conflicts).
- SXT locks its local vault view after 15 minutes of inactivity and expires copied
  credentials after 30 seconds by default. Both timers are configurable. Authenticated
  shells and transfers can continue after a vault lock.
- Release builds produce a checksum manifest and request GitHub build attestations.
  Package jobs verify the manifest before distributing binaries.

## Bug fixes

- Screen scrolling keeps the cursor in place and respects applications that hide it.
- A background login prompt stays with the pane that requested it. Late connection
  results cannot take over a replacement pane.
- Reverse tunnel diagrams identify the remote listener and show the request direction.
  A dropped SSH transport releases the local listener.
- Transfer conflicts preserve existing destinations. If cleanup cannot be confirmed,
  the queue shows **Review** and identifies the staging file to check before retrying.

## Known limits

SXT implements a subset of OpenSSH configuration. It does not automatically merge system
policy, execute proxy commands or directly access hardware security keys.

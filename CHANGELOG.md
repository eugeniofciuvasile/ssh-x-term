# SSH-X-Term 3.0.0

This major release brings host management, tiled SSH sessions, file transfers and tunnel
monitoring into one terminal workspace.

## Before upgrading

- Back up your SSH config, included files and SXT data. Run `sxt -i` and inspect representative
  aliases offline with `sxt -G alias`. SXT imports SSH configuration read-only by default.
- Provision trusted host keys for each SSH endpoint and jump host. A changed key stops the
  connection until you verify it independently. Do not approve unexpected changes.
- The Go install path now includes `/v3`. Install the command with
  `go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.0.0`.
- Press **F12** or **Ctrl+]** before workspace commands. To forward the prefix itself, press it
  twice. Remap or disable the alternate prefix in Settings if another tool uses F12.
- **T** opens the system overview. Lowercase **t** manages one profile's tunnels.

- Listeners outside loopback now need confirmation on each start. SXT skips their
  auto-start requests. Review the [listener rules](docs/TUNNELS.md#listener-approval-and-conflicts).
- SXT locks its local vault view after 15 minutes of inactivity by default. Clipboard
  expiry for copied credentials defaults to 30 seconds. Both preferences are configurable.
  Existing authenticated sessions and transfers can continue after locking.

## Highlights

- Inspect resolved SSH settings and each jump host offline with **I**. Apply optional
  shared defaults with `-system-config`. Resolve SSH tags and explicit global host keys.
- Render RGB terminal output, track cursor visibility and preserve the cursor during screen
  scrolling. Watch the [recorded workspace tour](media/tour.mp4) for a walkthrough.
- Organize imported and local profiles with tags, favorites, pins, search and manual ordering.
- Work in tabs with up to nine panes apiece. Move panes with Vim keys and save layouts by
  profile ID.
- Use native SSH with jump hosts, OpenSSH user certificates, verified host keys and local keyring
  support. Complete keyboard-interactive challenges on each hop.
- Press **u** for alternate local logins, separate optional passwords and one-time SSH or SFTP.
- Configure per-account Bitwarden CLI profiles and use **Ctrl+O** for browser SSO at sign-in.
- Browse local and remote files, queue SFTP copies, pause or cancel work and inspect errors.
  Open a transfer with **Enter** to review paths and any uncertain staging cleanup.
- Plan forwarding routes from saved hosts and watch measured traffic in the animated dashboard.
- Choose a palette, configure keyboard shortcuts and mouse input, and review notifications.
- Release builds produce a checksum manifest and request GitHub build attestations. Package jobs
  verify the release manifest before distributing the binaries.

## Compatibility

SXT implements a subset of OpenSSH configuration. System-wide SSH policy is not automatically
merged. Executable proxy directives and direct hardware-key access
remain unsupported. Check the compatibility guide before rollout. Saved layouts open fresh SSH
sessions. Transfer jobs exist only for the lifetime of the running application.

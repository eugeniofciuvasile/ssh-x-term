# Upgrade to SSH-X-Term 3.3.0

Read [native SSH compatibility](docs/OPENSSH_COMPATIBILITY.md) and the
[release notes](CHANGELOG.md) before upgrading. Keep the current executable available
until the new version has passed your own connection checks.

## From 3.2.0

Upgrade through your existing channel and confirm `sxt --version` reports
`v3.3.0`. Existing SSH profiles need no migration. Press **T** to review
saved routes. Listener recovery and proxy credentials are opt-in.

**Before rolling back**, stop protected listeners. Version 3.2.0 refuses to
start restricted routes. Avoid editing those routes with an older client.
Older clients ignore [upstream assignments](docs/UPSTREAM.md) and can connect
directly. If a proxy is mandatory, enforce that policy independently before
using an earlier version. Keep a private backup of `upstreams-v1.json` with
your SXT settings. Its credential references require the original keyring.

## From 3.1.x

No automatic migration is required. Press **e** to [edit an imported host](docs/CONTROLS.md#edit-imported-profiles).
Review the proposed changes before allowing SXT to back up and replace your personal SSH config.
Other SSH clients share that file. Passwords and passphrases stay in the system keyring.
Changing the destination or user can require entering credentials for that login again.

On first connection, independently verify the [host fingerprint](docs/CONTROLS.md#unknown-host-keys)
before accepting a new key. Existing trust records and profile pins remain in effect.
Source users should install the latest security patch for their supported Go release.

### Build requirement introduced in 3.1.1

Upgrade through the same package channel. No changes to profiles, SSH configuration,
stored credentials or shortcuts are required. Building from source or using `go install`
requires Go 1.26 or newer. Prebuilt binaries do not require a separate Go installation.

## From 3.0.0

Install 3.3.0 using the same channel, restart SXT and check `sxt --version`.
No profile migration or keyring changes are required. The clipboard timeout setting
is preserved. Expiring copies now use a fresh, temporary comparison value and SXT
checks for newer clipboard contents again before clearing.

## Protect existing data

1. Close old SXT instances before changing versions. Keep a private backup of
   `~/.ssh/config`, any included configuration files, `~/.ssh/known_hosts` and
   `~/.config/ssh-x-term/`. Protect vault caches and logs as sensitive data.
2. Keep the same OS account and keyring. Existing SXT IDs link imported connections to
   stored credentials. A configuration backup by itself does not restore keyring entries.
3. Run `sxt --version` and `sxt -i`. The latter reads the profile count without migrating
   source files. Use `sxt -G alias` and `sxt -G user@alias` to check user, port, identity
   paths and jumps. The output may contain private hostnames and file paths.
4. Verify the destination key and each jump host independently. Test one non-production
   shell, SFTP directory and forwarding rule before rolling out more widely.

## Commands and shortcuts from v2

| In v2 | In v3 |
| --- | --- |
| `sxt -i` runs initialization and migration | Counts local profiles without writing to SSH configuration. You can start SXT directly. |
| `sxt -l` and `sxt -c ID` require initialization | Both work on first use. The picker filters while you type. |
| SXT tries to launch inside tmux | The workspace runs directly. Use **o** on Hosts to change the new-window default. |
| **s** opens the two-pane file manager | Files uses its own authenticated SFTP connection. **/** filters locally and **Ctrl+F** starts a recursive search while filtering. |
| **Enter** in the tunnel form | Advances through fields and submits on Save. **Ctrl+S** saves from any field. |
| `go install github.com/eugeniofciuvasile/ssh-x-term/cmd/sxt@latest` | Use `go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.3.0`. |

## What changes from v2

- **Storage.** SXT reads existing SSH aliases, legacy SXT metadata and the older
  `ssh-x-term.json` file. New local profiles and per-ID overrides live in
  `profiles.json`. Removing an imported profile hides it in SXT. That action does
  not remove its SSH alias from other clients. Earlier writers may have rewritten
  SSH configuration during save or migration.
- **Labels.** The tag catalog in `tags-v1.json` is separate from display names.
  Bracketed text in existing names stays literal. Press **#** to manage tags and
  **r** on Hosts to rename.
- **Verification.** Use **H** on Hosts to review a profile fingerprint. After a
  mismatch, **r** in the failed pane opens review for eligible personal records.
  See [changed host keys](docs/CONTROLS.md#changed-host-keys).
- **Account selection.** Local profiles open first by default. **b** opens Bitwarden.
  **B** configures an isolated account. Keep using the external CLI option to reuse
  its existing state. Check your account and server before entering a password.
- **Keyboard.** **Esc** in a live pane reaches the remote application. Use **F12**
  then **h** to return to Hosts. **F12** then **x** disconnects the current pane.
  **T** opens the overview and **t** opens the selected tunnel manager.
- **Go users.** The versioned module is `github.com/eugeniofciuvasile/ssh-x-term/v3`.
  Update tool installation commands and any imports of `pkg/sshutil`. The installed
  command remains `sxt`. Check for an older binary earlier on PATH.

## Roll back

Stop or complete transfers and close SXT. Launch the last trusted binary. Review changes
before restoring any backup. Older versions can write to SSH config and may ignore v3
overrides, tags, account selections and layouts. Keep those files for a later upgrade.
Restoring a previous binary cannot undo remote file operations or vault edits.

For the original JSON migration procedure, see the
[historical v2 guide](https://github.com/eugeniofciuvasile/ssh-x-term/blob/v2.1.4/MIGRATION.md).

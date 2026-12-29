# Settings, input and recovery

Open Settings from Hosts with **,** or **?** → **Settings**. Changes are a draft until **Enter**
saves them. **Esc** discards the preview. The app writes `~/.config/ssh-x-term/settings.json`
privately and checks for concurrent edits. If another instance has changed it, restart before
saving again. Direct **o** and **Ctrl+T** changes on Hosts save immediately.

## Inspect SSH settings

Select an imported SSH alias and press **I** or choose **Inspect SSH settings** from
**?**. The report uses the same resolved fields as `sxt -G alias`. Check the destination,
user, port and any **blocked** or **ignored** rows before connecting. A blocked option
prevents the connection. Ignored options have no effect on the native client.

- **Tab** and **Shift+Tab** cycle between the destination and each gateway.
- Use **↑↓**, **j/k**, the mouse wheel, **PgUp/PgDn** or **Home/End** to scroll.
- **Esc** returns to the selected host. Remap **I** under Settings → Shortcuts.

The report uses the current inventory snapshot. It never dials a host or reads credentials.
The `passwordauthentication` row shows whether the configured policy allows password
authentication. The value stays the same when you save or forget a password.
Hostnames and identity file paths may be sensitive. Review screenshots before sharing them.
The SSH `tag` row belongs to SSH configuration matching. **#** manages SXT categories separately.

## Test a connection

Choose a saved host and press **Ctrl+G** or select **Test SSH connection** from **?**.
Review the destination, upstream and jump hosts. **Esc** returns to Hosts without dialing.
**Enter** starts a real login attempt. It can trigger MFA, server audit records and failed
login limits. Use **I** or `sxt -G alias` for offline inspection.

The test uses the same native transport, proxy, host verification and login settings as
the selected connection. No shell, SFTP session or saved tunnel starts. After login SXT
closes the transport, including its private jumps. A pass establishes that authentication
worked. It cannot establish that the account may open a particular subsystem or forward.

- **Esc** cancels a running test, including a masked login prompt. **Esc** again closes
  the result. A canceled or expired prompt cannot respond to a later test.
- **↑↓**, **j/k**, **PgUp/PgDn**, **Home/End** or the mouse wheel scroll the timeline.
  Timings are wall time per stage. They include connection retries and time spent
  answering prompts. On wider screens each bar is relative to the longest stage.
- **r** reopens the preview. Only another explicit confirmation starts a new test.
- **y** copies the completed report. It contains fixed stage descriptions, jump numbers,
  timings, status and recovery advice. It omits hostnames, usernames, addresses, paths,
  fingerprints, passwords, server messages and challenge responses. The initial local
  preview and authentication cards can show sensitive details. Avoid sharing screenshots
  of those screens.

### Read the result

| Stage | What to check if it fails |
| --- | --- |
| Settings or SSH policy | Review **I** for blocked options and conflicting upstream assignments. |
| Trust files | Check the trust store and profile fingerprint settings. |
| Local DNS or Proxy DNS requested | Check the first destination and [DNS choice](UPSTREAM.md#routing-and-dns). |
| Proxy TCP, TLS or keyring | Check the proxy endpoint, its certificate or the local keyring. |
| SOCKS5 or HTTP CONNECT | Confirm the proxy login method and destination permission. |
| SSH TCP or Jump channel | Check reachability from the computer or preceding jump, respectively. |
| SSH handshake | Check whether the endpoint speaks SSH and supports compatible algorithms. |
| Host key | Verify the fingerprint independently. A test never accepts or replaces a key. |
| SSH login | Review the username, SSH agent, key and required authentication factors. |

A proxy DNS request reports the routing choice. Resolution by the proxy is included in
proxy negotiation. Direct name resolution is part of TCP setup. A gateway resolves
subsequent hostnames while opening the next jump channel.

### Scripted checks

```sh
sxt -test app
sxt -test reader@app
sxt -test -c saved-profile-id
```

The CLI starts immediately, uses available credentials and never asks for SSH challenge
answers on stdin. The OS keyring or agent can still require approval. Use the workspace
for interactive login. The command exits with **0** on success, **1** on failure and
**2** for invalid usage. **Ctrl+C** cancels the test. The test flag cannot be combined
with **-G**. For an alternate alias file, use `sxt -F path/to/config -test app`.

## Edit imported profiles

Select a connection on Hosts and press **e**, or choose **Edit connection**
from **?**.

1. Use **Tab**, **Shift+Tab**, **↑↓** or click a field. **Ctrl+U** clears it.
   **Ctrl+P** switches between password and key file, clears the typed authentication
   secret and moves to the relevant field. In key mode press **Ctrl+K** or click Browse.
   Type to filter filenames, then choose with **↑↓** and **Enter** or click a row.
   **Esc** returns to the form without changing the path. You can also type a path directly.
2. Enter a replacement password, key passphrase or sudo password in the masked field.
   Blank keeps any matching saved credential. SXT does not load saved secrets into this form.
3. Press **Ctrl+S** from a field or **Enter** on Save. Credential-only changes use the
   system keyring. A display name stays local to SXT. Neither requires an SSH file write.
4. For a file change, review the alias, old and new values and affected file. Press
   **Shift+Y** or click **Back up and apply**. The initial selection is **Back**.
   Use **Tab** or **←→** and **Enter** to choose. **Esc** returns to the draft, then
   **Esc** in the form discards it.
5. Check the result with **I**. **F8** shows the backup path. To undo, close SXT and compare
   the private `~/.config/ssh-x-term/backups/ssh-config-*` copy against `~/.ssh/config`.
   Restore the affected block only, preserving any later edits. Backups contain the entire
   original config. Keep them private. They do not restore keyring entries or display labels.

The editor updates `HostName`, `User`, `Port` and `IdentityFile` for one literal Host block
in the personal config. Other clients and routes using that alias will see those changes.
The alias itself stays fixed. The SXT authentication choice uses a `#sxt:use_password`
comment and respects SSH authentication restrictions. SXT uses `#sxt:scope_login` and
`#sxt:scope_key` comments to keep previous credentials separate after a change of destination,
user or key path. No private key material or passwords are added to the file.

Edit shared, repeated, included or multi-word rules, complex identity lists, symlinked files
and legacy JSON endpoints at their source. A conflicting SSH rule, an external file change
or a failed backup stops the save. Reload after external edits. Editing your login does
not fix a [changed server key](#changed-host-keys).

## Alternate logins

Press **u** on a local host. Type a username for one connection or use **↑↓** in the
username field to select a saved login. **Tab** switches between username and optional
password. **Enter** opens SSH and **Ctrl+F** opens SFTP. **Esc** returns to Hosts.
A password you type takes priority for this connection.

**Ctrl+S** saves a login. SXT keeps the username, resolved endpoint, host key alias and
an optional keyring reference in `profiles.json`. The system keyring stores the password.
Leaving the password blank preserves an existing entry. **Ctrl+D** in the username field
followed by **y** removes the selected login and its password. Removing or hiding its
parent profile also removes these alternate logins.

Typing a name alone never selects a saved password. Alternate logins skip the parent
password, key passphrase, sudo password and automatic tunnels. They stay inside SXT and
cannot be restored from a layout. SSH aliases still use the configured agent, identity
files and user-specific Match rules. A changed endpoint or host key alias requires
recreating the saved login. Bitwarden accounts use their own entries.

## SSH authentication

Check the jump host or destination on the card before answering. **Enter** advances
through each question and **Esc** cancels the connection. For background panes, focus
the pane to answer within two minutes. Server challenges always use masked input.
See the [native SSH guide](OPENSSH_COMPATIBILITY.md) for method order and limits.

## General

Move with ↑ and ↓. Use ← and → to cycle choices. On a wide terminal click a palette to preview
it. **r** resets the current section. **Tab** switches between General and Shortcuts. The
general options cover palette, launch destination, startup provider, reduced motion, glyphs,
mouse, notifications and popup duration. See [appearance](../COLOR_SUPPORT.md).

A minimal settings example uses version 1. Absent fields receive defaults. This example starts
locally, leaves mouse selection to the terminal and maps the Files action on Hosts to z.

```json
{
  "version": 1,
  "theme": "Lagoon",
  "startup": "local",
  "new_window": false,
  "reduced_motion": false,
  "glyphs": "safe",
  "mouse": false,
  "notifications": "errors",
  "popup_seconds": 5,
  "vault_idle_minutes": 15,
  "credential_clipboard_seconds": 30,
  "shortcuts": {"hosts.files": "z"}
}
```

Prefer editing in the UI. The settings file contains no credentials. `startup` accepts `local`
or `bitwarden`. `notifications` accepts `all`, `errors` or `history`. The latter keeps the inbox
and suppresses automatic cards.

## Bitwarden accounts

**B** on Hosts opens Bitwarden account setup. You can also use
**, → Bitwarden account → Enter**, click **B Setup** on wide screens, or search for
**Reconfigure Bitwarden** in the action palette. The account selection saves separately from
General settings. It is independent of the **Start with** preference.

1. Enter your HTTPS vault server. A blank server selects US cloud. Use
   `https://vault.bitwarden.eu` for EU cloud. Confirm a self-hosted URL with your administrator.
2. Enter the account email. Use **Tab** to select **Save profile** and press **Enter**, or press
   **Ctrl+S** from an input. **Esc** cancels. Saving from an open vault returns to local hosts.
   Existing SSH sessions keep running.
3. Press **b** on Hosts to open the selected vault. Verify the server and email shown before
   entering credentials. **Ctrl+R** opens account setup during login, unlock, organization
   selection or collection selection. **Save & connect** restarts authentication. Canceling this
   flow returns to Hosts.
4. To return to the CLI environment you already use outside SXT, open **B** on Hosts and select
   **Use existing CLI**. Open the vault again with **b**.

Without a saved account, SXT uses the existing CLI configuration. If that CLI is signed out, the
in-app login flow configures an isolated SXT profile. The selection in
`~/.config/ssh-x-term/bitwarden.json` contains the server URL and email. Each configured server
and email pair has a separate [Bitwarden CLI data directory](https://bitwarden.com/help/cli/)
under `~/.config/ssh-x-term/bw/`. The CLI manages its own cached vault data there. Treat these
directories as sensitive. SXT keeps local vault preferences, host fingerprints, tag assignments
and workspace references separate for configured accounts.

Switching away cancels pending requests and releases the active adapter. It does not erase the
CLI cache, lock the CLI, sign out other applications or close SSH shells, tunnels and transfers.
In-app sign-in supports a master password and an optional six-digit authenticator code.
SXT sends the code to the CLI prompt on standard input and never retries with a code on
the command line.

### Browser SSO

With a configured SXT account, press **Ctrl+O** on the Bitwarden sign-in card to run
[`bw login --sso`](https://bitwarden.com/help/cli/) in that account's CLI directory.
Complete the organization's sign-in in your browser. SXT checks the returned server
and email before showing the vault unlock prompt. You still need a CLI-compatible
unlock method with a master password. Browser approval alone never loads vault items.

**Esc** stops the pending CLI request. Close the browser tab yourself if it remains open.
The browser step times out after three minutes and the configured vault idle lock can
end it earlier. A canceled sign-in may have updated the CLI cache. For environments
without a local browser, email codes or other challenges, sign in with the external CLI
before opening SXT and select **Use existing CLI**.

### Vault idle lock

Press **L** on Bitwarden Hosts or choose **Lock Bitwarden in SXT** from Actions.
By default the vault also locks after 15 minutes without keyboard input, clicks or scrolling.
Animations, background output and pointer movement do not reset this timer. Settings →
**Vault idle lock** offers Off, 1, 5, 15, 30 and 60 minutes.

Locking clears the adapter's session and cached items, dismisses credential prompts and
returns to local Hosts. Unsaved vault edits are discarded. Submitted writes are allowed
to finish. A subsequent vault open requires an unlock in this SXT process, even with an
inherited CLI session. This is a local application lock. It does not erase the CLI cache,
invalidate sessions in other programs, or replace a workstation screen lock. Existing
authenticated terminals, active listeners and queued transfers can continue running.

## Host tags

Select a connection on Hosts. Click **Tags**, press **#** or search for Tags in the action
palette. The table shows the primary category and its number, with a count for additional tags.
The Details card lists the assigned names. Two profiles can have identical display names and
different tags.

| Control in Tags | Action |
| --- | --- |
| ↑ / ↓ or j / k | Select a category. Home and End jump to the ends. |
| Space or click the checkbox | Assign or remove a tag for this connection. The first assignment becomes primary. |
| p | Make the selected tag primary, assigning it if necessary. A star marks the primary. |
| n | Create a tag and assign it to the selected host. |
| r | Rename a category across all profiles that use it. |
| K / J | Change the category number by moving the label up or down. |
| d | Delete an unused category. Assigned tags must first be removed from their profiles. |
| Enter or s | **Save & back** saves the draft and returns to Hosts with the existing filter. While typing a name, Enter accepts the text and returns to the tag list. |
| f | **Save & filter** saves the draft and filters Hosts by the selected category. Secondary tags also match. On the active category this becomes **Save & clear filter**. |
| Esc | Cancel text input or discard the draft. On Hosts, clear search and category filters one at a time. |

Click **Sort** or press uppercase **O** on Hosts to cycle through **Manual**, **Tag #** and
**Tag A–Z**. The first tag assigned to a host determines its group. Within each group, pinned
hosts come first and manual ranks are preserved. Untagged profiles follow the named groups.
Return to Manual and clear filters before using K or J to reorder individual hosts.

Category numbers start at 1 and follow the catalog order. Moving categories changes their
numbers across all profiles. The editor counts hosts in the current provider list. **/**
searches every assigned name in Hosts and the compact picker includes tags in its regular text
search.

The device-local catalog and view order live in `~/.config/ssh-x-term/tags-v1.json`. Assignments
use the provider and profile ID. Renaming a connection preserves its tags. SXT never parses
brackets in display names or rewrites SSH config to assign tags. Tag changes never modify
Bitwarden items. If another instance updates the catalog, restart before saving again.

## Notifications

Cards appear in the lower-right corner, directly above the panel border and command bar. Tiny
windows without room for a card still retain history. A newer message replaces the visible card.
Opening the inbox preserves the underlying screen and pauses input to it.

| Action | Management screens | Live embedded shell |
| --- | --- | --- |
| History | F8 or click Inbox | F12 then i |
| Copy visible or latest message | F9 | F12 then y |
| Dismiss a card | Click × or wait for expiry | Same |
| Inspect a card | Click its body | Same |

Inside history, use arrows or the wheel, Enter for details, y or F9 to copy, Esc to return and D
to clear all entries. Long details scroll with ↑, ↓, Page Up and Page Down. F8 closes the inbox
directly. The history contains at most 50 messages and disappears on exit. Text is cleaned of
terminal controls and common labeled secrets are masked. Hostnames, user names and paths can
still appear. Check the content before sharing it. Clipboard access requires an available
operating-system provider. SXT gives feedback if the provider fails.

The credentials dialog has a separate **c** copy action. Revealed passwords hide after ten
seconds. Settings → **Credential clipboard** controls expiry of login passwords, sudo
passwords and key passphrases copied from Hosts or the dialog. The default is 30 seconds.
Other choices are Off, 15, 60 and 120 seconds. With expiry enabled SXT also attempts to
clear the current credential on a local vault lock or normal exit.

SXT compares the clipboard with a temporary, independently salted verifier. It reads
the clipboard again before clearing it to preserve text copied during the comparison.
If a clipboard operation fails, check the clipboard and clear the credential manually.
These checks are best effort. Reading and clearing are separate OS operations and cannot
erase clipboard history, remote selections or synchronized copies.
Ordinary message copies, packet samples and selected terminal text have no expiry timer.

Keep credentials and packet samples out of support messages.

## Unknown host keys

SXT stops the first handshake and shows **Unknown SSH host** for eligible
workspace connections. Compare the entire SHA256 fingerprint and algorithm with a trusted
server console or administrator. Confirm the host, port and effective record. A jump host
can be the first endpoint. One `HostKeyAlias` can cover multiple connections.

- **Cancel** has initial focus. **Esc** or **n** declines. Press **r** in a
  failed pane or select the error in **F8** and press **r** to review again.
- After verification, press **Shift+Y**, click the trust button or select it with
  **Tab** or **→** and press **Enter**. SXT saves the presented key under a hashed name
  in `~/.ssh/known_hosts`. An existing file gets a private `known_hosts.sxt-backup-*`
  copy. A missing file is created only after approval. If the file has changed, reconnect
  and review the current key.
- The active shell or Files dialog retries with strict verification. After approval in
  history or Tunnels, reconnect or start the tunnel manually.

This dialog applies to ordinary public keys in the default personal trust store.
Batch mode, explicit `StrictHostKeyChecking yes`, custom or mixed trust files and unsafe
paths do not offer first-use approval. CLI connections never save keys. SXT never accepts
a key silently. A revoked key or a mismatch with an approved profile fingerprint cannot
be accepted through this dialog. See [OpenSSH host verification](https://man.openbsd.org/ssh.1#VERIFYING_HOST_KEYS).

## Changed host keys

A changed host key can indicate a server rebuild, a planned rotation or interception. SXT stops
the handshake. If you did not expect a change, cancel and contact the server owner.

1. Press **r** on the failed embedded shell pane. For SFTP or tunnels, open **F8**, select the
   error and press **r**. In a shell, **F12** then **i** opens the same history.
2. Check the endpoint, the effective trust record, the algorithm and the saved and presented
   SHA256 fingerprints. A jump host may be the endpoint that failed. Updating a shared
   `HostKeyAlias` affects every connection that uses that record.
3. Verify the **entire** presented fingerprint through an independent trusted channel such as
   the server console or your administrator. See
   [OpenSSH host key verification](https://man.openbsd.org/ssh.1#VERIFYING_HOST_KEYS). If you
   cannot verify it, press **Esc**.
4. Paste the trusted full fingerprint including `SHA256:`, or after comparing it in full, type
   its last eight characters. Press **Enter**. A review opened from a failed pane retries that
   pane with strict verification. A review opened from history saves the key and leaves
   reconnection to you.

SXT first tries to negotiate a key type already saved for the destination. If that key changed,
**Save and retry** replaces just the matching public key. If the server offers a different type
and exactly one ordinary record identifies this host, **Add and retry** adds the independently
verified key alongside the previous one. The review shows both algorithms and the intended
change. The previous key remains trusted when adding another type. If it has been retired, ask
your administrator to review that record.

Review is limited to the default personal `~/.ssh/known_hosts`. SXT can update exact and hashed
entries, including nonstandard ports. It keeps all other records, comments and host hashes. SXT
creates a private `known_hosts.sxt-backup-*` in the same directory and records its path in
history. If the file changed during review, reconnect and review the current record.

Revoked keys, certificates, wildcard or multi-host records, ambiguous matches,
symlinks and custom trust files require manual administration. Direct CLI connections never edit
trust records.

## Profile fingerprint

Highlight a connection on Hosts and press **H** or use **?** → **Host key verification**. The
default method is Known hosts. To require a specific server identity for this profile, cycle
with **Tab** or **← / →** to the correct algorithm, then paste the full `SHA256:` fingerprint
obtained from a trusted source. **Enter** reviews the change and **y** confirms it. **Esc**
cancels. Select Known hosts again to remove a saved fingerprint.

The fingerprint is stored on this device in `~/.config/ssh-x-term/host-keys-v1.json`. It applies
to future SSH, Files and tunnel connections. It is scoped by provider, profile ID, endpoint,
port and host key alias. A matching fingerprint can establish identity without a matching
personal known_hosts record. A mismatched fingerprint always fails, even when known_hosts would
accept the server. Revoked keys remain blocked. Custom UserKnownHostsFile settings require
standard verification. Each jump is verified independently.

SXT never sends this preference to Bitwarden and never changes SSH configuration or known_hosts
when saving it. Review an edited destination with **H** before reconnecting. If a key has
changed unexpectedly, do not approve the fingerprint from the failed connection alone.

## Shell navigation in tmux

Press **F12**, release it, then press **h** to return to Hosts without closing the shell.
**Space** resumes it. **Ctrl+]** remains available. Press **h** directly in a closed or failed
pane, or click the **Hosts** footer action. A live shell receives ordinary text, including
**h**.

In **Settings → Shortcuts**, press **End** to select **Terminal / Alternate prefix**. Press
**Space**, then a function key from F1–F7 or F10–F12 to bind it, or Delete to turn it off. Save
with Enter. Press the alternate prefix twice to send the function key to the remote application.
Keep that key free of other shell actions if you need to forward it.

## Tunnel overview

Press **T** for [Network Center](TUNNELS.md#network-center) or **t** for one SSH profile.
Use **1–5** for the overview, fixed tunnels, proxies, gateways and activity.
Press **g** to open the icon view. **Settings → Route style** also offers
3D models that you can rotate with **[** and **]**.
Use **r** to plan a route, **Ctrl+R** to reopen the picker within an editor and **Ctrl+S**
to save. See [routes, direction and live graphs](TUNNELS.md).

## Workspace commands

Press **Ctrl+]** or **F12** once for a single action. Press **?** after the prefix to see the
workspace key guide. Press **m** after the prefix to stay in **TILES** mode for repeated
changes. **Enter** or **Esc** leaves tile mode. A live remote Vim session receives ordinary
typing whenever SXT is outside its local action modes.

- **h j k l** move left, down, up and right. Arrow keys do the same in tile mode. **H J K L**
  exchange pane positions and follow the moved session. **Tab** and **Shift+Tab** cycle through
  panes, including hidden ones.
- **|** arranges columns, **-** arranges rows, **=** balances a grid. **v** or **s** picks a
  host and adds a pane after the current one, arranging the tab in columns or rows. A tab has a
  limit of nine panes. When the requested layout cannot fit, SXT uses a more compact grid or
  shows only the focused pane. Use **z** to zoom or unzoom.
- **p** lists all panes, including those in other tabs. Use **j / k** or the wheel to select.
  **Enter** or a click jumps to that pane. **s** exchanges the selected pane with the focused
  one. **J** brings the selection into this tab. The last pane leaving a tab removes the empty
  tab.
- **t** opens a new tab picker. **r** picks a replacement and moves the original shell to its
  own tab. **Esc** cancels either picker before connection. **d** detaches a pane. These actions
  preserve existing sessions and do not launch external windows.
- **1–9** select tab positions. **gt** and **gT** cycle forward and backward. **<** and **>**
  reorder the tab. Click a tab, an individual pane or its title to focus it.

### Command line

After the prefix, or while in tile mode, press **:**, type the command and press **Enter**.
**Esc** cancels editing. **Ctrl+U** clears the line. Commands operate on SXT locally. Pane IDs
appear as **#1**, **#2** and so on. They remain stable for the lifetime of a pane. Tab numbers
change with tab order. The examples below include the initial colon.

| Command | Result |
| --- | --- |
| `:ls`, `:tabs` | Open the pane list with IDs and current status |
| `:pane 4`, `:buffer 4` | Focus pane #4 wherever it currently lives |
| `:swap 4` | Exchange places with pane #4, including across tabs |
| `:join 4` | Move pane #4 into the current tab |
| `:move 2` | Move the current pane into tab 2 |
| `:tab 12`, `:12` | Select tab position 12 |
| `:tabnext`, `:tabprevious` | Switch to the next or previous tab |
| `:tabmove 2` | Move this tab to position 2 |
| `:tabnew`, `:replace` | Choose a host for a new tab or replacement pane |
| `:vsplit`, `:split` | Choose another host for columns or rows |
| `:columns`, `:rows`, `:grid` | Reorganize existing panes without reconnecting |
| `:zoom`, `:detach` | Toggle zoom or detach the focused pane |
| `:tiles`, `:hosts`, `:workspaces`, `:help` | Enter tile mode or open a workspace screen |
| `:close`, `:q` | Disconnect the focused pane. Use the prefix followed by h to leave it running instead. |

Saved workspaces include pane order, layout and focus. Restoring opens new sessions with fresh
IDs. Prefix actions are customizable in Settings. Tile mode motions and the command names stay
fixed.

## Pointer behavior

| Surface | Interaction |
| --- | --- |
| Hosts | Hover to preview a row highlight. Click to select, double-click to connect. Scroll to move the selection. Click the star or pin column to toggle its status. The scope tabs, Tags, Sort, Search, Settings and source switch are clickable. |
| Files | Click a pane or row to focus it, double-click a folder to enter and scroll to navigate. Use the footer for transfer actions. |
| Shells | Click a tab or pane to focus it. Drag to select text. The wheel scrolls terminal history. |
| Tunnels | Click a row to select, double-click to inspect its route and use the graph arrows or wheel to change tunnels. |
| Dialogs | Click action rows, palette entries, shortcut rows and editable connection or tunnel fields. Save or cancel with the labeled controls. |
| Queue and inbox | Click a job to select it or a message to inspect it. Use the wheel for navigation. |

Mouse support uses terminal reporting. The terminal emulator controls the actual pointer shape.
Disable **Mouse** and save to release reporting immediately and on the next launch. Keyboard
controls remain available. The quick picker and direct SSH mode do not enable workspace mouse
tracking.

## Custom shortcuts

Choose **Shortcuts**, highlight an action and press Space or click its row. Press the new key
once. Esc cancels capture, Backspace restores one default, and **r** resets the shortcut
section. Save with Enter. The editor accepts printable ASCII keys and F1–F7 or F10–F12 that are
available in that context. Use the [binding registry](../internal/ui/shortcuts.go) for exact
IDs.

Bindings are scoped to Hosts, Files, Tunnels, Topology, transfers or the shell prefix. Rebinding
a host shortcut does not change text entry or remote commands. Navigation, confirmation, the
workspace prefix, Settings access, notification function keys and sensitive copy actions have
reserved controls. F8 and F9 are passed to remote applications inside an active shell. Some
terminal emulators intercept function keys. Use the mouse or the command palette if necessary.

## Transfer recovery

Open **Q** from Hosts or Files. Select a transfer and press **Enter** or double-click its
row. Use **↑↓**, **j/k**, **PgUp/PgDn**, **Home/End** or the mouse wheel to inspect
the paths, byte count and any error. **Esc** returns to the queue. Press **F8** to
review recent errors in notification history.

- **Conflict** means the destination already exists. Check its contents before choosing
  another name or directory. SXT will not request an overwrite.
- **Review** means that SXT could not confirm publication or cleanup. This warning takes
  precedence over a cancellation. A lost connection can leave a hidden `.sxt-*.part`
  file, or the destination may already be complete if the final response was lost.
- **Canceled** means the worker stopped without a reported cleanup problem. Previously
  completed files in a directory transfer remain in place.

Before closing SXT, record the affected endpoint and paths privately. Reconnect in Files,
inspect the destination and check the exact staging path in the report. Remove a temporary
file only after confirming that it is abandoned and belongs to this copy. A fresh transfer
starts from the beginning and never clears old staging files automatically. Queue details
and inbox history are held in memory.

## Cancel, pause and exit

| Operation | Control and behavior |
| --- | --- |
| Connecting a shell or SFTP browser | Esc or Ctrl+C closes the pending pane or browser. A late reply cannot reopen it. |
| SSH authentication or login form | Esc discards the current prompt. A live shell receives literal Escape. |
| Bitwarden status, login, unlock or collection listing | Esc cancels the pending CLI request and returns to local hosts. It does not undo a change already applied by the provider. |
| Directory navigation or search | Esc cancels the pending navigation or clears search. Late directory results are ignored. |
| Transfer | Q opens the queue. Press p or Space to pause or resume and c to cancel. A paused worker can be canceled directly. The current I/O call may need to finish. |
| Tunnel | Space toggles a listener or stops a pending start. f freezes the visualization only. |
| Writes, rename and deletion | Cancel at the form or confirmation before submitting. There is no general rollback for a completed local or remote write. |
| Quit | q on Hosts checks for transfers and open tabs. Complete or cancel transfers first. Confirm closing live tabs with y. |

Closing Files releases its client after the last queued copy finishes. Partial regular files use
temporary names. Cancellation can leave directories and previously completed files. Pausing does
not survive process exit or a lost transport. Saved layouts open fresh connections and never
replay commands.

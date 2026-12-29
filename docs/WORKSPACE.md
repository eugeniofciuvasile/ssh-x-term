# Workspace reference

[Back to SSH-X-Term](../README.md) · [Settings and recovery](CONTROLS.md) · [Tunnels](TUNNELS.md)

## Keyboard and pointer controls

### Workspace and appearance

SXT opens local hosts by default. Press **,** on Hosts to open **Settings** or find Settings
with **Ctrl+K**. The General card previews changes immediately. Tab switches between General and
Shortcuts. Use ↑ / ↓ to choose a setting, ← / → to change it, Enter to save, or Esc to discard
the preview. Press **r** to preview factory defaults.

| Preference | Choices |
| --- | --- |
| Theme | 20 palettes with live color swatches |
| Open connections | In-app tab or new window for local profiles |
| Start with | Local or Bitwarden |
| Bitwarden account | Change server or email, or restore the existing CLI. Saves separately. |
| Motion | On or reduced |
| Glyphs | Safe, Unicode or plain |
| Mouse | Enable pointer tracking or leave selection and scrolling to the terminal |
| Notifications | All popups, errors only, or history only |
| Popup duration | 3, 5, 8 or 12 seconds |
| Vault idle lock | Off, 1, 5, 15, 30 or 60 minutes. Defaults to 15. |
| Credential clipboard | Off, 15, 30, 60 or 120 seconds. Defaults to 30. |

The dark palettes are Lagoon, Dusk, Ember, Glacier, Matcha, Orchid, Carbon, Cobalt, Cherry,
Amber, Abyss, Terminal and Tide. The light palettes are Paper, Porcelain, Sand, Mint, Lilac,
Rose and Daybreak. Each palette sets the application background and contrast colors. Remote
shell output retains its own colors.

**Ctrl+T** cycles themes and immediately saves the selection. **o** toggles and saves the window
preference. **b** switches sources temporarily. Choose the startup source in Settings to make it
permanent. Bitwarden still requires normal authentication. If the CLI is unavailable, SXT
returns to local hosts.

The window preference applies to ordinary local connections from Hosts. SXT starts a new tmux
window when running inside tmux. Otherwise it looks for a supported desktop terminal on Unix or
uses Windows Terminal or a new console on Windows. If the launcher cannot start, SXT falls back
to an in-app tab. Vault and one-time logins, splits and restored workspaces stay inside SXT.

Preferences are local to the user in `~/.config/ssh-x-term/settings.json`. Environment variables
can override the startup appearance. For example, try a light theme or switch to ASCII borders
and escaped labels on a terminal with inconsistent glyph widths.

```sh
SXT_THEME=paper sxt
SXT_THEME=dusk SXT_REDUCED_MOTION=1 sxt
SXT_GLYPHS=plain sxt
```

The default safe mode normalizes emoji selectors and joined icons before measuring labels. Set
`SXT_GLYPHS=unicode` to preserve original emoji presentation. These settings leave saved names
and remote shell output unchanged. Wide terminals show Connections, Details and workspace
activity side by side. Narrow terminals stack or collapse secondary cards.

### Messages and shortcuts

Press **F8** to review recent notifications, **Enter** to expand a message, **y** to copy it, or
**F9** to copy the latest message directly. In an embedded shell, use **F12** then **i** for
history or **y** for copy. The inbox retains up to 50 messages in memory.

If a host key changes, press **r** in the failed shell pane or on the error in the inbox.
[Review both fingerprints](CONTROLS.md#changed-host-keys) and verify the full new SHA256
fingerprint independently before approving a replacement or adding another key type. **Esc**
cancels. To use a profile-specific trusted fingerprint, select the host and press **H**. See
[host verification settings](CONTROLS.md#profile-fingerprint).

Use **,** then **Tab** to customize shortcuts. Select an action, press **Space**, press the new
key, and save with **Enter**. Duplicate and reserved bindings are rejected. The
[controls guide](CONTROLS.md) covers mouse targets, cancellation, reserved keys and
configuration examples.

### Host controls

| Key | Action |
| --- | --- |
| `Enter` | Connect using your saved window preference |
| `Space` | Resume the active tab |
| `H` | Review or change host key verification for the selected profile |
| `Ctrl+G` | [Test SSH login](CONTROLS.md#test-a-connection) and inspect stage timings |
| `Ctrl+P` | Choose a reusable [upstream proxy](UPSTREAM.md) for the next connection |
| `v` / `V` | Add the selected host as a column / row in the active tab |
| `w` | Manage saved workspaces |
| `Q` | View background transfers |
| `?` / `Ctrl+K` | Find and run an action |
| `Tab` / `Shift+Tab` | Cycle All, Favorites and Pinned |
| `*` / `f` | Toggle favorite / pin |
| `J` / `K` | Move down / up within a pin group in All |
| `r` | Rename |
| `p` | Open masked credentials. Press v to reveal for ten seconds. |
| `b` | Switch between local and Bitwarden |
| `B` | Configure the Bitwarden account and server |
| `L` | [Lock Bitwarden in SXT](CONTROLS.md#vault-idle-lock) |
| `,` | Open Settings and preview defaults |
| `Ctrl+T` | Cycle and save the palette |
| `I` | [Inspect SSH settings](CONTROLS.md#inspect-ssh-settings) and jump hosts offline |
| `u` | [Choose a saved login](CONTROLS.md#alternate-logins) or connect once as another user on a local host |
| `t` | Manage tunnels for the selected host |
| `T` | Open Network Center |
| `#` | Manage tags and filter by category |
| `O` | Cycle manual, tag number and tag name ordering |
| `s` | Open the native SFTP file manager |
| `a` / `e` / `d` | Add, [edit a profile](CONTROLS.md#edit-imported-profiles) or remove it. Delete hides imports. |
| `o` | Toggle and save in-app tab / new window |
| `/` | Filter / Search hosts |
| `q` | Quit application |

### Tags and categories

On Hosts, click **Tags** or press **#** to manage tags for the selected connection. Press **n**
to create a tag, **Space** to toggle assignment and **p** to choose the primary tag. **K** and
**J** move a tag up or down in the numbered catalog. In the tag list, choose **Save & back**
with **Enter** to return to Hosts with your current filter. **Esc** discards the draft.

Click **Sort** or press **O** to cycle between manual order, tag number and alphabetical tag
order. The choice persists without changing manual host ranks. **/** searches tag names
alongside host fields. For an exact category, select a tag in the editor and press **f** to save
and filter. **Esc** on Hosts clears the filter.

The [tag guide](CONTROLS.md#host-tags) explains secondary tags, renaming and local storage.
The quick picker also uses the saved order and searches tags.

### Tabs and panes

Shell panes track screen scrolling, cursor visibility and [remote colors](../COLOR_SUPPORT.md#remote-shell-colors)
independently. A screen scroll keeps the cursor in place. Scrolling through local history
does not send input to the remote program.

Press **Ctrl+]** or **F12**, release it and press a command key. Try **F12 v**, choose another
host, then use **F12 m** to arrange panes. The **TILES** label means Vim motion keys are local
to SXT. **Enter** or **Esc** returns keyboard input to the selected shell.

| Key after the prefix | Action |
| --- | --- |
| `?` / `:` | Show workspace help / open the SXT command line |
| `m` | Enter tile mode. Use **h j k l** to focus and **H J K L** to swap with a neighbor. |
| `p` | List panes by ID. Enter focuses, s swaps and J joins a pane here. |
| `t` / `n` | Choose a host for a new in-app tab, even when the new-window default is on |
| `r` | Replace the focused pane and keep the original session in a separate tab |
| `v` / `s` | Select a host to add a column / row. Esc cancels the picker. |
| `\|` / `-` / `=` | Arrange existing panes in columns / rows / a grid |
| `Tab` / `Shift+Tab` | Focus the next / previous pane |
| `z` / `d` | Zoom the focused pane / detach it into a new tab |
| `1`–`9` | Select a tab by position. Use **:tab 10** for higher positions. |
| `gt` / `gT` | Next / previous tab. Arrow keys and square brackets also switch tabs. |
| `<` / `>` | Move the active tab left / right |
| `h` / `x` | Return to Hosts / close the focused shell |
| `w` / `q` | Workspaces / transfer queue |
| `i` / `y` | Open notification history / copy the latest message |

Each tab holds up to nine independently authenticated shells. **#IDs** stay with live panes when
you reorder, join or detach them. Numbered tabs describe positions. Small terminals reflow panes
and show only the focused pane when there is too little space. Growing the window restores the
requested layout. A dot marks tabs with background activity.

See [workspace commands](CONTROLS.md#workspace-commands) for examples such as `:pane 4`,
`:swap 7`, `:join 2` and `:tabmove 1`. On a failed or closed pane, **h** alone returns to Hosts.
Press the same prefix twice to send it to the remote program.
**Settings → Shortcuts → Terminal / Alternate prefix** changes or disables F12.

### Saved workspaces

Open **w** from Hosts. Press **n**, enter a name and confirm to save the current layout. Enter
previews a saved layout and **y** opens fresh shells alongside existing tabs. **d** followed by
**y** removes the saved layout. SXT stores the workspace name, profile references, pane order,
layout and focus in `~/.config/ssh-x-term/workspaces.json`. Commands, scrollback, passwords and
running processes are not restored. Alternate logins stay out of layouts. Load the relevant Bitwarden
collection before restoring its profiles. Missing or blocked profiles stop restoration before
any connection starts.

### Background transfers

From Files, press **u** on a local item or **g** on a remote item. Copies run one at a time and
continue when you leave Files. **Q** on Hosts or Files shows progress, speed, endpoints and
errors. Select a job and press **p** or **Space** to pause or resume, **c** to cancel, **d** to
clear finished jobs, or **Esc** to return. A paused running job holds the worker. A paused
waiting job is skipped until resumed. Pause and cancellation take effect between I/O operations.
Closing the queue keeps the jobs running. Press **Enter** or double-click a job to read
the full paths and error. If a job says **Review**, [check the destination and staging
file](CONTROLS.md#transfer-recovery) before retrying.

Use **Tab** to change file panes, **/** to filter the current directory and **Ctrl+F** during
filtering for a recursive search. **Backspace** goes up a directory. **n**, **r**, **d** and
**c** start create, rename, delete and change-directory operations. **Esc** cancels a pending
connection, navigation or search. Once a filesystem write is submitted, allow it to finish.

Existing destinations cause a conflict. Rename the destination or choose a new directory before
queuing the item again. SXT stages regular files before publishing them. Local downloads require
hard-link support. Directory transfers can leave previously completed files if a later item
fails or is canceled. Jobs live only in the running process. Ordinary quit waits for you to
finish or cancel all jobs.

### Network Center and route planner

Press **T** for [Network Center](TUNNELS.md#network-center). See listener counts, pending starts, clients,
errors, live terminal panes, transfers and measured forward and reply rates. The map groups routes
by gateway. Keys **1–5** switch views. Press **r** to choose **Listener**, **Via** and **Service**
from saved profiles. Review the bind address and service port before saving. See
[planning and monitoring tunnels](TUNNELS.md).

### Tunnel manager

Use local forwarding to reach a service through the remote host, remote forwarding for the
reverse direction, or dynamic forwarding for a SOCKS5 listener. Check which machine and
interface will listen before starting. The default bind is loopback. A listening tunnel does not
guarantee its destination is reachable. Space also stops a pending start.

| Key | Action |
| --- | --- |
| `Space` / `Enter` | **Activate / Deactivate** selected tunnel |
| `Ctrl+R` / `Space` during recovery | Retry now / cancel, also in overview and topology |
| `r` / `T` | Plan a route / open Network Center |
| `Ctrl+P` | Draft a [SOCKS5 listener](TUNNELS.md#socks5-listeners) on loopback |
| `Ctrl+Y` | Copy the address of the selected running loopback proxy |
| `Ctrl+L` | [Manage live SOCKS5 clients](TUNNELS.md#live-proxy-clients) here or in Network Center |
| `v` / `g` | Open the topology graph and inspector |
| `a` / `e` / `d` | Add / Edit / Delete tunnel configuration |
| `Esc` / `q` | Return to host list |

### Tunnel form

| Key | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Navigate fields |
| `Ctrl+T` | Cycle tunnel type (`Local -L` / `Remote -R` / `Dynamic -D`) |
| `Ctrl+K` | Set [SOCKS5 access and client limits](TUNNELS.md#proxy-access) in Dynamic mode |
| `Ctrl+P` in Access | Switch proxy authentication method |
| `Ctrl+S` in Access | Apply to the draft. Save the tunnel separately. |
| `Ctrl+A` | Toggle **Auto-start on Connect** |
| `Ctrl+E` | Toggle [Reconnect after SSH loss](TUNNELS.md#listener-recovery) for loopback routes |
| `Ctrl+R` / `Ctrl+S` | Reopen route picker / save tunnel |
| `Enter` | Advance to the next field, or submit when Save is selected |
| `Esc` | Cancel |

### Topology graph and traffic inspection

Open **T** for the overview. **Tab** switches between aggregate and selected
[route measurements](TUNNELS.md#route-measurements). Link markers show which
directions carried traffic during the last interval. **V** reveals or hides
a fixed service in the overview or topology.

Press **x** to inspect a running listener. Leaving inspection, switching
tunnels or losing transport clears the samples. Freezing only pauses the
display. It leaves sampling and traffic running.

| Key | Action |
| --- | --- |
| `Space` / `Enter` | Activate / Deactivate tunnel |
| `V` | Reveal or hide the fixed service in the topology |
| `[` / `]` | Rotate models in the full-size color topology with **Route style → 3D** |
| `x` | Toggle **Live Traffic Inspector** / Topology View |
| `y` / `Ctrl+Y` | **Copy all captured packets to clipboard** |
| `m` | Toggle Hex + ASCII Dump / ASCII Text Stream mode |
| `f` | Freeze or resume the tracer and chart or packet display |
| `c` | Clear packet capture buffer |
| `←` / `→` | Switch between tunnels |
| `↑` / `↓` / `PgUp` / `PgDn` | Scroll packet stream |
| `Esc` / `q` | Back to Tunnel Manager |

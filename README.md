# SSH-X-Term

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./logo.svg" width="240">
    <source media="(prefers-color-scheme: light)" srcset="./logo.svg" width="240">
    <img alt="SSH-X-Term Logo" src="./logo.svg" width="240">
  </picture>
  <br>
  <!-- Releases -->
  <a href="https://github.com/eugeniofciuvasile/ssh-x-term/releases"><img src="https://img.shields.io/github/v/release/eugeniofciuvasile/ssh-x-term?style=flat-square" alt="Latest Release"></a>
  <!-- Homebrew -->
  <a href="https://github.com/eugeniofciuvasile/homebrew-tap"><img src="https://img.shields.io/badge/homebrew-available-brightgreen?style=flat-square&logo=homebrew" alt="Homebrew Tap"></a>
  <!-- Chocolatey -->
  <a href="https://community.chocolatey.org/packages/ssh-x-term"><img src="https://img.shields.io/chocolatey/v/ssh-x-term?style=flat-square&logo=chocolatey" alt="Chocolatey Version"></a>
  <!-- NPM -->
  <a href="https://www.npmjs.com/package/ssh-x-term"><img src="https://img.shields.io/npm/v/ssh-x-term?style=flat-square&logo=npm" alt="NPM Version"></a>
  <!-- Downloads -->
  <a href="https://github.com/eugeniofciuvasile/ssh-x-term/releases"><img src="https://img.shields.io/github/downloads/eugeniofciuvasile/ssh-x-term/total?style=flat-square&color=blue" alt="GitHub Downloads"></a>
  <a href="https://www.npmjs.com/package/ssh-x-term"><img src="https://img.shields.io/npm/dt/ssh-x-term?style=flat-square&logo=npm" alt="NPM Downloads"></a>
  <!-- CI -->
  <a href="https://github.com/eugeniofciuvasile/ssh-x-term/actions"><img src="https://github.com/eugeniofciuvasile/ssh-x-term/actions/workflows/go.yml/badge.svg" alt="Build Status"></a>
  <!-- Meta -->
  <a href="https://github.com/eugeniofciuvasile/ssh-x-term/stargazers"><img src="https://img.shields.io/github/stars/eugeniofciuvasile/ssh-x-term?style=flat-square" alt="GitHub Stars"></a>
  <a href="https://github.com/eugeniofciuvasile/ssh-x-term/blob/main/LICENSE"><img src="https://img.shields.io/github/license/eugeniofciuvasile/ssh-x-term?style=flat-square" alt="License"></a>
</p>

---

**SSH-X-Term (SXT)** is a keyboard- and mouse-driven terminal workspace for SSH, SFTP and port forwarding. One native Go client handles both saved connections and imported SSH aliases. No system SSH or SFTP executable is required.

[![SSH-X-Term workspace tour with fictional hosts, tiled SSH sessions, file transfers and tunnel monitoring](media/tour.gif)](media/tour.mp4)

[Watch the full-resolution video](media/tour.mp4) · [Record the demo with fictional data](docs/RECORDING.md)

This guide and the recording describe the source checkout. Published binaries may show an older interface.

[Controls and notifications](docs/CONTROLS.md) · [SSH compatibility](docs/OPENSSH_COMPATIBILITY.md) · [Contributing](CONTRIBUTING.md) · [Architecture](IMPLEMENTATION.md) · [Releases](DISTRIBUTION.md)

## First run

Build with Go 1.25 or newer. The example uses fictional destinations. You can inspect the resolved settings without contacting a server.

```sh
go build -o sxt-review ./cmd/sxt
./sxt-review -F docs/review.sshconfig -G reader@app
./sxt-review -i
./sxt-review
```

SXT reads your existing SSH configuration without migrating or rewriting it. Verify the destination key and each jump host independently before provisioning trusted entries. Unknown, changed and revoked keys stop the connection. Read the [compatibility guide](docs/OPENSSH_COMPATIBILITY.md) for supported directives and limits.

Press **/** to search, **Enter** to connect, **s** for Files or **t** for tunnels. Press **?** for actions or **,** for Settings. To leave a live embedded shell running and return to Hosts, press **F12** then **h**. **Ctrl+]** remains available as a prefix.

## Command line

| Invocation | Purpose |
| --- | --- |
| `sxt` | Full-screen workspace |
| `sxt -i` | Count local profiles without migrating data |
| `sxt -l` | Compact picker with type-to-filter |
| `sxt -c <id>` | Connect to a local profile by stable ID |
| `sxt app`, `sxt reader@app` | Connect directly by SSH alias or literal host |
| `sxt -as reader -ssh app` | Apply an explicit one-time user |
| `sxt -G app` | Print native resolution and compatibility diagnostics offline |
| `sxt -F <path> -G app` | Inspect an alternate configuration |
| `sxt -v`, `sxt -h` | Version and help |

Direct and quick connections use the current terminal. Workspaces, transfer jobs and notification history belong to the full-screen application.

## 🛠️ Prerequisites

### Required
* **Go 1.25+** (only if building from source)
* **System Keyring** (for local password storage)

### Optional
* **SSH Agent** (recommended for encrypted SSH keys)
* **Bitwarden CLI (`bw`)** — for Bitwarden vault support
* **tmux** — open SSH sessions in new tmux windows

---

## 📥 Installation

### Option 1: Install via npm (Recommended)

```sh
npm install -g ssh-x-term
sxt
```

### Option 2: Install via Homebrew (macOS/Linux)

```sh
brew tap eugeniofciuvasile/tap
brew install ssh-x-term
sxt
```

### Option 3: Build from source

```sh
git clone https://github.com/eugeniofciuvasile/ssh-x-term.git
cd ssh-x-term
go build -o sxt ./cmd/sxt
```

Or:

```sh
go install github.com/eugeniofciuvasile/ssh-x-term/cmd/sxt@latest
```

### Option 4: Prebuilt Binary

Download prebuilt binaries for Linux, macOS, and Windows from the [GitHub Releases](https://github.com/eugeniofciuvasile/ssh-x-term/releases) page.

---

## Keyboard and pointer controls

### Workspace and appearance

SXT opens local hosts by default. Press **,** on Hosts to open **Settings** or find Settings with **Ctrl+K**. The General card previews changes immediately. Tab switches between General and Shortcuts. Use ↑ / ↓ to choose a setting, ← / → to change it, Enter to save, or Esc to discard the preview. Press **r** to preview factory defaults.

| Preference | Choices |
| --- | --- |
| Theme | 20 palettes with live color swatches |
| Open connections | In-app tab or new window for local profiles |
| Start with | Local or Bitwarden |
| Bitwarden account | Manage server and email or restore the existing CLI context. This action saves separately. |
| Motion | On or reduced |
| Glyphs | Safe, Unicode or plain |
| Mouse | Enable pointer tracking or leave selection and scrolling to the terminal |
| Notifications | All popups, errors only, or history only |
| Popup duration | 3, 5, 8 or 12 seconds |

The dark palettes are Lagoon, Dusk, Ember, Glacier, Matcha, Orchid, Carbon, Cobalt, Cherry, Amber, Abyss, Terminal and Tide. The light palettes are Paper, Porcelain, Sand, Mint, Lilac, Rose and Daybreak. Each palette sets the application background and contrast colors. Remote shell output retains its own colors.

**Ctrl+T** cycles themes and immediately saves the selection. **o** toggles and saves the window preference. **b** switches sources temporarily. Choose the startup source in Settings to make it permanent. Bitwarden still requires normal authentication. If the CLI is unavailable, SXT returns to local hosts.

The window preference applies to ordinary local connections from Hosts. SXT starts a new tmux window when running inside tmux. Otherwise it looks for a supported desktop terminal on Unix or uses Windows Terminal or a new console on Windows. If the launcher cannot start, SXT falls back to an in-app tab. Vault and one-time logins, splits and restored workspaces stay inside SXT.

Preferences are local to the user in `~/.config/ssh-x-term/settings.json`. Environment variables can override the startup appearance. For example, try a light theme or switch to ASCII borders and escaped labels on a terminal with inconsistent glyph widths.

```sh
SXT_THEME=paper sxt
SXT_THEME=dusk SXT_REDUCED_MOTION=1 sxt
SXT_GLYPHS=plain sxt
```

The default safe mode normalizes emoji selectors and joined icons before measuring labels. Set `SXT_GLYPHS=unicode` to preserve original emoji presentation. These settings leave saved names and remote shell output unchanged. Wide terminals show Connections, Details and workspace activity side by side. Narrow terminals stack or collapse secondary cards.

### Messages and shortcuts

Press **F8** to review recent notifications, **Enter** to expand a message, **y** to copy it, or **F9** to copy the latest message directly. In an embedded shell, use **F12** then **i** for history or **y** for copy. The inbox retains up to 50 messages in memory.

If a host key changes, press **r** in the failed shell pane or on the error in the inbox. [Review both fingerprints](docs/CONTROLS.md#changed-host-keys) and verify the full new SHA256 fingerprint independently before approving a replacement or adding another key type. **Esc** cancels. To use a profile-specific trusted fingerprint, select the host and press **H**. See [host verification settings](docs/CONTROLS.md#profile-fingerprint).

Use **,** then **Tab** to customize shortcuts. Select an action, press **Space**, press the new key, and save with **Enter**. Duplicate and reserved bindings are rejected. The [controls guide](docs/CONTROLS.md) covers mouse targets, cancellation, reserved keys and configuration examples.

### Main Host View
| Key | Action |
| --- | --- |
| <kbd>Enter</kbd> | Open the selected host in a new tab, including from search |
| <kbd>Space</kbd> | Resume the active tab |
| <kbd>H</kbd> | Review or change host key verification for the selected profile |
| <kbd>v</kbd> / <kbd>V</kbd> | Add the selected host to the current single-pane tab side by side / stacked |
| <kbd>w</kbd> | Manage saved workspaces |
| <kbd>Q</kbd> | View background transfers |
| <kbd>?</kbd> / <kbd>Ctrl+K</kbd> | Find and run an action |
| <kbd>Tab</kbd> / <kbd>Shift+Tab</kbd> | Cycle All, Favorites and Pinned |
| <kbd>*</kbd> / <kbd>f</kbd> | Toggle favorite / pin |
| <kbd>J</kbd> / <kbd>K</kbd> | Move down / up within a pin group in All |
| <kbd>r</kbd> | Rename |
| <kbd>p</kbd> | Open masked credentials. Press v to reveal or hide. |
| <kbd>b</kbd> | Switch between local and Bitwarden |
| <kbd>B</kbd> | Configure the Bitwarden account and server |
| <kbd>,</kbd> | Open Settings and preview defaults |
| <kbd>Ctrl+T</kbd> | Cycle and save the palette |
| <kbd>u</kbd> | Connect once as another user on an imported SSH alias |
| <kbd>t</kbd> | Open the native tunnel manager |
| <kbd>s</kbd> | Open the native SFTP file manager |
| <kbd>a</kbd> / <kbd>e</kbd> / <kbd>d</kbd> | Add / Edit / Delete local profiles. Delete hides imported entries. |
| <kbd>o</kbd> | Toggle and save in-app tab / new window |
| <kbd>/</kbd> | Filter / Search hosts |
| <kbd>q</kbd> | Quit application |

### Tags and categories

On Hosts, click **Tags** or press **#** to manage tags for the selected connection. Press **n** to create a tag, **Space** to toggle assignment and **p** to choose the primary tag. **K** and **J** move a tag up or down in the numbered catalog. In the tag list, choose **Save & back** with **Enter** to return to Hosts with your current filter. **Esc** discards the draft.

Click **Sort** or press **O** to cycle between manual order, tag number and alphabetical tag order. The choice persists without changing manual host ranks. **/** searches tag names alongside host fields. For an exact category, select a tag in the editor and press **f** to save and filter. **Esc** on Hosts clears the filter.

The [tag guide](docs/CONTROLS.md#host-tags) explains secondary tags, renaming and local storage. The quick picker also uses the saved order and searches tags.

### Tabs and panes

Press **Ctrl+]** or **F12**, release it and press a command key. Try **F12 v**, choose another host, then use **F12 m** to arrange panes. The **TILES** label means Vim motion keys are local to SXT. **Enter** or **Esc** returns keyboard input to the selected shell.

| Key after the prefix | Action |
| --- | --- |
| `?` / `:` | Show workspace help / open the SXT command line |
| `m` | Enter tile mode. Use **h j k l** to focus and **H J K L** to swap with a neighbor. |
| `p` | List live pane IDs across tabs. Enter focuses, s swaps and J joins the selected pane to the current tab. |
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

Each tab holds up to nine independently authenticated shells. **#IDs** stay with live panes when you reorder, join or detach them. Numbered tabs describe positions. Small terminals reflow panes and show only the focused pane when there is too little space. Growing the window restores the requested layout. A dot marks tabs with background activity.

See [workspace commands](docs/CONTROLS.md#workspace-commands) for examples such as `:pane 4`, `:swap 7`, `:join 2` and `:tabmove 1`. On a failed or closed pane, **h** alone returns to Hosts. Press the same prefix twice to send it to the remote program. **Settings → Shortcuts → Terminal / Alternate prefix** changes or disables F12.

### Saved workspaces

Open **w** from Hosts. Press **n**, enter a name and confirm to save the current layout. Enter previews a saved layout and **y** opens fresh shells alongside existing tabs. **d** followed by **y** removes the saved layout. SXT stores the workspace name, profile references, pane order, layout and focus in `~/.config/ssh-x-term/workspaces.json`. Commands, scrollback, passwords and running processes are not restored. One-time logins cannot be saved. Load the relevant Bitwarden collection before restoring its profiles. Missing or blocked profiles stop restoration before any connection starts.

### Background transfers

From Files, press **u** on a local item or **g** on a remote item. Copies run one at a time and continue when you leave Files. **Q** on Hosts or Files shows progress, speed, endpoints and errors. Select a job and press **p** or **Space** to pause or resume, **c** to cancel, **d** to clear finished jobs, or **Esc** to return. A paused running job holds the worker. A paused waiting job is skipped until resumed. Pause and cancellation take effect between I/O operations. Closing the queue keeps the jobs running.

Use **Tab** to change file panes, **/** to filter the current directory and **Ctrl+F** during filtering for a recursive search. **Backspace** goes up a directory. **n**, **r**, **d** and **c** start create, rename, delete and change-directory operations. **Esc** cancels a pending connection, navigation or search. Once a filesystem write is submitted, allow it to finish.

Existing destinations cause a conflict. Rename the destination or choose a new directory before queuing the item again. SXT stages regular files before publishing them. Local downloads require hard-link support. Directory transfers can leave previously completed files if a later item fails or is canceled. Jobs live only in the running process. Ordinary quit waits for you to finish or cancel all jobs.

### Tunnel Manager (<kbd>t</kbd>)

Use local forwarding to reach a service through the remote host, remote forwarding for the reverse direction, or dynamic forwarding for a SOCKS5 listener. Check which machine and interface will listen before starting. The default bind is loopback. A listening tunnel does not guarantee its destination is reachable. Space also stops a pending start.
| Key | Action |
| --- | --- |
| <kbd>Space</kbd> / <kbd>Enter</kbd> | **Activate / Deactivate** selected tunnel |
| <kbd>v</kbd> / <kbd>g</kbd> | Open **Visual Topology Graph & Inspector** |
| <kbd>a</kbd> / <kbd>e</kbd> / <kbd>d</kbd> | Add / Edit / Delete tunnel configuration |
| <kbd>Esc</kbd> | Return to host list |

### Tunnel Form (<kbd>a</kbd> / <kbd>e</kbd>)
| Key | Action |
| --- | --- |
| <kbd>Tab</kbd> / <kbd>Shift+Tab</kbd> | Navigate fields |
| <kbd>Ctrl+T</kbd> | Cycle tunnel type (`Local -L` / `Remote -R` / `Dynamic -D`) |
| <kbd>Ctrl+A</kbd> | Toggle **Auto-start on Connect** |
| <kbd>Enter</kbd> | Save tunnel |
| <kbd>Esc</kbd> | Cancel |

### Topology Graph & Live Inspector (<kbd>v</kbd> / <kbd>g</kbd>)

The moving tracer illustrates the route, including while a tunnel is stopped. The listener status, client count, byte totals and recent rates come from the tunnel engine. Rate samples are collected only while the graph is open. Press **f** to freeze the tracer or inspector. Press **x** to start viewing payload samples. Leaving inspection or switching tunnels releases the previous sample history.


| Key | Action |
| --- | --- |
| <kbd>Space</kbd> / <kbd>Enter</kbd> | Activate / Deactivate tunnel |
| <kbd>x</kbd> | Toggle **Live Traffic Inspector** / Topology View |
| <kbd>y</kbd> / <kbd>Ctrl+Y</kbd> | **Copy all captured packets to clipboard** |
| <kbd>m</kbd> | Toggle Hex + ASCII Dump / ASCII Text Stream mode |
| <kbd>f</kbd> | Pause / Resume live packet stream |
| <kbd>c</kbd> | Clear packet capture buffer |
| <kbd>←</kbd> / <kbd>→</kbd> | Switch between tunnels |
| <kbd>↑</kbd> / <kbd>↓</kbd> / <kbd>PgUp</kbd> / <kbd>PgDn</kbd> | Scroll packet stream |
| <kbd>Esc</kbd> / <kbd>q</kbd> | Back to Tunnel Manager |

---

## ⚙️ Configuration

| Storage | Description |
| --- | --- |
| Local | Read-only SSH imports and SXT-owned profiles, with local secrets in the system keyring |
| Bitwarden | Secrets stored securely in Bitwarden vault via `bw` CLI |

SXT reads existing `#sxt:` metadata. New profiles and overrides are stored in `~/.config/ssh-x-term/profiles.json`. Pinning, ordering, renaming or hiding imports leaves your SSH files untouched. Native sessions verify host keys against `~/.ssh/known_hosts` by default. A profile can require an independently verified fingerprint instead. SXT verifies each jump host and the destination separately. Native authentication supports OpenSSH user certificates paired with file or agent identities. See [certificate behavior](docs/OPENSSH_COMPATIBILITY.md#native-support-in-this-review-build).

Bitwarden requires the optional `bw` client. Press **B** on Hosts or open **Settings → Bitwarden account** to [change the server or email](docs/CONTROLS.md#bitwarden-accounts). Press **b** to connect and **o** in Organizations for your personal vault. **Ctrl+R** reopens setup from a sign-in or unlock prompt. The system keyring stores local credentials. Bitwarden login items use SSH URIs and SXT-managed fields.

Read the [upgrade and compatibility guide](docs/OPENSSH_COMPATIBILITY.md) before upgrading or rolling back.

---

## 🔑 SSH Agent Setup (Recommended)

```sh
eval $(ssh-agent)
ssh-add ~/.ssh/id_ed25519
```

Once added, SSH-X-Term can use encrypted keys seamlessly without prompting for passphrases.

---

## 🛡️ Security & Disclaimer

For production rollout decisions, review the [release checklist](docs/RELEASE_CHECKLIST.md) and [native SSH compatibility](docs/OPENSSH_COMPATIBILITY.md).

SSH-X-Term is released under the **MIT License**.

* Verify host keys independently. SXT blocks executable configuration directives such as `ProxyCommand` and `Match exec`.
* Treat local debugging logs and the tunnel inspector as sensitive. Inspection retains up to 150 samples of at most 512 bytes each in memory per inspected tunnel. Freezing the view does not disable collection. Review notifications before copying them into support tickets.

---

## 👏 Credits

* [Bubble Tea](https://github.com/charmbracelet/bubbletea) & [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal UI framework & styling
* [go-keyring](https://github.com/zalando/go-keyring) — Secure OS credential storage
* [Bitwarden CLI](https://bitwarden.com/help/cli/) — Vault integration
* [OpenSSH](https://www.openssh.com/) — Protocol specifications and compatibility

# SSH-X-Term

![SSH-X-Term logo](media/logo.png)

[![Latest release](https://img.shields.io/github/v/release/eugeniofciuvasile/ssh-x-term)](https://github.com/eugeniofciuvasile/ssh-x-term/releases)
[![npm version](https://img.shields.io/npm/v/ssh-x-term)](https://www.npmjs.com/package/ssh-x-term)
[![Homebrew tap](https://img.shields.io/badge/Homebrew-tap-blue)](https://github.com/eugeniofciuvasile/homebrew-tap)
[![Chocolatey version](https://img.shields.io/chocolatey/v/ssh-x-term)](https://community.chocolatey.org/packages/ssh-x-term)
[![Build status](https://github.com/eugeniofciuvasile/ssh-x-term/actions/workflows/go.yml/badge.svg)](https://github.com/eugeniofciuvasile/ssh-x-term/actions)

[![GitHub downloads](https://img.shields.io/github/downloads/eugeniofciuvasile/ssh-x-term/total?label=GitHub%20downloads&color=blue)](https://github.com/eugeniofciuvasile/ssh-x-term/releases)
[![npm downloads](https://img.shields.io/npm/dt/ssh-x-term?label=npm%20downloads&color=CB3837)](https://www.npmjs.com/package/ssh-x-term)
[![Chocolatey downloads](https://img.shields.io/chocolatey/dt/ssh-x-term?label=Chocolatey%20downloads&color=80B5E3)](https://community.chocolatey.org/packages/ssh-x-term)

**SSH-X-Term 3.3.0** brings SSH sessions, SFTP transfers and tunnels into one terminal
workspace. Find a host by tag, open shells side by side and keep working while files
transfer. The native Go client runs without a system SSH or SFTP executable.

**New in 3.3** · Press **T** for [Network Center](docs/TUNNELS.md#network-center).
Track tunnel traffic, pause new SOCKS5 clients and check gateway latency.
Use **Ctrl+P** on Hosts to choose an [upstream proxy](docs/UPSTREAM.md)
or **Ctrl+G** to [test an SSH login](docs/CONTROLS.md#test-a-connection).

[Release notes](CHANGELOG.md) · [Upgrade guide](MIGRATION.md) · [Workspace reference](docs/WORKSPACE.md)

## Workspace tour

[![Play the 20-second tour of SSH-X-Term with fictional hosts](media/workspace.png)](media/tour-mobile.gif?raw=true)

[Play short tour (20s)](media/tour-mobile.gif?raw=true) · [Full tour (1:40)](media/tour-full.gif?raw=true) · [Wide preview](media/tour.gif?raw=true)

## First run

Build with Go 1.26 or newer. The example uses fictional destinations. You can inspect the
resolved settings without contacting a server.

```sh
go build -o sxt-review ./cmd/sxt
./sxt-review -F docs/review.sshconfig -G reader@app
./sxt-review -i
./sxt-review
```

Opening SXT leaves your existing SSH configuration untouched. Press
**e** to [edit an imported host](docs/CONTROLS.md#edit-imported-profiles). File changes
require confirmation and a private backup. Verify each [unknown host key](docs/CONTROLS.md#unknown-host-keys)
independently before trusting it. Changed keys require separate review. Revoked keys stop
the connection. Read the
[compatibility guide](docs/OPENSSH_COMPATIBILITY.md) for supported directives and limits.

Press **/** to search, **Enter** to connect, **s** for Files or **t** for tunnels. Press **?**
for actions or **,** for Settings. To leave a live embedded shell running and return to Hosts,
press **F12** then **h**. **Ctrl+]** remains available as a prefix.

## Command line

- `sxt` opens the workspace. `sxt -l` opens the quick picker.
- `sxt -i` counts local profiles without migration. `sxt -c ID` connects by profile ID.
- `sxt app` opens an alias. `sxt reader@app` or `sxt -as reader -ssh app` overrides the login once.
- `sxt -G app` shows effective settings offline. Add `-F PATH` to choose another config or
  [`-system-config PATH`](docs/OPENSSH_COMPATIBILITY.md#shared-configuration) for shared defaults.
- `sxt -test app` [tests a real SSH login](docs/CONTROLS.md#test-a-connection) and disconnects.
- `sxt -v` or `sxt --version` shows the version. `sxt -h` or `sxt --help` shows usage.

Direct and quick connections use the current terminal. Workspaces, transfer jobs and
notification history belong to the full-screen application.

## Installation

Choose one method for your platform. Run `sxt --version` to confirm which binary is on PATH.
If a package update is still pending, use the matching GitHub release or the source build above.

### npm

```sh
npm install -g ssh-x-term@3.3.0
```

### Homebrew on macOS and Linux

```sh
brew install eugeniofciuvasile/tap/ssh-x-term
```

### Chocolatey on Windows x64

```powershell
choco install ssh-x-term --version=3.3.0 -y
```

### Go install

Use Go 1.26 or newer. Ensure the Go binary directory is on PATH.

```sh
go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.3.0
```

### Standalone binaries

Choose the correct platform and architecture from
[GitHub Releases](https://github.com/eugeniofciuvasile/ssh-x-term/releases).
Read the [distribution and verification guide](DISTRIBUTION.md).

Run `sxt --version` to check which executable is on PATH. The system keyring is used for
local password storage. An SSH agent can supply signing keys. Bitwarden requires the
optional `bw` client. The embedded workspace runs without tmux.

## Keyboard and pointer controls

### Workspace and appearance

Press **,** for Settings. Choose a palette, reduce motion, disable the mouse or remap
shortcuts. **Enter** saves and **Esc** cancels. See [all preferences](docs/WORKSPACE.md#workspace-and-appearance).

### Messages and shortcuts

Press **F8** for notification history or **F9** to copy a message. Use **Ctrl+K** to find
an action. See [notifications](docs/CONTROLS.md#notifications) and [custom shortcuts](docs/CONTROLS.md#custom-shortcuts).

### Host controls

Use **/** to search, **Tab** to cycle between all hosts, favorites and pins, and **Enter**
to connect. Use **I** to inspect an imported alias or **u** for an alternate login.
Use **Ctrl+G** to [test a connection](docs/CONTROLS.md#test-a-connection) and review timings.
Press **Ctrl+P** on Hosts to choose an [upstream SOCKS5 or HTTP CONNECT proxy](docs/UPSTREAM.md).
See [host shortcuts](docs/WORKSPACE.md#host-controls).

### Tags and categories

Press **#** to manage tags and **O** to cycle sort modes. **Enter** saves and returns
to Hosts. **f** saves and filters. See [host tags](docs/CONTROLS.md#host-tags).

### Tabs and panes

Press **F12** or **Ctrl+]**, release it, then press **t** for a new tab, **v** to split
side by side, **s** to stack or **m** for Vim-style pane controls. Use the prefix then
**h** to return to Hosts without closing the shell. See [pane controls](docs/WORKSPACE.md#tabs-and-panes).

### Saved workspaces

Press **w** on Hosts, then **n** to save a layout. Restoring opens new connections.
Passwords, commands and scrollback stay out of [saved layouts](docs/WORKSPACE.md#saved-workspaces).

### Background transfers

Press **s** for Files, **Tab** to switch panes, **u** to upload or **g** to download.
Open **Q** to pause, resume, cancel or inspect jobs. See [file transfers](docs/WORKSPACE.md#background-transfers)
and [recovery](docs/CONTROLS.md#transfer-recovery).

### Network Center and route planner

Press **T** for [Network Center](docs/TUNNELS.md#network-center). Use **1–5** to switch
between the route map, tunnels, SOCKS5 proxies, gateways and recent activity.
Press **g** to see traffic between icons. Change **Settings → Route style** to
**3D** if you prefer rotatable models.
Use **r** to [plan a route](docs/TUNNELS.md#choose-a-route) from saved hosts.

### Tunnel manager

Press **t** on a host to manage local, reverse and SOCKS5 tunnels. Use **Space** to
start or stop a tunnel. **Ctrl+P** drafts a loopback proxy. **Ctrl+Y** copies its address
when listening. **Ctrl+L** opens [live clients](docs/TUNNELS.md#live-proxy-clients) for
the selected proxy. **Esc** or **q** returns to Hosts from Tunnels. See the
[SOCKS5 setup and access limits](docs/TUNNELS.md#socks5-listeners) for dynamic forwarding.

### Tunnel form

Press **a** to add or **e** to edit. Use **Ctrl+T** to cycle types and **Ctrl+S** to
save. For SOCKS5, press **Ctrl+K** to configure [client limits and optional password
access](docs/TUNNELS.md#proxy-access). Keep the default loopback bind. See
[listener approval](docs/TUNNELS.md#listener-approval-and-conflicts).

Use **Ctrl+E** in the form to enable [listener recovery](docs/TUNNELS.md#listener-recovery)
after SSH loss. During the countdown, **Ctrl+R** retries now and **Space** cancels.
Reconnect interrupted clients when the listener returns.

### Topology graph and traffic inspection

Press **T** for Network Center. **Tab** switches between all traffic and the selected
route. View [gateway round-trip times and recent rates](docs/TUNNELS.md#route-measurements)
without recording payloads. Press **V** to reveal a fixed service.

Press **g** in Tunnels for the topology. Press **x** to inspect traffic only when
authorized. See [inspection controls](docs/WORKSPACE.md#topology-graph-and-traffic-inspection).

## Configuration

SXT reads existing `#sxt:` metadata. New profiles and overrides are stored in
`~/.config/ssh-x-term/profiles.json`. Pinning, ordering, renaming or hiding imports leaves your
SSH files untouched. Native sessions verify host keys against `~/.ssh/known_hosts` by default. A
profile can require an independently verified fingerprint instead. SXT verifies each jump host
and the destination separately. [Native SSH](docs/OPENSSH_COMPATIBILITY.md) supports user
certificates paired with file or agent identities and [multi-step authentication](docs/CONTROLS.md#ssh-authentication)
on each hop. Automatic tunnels never ask for input.

Bitwarden requires the optional `bw` client. Press **B** on Hosts or open
**Settings → Bitwarden account** to
[change the server or email](docs/CONTROLS.md#bitwarden-accounts). Press **b** to connect and
**o** in Organizations for your personal vault. **Ctrl+R** reopens setup from a sign-in or
unlock prompt. **Ctrl+O** starts [browser SSO](docs/CONTROLS.md#browser-sso) from the sign-in
card for a configured account. The system keyring stores local credentials.
Bitwarden login items use SSH URIs and SXT-managed fields.

Read the [upgrade and compatibility guide](docs/OPENSSH_COMPATIBILITY.md) before upgrading or
rolling back.

---

## SSH agent setup

```sh
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_ed25519
```

Once added, SSH-X-Term can use encrypted keys seamlessly without prompting for passphrases.

---

## Security and license

Before connecting, use `sxt -G alias` to review the destination, user and jump hosts.
See [SSH compatibility](docs/OPENSSH_COMPATIBILITY.md) for supported settings and
the [release checklist](docs/RELEASE_CHECKLIST.md) for tested behavior and known limits.

Read the [Privacy Policy](PRIVACY.md) for local storage, credential handling and network
communications.

SSH-X-Term is released under the **MIT License**.

* Verify host keys independently. SXT blocks executable configuration directives such as
  `ProxyCommand` and `Match exec`.
* Treat local debugging logs and the tunnel inspector as sensitive. Inspection retains up to 150
  samples of at most 512 bytes each in memory per inspected tunnel. Freezing the view does not
  disable collection. Review notifications before copying them into support tickets.

---

## Project guides

[Contributing](CONTRIBUTING.md) · [Feature specs](openspec/README.md) ·
[Architecture](IMPLEMENTATION.md) · [Distribution](DISTRIBUTION.md) · [Tour and chapters](docs/RECORDING.md)

## Credits

* [Bubble Tea](https://github.com/charmbracelet/bubbletea) &
  [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal UI framework & styling
* [go-keyring](https://github.com/zalando/go-keyring) — Secure OS credential storage
* [Bitwarden CLI](https://bitwarden.com/help/cli/) — Vault integration
* [OpenSSH](https://www.openssh.com/) — Protocol specifications and compatibility

# Upstream proxy profiles

Use an upstream proxy when SXT needs a relay to reach the first SSH server. Select a host
and press **Ctrl+P**. This changes how SXT connects to that profile. To let other applications
use a SOCKS5 listener on your computer, use **Ctrl+P** in [Tunnels](TUNNELS.md#socks5-listeners)
instead. The two features have separate passwords and controls.

## Manage profiles

1. On Hosts, choose a local or Bitwarden connection. Press **Ctrl+P** or choose
   **Upstream proxy** in **?**. The check mark shows the explicit choice. The current
   route also accounts for any jump-host assignment.
2. Press **a** to create a profile. Enter a unique name, a hostname or IP without a scheme,
   and a port. Use **Tab** or **Shift+Tab** to move, **Ctrl+U** to clear a field,
   or click a field. Enter IPv6 literals without brackets.
3. **Ctrl+T** switches between SOCKS5 and HTTP CONNECT. **Ctrl+D** selects who resolves
   the first SSH destination. **Ctrl+L** toggles TLS to the proxy. The port stays editable.
4. For an authenticated proxy, enter a dedicated username and password. **Ctrl+S** saves
   the reusable profile. **Enter** in the list assigns the highlighted profile to this host.
   The change applies to the next connection. Existing sessions and listeners keep their route.
5. Check Details or use **I** on an imported SSH alias. For an offline CLI check, run
   `sxt -G alias`. The upstream row shows the profile name, protocol, TLS, endpoint and
   DNS choice. Inspection does not contact the proxy or read its password.

Select a saved profile with **↑↓**, **j/k**, **Home**, **End** or the mouse. Press **e** to
edit. Changes to a profile already assigned to hosts require **Shift+Y** after review. The
count represents direct assignments. A host used as a gateway may affect additional routes.
**Esc** backs out. Saving a reusable profile and assigning it are separate operations.

To detach, select **Direct** and press **Enter**. This clears only this host's explicit choice.
Check the effective route if the host uses a gateway. Before removing a host from inventory,
clear its proxy assignment if you will no longer need it. To delete an unassigned proxy,
press **d**, review the endpoint and press **Shift+Y**. Deletion removes the keyring item too.

## Routing and DNS

For a host called `app` reached through a jump called `edge`, the route is

```text
SXT → upstream proxy → edge (SSH) → app (SSH)
```

The proxy opens a TCP stream to the first SSH endpoint only. Each SSH server still has its
own host key verification, login and policy. The same routing applies to direct CLI aliases,
saved profiles, alternate usernames, terminal panes, SFTP and tunnels. ProxyJump continues
to work through the native Go SSH transport. SXT never executes ProxyCommand.

- **Proxy DNS** passes the first SSH hostname to the proxy. This is the default.
- **Local DNS** uses the first matching IP returned by the local resolver. Choose this when
  enforcing an SSH IPv4-only or IPv6-only address family for a hostname.
  IPv4-mapped IPv6 addresses count as IPv4 for both address checks and proxy requests.
- A literal IP needs no name lookup. The proxy endpoint itself must be reachable from this
  computer. Names after the first SSH hop are handled by the relevant SSH gateway.

An assignment to a jump host also applies when that host appears in another route.
Matching choices use a single proxy connection. Conflicting choices block the route.
A refused connection, missing credential, failed certificate check or invalid catalog
stops the connection. SXT does not retry the destination directly. SSH ConnectionAttempts
applies to the TCP link to the proxy. Proxy login and SSH authentication are not retried
by this transport retry setting.

## Credentials and compatibility

SXT supports SOCKS5 username/password and HTTP Basic proxy authentication. Enable
**Proxy TLS** for a proxy with a TLS endpoint. SXT uses the system trust roots and verifies
the proxy hostname or IP. A login without TLS is allowed only for a literal loopback IP,
such as `127.0.0.1` or `::1`. Only use a local proxy you trust. Plain SOCKS5 passwords
and HTTP Basic credentials are readable on an unencrypted connection. See
[RFC 1929](https://www.rfc-editor.org/rfc/rfc1929#section-3) and
[RFC 7617](https://www.rfc-editor.org/rfc/rfc7617#section-4).

Leave the password blank to keep it when the proxy endpoint, protocol, TLS and username
are unchanged. Changing any of those requires re-entering the password to retain login.
Clear the username and password to switch to anonymous access. Passwords are stored in
the system keyring, separately from SSH logins and SOCKS5 listener credentials.

The private file `~/.config/ssh-x-term/upstreams-v1.json` contains profiles, usernames,
credential references and host assignments. An assignment uses the stable profile ID,
including provider and configured vault account scope. A different SSH config loaded with
`-F` can resolve to the same ID. Inspect the route before using unfamiliar configs.
Neither SSH config nor shared vault items are modified by the picker.

Keep the catalog private and back it up with SXT settings. A missing catalog means there
are no upstream preferences. A backup does not restore keyring entries. Earlier builds
ignore this file and may connect directly. If a proxy is mandatory, verify the client
version and enforce the network policy independently.

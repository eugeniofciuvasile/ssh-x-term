# Planning and monitoring tunnels

Press **T** on Hosts for Network Center. Lowercase **t** opens the selected
host's tunnel manager. The two screens share a route planner and a live map.
Choose **r** in either screen to plan a new forward.

## Choose a route

The planner uses saved profiles from the current source, including imported
aliases and the loaded Bitwarden collection. Use arrows, j and k, or the mouse.
Press **/** to search by name, address, username, SSH alias or tag. **Enter**
accepts a choice. **Backspace** returns to the previous step. **Esc** clears
search or discards the route draft.

1. **Listener** selects where the listening port lives. Choose **This computer**
   for a local forward or a saved SSH server for a reverse forward.
2. **Via** selects an SSH gateway for a local forward. For a reverse forward,
   the listener is already on the selected server, so the SSH client on this
   computer is the only available relay.
3. **Service** selects the service as seen from the machine that opens the TCP
   connection. Choose a saved host to copy its resolved address, select
   loopback or enter a custom address in the form. For a local listener, choose **SOCKS5
   proxy** to let each client supply its own destination. Use **Home** or search for
   `socks5` on this step. Reverse forwards keep a fixed service.
4. Review the tunnel name, bind address, listener port and **service port**.
   Press **Ctrl+S** to save. Press **Space** on the saved tunnel to start it.
   The route preview itself does not connect to a server.

For example, to reach a database through an SSH gateway, choose **This
computer → Gateway → Database**. Set a local port such as 15432 and the
database service port 5432. The database must be reachable from the gateway.
Choosing **Gateway itself** targets loopback on that gateway.

## Reading a reverse forward

For a reverse forward, select the SSH server as **Listener**, **This computer**
as **Via**, and the service address reachable from this computer as **Service**.
The map places the service on the left and the remote listener on the right.

```text
SERVICE                  VIA                     REMOTE LISTENER
app.internal:80  ↔ TCP ↔ This computer  ↔ SSH ↔  gateway:9999
                 ← requests       replies →
```

Clients connect to the gateway. Requests travel from right to left over SSH
to this computer, which opens a TCP connection to the service. Replies travel
back from left to right. A local forward has the listener on the left.
Press **V** in the overview or topology to reveal a fixed service. A name appears
if its address matches exactly one loaded profile.
This is a display hint. The configured service address and port stay unchanged.

A bind such as `0.0.0.0:9999` requests all IPv4 interfaces on the listener.
It is not a client destination or proof of public reachability. Actual access
depends on the server's [GatewayPorts policy](https://man.openbsd.org/sshd_config.5#GatewayPorts)
and network rules. Two saved routes requesting the same listener on the same
profile are flagged. Run only one at a time or assign separate listener ports.
Keep the loopback bind unless wider exposure is explicitly intended.

## Ownership and editing

The selected SSH server owns the saved definition. Picking a service copies its
address only. Its SSH login, private key, SSH port and jump settings are never
copied into the route. If that target's address changes later, edit the tunnel.

Existing routes stay on their original SSH profile. Stop active tunnels before
editing. **Ctrl+R** reopens the planner inside the form. Changing the listener
side or gateway resets the bind address to loopback and turns off auto-start
and reconnect.

## SOCKS5 listeners

Use a dynamic listener when an application needs multiple TCP destinations through one
SSH gateway. The proxy applies only to applications configured to use it.

1. Select a gateway on Hosts and press **t**, then **Ctrl+P**. This creates a draft.
   SXT suggests an available loopback port between 1080 and 1095, skipping conflicts
   with saved routes in the loaded source. If none is available, enter a port manually.
2. Keep the loopback bind and review the port. Press **Ctrl+K** for
   [proxy access](#proxy-access). **Ctrl+S** in the tunnel form saves the route
   without starting it. **Esc** discards the draft.
3. Press **Space** to start. When the loopback proxy is listening, press **Ctrl+Y**
   to copy its `host:port` address, such as `127.0.0.1:1080`. Stopped listeners and
   non-loopback binds cannot be copied. Both shortcuts can be remapped in Settings.
4. Choose SOCKS5 in the application and enter the listener address. Keep SXT running.
   Check the client count and traffic in **T**. Stop the listener with **Space** and
   clear the application's proxy setting when finished.

To choose a different gateway first, use **r** → **This computer** → a saved SSH
gateway → **SOCKS5 proxy**. The manual path **a** → **Ctrl+T** → **Dynamic** also works.

**Client authentication is optional and off by default.** With it off, anyone who can
reach the listener can request TCP connections through your gateway. This includes
other users on the same machine.
Keep the loopback default. Review the [exposure policy](#listener-approval-and-conflicts)
before choosing a wider bind. SSH verifies and authenticates the gateway separately.

The client must offer the configured method. SXT supports SOCKS5 TCP CONNECT for
IPv4, IPv6 and hostnames. BIND and UDP ASSOCIATE are unsupported. When the application
sends a hostname, the gateway resolves it. An application that resolves names locally
sends an IP address instead. See [RFC 1928](https://www.rfc-editor.org/rfc/rfc1928).

The greeting, login, request and SSH channel open share a 15-second timeout. Established
connections have no SOCKS5 setup deadline. A rejected request affects only that client.
SXT never retries a failed gateway connection by dialing the destination directly.
The counters include pending clients. Byte totals exclude SOCKS5 setup.

## Proxy access

Stop a running route before editing it. From a new or existing **Dynamic** tunnel,
press **Ctrl+K** or click **Access**.

1. Set **Client limit**. New proxy drafts suggest **32** simultaneous clients.
   Enter **0** for unlimited access or choose a limit from 1 to 65535. Existing routes
   without a limit retain their previous unlimited behavior. Each pending handshake,
   opening channel and active connection occupies a slot until it closes.
2. Press **Ctrl+P** to switch between anonymous access and username/password. Enter a
   dedicated proxy user and password. **Tab** advances. Each field accepts 1–255 bytes.
   Use a separate password from your SSH or vault login.
3. Press **Ctrl+S** to apply access settings to the draft, then **Ctrl+S** in the
   tunnel form to save. **Esc** inside Access cancels just those edits. Removing a
   saved login requires **Shift+Y** at the final review.
4. Start with **Space** and supply the proxy login in your application. **Ctrl+L**
   shows current clients, the limit and whether a password is required. At capacity,
   new sockets close immediately. Existing clients continue.

**The client-to-listener link is unencrypted.** SOCKS5 sends username and password in
cleartext on that link. See [RFC 1929](https://www.rfc-editor.org/rfc/rfc1929#section-3).
Keep the listener on loopback. Wider binds always need a separate exposure review.
The SSH connection from SXT to the gateway has its own authentication and verification.

The proxy password stays in the local system keyring. The route stores the username,
limit and an opaque credential reference. These settings can be visible to others with
access to a shared Bitwarden item. A password-only update on an existing route stays on
this device. To provision a second device, edit the existing proxy and set its password
there. Changing the username requires a new password. Changing the route and password
together creates a new reference, which can require provisioning other devices again.

Leave a matching saved password blank to keep it. A missing or locked keyring prevents
protected startup. Unlock it or enter a new password, then retry. There is no anonymous
fallback. SXT reads the password at startup and checks client logins in memory. Locking
the keyring later does not stop a running listener. Stop the listener to end access.
SOCKS5 setup bytes stay out of traffic totals and packet inspection.

Restricted routes use distinct saved types so the 3.2.0 engine refuses to start them.
Stop restricted routes before a downgrade and avoid editing them with older versions.

### Check a dynamic listener

With a disposable gateway and a known TCP test service, check the following.

- An anonymous listener accepts a client offering no authentication and refuses a
  password-only client. Verify that a hostname supplied by the client reaches the gateway.
- On a protected listener, verify that anonymous and incorrect logins fail. At a limit
  of one, a second connection is refused until the first closes.
- An idle client that never completes setup closes after 15 seconds. A previously
  established connection still carries traffic after that interval.
- Stop the listener while a client is connecting. Confirm that existing and pending
  clients close and the same port can be started again.
- Select a non-loopback bind in a disposable draft. Confirm the warning identifies
  the authentication mode and cleartext risk where applicable, then cancel. No listener
  should start.

## Live proxy clients

In **T** (Network Center) or **t** (Tunnels), select a running SOCKS5 route and press
**Ctrl+L**. The client list follows one start of one listener. Closing the list leaves
the proxy running. A restarted proxy gets a fresh list and fresh controls.

| Key | Action |
| --- | --- |
| **↑↓** or **j/k** | Select a client. Click a row or use the mouse wheel to move. |
| **Home / End**, **PgUp / PgDn** | Jump or move through a long list. |
| **s** | Sort by ID, combined rate, combined bytes, newest first or state. |
| **v** | Reveal destinations for this view. Press again to hide them. |
| **p** | Pause new connections or resume admissions. |
| **x** | Review disconnecting the highlighted client. |
| **Space** | Review stopping this listener and all its connections. |
| **Esc** | Cancel a review or return to the originating screen. |

The initial order is ascending ID. Refreshes and sorting follow the highlighted ID.
Confirm disconnect or stop with **y** or click the action button. If a reviewed client
disappears, its replacement cannot inherit that decision. SXT refuses confirmation
when the full dialog does not fit.

A paused proxy keeps its port bound. It closes new sockets immediately. Requests already
admitted, including incomplete handshakes, may finish. Existing streams keep their SSH
connection. Applications may retry independently. Resume before connecting a new client.

The list shows **Handshake**, **Opening**, **Active** and **Closing**. Age starts at
admission. Sent measures application data toward the gateway and received measures
the return path. Rates use consecutive samples about one second apart. New rows start
with zero rates. The summary adds rates for clients currently in the list. Short-lived
connections can fall between samples and still contribute to the tunnel totals.

Destinations are hidden on entry. Revealing them shows the requested hostname or IP
and port. SXT keeps no client history and does not enable payload inspection. A visible
destination can be sensitive. Hide names before sharing the screen.

## Network Center

Press **T** on Hosts or in a tunnel manager. Select a numbered tab with **1–5**,
the left and right arrows or the mouse. Move through routes using **↑ / ↓**,
**j / k**, **Home / End**, the mouse wheel or a click. A map branch selects
its route. Clicking a gateway selects its first visible child.

| View | What it shows | Controls |
| --- | --- | --- |
| **1** Overview | Routes grouped under their owning SSH profiles | **Tab** changes the chart scope |
| **2** Tunnels | Local and reverse forwards | **g** opens the selected topology |
| **3** Proxies | SOCKS5 listeners, login policy, capacity and masked clients | **a** drafts a proxy, **p** pauses or resumes admission, **Ctrl+L** manages clients |
| **4** Gateways | Counts per profile and measured SSH latency for the selected listener | **Ctrl+G** reviews an SSH test, **Ctrl+P** manages the selected gateway's upstream proxy |
| **5** Activity | Recent starts, retries, failures and stops in local time | **F8** opens notifications for more detail |

The route map shows ownership. The arrows in the topology show traffic
direction. The default **Icons** style uses five rows of box-drawing characters
for each device. A terminal represents the workstation, stacked servers mark
the gateway, an app window marks the service and a branching link represents
SOCKS5. The icons use the same lines as the panels and require no special font.

To change the style, press **,** on Hosts, choose **Route style**, use the
arrow keys to switch between **Icons** and **3D**, then press **Enter** to save.
In 3D mode, **[** and **]** turn the camera in the detailed graph. Narrow
screens use compact rows. Monochrome or plain glyphs use ASCII symbols.
Reduced motion leaves the measured values live.

### Route actions

- **Space** starts or stops the selected listener. **Enter** opens its manager.
- **e** edits a stopped route. **Ctrl+D** opens a copy with a new identity, a
  loopback bind and an empty port. Auto-start and reconnect are off. Protected
  proxies need a new password. **Esc** discards the draft.
- **R** asks to restart a running loopback listener. Confirm with **y** after
  checking the route. Existing clients disconnect. If reopening fails, the
  listener stays down. Resume paused proxies first. Stop and start exposed
  listeners separately to review their network access again.
- **r** opens the route planner. **Esc** leaves Network Center.

The proxy tab lists SOCKS5 servers created by SXT. An [upstream proxy](UPSTREAM.md)
is a separate choice for reaching a gateway. Changes apply to future connections.
A paused SOCKS5 listener keeps existing clients connected.

The activity list shows the newest entries that fit from a process-wide buffer
of 64 state changes. It resolves identifiers against the loaded source. It stores
time, route key, status and attempt number in memory. It excludes payloads,
client destinations and server error text. SSH timing history follows the
route history setting and resets with the listener.

## Read the dashboard

The counters summarize listeners, pending starts, clients, errors,
connected terminal panes and pending transfers in this SXT process. The
route table lists saved tunnels in the loaded source. Switching sources leaves
running listeners active. Their counters continue contributing to the totals.
The dashboard does not collect host CPU, memory, or traffic from other programs.

- **↑ / ↓** select a route. The map follows the highlight.
- **Enter** or double-click opens the owning host's tunnel manager.
- **Space** toggles the selected listener. **g** opens its detailed graph.
- **r** starts the planner. **Esc** returns to Hosts.

## Route measurements

Press **Tab** in Network Center to switch between **All SXT traffic** and
**Selected route**. The top counters always cover the whole process. The map
follows the selection, including in the all-traffic view.

- **Forward** measures bytes from clients toward the service. **Reply** measures
  bytes back to clients. On a reverse tunnel the forward lane points left.
- Each moving marker means the latest interval had traffic in that direction.
  Its speed is decorative. The grid and cursor can animate while idle.
  Choose **Settings → Motion → Reduced** for a static diagram. Rates still update.
- The number beside a chart is its latest rate. SXT divides byte changes by
  elapsed time. Each chart scales independently. When samples share a column,
  the tallest peak wins. Narrow terminals use compact charts.
- **SSH RTT** measures how long the selected gateway takes to answer an SSH
  request on the current connection. It includes any jumps, proxy, queueing
  and server processing. It cannot confirm whether the final service is up.

### Timing and retention

**Settings → Gateway timing** defaults to **On**. While viewing the selected
live route in the overview or topology, SXT sends at most one SSH keepalive
request every ten seconds. An SSH rejection also confirms a round trip.
A probe never dials a separate address. SXT ignores replies taking more than
five seconds and expires a reading after fifteen seconds. A dash means no fresh
reading. A reply within the same clock tick appears as **<1 ms**.
A pending probe blocks further probes on that listener. Switching
timing off clears readings and stops new requests. Configured SSH keepalives
remain independent.

**Settings → Route history** offers **Off**, **1**, **5**, **15** or **30 minutes**.
The default is five minutes. Each active listener samples rates about once per
second, including while you use other screens. Shortening the window takes
effect on save. **Off** clears retained route samples and keeps current rates.
Stopping a listener, reconnecting or exiting SXT clears its history. The
all-traffic chart keeps up to 60 samples while Network Center is open.

History stays in memory and contains only times and rates. **V** reveals or
hides the selected fixed service. Changing routes hides it again. Gateway
addresses, listener addresses and user-defined names remain visible. The
planner and manager show configuration details. For individual SOCKS5
destinations, use [live proxy clients](#live-proxy-clients).

Monitoring never enables packet inspection. Press **x** on a running route's
topology only when authorized. Switching routes or losing the transport ends
inspection and clears captured samples.

## Listener recovery

To keep a loopback tunnel or SOCKS5 proxy available after an SSH transport loss,
stop it, press **e**, toggle **Reconnect** with **Ctrl+E** and save with **Ctrl+S**.
Start the listener with **Space**. Reconnect defaults to off and works independently
of **Auto-start**. A failed initial start always needs manual attention.

| While recovering | Action |
| --- | --- |
| **Ctrl+R** | Run the next attempt now, using the same retry budget |
| **Space** | Cancel the countdown or pending connection and stop the route |
| **Esc** | Leave the view and let recovery continue |
| **F8** | Review interruption, recovery and failure notices |

Select the route in Tunnels, Network Center or the topology to see the countdown.
In the tunnel **form**, **Ctrl+R** still opens the route planner.

**Reconnect interrupted clients** after the listener returns. SXT closes existing
streams and starts fresh counters. It preserves a paused SOCKS5 listener, its
client limit and its login requirement. Reopen **Ctrl+L** for the new client list.
Recovery applies only to listeners. It cannot resume shells or file transfers.

SXT reserves the address within the app while waiting. The operating system or
remote SSH server may still assign the port to another service. SXT makes at most
five attempts, with a randomized wait of 80–100% of 2, 4, 8, 16 and 30 seconds.
A minute of continuous uptime resets the budget. Repeated TCP failures consume
the budget. Each connection attempt has a 30-second timeout, subject to shorter
SSH limits. Closing SXT ends recovery.

Before retrying, SXT reloads the local profile or checks the original unlocked
Bitwarden collection. It checks the saved route, jump configuration, upstream
proxy and host trust again. Authentication runs without SXT prompts. If a
profile or proxy changed, trust or login fails, or the port is occupied, review
the route and start it manually. A non-loopback listener always needs fresh
approval. SXT never reuses a previous approval to restart one.

## Listener approval and conflicts

Loopback listeners can start automatically when a saved profile explicitly enables
auto-start. SXT treats a blank host and `localhost` as `127.0.0.1`. Every other
non-loopback address, including private LAN addresses, hostnames, `0.0.0.0` and
`::`, requires review on each start. The form skips port probes for those addresses.
Disable auto-start and reconnect before saving an exposed listener.

The manager, overview and individual topology use the same confirmation screen.
Check the machine, bind address and destination, then press **y** to start once.
**Esc** or **n** cancels. Approval is discarded on cancellation, a changed route or
exit. Stopping a tunnel needs no approval. Imported auto-start requests for
non-loopback listeners are skipped and reported in Notifications.

The overview flags overlapping saved listeners across loaded profiles. Local
forwards and SOCKS5 share the local port space. Remote listeners are compared
on the same normalized gateway hostname or IP. The engine reserves a binding
while it starts, including against other providers' running tunnels. Checks
avoid DNS lookups, so distinct hostnames resolving to one address can still
conflict. IPv6 wildcard binds are treated conservatively. The host operating
system and SSH server make the final bind decision.

Closing SXT cancels pending starts and closes active listeners and their
forwarded sockets. Loss of SSH transport stops the corresponding local listener.

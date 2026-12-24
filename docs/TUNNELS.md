# Planning and monitoring tunnels

Press **T** on Hosts for the system overview. Lowercase **t** opens the selected
host's tunnel manager. The two screens share a route planner and a live map.
Choose **r** in either screen to plan a new forward.

## Choose a route

The planner uses saved profiles from the current source, including imported
aliases and the loaded Bitwarden collection. Use arrows, j and k, or the mouse.
Press **/** to search by name, address, username, SSH alias or tag. **Enter**
accepts a choice. **Backspace** returns to the previous step. **Esc** clears
search or discards the route draft.

1. **From** selects where the listening port lives. Choose **This computer**
   for a local forward or a saved SSH server for a reverse forward.
2. **Via** selects an SSH gateway for a local forward. For a reverse forward,
   the listener is already on the selected server, so the SSH client on this
   computer is the only available relay.
3. **To** selects the service as seen from the machine that opens the TCP
   connection. Choose a saved host to copy its resolved address, select
   loopback or enter a custom address in the form.
4. Review the tunnel name, bind address, listener port and **service port**.
   Press **Ctrl+S** to save. Press **Space** on the saved tunnel to start it.
   The route preview itself does not connect to a server.

For example, to reach a database through an SSH gateway, choose **This
computer → Gateway → Database**. Set a local port such as 15432 and the
database service port 5432. The database must be reachable from the gateway.
Choosing **Gateway itself** targets loopback on that gateway.

For a development service on your laptop, choose **Server → This computer →
This computer**. A listener on the server forwards to the local service.
Choosing another saved target in the final step instead directs the connection
to that target from your laptop. Remote listener policy is enforced by the SSH
server. Keep the loopback bind unless wider exposure is explicitly intended.

## Ownership and editing

The selected SSH server owns the saved definition. Picking a service copies its
address only. Its SSH login, private key, SSH port and jump settings are never
copied into the route. If that target's address changes later, edit the tunnel.

Existing routes stay on their original SSH profile. Stop active tunnels before
editing. **Ctrl+R** reopens the planner inside the form. Changing the listener
side or gateway resets the bind address to loopback and turns off auto-start.
For a SOCKS5 listener, use **a** to configure manually and **Ctrl+T** to
select Dynamic. The client supplies the destination for each request.

## Read the dashboard

The six counters summarize listeners, pending starts, clients, errors,
connected terminal panes and pending transfers in this SXT process. The
route table lists saved tunnels in the loaded source. Switching sources leaves
running listeners active. Their counters continue contributing to the totals.
The dashboard does not collect host CPU, memory, or traffic from other programs.

- **↑ / ↓** select a route. The map follows the highlight.
- **Enter** or double-click opens the owning host's tunnel manager.
- **Space** toggles the selected listener. **g** opens its detailed graph.
- **r** starts the planner. **Esc** returns to Hosts.

Forward and reply charts use counter deltas divided by elapsed sample time.
Each chart scales independently across its visible history. Sampling starts
when you open the screen. A restarted listener gets a new baseline. A moving
pulse or spark illustrates direction and does not indicate a real packet,
collision or error. Inspection stays off until you explicitly enable it on a
single graph. Use reduced motion or plain glyphs in Settings for simpler
rendering. Small windows use a compact route summary.

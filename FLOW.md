# Workspace event flow

The full-screen program uses Bubble Tea. [main.go](cmd/sxt/main.go) routes direct connections,
offline inspection and the quick picker separately. The following flow applies to the workspace.

```text
Model.Init ── local snapshot ── Hosts ─── b ─── Bitwarden
                                 │             login / unlock / scope
                                 ├─ Enter ── Shell tab ── split / zoom / Hosts
                                 ├─ s ────── Files ────── transfer queue
                                 ├─ t ────── Tunnels ──── topology / inspector
                                 ├─ w ────── Saved layouts
                                 ├─ , ────── Settings / shortcuts
                                 └─ F8 ───── Notification history

input or worker result → Update → state changes → View
                            └──→ tea.Cmd → result message → Update
```

## Initialization

[Model.Init](internal/ui/model.go) loads versioned preferences, applies environment overrides
and enables mouse tracking only when selected. The local host snapshot stays available for
fallback. A Bitwarden startup preference initiates a vault request once per launch. Canceling an
unlock or losing the provider returns to the local list. The quick picker reads presentation
preferences independently.

## Routing

- [Update](internal/ui/update.go) translates physical shortcuts only in their active scope. It
  dispatches typed results to host, vault, tunnel, transfer or shell handlers. Its
  post-processing coordinates popup timing, mouse reporting and busy indicators.
- [Key routing](internal/ui/keys.go) prioritizes notification history, shortcut capture,
  dialogs, workspaces, transfers and the command palette before forwarding to the active screen.
  [Host actions](internal/ui/host_keys.go) leave text editing and confirmation keys with their
  owning component.
- [Mouse handling](internal/ui/mouse.go) uses the same canonical actions as keyboard dispatch.
  The footer renderer returns the actual visible hit targets.
  [Component targeting](internal/ui/components/pointer.go) translates application coordinates to
  visible rows.
- [Navigation](internal/ui/navigation.go) consumes child state such as submitted forms.
  [Commands](internal/ui/commands.go) return typed [messages](internal/ui/messages.go). A
  canceled vault request cannot publish into a later provider instance.

## Ownership and cancellation

| Work | Identity | Completion or cancellation |
| --- | --- | --- |
| SSH handshake and output | Terminal component pointer for one generation | A stale handshake closes its session. Hidden panes keep reading. Authentication prompts wait for focus. |
| SFTP open | Requesting file manager | Late results close any new client and cannot reopen Files. |
| Navigation and recursive search | File manager plus generation | Cancel the context and discard late results. |
| Copy | Queue job pointer and client lease | The worker checks cancellation and pause between I/O calls. Release the lease once on completion or cancellation. |
| Tunnel | Stable tunnel ID and runtime record | Register starting, dial outside the engine lock, then publish listening only after binding. |
| Notification | Monotonic popup ID | Stale animation or expiration ticks never dismiss a newer card. |

## Rendering

[View](internal/ui/view.go) reserves a one-row header and footer. Components own the remaining
grid. The [theme package](internal/ui/theme) measures terminal cells, applies the palette and
draws responsive cards. [Popup rendering](internal/ui/popup.go) composes onto the final frame
without resizing a PTY. Terminal output retains remote colors. See
[layout tests](internal/ui/components/layout_test.go) and
[notification tests](internal/ui/notifications_test.go).

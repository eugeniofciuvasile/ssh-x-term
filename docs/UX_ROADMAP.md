# SSH-X-Term • Terminal workspace roadmap

> This proposal records the pre-change baseline. See the [current compatibility guide](OPENSSH_COMPATIBILITY.md) for implemented behavior.

Product proposal based on revision `dd7ca92`. The screens, shortcuts and performance targets below describe a proposed release.

**Release priority** • A first load of a synthetic SSH configuration dropped directives and comments. Start with the [v3 design plan](V3_DESIGN.md) for the reproduction, read-only import, multiple identities, SFTP and tunnels. The [implementation guide](OPENSSH_COMPATIBILITY.md) tracks the fixes since that baseline.

The most useful daily workflow is to open SXT, find a host, start a shell, check a second host, and return to the first shell with its scrollback intact. The same flow should work on an 80×24 terminal, with a locked vault, and without tmux installed.

## What to fix first

| Symptom | Evidence in this checkout | Change |
| --- | --- | --- |
| The screen shifts or clips | The [root view](../internal/ui/view.go) reserves a single footer row for 13 actions. At 80×24 the rendered list measured 80×25. | Budget in terminal cells. Render only hints that fit, with the full map behind `?`. |
| A canceled edit loses your place | [Reset](../internal/ui/components/connection_list.go) selects row zero. [Returning from forms and sessions](../internal/ui/model.go) calls it. | Clear the pending action separately. Keep the query, selected identity and viewport until the user changes them. |
| A pin can empty filtered results | [SetConnections](../internal/ui/components/connection_list.go) discards the command returned by `SetItems`. [The parent](../internal/ui/update.go) selects an index from the full list and tracks a separate highlighted copy. | Recompute visible IDs once per change. Resolve every action from the same visible selection. |
| Reordering can stall and later revert | [Move up/down](../internal/ui/update.go) can renumber every entry, save only two and ignore both errors. Each [Bitwarden edit](../internal/config/bitwarden.go) can encode, replace and reload the vault scope. | Store personal preferences locally in one atomic update. Handle write failure with retry or rollback. |
| Feedback vanishes or blocks navigation | [View](../internal/ui/view.go) clears the error during rendering. [Update](../internal/ui/update.go) ignores almost every key while loading. | Make rendering read-only. Keep an inline status per operation. Let users cancel or switch views. Preserve failed form input except secrets. |
| Remote editors feel broken | [Terminal input](../internal/ui/components/terminal.go) consumes the first Escape and disconnects on a second within two seconds. [Resize](../internal/ui/components/vterm.go) initializes a fresh buffer and scrollback. | Forward Escape immediately in a live shell. Reserve an explicit workspace prefix. Preserve terminal history across resizes before adding splits. |

### Checks behind the recommendations

Temporary Go tests used synthetic hosts, an in-memory storage double and no remote SSH or Bitwarden connection. The following cases should become regression tests.

- Render 30 hosts at 48, 80, 100, 120 and 160 columns with a 24-line budget. The respective heights were 27, 25, 25, 25 and 24. A long name containing Japanese characters also produced invalid UTF-8 at 80 columns. Test combining marks and wide characters with cell-aware truncation.
- Select row two, edit, cancel. Selection returned to row one. Set an error, render twice without an update. The second render lost the error.
- Give five alphabetically ordered entries equal ranks. Move C above B. The UI showed A C B D E. Reloading from a provider returning independent copies showed A D E C B. Pinning the sole filtered result then yielded zero visible matches and a stale highlight.
- Write a line to the virtual terminal and resize from 80×24 to 81×24. The line disappeared.

A short Linux/amd64 benchmark with Go 1.25.8 averaged about **1 ms and 349 KB allocated per Down + View** with 1,000 synthetic hosts at 100×30. This excluded terminal painting, vault calls, keyring prompts and network latency. Measure those separately before replacing Bubble Tea or rewriting the renderer.

## Proposed daily experience

Open the host list immediately. Show local entries first, restore the last view when available, and offer vault unlock inline. Changing source is a filter. A locked source has an explicit locked state and keeps its host details hidden. Keep storage selection for setup and adding a profile.

```text
 SXT   Hosts   Sessions 2   Tunnels 1                 Local • Vault locked
 / prod                                                3 matches · Manual

     NAME             DESTINATION                SOURCE     ACTIVITY
 > ^ edge-prod        ops@edge-01:22             Local      2 shells
   * api-prod         deploy@api-02:22           Local      1 tunnel
     db-prod          admin@db-01:2222           Local      Last used 2d

 Enter Open   / Search   f Pin   * Favorite   Ctrl+K Actions   ? Help
```

The cursor, pin and favorite each get a dedicated cell. Highlight the selected row across its width. Use one accent, a distinct focus marker, and text for locked, failed and production states. At narrow widths collapse to name and activity with destination details for the selection. On wide terminals offer a toggleable inspector with source, user, port, authentication method, active sessions, tunnels and last outcome. Keep secrets out of previews.

### Navigation and organization

| Gesture | Proposed behavior |
| --- | --- |
| `/` or launch `sxt -l` | Search name, alias, host, user and tags with one shared matcher. Rank exact aliases first. Support `env:prod`, `is:active` and `source:local`. |
| `Enter` | Open the highlighted target directly from search. With one running shell, focus it. With several, offer a picker. `n` always opens a new shell in browse mode. |
| `Esc` in the manager | Dismiss the top overlay, then clear search, then go back. Editing text suspends single-letter actions. |
| `Ctrl+K` and `?` | Search actions or show keyboard help. Generate both and the compact footer from a single contextual keymap. Show why an action is unavailable. |
| `f` and `*` | Keep the current pin shortcut. A pin reserves a top position in its scope. A favorite joins a saved view and leaves rank unchanged. Both flags can coexist. |
| `J` / `K` | Move within a pin group in manual order. In a search or automatic sort, offer to return to manual order first. Show an undo action. |
| `u`, `s` and `t` | Choose “Connect as…”, open files or manage tunnels for the selected profile. Returning restores the exact row. |
| `o` | Choose the launch destination explicitly. Default to an internal tab. Offer tmux or an external terminal only for resolvable profiles. |

Add saved views for All, Favorites, Recent, Active and user-defined queries. Offer manual, name, last successful connection and frequency sorts. Freeze automatic ranking while navigating. Never count a failed login as recent. Allow disabling and clearing history.

Use a versioned preferences file under the SXT config directory. Key it by provider, account and stable profile ID. For untagged SSH entries, fix [generated IDs on parse](../internal/config/sshconfig.go) before relying on them across restarts. Import existing pin/order values once as defaults. Preserve explicit unpins. Store an ordered ID sequence per scope, with deterministic fallback for new entries. Keep pins, favorites and recency private to this user by default. Write atomically with restricted permissions and handle concurrent SXT instances. A reorder should cause zero SSH config rewrites and zero vault calls.

### Motion that earns its space

- Move focus on the next frame. Keep rows stationary while typing. Underline matching characters and retain a visible selection in monochrome.
- Show a progress indicator only after about 150 ms. Identify the phase, such as waiting for keyring, verifying host, authenticating or opening shell. A successful pin gets a short checkmark in its row.
- Animate only visible work. Stop ticks when idle, hide decorative motion in reduced-motion mode and never delay keyboard handling. Errors stay until dismissed or resolved.

## Trust and credentials

Make these release blockers for a professional SSH client.

1. **Verify the server.** The [shared client](../internal/ssh/client.go) accepts every host key. Use [Go knownhosts](https://pkg.go.dev/golang.org/x/crypto/ssh/knownhosts) across direct CLI, TUI, file transfer and tunnels. For unknown hosts show the endpoint, algorithm and SHA-256 fingerprint for independent verification before saving. Block changed and revoked keys. Unattended opens must fail closed. Test non-default ports and concurrent first connections.
2. **Separate profiles from secrets.** The [connection model](../internal/config/models.go) reuses the password field for different material. The [UI key helper](../internal/ui/model.go) writes key bytes to disk. Pass metadata and credential references to views. Resolve only the requested secret at use time. Prefer agent signing, support encrypted files, and use an in-memory signer for legacy vault keys. Never show private keys through the password UI.
3. **Make keyring behavior explicit.** Offer “Use once” and “Remember in system keyring” after successful authentication. Use distinct names for passwords, passphrases and sudo credentials. Provide forget, locked, unavailable and retry states. Mask reveals by default. Require deliberate copying and offer best-effort timed clearing only if the clipboard is unchanged.
4. **Protect existing data.** The [config writer](../internal/config/sshconfig.go) truncates and rebuilds the file from recognized fields. Preserve unmanaged directives, comments and ordering. Test round trips with Include, Match, wildcards and ProxyJump. Preview migrations and use atomic replacement. Distinguish removing a shortcut from deleting its vault item. Current [vault deletion](../internal/config/bitwarden.go) requests permanent removal. Default to recoverable deletion with the destination named in the confirmation.

## Bitwarden integration

Start with the existing CLI behind a cancellable adapter. Make Sync, Lock, Unlock, last successful refresh, source scope and retry available from the host list. Local browsing must remain usable while the vault is busy.

- Treat CLI status and possession of a usable vault session separately. The current [status check](../internal/config/bitwarden.go) can report unlocked while the new manager still lacks its own session. Distinguish externally owned sessions from SXT-owned sessions and make the scope of locking clear.
- Keep passwords, one-time codes and session keys out of command arguments and logs. Prefer interactive authentication where needed. For supported commands scope [Bitwarden CLI environment options](https://bitwarden.com/help/cli/) to the intended child process. Avoid raw stderr in diagnostics.
- Share one importer for personal and organization items. Validate SSH URIs, including IPv6 and nonstandard ports. Discard unrelated items and secret fields from list results immediately. Resolve credentials on demand. Clear vault-derived state on lock and ignore late completions from a previous unlock.
- Prefer the [Bitwarden SSH Agent](https://bitwarden.com/help/ssh-agent/) where available. Support native SSH key items alongside legacy login-based references. For edits, fetch the current item, preserve unrelated fields and detect stale changes. The [CLI edit operation](https://bitwarden.com/help/cli/) replaces the object.
- Benchmark process startup and sync separately. Consider the optional [local Vault Management API](https://bitwarden.com/help/vault-management-api/) through `bw serve` only if repeated CLI startup still dominates. Require explicit enablement, keep loopback binding and origin protection, document local-process access, and stop any SXT-owned service on lock or exit.

## Native multiplexing

Build tabs before splits. Separate a **profile** (saved destination), a **transport** (verified SSH connection), a **session** (shell or subsystem) and a **pane** (a view). The current [root model](../internal/ui/model.go) owns one terminal. The [external launch path](../internal/ui/connection_handler.go) delegates to `sxt -c`, which [loads local config](../cmd/sxt/main.go) even when the selection came from Bitwarden.

```text
 SXT   1 edge-prod    2 api-prod •    3 db-stage             1 tunnel
 ops@edge-01 $ _

 Ctrl+] then   h Hosts   1–9 Switch   l Last   n New   x Close   ? More
```

Make the prefix configurable and double it to forward the literal key. Outside prefix mode remote applications own their input. Add a last-session toggle, tab names, background activity dots, unread completion notices, scrollback search, pane zoom and focus indicators. Show which tasks would close before quitting.

- Route output, resize, errors and completion by session ID and generation. Keep background readers alive. Bound scrollback memory and coalesce repaints without dropping output. A noisy pane must leave the active pane responsive.
- Start with independent connections. Then allow new channels over a verified transport only for matching endpoint, user, authentication identity, route and trust policy. The [SFTP client](../internal/ssh/sftp.go) and [tunnel engine](../internal/tunnel/engine.go) currently dial separately. Track ownership so closing a tab leaves a dependent transfer or tunnel running.
- Save layout and profile references on request. Restoring a layout opens fresh shells after confirmation. Retain optional tmux integration for workflows that need processes to survive client exit. Never replay previous commands automatically.

## Observability and performance

Offer a local Activity view with running sessions, tunnel rates, transfer progress, last failure phase and retry. Reuse existing tunnel counters. A session details view can show time spent resolving credentials, dialing, verifying, authenticating and opening the PTY. Display unavailable timings as unknown.

Keep telemetry local by default. Use a bounded event history and an allowlist of operation, duration, outcome and coarse error category. Avoid raw errors, hosts, usernames, IPs, paths, secrets, keystrokes, commands, terminal output and packet contents in exports. Provide a previewable diagnostic report and opt-in aggregate metrics export. The [tunnel copy loop](../internal/tunnel/engine.go) currently records payload samples while forwarding. Make capture explicitly enabled per tunnel, visibly indicated, short-lived and excluded from telemetry.

| Proposed acceptance target | How to verify |
| --- | --- |
| First usable local list within 150 ms on a documented warm test machine | Launch with 1,000 profiles and an unavailable vault. Track cold start separately. |
| p95 key-to-frame under 16 ms for navigation and under 50 ms for search | Replay typing and arrow keys with 1,000 and 10,000 hosts. Record render and terminal write times separately. |
| Switch live tabs within 50 ms at p95 | Run eight synthetic sessions, one with continuous output. Check that input reaches only the focused session. |
| No blocking provider work on the UI thread | Delay the fake keyring and vault by two seconds. Navigate, cancel, change source and reject stale results. |
| No data loss on resize, failed save or lock | Exercise fixture configs, Unicode rows, rapid resizes, stale callbacks and interrupted writes. Check diagnostics with sentinel secrets. |

## Suggested delivery order

1. **Safety release.** Make first load read-only, isolate SXT data, preserve legacy IDs and gate publishing on compatibility tests. Prioritize host verification, credential safeguards, explicit overwrite decisions and accurate tunnel binding status.
2. **Fast launcher.** Share search, identity selection and ranking across entry points. Fix layout, selection, filtered actions, Escape and scrollback. Add the compact footer, action palette, local preferences, favorite views, undo and inline vault status. Remove synchronous provider calls from the UI loop.
3. **Live workspace.** Deliver native tabs, last-session switching, session-aware event routing, background SFTP jobs and a global tunnels list. Measure responsiveness with simultaneous transfers and shells.
4. **Power-user tools.** Add splits, verified transport reuse, saved layouts, tunnel groups, connection diagnostics and optional metrics export after lifecycle tests pass.

The first end-to-end demo should find a host, pin it under a filter, cancel an edit, connect, use Escape in a remote editor, resize, and return to the same filtered host. Repeat with a slow vault and a failed save.

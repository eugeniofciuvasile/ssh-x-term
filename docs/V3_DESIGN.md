# SSH-X-Term v3 design and implementation plan

> This proposal records the pre-change baseline. See the [current compatibility guide](OPENSSH_COMPATIBILITY.md) for implemented behavior.

Companion to the [terminal UX roadmap](UX_ROADMAP.md). This is a proposed implementation sequence against `dd7ca92`. The examples use fictional destinations. New commands and shortcuts are design proposals.

## 1. Make a read safe before shipping more writes

**Observed on first load.** In an isolated temporary home with a mock keyring and no migration marker, one call to [SSHConfigManager.Load](../internal/config/sshconfig.go) made a backup, then rewrote the file below. The comment, Include, ProxyJump and ServerAliveInterval were all gone. This happened before any user edit. The test only establishes behavior for the fixture in this checkout. It says nothing about the number of affected installations.

```sshconfig
# owner notes
Include config.d/*
Host app
  HostName app.example.org
  User ops
  ProxyJump relay
  ServerAliveInterval 60
Host relay
  HostName relay.example.org
  User ops
```

The parser extracts a subset of directives. The writer opens the original with truncation and rebuilds it from those fields. A backup failure is logged and migration continues. Even after first run, renaming, pinning and editing a tunnel can take that same write path. The current [preservation test](../internal/config/sshconfig_test.go) checks entry and metadata counts. Those counts can pass while the meaning changes.

### First patch

- Split reading, importing, editing and exporting. Make construction and reads side-effect free, including when `~/.ssh` is missing. Remove automatic migration and password recovery from startup and browsing. Audit [legacy JSON loading](../internal/config/config.go) and [all entry points](../cmd/sxt/main.go), including `-i`, `-l` and `-c`. Keep old flags, IDs and keyring references working without a migration marker prerequisite.
- Treat existing OpenSSH files as user-owned, including configurations carrying old SXT comments. Read existing IDs and metadata. Save overrides, additional identities, tunnel definitions and preferences in versioned SXT-owned storage. Label imported values and overrides. “Reset override” reveals the source value. “Hide from SXT” affects only this user's view.
- For untagged entries, maintain a local mapping of source, alias and persistent ID. Detect duplicates and ambiguous renames. Ask before relinking credentials when the endpoint, account or route changes. Never guess a secret from hostname alone. Keep old IDs addressable for scripts.
- Respect [OpenSSH matching and ordering](https://man.openbsd.org/ssh_config). Preserve original bytes even for rules SXT cannot interpret. Keep wildcards, negations and Match blocks out of the list of literal hosts. Surface unsupported routing or security directives before connecting. Block connections when required settings cannot be honored. Never silently connect directly around a jump host. Do not execute config-supplied commands during discovery.
- Offer an explicit export to a separate SXT-managed file with a diff. Leave the user's main file alone by default. If later offering integration, explain Include ordering and check for conflicting aliases. Before any authorized change, detect external modifications, handle symlinks deliberately, require a verified backup, preserve permissions and ownership, and use an atomic same-directory replacement where supported. Abort safely on failure.
- Provide a read-only recovery screen for existing `config.backup.*` files. Compare a selected backup with the current file locally, highlight missing directives and preserve newer changes. Never restore automatically or upload the diff.

### Release gate

The [current build workflow](../.github/workflows/go.yml) can push a version and tag on a main-branch push before building binaries. No test step appears in that workflow. Separate pull-request checks from deliberate publishing. Gate tags, binaries and package distribution on the same tested commit. Roll out the compatibility fix independently of the workspace redesign.

| Fixture or operation | Required result |
| --- | --- |
| First launch, repeated launch, list, filter, pin, reorder, change user, add tunnel | Byte-identical source file and includes, unchanged file metadata and symlink targets, no implicit vault edits or credential migration |
| Missing file, read-only home, broken include, ambiguous alias, failed parse | Actionable explanation, no empty replacement file and no migration marker written on failure |
| Mixed SXT and hand-edited entries, multiple identities, CRLF, Unicode, duplicate aliases, wildcards, Match, Include, ProxyJump | Existing IDs resolve to the intended profile. Unknown semantics are visible. Compare supported cases with OpenSSH on controlled, inert fixtures in CI. |
| Old JSON, legacy keyring IDs, duplicate IDs and partially completed migration | Dry-run report, explicit import, idempotent retry, rollback and no deletion of originals |
| External modification during save, disk full, backup failure, interruption | Conflict or error reported. Original remains intact. No false success. |

Run filesystem tests with isolated home directories and mock keyrings on Linux, macOS and Windows. Add native keyring smoke tests in disposable environments. Publish upgrade and rollback guidance, including the risk of reopening a config in a legacy version that automatically migrates it.

## 2. Make connecting fast across identities

A destination owns its alias, endpoint, port, jump route and trust policy. It can have multiple login profiles. Each login owns a username, authentication method and credential reference. A one-time override lives only for the pending connection. An active session records the resolved identity it actually used.

```text
 Connect as   edge-prod                           PROD · via relay
 > ops        Agent        Personal key                 Default
   deploy     Bitwarden    Deploy key                   Locked
   reader     Keyring      Password                     Available
   + Use another username once…
 Enter Connect     n New login     d Set default     Esc Back
```

- **Routine** — Enter opens or focuses the configured default identity. Show the effective user and environment in the list, tab, transfer and tunnel. Never silently promote the last privileged login to default.
- **Alternate** — Press `u` to choose another login, enter a one-time username or request a fresh password. This opens a separate authenticated connection. The previously running shell keeps its original identity.
- **Quick connect** — Propose `sxt edge-prod`, `sxt deploy@edge-prod`, `sxt edge-prod --as reader` and `sxt --last`. Keep `sxt -c <id>` stable. Exact matches may connect directly. Fuzzy and ambiguous matches require selection. Never accept passwords via flags, URLs or history. Resolve the same identity from the TUI and CLI.
- **Secrets** — Choose agent key, key file, keyring reference, Bitwarden reference or prompt. Distinguish SSH password, key passphrase, sudo and interactive challenges. Offer to remember a new password only after successful authentication. Separate changing a saved reference from rotating a remote password. Show other linked profiles before changing a shared credential.
- **Reuse** — Focus the existing tab immediately. For a new shell or SFTP channel, reuse a live verified transport only when the resolved user, credential identity and revision, endpoint, route and trust settings match. Honor policies requiring fresh authentication. Never pool one-off credentials across requests. Keep idle lifetimes bounded and provide “Disconnect all for this login”.

**Acceptance test** — Keep ops and deploy shells open on one alias. Start a transfer as ops, lock the vault, then request a new deploy connection. The transfer retains its identity, the new request follows the lock policy, and no credentials cross users. Show whether existing authenticated sessions remain open when locking. Test password cancellation, unavailable keyring, expired vault session, keyboard-interactive prompts and a changed host key.

## 3. Make SFTP a background workflow

The [file manager](../internal/ui/components/scp_manager.go) invokes a recursive walk from its input handler on each search edit and suppresses most input during file operations. [Transfers](../internal/ssh/sftp.go) create final destination files before copying. The existing two-pane layout is a useful starting point.

```text
 Files   ops@edge-prod    PROD                         2 jobs · 1 decision
 Local  ~/build                         Remote  /srv/releases
 > [x] api.tar.gz      86 MB            [ ] current/                 dir
   [x] notes.txt        4 KB            [ ] api.tar.gz             82 MB
 Upload  api.tar.gz  [=========    ]  72%   6.2 MB/s   4s remaining
 Tab Pane   Space Mark   u Upload   g Get   / Filter   q Queue   ? More
```

| Priority | User-facing behavior | Implementation and acceptance |
| --- | --- | --- |
| First | Type to filter the current directory instantly. Start recursive search explicitly. | Filter cached rows locally. Run bounded, cancellable walks in the background. Stream batches, report skipped folders and discard stale results. A ten-character local filter triggers zero remote requests. |
| First | Show both full paths, user, size and timestamps on a conflict. Offer skip, rename, replace or cancel. | Default to keeping the existing file. Write to a unique sibling temporary file. Check copy, close and expected size. Recheck destination changes before publishing. Use [server-supported replacement](https://pkg.go.dev/github.com/pkg/sftp#Client.PosixRename) only after explicit approval. Where safe replacement is unavailable, offer a new name. |
| First | A transfer keeps running while the user changes tabs. The queue shows progress, rate, ETA, retry, cancel and per-file errors. | Capture immutable job IDs, source, destination and identity at enqueue time. Bound concurrency per connection. Never read a changing panel selection from a worker. Canceling a job leaves the original destination intact. |
| Next | Multi-select, range selection, bookmarks, path completion, back/forward history, hidden files, sort and a single-pane option for narrow screens. | Preserve selection by path on refresh. Use remote slash paths separately from native local paths. Support Unicode. Show symlinks explicitly and avoid following them during recursive operations by default. |
| Next | Directory comparison, dry-run batch plans, resumable transfers and optional verification. | Check source identity and partial contents before resume. If uncertain, restart to a fresh temporary file. Make recursive deletion a separate preview with path, count and identity. |

**Test matrix** — Slow directory listing, 10,000 entries, empty directories, permission failures, concurrent rename, interrupted upload and download, full disk, cancellation near completion, symlink loops, Windows local paths and servers without atomic replacement. Include an active shell sharing the transport. Closing the file view must leave both shell and queued work intact.

## 4. Make tunnel state trustworthy

The [tunnel list](../internal/ui/components/tunnel_manager.go) is scoped to one host. The [toggle handler](../internal/ui/update.go) runs synchronously and constructs a fresh list. [StartTunnel](../internal/tunnel/engine.go) holds the engine lock while connecting and marks a tunnel active before its listener finishes binding. For an empty remote bind address, the list displays loopback while the engine requests a wildcard. The form normally supplies loopback. Actual remote exposure also depends on [server GatewayPorts policy](https://man.openbsd.org/sshd_config#GatewayPorts).

```text
 Tunnels   All hosts                      2 listening · 1 needs attention
   NAME       VIA               LISTENER           STATE        CLIENTS
 > Database   ops@edge-prod     local 127.0.0.1    Listening          2
   Metrics    ops@edge-stage    local 127.0.0.1    Port busy          0
   DevProxy   dev@edge-dev      local 127.0.0.1    Listening          1

 This machine 127.0.0.1:15432  →  edge-prod  →  db.internal:5432
 Space Start/Stop   Enter Details   c Copy address   g Graph   ? More
```

1. **One global inventory.** Keep `t` as a filtered shortcut from a host. Show saved, running and temporary tunnels together. Use a scrollable viewport, stable selection, filter by identity and a full route preview. Label where the listener and destination live. Show the effective local port and distinguish requested remote binding from confirmed information.
2. **Accurate lifecycle.** Separate saved definitions, desired state and live runtime. Use stopped, connecting, binding, listening, retrying, stopping and failed. Only mark listening after bind success. Distinguish listener readiness from target availability. Use per-tunnel cancellation and generation IDs. Never hold the registry lock across a dial. A slow start must not delay stopping another tunnel.
3. **Deliberate exposure.** Normalize bind defaults once across the form, list, graph and engine. Default to loopback. Show a clear warning for broader exposure, with an option to restrict listeners to loopback. Require confirmation before deleting a live definition. Offer stop, drain, or cancel. Keep automatic start configurable per identity and separate from exporting OpenSSH forwarding directives.
4. **Recovery.** Distinguish port conflicts, permission errors, server refusal, unavailable credentials and transport loss. Offer another local port without silently changing a saved endpoint. Retry transient failures with bounded backoff and cancel on manual stop. Pause for trust or authentication decisions. Show what remains running after a shell closes.
5. **Operations.** Add named groups, temporary lifetimes, copyable endpoints, per-direction rates, total bytes, current clients, last error and a sanitized event timeline. Make group failures visible per member. No payload retention by default. If enabled by policy, keep inspection separate from metrics and time-limited.

**Test matrix** — Occupied port, denied bind, empty bind, IPv6, delayed authentication, rapid start/stop, disconnect during bind, multiple profiles with the same tunnel name, failed persistence, stale completion and app exit. Check listener cleanup and session ownership under the race detector.

## 5. Security defaults and release testing

- Offer centrally managed restrictions for vault providers, clipboard use, credential retention, forwarding, capture and telemetry export. Display the source of each restriction. Keep enforcement claims limited to SXT itself.
- Separate a local diagnostic timeline from an optional organization audit sink. Define retention, access, event fields and redaction before enabling export. Avoid terminal contents, payloads and raw provider errors in both.
- Release safety fixes first. Pilot the new launcher with existing users, then enable native tabs and job management. Keep a documented fallback UI that uses the same safe storage layer. Track time to first usable list, connection failures by phase, canceled transfers, failed tunnel starts and config preservation test results.

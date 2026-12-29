# Native SSH configuration and upgrade guide

SXT uses one SSH engine, implemented in Go with
[x/crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh). Interactive sessions, SFTP and
tunnels use this engine. SXT never launches the system SSH or SFTP client. The optional
Bitwarden provider still uses `bw`. Opening another tmux window is a separate, optional user
action.

The [upstream picker](UPSTREAM.md) can route the first SSH connection through SOCKS5 or
HTTP CONNECT, including an SSH jump chain. It reads a separate local catalog and leaves
SSH config intact.

## Review without connecting

Run these commands from the repository root with the Linux review build. The
[example configuration](review.sshconfig) uses fictional destinations. No network connection,
login, keyring lookup or host key enrollment occurs with `-G`.

```sh
./sxt-review -F docs/review.sshconfig -G app
./sxt-review -F docs/review.sshconfig -G reader@app
```

The first command resolves to deploy on port 22. The second selects reader on port 2200 through
a Match rule. Both use the edge jump host on port 2222. The identity path changes with the
login.

| Action | Behavior |
| --- | --- |
| `sxt -test app`, `sxt -test -c ID` | [Authenticate and disconnect](CONTROLS.md#test-a-connection) with the native SSH transport. This contacts the server. |
| `sxt -i` | Read local sources and report the host count without migration. |
| `sxt -G app` | Inspect an alias in your SSH config. Blocked settings produce a nonzero exit. The output contains hostnames and file paths, so review it before sharing. |
| `sxt app`, `sxt reader@app`, `sxt -as reader -ssh app` | Connect directly using the native resolver. Accepts literal hosts covered by wildcard rules. `-F` selects a different source file for this invocation. |
| `sxt -l`, `sxt -c <id>` | Pick a saved profile or connect to its exact ID. |
| `u` on a local profile | [Select a login](CONTROLS.md#alternate-logins) or type a one-time user. Aliases re-evaluate Match rules. Configured identities and agent keys remain available. |
| `s` and `t` | Open the integrated SFTP browser and tunnel manager. |

## Shared configuration

Use `-system-config PATH` to apply a second read-only SSH file to imported aliases and
direct destinations. Only select a trusted file. It can supply routing, login, identity
and trust settings for a destination or any jump host. Preview the result offline.

```sh
./sxt-review -F docs/review.sshconfig -system-config docs/review-system.sshconfig -G reader@app
```

The example keeps the personal port 2200 and appends the company identity after the
personal identities. The SSH configuration tag selects a rule for the reader login.
Inspect the gateway separately with `-G edge` or switch pages with **Tab** in the
[workspace inspector](CONTROLS.md#inspect-ssh-settings).

- Personal rules run first. The first matching scalar value wins. Repeated identity files
  accumulate. Each root file starts a fresh matching scope and resolves relative includes
  from its own directory. A missing explicit root file fails the load.
- Shared rules supply defaults. They cannot enforce a setting already supplied by a user.
  The shared file contributes no host list entries or SXT comment metadata.
- The flag also works with `-i`, `-c`, `-l` and the full workspace. A new SXT window opened
  by the workspace receives the absolute system path. Omit the flag for the original
  single-file behavior. No system configuration file is loaded automatically.
- The first applicable `Tag` supplies the value for subsequent `Match tagged` patterns.
  A wildcard requires a tag. SXT display categories have no effect on matching.
- Explicit `GlobalKnownHostsFile` paths join the personal trust database at each endpoint.
  Use static absolute paths for predictable results. Dynamic substitutions in global
  paths are unsupported. Missing host key files supply no keys. Existing unreadable or
  malformed files fail verification. With a global source configured, mixed-source host
  key updates require manual review outside SXT. No default global paths are added.

## Native support in this review build

The reference is [ssh_config(5)](https://man.openbsd.org/ssh_config). Compatibility is partial.
SXT resolves supported rules from the user's file or the selected alternate file, followed
by optional shared defaults. Native SXT profiles and Bitwarden entries keep their own
connection fields.

| Area | Supported behavior |
| --- | --- |
| Discovery | Literal aliases, multiple names per Host, repeated blocks, case-insensitive keywords, single and double quoted fields, optional equals signs and static Include patterns with bounded recursion. Relative includes use the root config directory. |
| Matching | Ordered first-value resolution, Host wildcards and negation, Match all, host, originalhost, user, localuser and tagged. Static includes are evaluated in their containing scope. |
| Destination | HostName with %h, User, Port, AddressFamily, ConnectionAttempts and ConnectTimeout in seconds. Identity paths support ~/ and common tokens including %h, %n, %r, %p and %u. |
| Credentials | Multiple IdentityFile and CertificateFile values, agent keys, IdentityAgent socket paths or none, IdentitiesOnly, BatchMode, PubkeyAuthentication, PasswordAuthentication, KbdInteractiveAuthentication (also ChallengeResponseAuthentication) and the publickey, password and keyboard-interactive entries of PreferredAuthentications. Existing tagged profiles retain explicit SXT authentication preferences. |
| Routing | Native ProxyJump with a comma-separated chain and optional user and port per hop. Jump aliases resolve independently. Cycles, ambiguous nested routes and excessive depth are blocked. Each hop can request its own interactive login. |
| Trust | UserKnownHostsFile, GlobalKnownHostsFile, HostKeyAlias and strict verification at every hop. By default, unknown, changed and revoked keys fail the handshake. Saved algorithms are preferred as in [OpenSSH HostKeyAlgorithms](https://man.openbsd.org/ssh_config.5#HostKeyAlgorithms). A [profile fingerprint](CONTROLS.md#profile-fingerprint) can independently verify a specific public key. Revocations still apply. The workspace offers [first-use approval](CONTROLS.md#unknown-host-keys) and [explicit review of changed keys](CONTROLS.md#changed-host-keys) for eligible personal known_hosts records. Custom trust files remain read-only. Weaker StrictHostKeyChecking modes never disable verification. |
| Connection health | ServerAliveInterval and ServerAliveCountMax govern periodic SSH keepalive requests and the outstanding reply timeout. |
| Forwarding | TCP LocalForward, RemoteForward and DynamicForward become entries in the tunnel manager. Start them explicitly. Existing SXT metadata can retain its original auto-start flag. |

When preferring a saved algorithm, SXT uses the host key list from Go’s
`ssh.SupportedAlgorithms()`. Servers limited to legacy SHA-1 RSA signatures or DSA may fail
negotiation. Go FIPS mode retains its own negotiation defaults.

**Interactive login.** Shells, SFTP and manually started tunnels keep one SSH handshake
open for multiple factors. Check the destination or jump host above the server's questions.
Answers are masked even when the server requests echo. A password from the keyring is only
used for password authentication. SXT never fills a server challenge with that password.
Enter advances through the questions. Esc cancels the pending operation. The TUI allows two
minutes per round, including time waiting for a background tab to receive focus. Each endpoint
allows 16 rounds, with at most 16 questions and 8 KiB of prompt text per round.

The native default order is publickey, password, keyboard-interactive. To prefer a server's
interactive login, set `PreferredAuthentications publickey,keyboard-interactive,password`.
`BatchMode yes` suppresses prompts for that endpoint. Auto-started tunnels and direct CLI
connections without terminal input cannot prompt. Set `ConnectionAttempts` from 1 to 100 for
transport retries one second apart within the dial budget. Verification and authentication
failures never trigger a redial. The network timeout pauses during an interactive prompt.

**User certificates.** Set `CertificateFile` to an OpenSSH user certificate and provide its
matching signer through `IdentityFile` or the SSH agent. SXT expands the same configured tokens
as identity paths and tries matching certificates first. Without an explicit certificate list it
checks the `-cert.pub` companion of each file identity. `CertificateFile none` disables
companion discovery. The SSH server validates the certificate authority and principals. Local
checks reject an expired, premature or wrong-type certificate. With explicit paths, at least one
must match a signer unless the only setting is `none`. Normal configured login methods can still
be tried by the SSH library. Use server policy to require certificates. Inspect explicit paths
offline with `sxt -G alias`.

**Limits.** Unsupported routes and unrecognized directives block affected connections. SXT never
runs configuration-supplied shell commands. ProxyCommand, Match exec, dynamic includes, custom
algorithm policies and CA signature algorithm restrictions are examples of unsupported settings.
Some options including ControlMaster, agent forwarding, X11 forwarding, environment forwarding
and compression are reported as ignored by `-G`. Direct FIDO device support and full
OpenSSH parity remain future work.

## Data ownership and rollback

- [Settings and custom keys](CONTROLS.md) live in `settings.json` and named layouts in
  `workspaces.json` under `~/.config/ssh-x-term`. Layouts refer to profiles by provider and ID.
  Neither file stores credentials or shell contents.
- Bitwarden profile edits merge the current login item before replacement. The adapter checks
  its revision when present, retains unrelated fields and URIs, and writes configured tunnels to
  a hidden `sxt_tunnels` custom field. Closing SXT or canceling a vault read does not lock the
  external CLI session.

- Discovery leaves SSH config, includes and legacy `~/.config/ssh-x-term/ssh-x-term.json`
  untouched. SXT can [edit one personal Host block](CONTROLS.md#edit-imported-profiles)
  after review and backup. Includes, system defaults and legacy JSON stay read-only.
  SXT leaves prior backups, migration markers and private key files alone.
  Existing IDs link to system keyring records. For older SXT blocks with a stored ID and a
  multi-word Host line matching the stored display name, the entire label represents one
  profile. Ordinary multi-alias Host rules still produce separate rows. Untagged aliases receive
  deterministic local IDs. Duplicate IDs produce an error to avoid choosing the wrong
  credential.
- Local additions and per-ID overrides live in `~/.config/ssh-x-term/profiles.json`. Rename
  changes the display label. Delete hides an import without touching its credentials.
  Remove an imported ID's `hidden` override with
  SXT closed to restore visibility.
- [Host tags](CONTROLS.md#host-tags) live in `~/.config/ssh-x-term/tags-v1.json`. Local and
  vault profiles use separate ID namespaces. Names with bracketed text remain literal. Grouping
  by tag never overwrites manual ranks.
- Personal Bitwarden favorites, pins and ordering live in
  `~/.config/ssh-x-term/vault-layout-v1.json` for the external CLI and in the account directory
  for [SXT profiles](CONTROLS.md#bitwarden-accounts). Pinning and reordering do not edit shared
  login items. Master passwords and session keys are passed via child-process environment
  variables using the [Bitwarden CLI](https://bitwarden.com/help/cli/) and its
  [login options](https://github.com/bitwarden/clients/blob/main/apps/cli/src/program.ts). The optional
  six-digit authenticator code is passed through the CLI prompt using standard input.
  [Local vault locking](CONTROLS.md#vault-idle-lock) releases the adapter and cached items.
  Account selection and CLI-managed vault data persist independently.
- Writes use a private temporary file, an exclusive lock file and replacement after flushing.
  Reload if another instance changed the snapshot. An interrupted writer may leave a `.lock`
  file. Check for active writers before removing a stale lock. File replacement and OS keyring
  updates cannot form a crash-proof transaction.
- Before a downgrade, back up both SXT data and all SSH configuration files. Older versions do
  not read the new profiles file and may migrate the main SSH config on first load. Compare
  existing `config.backup.*` files manually before restoring any lost directives. Never
  overwrite newer changes blindly.

## Further work

1. Add source file and line provenance, broader Match and token coverage, and more
   cross-platform compatibility fixtures.
2. Add explicit first-use trust review and scoped policy controls.
3. Extend the native tabs, tiled panes, stored workspace layouts and background SFTP queue with
   verified transport sharing and durable transfer checkpoints across restarts. See the
   [v3 design plan](V3_DESIGN.md) and [workspace roadmap](UX_ROADMAP.md).

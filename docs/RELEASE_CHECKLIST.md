# SSH-X-Term 3.3.0 release checklist

Use this checklist to see which SSH, SFTP, tunnel and interface changes have been
tested locally and which checks still need a specific device, account or operating system.
See [what changed in v3](../CHANGELOG.md) for the user-facing changes and
[the original design](V3_DESIGN.md) for the issues that led to them.

## Verified locally

- [x] Exercise the [disposable OpenSSH guest](VM_TESTS.md) with direct SSH, a jump host,
  SFTP, forwarding, listener recovery, SOCKS5 and HTTP CONNECT upstreams.
- [x] Verify SOCKS5 client admission, masking, pause, disconnect and resume in the terminal.
  Check route traffic charts and SSH round-trip timing.
- [x] Exercise listener and upstream credentials in an isolated Linux keyring.
  Check proxy address and diagnostic copying in a separate X11 session.
- [x] Scan the source and all five local release builds. The release workflow repeats
  the scans on its own artifacts before tagging.
- [x] Review personal SSH edits, private backups, canceled drafts and keyring rollback.
- [x] Verify first-use consent and SSH and SFTP retries against disposable loopback servers.
- [x] Check keyboard and mouse controls in the centered editor and identity picker.
- [x] Check terminal screen scrolling, cursor visibility, RGB output and history clearing.
- [x] Verify that the README preview loops, all 13 video chapters open and the npm package
  links to the tagged media without including local review files.
- [x] Load legacy JSON and tagged SSH imports without changing source files or keyring IDs.
- [x] Exercise user certificates through a jump server, host-key changes and fingerprint pins.
- [x] Authenticate to a loopback gateway with a password and challenge and reach SFTP
  through a destination certificate followed by two independent challenge rounds.
  Reconnect after replacing the synthetic certificate and verify its new serial with the
  same resolved profile. Check cancellation, background prompt ownership, strict host
  verification and noninteractive mode.
- [x] Start a loopback listener with a manual challenge and verify the same unattended
  route cannot prompt. Open an SFTP connection with a selected alternate password.
- [x] Exercise alternate SSH and SFTP login selection, per-login keyring separation, stale
  writes and destination changes with disposable profiles and a mock keyring.
- [x] Check [Bitwarden CLI 2026.1.0](../CONTRIBUTING.md#certificate-renewal-and-optional-bitwarden-cli-check)
  against an empty isolated directory. Verify signed-out status and the available
  login and unlock options. No live credentials were used.
- [x] Simulate Bitwarden browser SSO and account verification with a test CLI. Verify
  cancellation, late replies and the separate vault unlock step.
- [x] Compare 20 native settings against offline OpenSSH output for three synthetic
  destinations. Check include roots, per-hop settings and global host key revocations.
- [x] Load 1,000 and 10,000 synthetic profiles. Verify all IDs, the last search result and
  the original include file in the 10,000-host fixture.
- [x] Test isolated CLI status, profile switching, simulated lock and account mismatch,
  vault item round trips and separate account data directories.
- [x] Test the six-digit authenticator prompt with a disposable CLI fixture. Check that the
  code and master password are absent from process arguments.
- [x] Verify manual and idle vault locks. Keep live terminals running and discard pending
  authentication. Test clipboard expiry and preservation of newer copies with a fake provider.
- [x] Exercise real GNOME Keyring storage and X11 clipboard expiry on Fedora Linux 43
  x86-64 using the [isolated desktop check](../CONTRIBUTING.md#native-linux-desktop-check).
  Verify alternate login removal, vault lock and preservation of newer copies. Interactive
  unlock dialogs, desktop clipboard history, Wayland and other operating systems remain open.
- [x] Check listener approval in the dashboard, per-host manager and graph. Skip exposed
  auto-starts. Detect overlapping local, SOCKS5 and remote listener reservations.
- [x] Drop a loopback SSH transport and verify that the local listener releases its port.
  Exercise shutdown with an idle forwarding client and a pending transfer.
- [x] Exercise SFTP interruption, cancellation and concurrent destination creation. Simulate
  disk exhaustion, short writes and errors on close.
- [x] Repeat disk-backed uploads and downloads on Linux Btrfs with delayed replies.
  Exercise cancellation, competing destination writes, a dropped connection, cleanup
  warnings and a fresh retry. Repeat profile stale-write checks on the same filesystem.
- [x] Run Go tests, race detection, vet, exported documentation checks, module verification,
  formatting checks and the source line-width check.
- [x] Rehearse all five cross-builds, a versioned Go installation via a local proxy, a staged
  npm installation, Homebrew rendering and PowerShell staging of the Windows package.

These checks use synthetic data. They do not establish production performance or native
behavior on every supported platform. See the [reproduction commands](../CONTRIBUTING.md).

## Optional Linux VM verification

Run [the disposable OpenSSH check](VM_TESTS.md) for SSH, SFTP and proxy changes.
Record the kernel, OpenSSH and QEMU versions with the results. Keep real deployment
checks separate from this single-guest test.

## Before broad deployment

The [OpenSpec change](../openspec/changes/) named `verify-v3-pilot` owns the remaining
task checkboxes. Run `openspec list` for progress. Use the checks below to collect
evidence for the same six tasks in order.

- **Check SSH policy.** Test representative configurations against the
   [compatibility guide](OPENSSH_COMPATIBILITY.md). Shared defaults require `-system-config`.
   Verify certificate renewal against your CA and multi-factor challenges on each gateway
   and destination. Direct FIDO device support remains outstanding.
- **Test Bitwarden sign-in.** Exercise sign-in, MFA, SSO where required, collection
   permissions, account changes, lock and logout policies with test accounts.
   Confirm the CLI version accepts the authenticator code via its standard input prompt.
   Verify browser SSO and unlock with your identity provider. Check the external CLI
   workflow for other challenges.
- **Check secret handling.** Verify native keychain prompts, clipboard managers, local vault
   locks and CLI cache retention. A local SXT lock leaves the external CLI alone.
   Account changes leave SSH sessions running.
   Inspection is opt-in. The dashboard reads counters independently of packet capture.
- **Exercise recovery.** Repeat interruption and concurrency tests on real filesystems and
   high-latency links. Test full disks, large directories and the target operating systems.
   Transfer jobs do not survive restart.
- **Verify release provenance.** The [workflow](../.github/workflows/go.yml) only
   publishes after explicit dispatch on main. Verify real hosted attestations,
   downstream installs, platform signing requirements and rollback on each platform.
   A cross-build alone gives no evidence about native keychain or terminal behavior.
- **Obtain independent review.** Security and organization-specific compliance reviews
   remain outstanding. Local checks do not certify the release.

## Pilot record

For each trial, record the candidate commit and checksum, date, operating system, terminal
and relevant CLI versions, scenario, expected and actual outcome, reviewer, evidence
reference and rollback decision. Use sanitized labels. Keep the detailed evidence private.
Only close a task after reviewing all supported target environments for that task.

Start with non-production profiles and disposable vault items. Keep the prior binary
and private configuration backups. Record which server policies, login flows, terminal
emulators and operating systems passed before expanding the pilot.

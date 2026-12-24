# SSH-X-Term 3.0.0 release checklist

**Recommended scope — controlled pilot.** Treat these local results as evidence for
a pilot. Production approval depends on your SSH policies, authentication methods,
operating systems and release controls. The [earlier proposal](V3_DESIGN.md)
records the baseline before the workspace redesign.

## Local verification

- **SSH.** Tests cover read-only imports, changed host keys, profile fingerprints and an
  SFTP connection authenticated with a user certificate through an SSH jump server.
- **Bitwarden.** Tests cover isolated CLI status, profile switching, simulated lock and
  account mismatch, vault item round trips and separate account data directories.
- **Workspace.** Linux checks cover multiple loopback SSH sessions, pane movement in
  tmux, transfer cancellation, route persistence and live forwarding counters.
- **Packages.** Local checks cover all five cross-builds, a versioned Go installation
  from a temporary module proxy, a staged npm installation, Homebrew formula rendering
  and PowerShell staging of the Windows package.
- **Code.** Checks include unit tests, the race detector, vet, exported documentation,
  module integrity, source formatting, version consistency and the Go line-width budget.

## Before broad deployment

1. **Check SSH policy.** Test representative configurations against the
   [compatibility guide](OPENSSH_COMPATIBILITY.md). System-wide SSH policy is not merged.
   Verify user certificate renewal against your CA. Direct FIDO device support and
   keyboard-interactive authentication remain outstanding.
2. **Verify real vault access.** Exercise sign-in, MFA, SSO where required, collection
   permissions, account changes, lock and logout policies with test accounts.
   The in-app OTP uses the CLI code argument. Review local process visibility rules.
3. **Check secret handling.** Verify native keychain prompts, clipboard policy, lock
   behavior and CLI cache retention. Account changes leave SSH sessions running.
   Inspection is opt-in. The dashboard reads counters independently of packet capture.
4. **Exercise recovery.** Test interrupted links, disk exhaustion, concurrent clients,
   production-scale directories and the target operating systems. Transfer jobs do not
   survive restart.
5. **Verify release provenance.** The [workflow](../.github/workflows/go.yml) only
   publishes after explicit dispatch on main. Verify real hosted attestations,
   downstream installs, platform signing requirements and rollback on each platform.
   A cross-build alone gives no evidence about native keychain or terminal behavior.
6. **Obtain independent review.** Security and organization-specific compliance reviews
   remain outstanding. Local checks do not certify the release.

Start with non-production profiles and disposable vault items. Keep the prior binary
and private configuration backups. Record which server policies, login flows, terminal
emulators and operating systems passed before expanding the pilot.

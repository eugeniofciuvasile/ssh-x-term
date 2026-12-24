# Workspace review checklist

**Recommended scope — controlled pilot.** Local verification covers core flows. A production decision still depends on the organization's SSH policies, authentication methods, operating systems and release controls. This is a review of the current checkout. The [earlier release proposal](V3_DESIGN.md) describes the historical baseline.

| Area | Evidence in this checkout | Before broad deployment |
| --- | --- | --- |
| SSH configuration | Read-only import tests and local SSH handshakes, including a jump server, host key changes and profile fingerprints | Test representative configuration sets with the [compatibility guide](OPENSSH_COMPATIBILITY.md). System-wide SSH policy is not merged. Certificates, FIDO and keyboard-interactive authentication remain unsupported. |
| Bitwarden | Isolated CLI status and profile switching, simulated lock and account mismatch, vault item round trips | Exercise real sign-in, MFA, SSO where required, collection permissions, account changes, lock and logout policies with test accounts. The in-app OTP uses the CLI code argument. Review whether that is acceptable under local process visibility rules. |
| Secrets and sessions | Separate data directories for configured accounts, opt-in tunnel inspection and session-only notifications | Verify keychain prompts, clipboard policy, lock behavior and CLI cache retention on managed devices. Account changes leave active SSH sessions running. |
| Terminals and transfers | Linux loopback SSH and SFTP, tmux pane operations, transfer cancellation and local staging tests | Test interrupted links, disk exhaustion, concurrent clients, production-scale directories and the target operating systems. Transfer jobs do not survive restart. |
| Release and recovery | The [workflow](../.github/workflows/go.yml) requires tests before its release job. It can publish from main after all targets build and GitHub attests their provenance. Local installer tests cover interrupted and mismatched downloads. | Verify the hosted attestations and downstream package installs. Confirm release approvals and platform signing requirements. Rehearse a deployment and restore using the exact reviewed artifact. A cross-build alone gives no evidence about native keychain or terminal behavior. |
| Assurance | Go tests, race detector, vet, dependency integrity and formatting checks | An independent security review and organization-specific compliance review remain outstanding. Local checks do not certify the release. |

Start with a small set of non-production profiles and disposable vault items. Keep the prior binary and private configuration backups. Record which server policies, login flows, terminal emulators and operating systems passed before expanding the pilot.

# SSH-X-Term specifications

The current specs describe behavior in the source tree. Read a capability before changing
it, then review the active proposals in [changes](changes/). Historical proposals remain
in [the archive](changes/archive/). The [deployment checklist](../docs/RELEASE_CHECKLIST.md)
explains how to collect evidence for the open `verify-v3-pilot` tasks. Use `openspec list`
to see the number of tasks completed in each active change.

| Capability | Guide |
| --- | --- |
| [Host inventory](specs/host-inventory/spec.md) | [README.md](../README.md#first-run) |
| [Native SSH configuration](specs/ssh-config/spec.md) | [docs/OPENSSH_COMPATIBILITY.md](../docs/OPENSSH_COMPATIBILITY.md#native-support-in-this-review-build) |
| [Host verification](specs/host-trust/spec.md) | [docs/CONTROLS.md](../docs/CONTROLS.md#ssh-authentication) |
| [SSH login](specs/ssh-login/spec.md) | [docs/CONTROLS.md](../docs/CONTROLS.md#ssh-authentication) |
| [Bitwarden access](specs/vault-access/spec.md) | [docs/CONTROLS.md](../docs/CONTROLS.md#browser-sso) |
| [Terminal workspace](specs/terminal-workspace/spec.md) | [README.md](../README.md#tabs-and-panes) |
| [SFTP and transfers](specs/file-transfers/spec.md) | [README.md](../README.md#background-transfers) |
| [Tunnels and observability](specs/tunnel-routes/spec.md) | [docs/TUNNELS.md](../docs/TUNNELS.md#reading-a-reverse-forward) |
| [Workspace controls](specs/workspace-controls/spec.md) | [README.md](../README.md#workspace-and-appearance) |
| [Release distribution](specs/distribution/spec.md) | [Maintainer guide](../PUBLISHING.md) |

## Work on a feature

Use the [OpenSpec CLI](https://github.com/Fission-AI/OpenSpec/blob/main/docs/cli.md).
CI uses version 2.1.1 with Node 24. A standalone CLI also works. This repository uses the
standard spec-driven schema without editor-specific integrations. No setup command is
needed after cloning. OpenSpec is development tooling only.

```sh
openspec list --specs
openspec list
openspec new change improve-file-search
openspec instructions proposal --change improve-file-search
openspec status --change improve-file-search
```

1. Describe the problem, affected capabilities and user impact in the proposal. Record
   implementation decisions in the design. Write added, modified or removed requirements
   in the change's spec files. Use the CLI instructions for each artifact.
2. In each new or modified requirement, put a reference line before the scenarios.
   Paths start at the repository root. Use the exact name of a Go test or a release check.
   For a check that requires human review, use `manual:docs/file.md#procedure` to reference
   the actual procedure. Checking a reference never marks a manual task complete.

   ```text
   Guide `docs/CONTROLS.md#alternate-logins` · Check `TestAlternateLoginPicker`
   ```

3. Use checkboxes in `tasks.md` for code, tests, documentation and any manual verification.
   Check them off as evidence becomes available. Run the [project checks](../CONTRIBUTING.md)
   and review the scenarios against the actual behavior. The reference check detects renamed
   tests and guide headings. It cannot establish that the text and assertions agree.
4. Validate the change, review it and archive it when complete. Inspect the resulting diff
   in `openspec/specs`, update this index for new capabilities and rerun all checks.

```sh
openspec validate improve-file-search --strict
openspec archive improve-file-search
openspec validate --all --strict --no-interactive
openspec validate --archived --strict --no-interactive
python3 scripts/check-spec-coverage.py
```

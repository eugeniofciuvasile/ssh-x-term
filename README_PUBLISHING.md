# Package channel setup

The [maintainer checklist](PUBLISHING.md) covers release preparation, validation and recovery. This page lists the integration points for maintainers.

| Channel | Configuration and files |
| --- | --- |
| GitHub Releases | The [release job](.github/workflows/go.yml) needs contents, Actions, OIDC, attestation and artifact metadata permissions to attest the build, create a tag, publish and dispatch downstream jobs. Check branch and tag protection rules. |
| npm | The publish job checks out the tag, verifies the attested checksum manifest, sets the package version in that checkout and packs it with Node.js 24. It requests an OIDC identity token. Configure trusted publishing for the repository workflow. The [installer](install.js) verifies the download against the packaged checksum before replacing the binary under `~/.ssh-x-term`. The [launcher](index.js) invokes the executable. |
| Homebrew | [homebrew.yml](.github/workflows/homebrew.yml) uses `HOMEBREW_TAP_TOKEN` to update the separate homebrew-tap repository. It renders [the template](.github/homebrew-formula.rb.template) with release versions and checksums. |
| Chocolatey | [chocolatey.yml](.github/workflows/chocolatey.yml) uses `CHOCOLATEY_API_KEY` for publication. It updates the [nuspec](chocolatey/ssh-x-term.nuspec) and installer checksum in its checkout before packing. |

Configure credentials through repository or registry settings. Never commit tokens, include credentials in issue reports or print their contents in diagnostic logs. The Go test jobs need no publishing credentials.

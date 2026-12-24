# Package channel setup

The [release checklist](PUBLISHING.md) covers preparation and recovery. Each release starts
with a manual dispatch from main. A normal push runs tests only.

## GitHub Releases

The [release workflow](.github/workflows/go.yml) needs repository contents, Actions, OIDC,
attestation and artifact metadata permissions. Confirm branch and tag protection rules
and that the repository supports artifact attestations. No signing credentials belong in
source control.

## npm

Configure trusted publishing for this repository and the `go.yml` workflow. Node.js 24
stages a temporary npm package after verifying the release manifest. The registry README
uses versioned links to the repository, keeping video and image files out of the tarball.
The [installer](install.js) checks the selected binary against the embedded manifest before
replacing the file under `~/.ssh-x-term`. The [launcher](index.js) invokes the executable.

## Homebrew

The [tap workflow](.github/workflows/homebrew.yml) needs `HOMEBREW_TAP_TOKEN` to update
the external tap. The [formula template](.github/homebrew-formula.rb.template) receives
checksums from four verified artifacts. Test both architectures on macOS and Linux.

## Chocolatey

The [Windows workflow](.github/workflows/chocolatey.yml) needs `CHOCOLATEY_API_KEY` for
publication. It stages the [package specification](chocolatey/ssh-x-term.nuspec), checks
the installer version and fills its SHA256 digest. Test the actual shim on Windows x64
using the [Chocolatey checklist](chocolatey/README.md).

## Go

The public module proxy discovers the repository's `v3.0.0` tag through the `/v3`
module path. The path for command installation ends in `/v3/cmd/sxt`.

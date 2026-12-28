# Distribution

SXT 3.2.0 uses the same `sxt` command across distribution channels. Verify that
`sxt --version` reports the expected version before connecting.

| Platform | Release asset suffixes | Distribution |
| --- | --- | --- |
| Linux | `linux-amd64`, `linux-arm64` | GitHub, npm, Homebrew, Go |
| macOS | `darwin-amd64`, `darwin-arm64` | GitHub, npm, Homebrew, Go |
| Windows | `windows-amd64.exe` | GitHub, npm, Chocolatey, Go |

The macOS test suite runs on Apple Silicon for pull requests and Intel Macs for
main and release builds. The [build script](scripts/build-release.sh) checks the embedded
operating system and architecture of every binary before writing the checksum manifest.

Release filenames start with `ssh-x-term-`. The [build workflow](.github/workflows/go.yml)
builds five targets from the tested commit and requests GitHub attestations for the binaries
and checksum manifest. These are build provenance records. They do not provide Apple
notarization or Windows Authenticode signatures.

## Verify a standalone download

Download the binary and `SHA256SUMS` from the same
[GitHub release](https://github.com/eugeniofciuvasile/ssh-x-term/releases). For Linux x64,
check the attested binary using the GitHub CLI.

```sh
gh attestation verify ssh-x-term-linux-amd64 \
  --repo eugeniofciuvasile/ssh-x-term \
  --signer-workflow eugeniofciuvasile/ssh-x-term/.github/workflows/go.yml
```

With a trusted source commit ID, use the [release verification script](scripts/verify-release.sh)
to check the manifest against that commit and compare one or more files. See the
[official attestation guide](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations).
Older releases may lack attestations.

## Install from source

The Go module uses the major-version suffix `/v3`. Install the command with
`go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@v3.2.0`.
Use `go install ./cmd/sxt` in a checkout to test unpublished work. Library consumers can import
`github.com/eugeniofciuvasile/ssh-x-term/v3/pkg/sshutil`.

See the [installation guide](README.md#installation), [upgrade notes](MIGRATION.md),
[release checklist](PUBLISHING.md) and [channel setup](README_PUBLISHING.md).

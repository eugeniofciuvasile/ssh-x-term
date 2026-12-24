# Distribution

SXT builds one Go executable per operating system and architecture. The published package version can lag behind this checkout. See the [README](README.md) to build the review version or use a package manager.

| Platform | Release asset suffixes | Distribution |
| --- | --- | --- |
| Linux | `linux-amd64`, `linux-arm64` | GitHub, npm, Homebrew |
| macOS | `darwin-amd64`, `darwin-arm64` | GitHub, npm, Homebrew |
| Windows | `windows-amd64.exe` | GitHub, npm, Chocolatey |

The full asset name starts with `ssh-x-term-`. The release workflow attests each binary and its `SHA256SUMS` manifest. The npm tarball includes that manifest. Install from a published package or build from source with Go. The [build workflow](.github/workflows/go.yml) defines the targets and release triggers.

## Maintainer references

- [Publishing checklist and recovery](PUBLISHING.md)
- [Channel setup](README_PUBLISHING.md)
- [Actions entry points](.github/DISTRIBUTION.md)
- [Chocolatey package](chocolatey/README.md)
- [Homebrew formula template](.github/homebrew-formula.rb.template)

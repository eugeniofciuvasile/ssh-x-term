# Chocolatey package

The package installs `sxt.exe` on Windows x64. Chocolatey downloads the matching release asset,
checks its SHA256 digest and creates the `sxt` shim. The package does not embed an executable.

## Install from the community feed

After publication, run these commands from an elevated PowerShell session.

```powershell
choco install ssh-x-term --version=3.2.0 -y
sxt --version
```

## Test a release locally

Start from the repository root with PowerShell 7 and an independently verified Windows binary.
The staging script refuses to reuse an existing output directory. It leaves the tracked package
templates untouched.

```powershell
./scripts/prepare-chocolatey.ps1 -Version 3.2.0 `
  -Binary ./dist/ssh-x-term-windows-amd64.exe -Destination ./dist/chocolatey-3.2.0
Set-Location ./dist/chocolatey-3.2.0
choco pack ssh-x-term.nuspec
```

The [installer](tools/chocolateyinstall.ps1) reads the matching GitHub release URL. Test the
package on a disposable Windows machine once that asset is available.

```powershell
choco install ssh-x-term --version=3.2.0 --source . -y
Get-Command sxt
sxt --version
choco uninstall ssh-x-term -y
```

The [publication workflow](../.github/workflows/chocolatey.yml) verifies the signed release
manifest and stages the package before packing, publishing and uploading its artifact. It needs
the repository's Chocolatey API key. See the [maintainer checklist](../PUBLISHING.md).

## Investigate a scan note

The community page reports metadata validation, install and uninstall verification,
and malware scan results separately. An approved package can have a scan note.
Open **Virus Scan Results** for the version in question. Compare the package hash
with the uploaded workflow artifact and the Windows executable hash with the
attested release manifest. Check the linked reports for the affected file and
engines. Treat unexplained findings as unresolved until reviewed. Do not disable
endpoint protection or skip checksum verification.

# Stage a package beside the verified executable. Leave the source templates intact.
param(
    [Parameter(Mandatory)][ValidatePattern('^3\.\d+\.\d+$')][string]$Version,
    [Parameter(Mandatory)][string]$Binary,
    [Parameter(Mandatory)][string]$Destination
)

$ErrorActionPreference = 'Stop'
$source = Join-Path $PSScriptRoot '../chocolatey'
$spec = Join-Path $source 'ssh-x-term.nuspec'
$installer = Join-Path $source 'tools/chocolateyinstall.ps1'
$xml = Get-Content -LiteralPath $spec -Raw
$script = Get-Content -LiteralPath $installer -Raw
if (([xml]$xml).package.metadata.version -ne $Version) {
    throw 'The package specification does not match the release version.'
}
if (-not $script.Contains("`$version = '$Version'")) {
    throw 'The installer does not match the release version.'
}
if (-not $script.Contains('PLACEHOLDER_CHECKSUM')) {
    throw 'Missing installer checksum placeholder.'
}
$hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $Binary).Hash
$script = $script.Replace('PLACEHOLDER_CHECKSUM', $hash)
$target = New-Item -ItemType Directory -Path $Destination
Copy-Item -LiteralPath $spec -Destination $target.FullName
Copy-Item -LiteralPath (Join-Path $source 'tools') -Destination $target.FullName -Recurse
$rendered = Join-Path $target.FullName 'tools/chocolateyinstall.ps1'
[IO.File]::WriteAllText($rendered, $script)

$ErrorActionPreference = 'Stop'

$packageName = 'ssh-x-term'
$toolsDir = "$(Split-Path -parent $MyInvocation.MyCommand.Definition)"
$version = '3.0.0'

if (-not [Environment]::Is64BitOperatingSystem) {
  throw 'SSH-X-Term requires 64-bit Windows.'
}

$base = 'https://github.com/eugeniofciuvasile/ssh-x-term/releases/download'
$packageArgs = @{
  packageName    = $packageName
  fileFullPath   = Join-Path $toolsDir 'sxt.exe'
  url64bit       = "$base/v$version/ssh-x-term-windows-amd64.exe"
  checksum64     = 'PLACEHOLDER_CHECKSUM'
  checksumType64 = 'sha256'
}

Get-ChocolateyWebFile @packageArgs

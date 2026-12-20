#Requires -Version 7.0
[CmdletBinding()]
param([switch]$Test,[switch]$PublicPlayback,[switch]$Desktop)
# Keep all environment changes in a disposable PowerShell 7 process.
$arguments = @()
if ($Test) { $arguments += '-Test' }
if ($PublicPlayback) { $arguments += '-PublicPlayback' }
if ($Desktop) { $arguments += '-Desktop' }
& (Join-Path $PSHOME 'pwsh.exe') -NoProfile -File (Join-Path $PSScriptRoot 'scripts/build-local.ps1') @arguments
if ($LASTEXITCODE -ne 0) { throw 'MyBilibili 构建或测试失败，详见上面的输出。' }

#Requires -Version 7.0
[CmdletBinding()]
param([switch]$Desktop)
# Run this script using pwsh -File so the tool paths stay local to the build.
$ErrorActionPreference = 'Stop'
$desktopDir = [Environment]::GetFolderPath('DesktopDirectory')
. "$PSScriptRoot/env.ps1"
$ProgressPreference = 'SilentlyContinue'
Set-Location -LiteralPath $project
$release = Join-Path $project 'dist'
$version = (Get-Content -LiteralPath 'mygo.json' -Raw | ConvertFrom-Json).version
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Unexpected product version.' }
$files = @('MyBilibili.exe','libmpv-2.dll','LICENSE','LICENSE-MARGIN','NOTICE','mpv-Copyright','mpv-LICENSE.GPL','mpv-LICENSE.LGPL')
$size = 0
foreach ($file in $files) {
    $entry = Get-Item -LiteralPath (Join-Path $release $file)
    if ($entry.PSIsContainer -or $entry.Length -le 0) { throw "Missing release file $file" }
    $size += $entry.Length
}
if ((Get-Item -LiteralPath "$release\MyBilibili.exe").VersionInfo.ProductVersion -ne $version) { throw '请先运行 build.ps1 更新 dist。' }
. "$PSScriptRoot/libmpv.ps1"
if ((Get-FileHash -LiteralPath "$release\libmpv-2.dll").Hash -ne $mpvDllHash) { throw 'dist 中的 libmpv 校验失败。' }
$compiler = Join-Path $local 'nsis-3.13\Bin\makensis.exe'
if (!(Test-Path -LiteralPath $compiler)) {
    $archive = Join-Path $env:TMP 'nsis-3.13.zip'
    $expected = 'ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8'
    Invoke-WebRequest 'https://github.com/egoist/mygo/releases/download/nsis-3.13/nsis-3.13.zip' -OutFile $archive -TimeoutSec 120
    if ((Get-FileHash -LiteralPath $archive).Hash -ne $expected) { throw 'NSIS 归档校验失败。' }
    tar.exe -xf $archive -C $local
    if ($LASTEXITCODE -ne 0) { throw '无法解压 NSIS。' }
    Remove-Item -LiteralPath $archive
}
$work = Join-Path $local 'setup'
[void][IO.Directory]::CreateDirectory($work)
$iconFile = Join-Path $work 'MyBilibili.ico'
$icon = [System.Drawing.Icon]::ExtractAssociatedIcon((Join-Path $release 'MyBilibili.exe'))
$stream = [IO.File]::Create($iconFile)
try { $icon.Save($stream) } finally { $stream.Dispose(); $icon.Dispose() }
# Never enumerate dist. It can contain the current user's live credentials, profile and cache.
$installList = Join-Path $work 'files.nsh'
$deleteList = Join-Path $work 'remove.nsh'
$files | ForEach-Object { 'File "' + (Join-Path $release $_).Replace('$','$$') + '"' } | Set-Content $installList -Encoding utf8BOM
$files | ForEach-Object { 'Delete "$INSTDIR\' + $_ + '"' } | Set-Content $deleteList -Encoding utf8BOM
$fileName = "MyBilibili-Setup-$version-x64.exe"
$output = Join-Path $work $fileName
$sizeKB = [int][math]::Ceiling($size / 1KB)
& $compiler '-V2' '-INPUTCHARSET' 'UTF8' "/DVERSION=$version" "/DOUTPUT=$output" "/DICON=$iconFile" "/DSIZEKB=$sizeKB" "/DPAYLOAD=$installList" "/DREMOVE_LIST=$deleteList" "$PSScriptRoot\windows.nsi"
if ($LASTEXITCODE -ne 0 -or !(Test-Path -LiteralPath $output)) { throw 'NSIS 生成安装包失败。' }
$hash = (Get-FileHash -LiteralPath $output).Hash
if ($Desktop) {
    $dest = Join-Path $desktopDir $fileName
    if ((Test-Path -LiteralPath $dest) -and (Get-FileHash -LiteralPath $dest).Hash -ne $hash) {
        $dest = Join-Path $desktopDir ("MyBilibili-Setup-$version-x64-" + $hash.Substring(0,8) + '.exe')
    }
    if (!(Test-Path -LiteralPath $dest)) { [IO.File]::Copy($output,$dest,$false) }
    if ((Get-FileHash -LiteralPath $dest).Hash -ne $hash) { throw '桌面副本校验失败。' }
    Write-Output $dest
}
Get-FileHash -LiteralPath $output

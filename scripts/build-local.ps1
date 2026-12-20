#Requires -Version 7.0
param([switch]$Test,[switch]$PublicPlayback,[switch]$Desktop)
. "$PSScriptRoot/env.ps1"
Set-Location -LiteralPath $project
$ProgressPreference = 'SilentlyContinue'
. "$PSScriptRoot/libmpv.ps1"
if (!(Test-Path -LiteralPath "$env:GOROOT/bin/go.exe")) {
    $file = 'go1.27.5.windows-amd64.zip'
    $archive = Join-Path $env:TMP $file
    $expected = 'd32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847'
    Invoke-WebRequest -Uri "https://dl.google.com/go/$file" -OutFile $archive
    if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $expected) { throw 'Go 工具链校验失败。' }
    tar.exe -xf $archive -C $local
    if ($LASTEXITCODE -ne 0) { throw '无法解压 Go 工具链。' }
    Remove-Item -LiteralPath $archive
}
$go = Join-Path $env:GOROOT 'bin/go.exe'
function Invoke-LocalGo {
    & $go @args
    if ($LASTEXITCODE -ne 0) { throw "Go 命令失败 $args" }
}
Invoke-LocalGo telemetry off
Invoke-LocalGo version
Invoke-LocalGo mod download
Invoke-LocalGo mod verify
if ($Test) { Invoke-LocalGo test -short . ./internal/... }
if ($PublicPlayback) {
    $env:BILI_PUBLIC_TEST = '1'
    Invoke-LocalGo test -v -count=1 -timeout 180s ./internal/app
}
# Never point the packager at the portable user profile.
$stage = Join-Path $local 'stage'
Invoke-LocalGo tool mygo build -platform windows/amd64 -o $stage -skip-installer
$release = Join-Path $project 'dist'
[IO.Directory]::CreateDirectory($release) | Out-Null
$exe = Join-Path $release 'MyBilibili.exe'
$binary = Join-Path $stage 'windows-amd64/MyBilibili.exe'
if (!(Test-Path -LiteralPath $binary)) { throw '找不到 Windows x64 程序。' }
if ((Test-Path -LiteralPath $exe) -and (Get-CimInstance -ClassName Win32_Process -Filter "Name='MyBilibili.exe'" | Where-Object { $_.ExecutablePath -eq $exe })) {
    throw '请先退出正在运行的 MyBilibili，再重新构建。'
}
$runtime = Join-Path $release 'libmpv-2.dll'
if (!(Test-Path $runtime) -or (Get-FileHash -LiteralPath $runtime).Hash -ne $mpvDllHash) {
    if (!(Test-Path -LiteralPath $runtime)) {
        try { New-Item -ItemType HardLink -Path $runtime -Target $mpvDll -ErrorAction Stop | Out-Null }
        catch { Copy-Item -LiteralPath $mpvDll -Destination $runtime }
    } else {
        Copy-Item -LiteralPath $mpvDll -Destination $runtime -Force
    }
    if ((Get-FileHash -LiteralPath $runtime).Hash -ne $mpvDllHash) { throw 'libmpv 运行库校验失败。' }
}
Copy-Item -LiteralPath $binary -Destination $exe -Force
foreach ($file in 'Copyright','LICENSE.GPL','LICENSE.LGPL') { Copy-Item -LiteralPath "licenses/mpv/$file" -Destination "$release/mpv-$file" -Force }
foreach ($file in 'LICENSE','LICENSE-MARGIN','NOTICE') { Copy-Item -LiteralPath $file -Destination $release -Force }
if ($Desktop) {
    $folder = [Environment]::GetFolderPath('DesktopDirectory')
    $link = Join-Path $folder 'MyBilibili.lnk'
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($link)
    if ((Test-Path -LiteralPath $link) -and $shortcut.TargetPath -ne $exe) { throw "桌面已有不同的同名快捷方式 $link" }
    $shortcut.TargetPath = $exe
    $shortcut.WorkingDirectory = $release
    $shortcut.IconLocation = "$exe,0"
    $shortcut.Description = 'MyBilibili · 哔哩哔哩精简客户端'
    $shortcut.Save()
    if ($shell.CreateShortcut($link).TargetPath -ne $exe) { throw '桌面快捷方式检查失败。' }
    Write-Output $link
}
Get-FileHash -LiteralPath $exe

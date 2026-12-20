#Requires -Version 7.0
# Copy just the shipping executable. Never read the running user's data folder.
[CmdletBinding()]
param([switch]$Decode,[switch]$Device,[switch]$Online)
. "$PSScriptRoot/env.ps1"
Set-Location -LiteralPath $project
$expected = '0cdea144d82472c0fa7b74e6184d30cbea123d2bcad9f4f8dec9bded4fccb62a'
$root = [IO.Path]::GetFullPath($env:GOTMPDIR)
$name = "便携 单文件-" + [guid]::NewGuid().ToString('N')
$dir = Join-Path $root $name
$test = Join-Path $dir 'MyBilibili.exe'
$runtime = Join-Path $dir ('data/runtime/' + $expected.Substring(0,12) + '/libmpv-2.dll')
[void](New-Item -ItemType Directory -Path $dir)
try {
    Copy-Item -LiteralPath 'dist/MyBilibili.exe' -Destination $test
    if (@(Get-ChildItem -LiteralPath $dir -Force).Count -ne 1) { throw 'Test directory is not clean' }
    foreach ($step in 'cold','cached','repair') {
        if ($step -eq 'repair') { [IO.File]::WriteAllText($runtime, 'corrupt test fixture') }
        $process = Start-Process -FilePath $test -WorkingDirectory $dir -ArgumentList '--check-libmpv' -WindowStyle Hidden -Wait -PassThru -RedirectStandardError "$dir/check.err" -RedirectStandardOutput "$dir/check.out"
        if ($process.ExitCode -ne 0) { throw (Get-Content -LiteralPath "$dir/check.err" -Raw) }
        if ((Get-FileHash -LiteralPath $runtime).Hash -ne $expected) { throw 'Unexpected DLL' }
        if ($step -eq 'cached' -and (Get-Item -LiteralPath $runtime).LastWriteTimeUtc -ne $stamp) { throw 'Unexpected rewrite' }
        $stamp = (Get-Item -LiteralPath $runtime).LastWriteTimeUtc
        Write-Output "libmpv $step OK"
    }
    $env:MYBILI_TEST_MPV = $runtime
    if ($Online) {
        $env:BILI_MPV_EMBED_TEST = '1'
        try {
            go test -count=1 -v -timeout 90s ./internal/app
            if ($LASTEXITCODE -ne 0) { throw 'Online playback failed' }
        } finally { $env:BILI_MPV_EMBED_TEST = '0' }
    }
    if ($Decode -or $Device) {
        $env:BILI_MPV_LOCAL_TEST = '1'
        if ($Device) { $env:BILI_MPV_DEVICE_TEST = '1' }
        go test -count=1 -v -timeout 80s ./internal/mpv ./internal/app -run 'TestDecode|TestEmbeddedD3D|TestMPVTracks'
        if ($LASTEXITCODE -ne 0) { throw 'Playback failed' }
    }
} finally {
    $actual = (Resolve-Path -LiteralPath $dir).Path
    if ((Split-Path $actual -Parent) -eq $root -and (Split-Path $actual -Leaf) -eq $name -and $root -eq (Join-Path $local 'tmp')) {
        Remove-Item -LiteralPath $actual -Recurse -Force
    }
}

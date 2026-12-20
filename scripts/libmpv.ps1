# Use only a pinned x64 build. Nothing is installed in Windows or added to PATH.
$mpvDir = Join-Path $local 'mpv'
$mpvDll = Join-Path $mpvDir 'libmpv-2.dll'
$mpvArchive = Join-Path $mpvDir 'mpv-dev.7z'
$mpvUrl = 'https://github.com/shinchiro/mpv-winbuild-cmake/releases/download/20261210/mpv-dev-x86_64-20261210-git-afd386480c.7z'
$mpvArchiveHash = '9f7cb0c52e4e1297aa5ab2e33fe59273b81646a8d93b9361042d8d4c875d3af5'
$mpvDllHash = '0cdea144d82472c0fa7b74e6184d30cbea123d2bcad9f4f8dec9bded4fccb62a'
[void][IO.Directory]::CreateDirectory($mpvDir)
if (!(Test-Path -LiteralPath $mpvDll)) {
    if (!(Test-Path -LiteralPath $mpvArchive) -or (Get-FileHash -LiteralPath $mpvArchive).Hash -ne $mpvArchiveHash) {
        Invoke-WebRequest -Uri $mpvUrl -OutFile $mpvArchive -TimeoutSec 240
    }
    if ((Get-FileHash -LiteralPath $mpvArchive).Hash -ne $mpvArchiveHash) { throw 'libmpv 归档校验失败。' }
    tar.exe -xf $mpvArchive -C $mpvDir libmpv-2.dll
    if ($LASTEXITCODE -ne 0) { throw '无法解压 libmpv。' }
}
if ((Get-FileHash -LiteralPath $mpvDll).Hash -ne $mpvDllHash) { throw 'libmpv DLL 校验失败。' }
$env:MYBILI_TEST_MPV = $mpvDll
# go:embed requires a file inside the module. Stream directly to a local staging file.
[void][IO.Directory]::CreateDirectory((Join-Path $project 'bundle'))
$payload = Join-Path $project "bundle/libmpv-$mpvDllHash.gz"
if (!(Test-Path -LiteralPath $payload)) {
    $tmp = "$payload.$PID.tmp"
    $source = [IO.File]::OpenRead($mpvDll)
    try {
        $out = [IO.File]::Create($tmp)
        try {
            $gzip = [IO.Compression.GZipStream]::new($out,[IO.Compression.CompressionLevel]::Optimal)
            try { $source.CopyTo($gzip) } finally { $gzip.Dispose() }
        } finally { $out.Dispose() }
        Move-Item -LiteralPath $tmp -Destination $payload -Force
    } finally {
        $source.Dispose()
        if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp }
    }
}

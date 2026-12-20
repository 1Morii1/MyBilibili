#Requires -Version 7.0
# Invoke via pwsh -NoProfile -File. All media are locally generated silent test patterns.
param([switch]$Device,[switch]$Online)
. "$PSScriptRoot/env.ps1"
. "$PSScriptRoot/libmpv.ps1"
$ProgressPreference = 'SilentlyContinue'
$PSNativeCommandUseErrorActionPreference = $true
$ffmpeg = Join-Path $local 'bin/ffmpeg.exe'
if (!(Test-Path -LiteralPath $ffmpeg)) { throw '测试需要 .local/bin/ffmpeg.exe，带 libx265。' }
$work = Join-Path $local 'tmp'
Set-Location -LiteralPath $work
& $ffmpeg -v error -y -f lavfi -i 'testsrc2=size=640x360:rate=24' -t 9 -pix_fmt yuv420p10le -c:v libx265 -preset ultrafast -x265-params 'log-level=error:pools=2:colorprim=bt2020:transfer=smpte2084:colormatrix=bt2020nc:hdr10=1:max-cll=1000,400:master-display=G(13250,34500)B(7500,3000)R(34000,16000)WP(15635,16450)L(10000000,1)' -color_primaries bt2020 -color_trc smpte2084 -colorspace bt2020nc -an -tag:v hvc1 -movflags '+dash+global_sidx' -f mp4 pq-test.m4s
& $ffmpeg -v error -y -f lavfi -i 'anullsrc=r=96000:cl=stereo' -t 9 -c:a flac -sample_fmt s32 -bits_per_raw_sample 24 -movflags '+dash+global_sidx' -f mp4 flac-test.m4s
$env:BILI_MPV_LOCAL_TEST = '1'
if ($Device) {
    $tool = Join-Path $local 'bin/dovi_tool.exe'
    if (!(Test-Path -LiteralPath $tool)) {
        Invoke-WebRequest 'https://github.com/quietvoid/dovi_tool/releases/download/2.3.4/dovi_tool-2.3.4-x86_64-pc-windows-msvc.zip' -OutFile dovi.zip
        if ((Get-FileHash dovi.zip).Hash -ne '0d9733d311dfe49f9dca0c350f7e6d978182673d333c6f07f7365daf9e6c81eb') { throw 'dovi_tool 校验失败。' }
        tar.exe -xf dovi.zip -C "$local/bin" dovi_tool.exe
    }
    '{"cm_version":"V40","length":216,"level6":{"max_display_mastering_luminance":1000,"min_display_mastering_luminance":1,"max_content_light_level":1000,"max_frame_average_light_level":400}}' | Set-Content generator.json -Encoding ascii
    & $ffmpeg -v error -y -i pq-test.m4s -c copy -bsf:v hevc_mp4toannexb base.hevc
    & $tool generate -j generator.json -o test.rpu
    & $tool inject-rpu -i base.hevc -r test.rpu -o dovi-test.hevc
    & $ffmpeg -v error -y -r 24 -i dovi-test.hevc -c:v copy -strict unofficial -tag:v hvc1 -f mp4 dovi-test.mp4
    $env:BILI_MPV_DEVICE_TEST = '1'
}
Set-Location -LiteralPath $project
go test -timeout 80s -count=1 -v ./internal/mpv ./internal/app -run 'TestDecode|TestEmbeddedD3D|TestMPVTracks|TestOutputControls|TestEnhancedSelection'
if ($Online) {
    $env:BILI_MPV_EMBED_TEST = '1'
    go test -v -count=1 ./internal/app
}

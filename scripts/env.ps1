#Requires -Version 7
$ErrorActionPreference = 'Stop'
$project = Split-Path $PSScriptRoot
$local = Join-Path (Split-Path $project) '.local'
foreach ($dir in 'tmp','home','cache','pkg','bin','config','appdata','localappdata') {
    [IO.Directory]::CreateDirectory((Join-Path $local $dir)) | Out-Null
}
$env:GOROOT = "$local\go"
$env:GOENV = 'off'
$env:GOTOOLCHAIN = 'local'
$env:GOWORK = 'off'
$env:GOPATH = "$local\home"
$env:GOBIN = "$local\bin"
$env:GOCACHE = "$local\cache"
$env:GOMODCACHE = "$local\pkg"
$env:GOTMPDIR = $env:TMP = $env:TEMP = "$local\tmp"
$env:APPDATA = "$local\appdata"
$env:LOCALAPPDATA = "$local\localappdata"
$env:XDG_CONFIG_HOME = "$local\config"
$env:PATH = "$env:GOROOT\bin;$env:GOBIN;$env:PATH"
$env:CGO_ENABLED = '0'
$env:GOPROXY = 'https://proxy.golang.org|https://goproxy.cn'

# 开发环境变量（本机沙箱内使用；容器构建不依赖此文件）
# 用法： pwsh -NoProfile -Command ". .\dev.ps1; go test ./..."

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path

$env:GOROOT    = Join-Path $Root '.toolchain\go'
$env:GOPATH    = Join-Path $Root '.gopath'
$env:GOMODCACHE = Join-Path $Root '.gopath\pkg\mod'
$env:GOCACHE   = Join-Path $Root '.gocache'
$env:GOPROXY   = 'https://goproxy.cn,direct'
$env:GOSUMDB   = 'off'
$env:GOFLAGS   = '-mod=mod'
$env:CGO_ENABLED = '0'
$env:PATH      = (Join-Path $env:GOROOT 'bin') + ';' + $env:PATH

$env:NPM_CONFIG_CACHE = Join-Path $Root '.npmcache'
$env:NPM_CONFIG_FUND  = 'false'
$env:NPM_CONFIG_AUDIT = 'false'
$env:NODE_NO_WARNINGS = '1'

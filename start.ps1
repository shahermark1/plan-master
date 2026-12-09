# 一键本地运行（Windows / PowerShell）
# 用法：  .\start.ps1            # 默认 8080 端口、数据在 .\data
#         .\start.ps1 -Port 9000 -DataDir D:\pm-data
param(
    [int]$Port = 8080,
    [string]$DataDir = ""
)

$ErrorActionPreference = "Stop"
$Root = $PSScriptRoot
Set-Location $Root

# 1) 准备 Go 工具链（优先项目内 .toolchain）
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    if (Test-Path ".\.toolchain\go\bin\go.exe") {
        . .\dev.ps1
    } else {
        throw "未找到 go 命令行，请安装 Go 1.22+ 或保留项目内 .toolchain 目录"
    }
}

# 2) 前端：board/dist 不存在则构建（需要 node/npm）
$BoardDir = Join-Path $Root "board"
$SpaDir = Join-Path $BoardDir "dist"
if (-not (Test-Path (Join-Path $SpaDir "index.html"))) {
    if (-not (Test-Path $BoardDir)) { throw "未找到前端目录 $BoardDir" }
    Write-Host "==> board/dist 不存在，开始构建前端..."
    Push-Location $BoardDir
    if (Test-Path "package-lock.json") { npm ci --no-audit --no-fund } else { npm install --no-audit --no-fund }
    npm run build
    Pop-Location
}

# 3) 后端构建（静态单文件）
Write-Host "==> 编译后端 planmaster.exe ..."
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o planmaster.exe ./cmd/server

# 4) 运行
if ([string]::IsNullOrEmpty($DataDir)) { $DataDir = Join-Path $Root "data" }
New-Item -ItemType Directory -Force $DataDir | Out-Null
$env:PORT = "$Port"
$env:PLAN_DATA_DIR = (Resolve-Path $DataDir).Path
$env:SEED_DEMO = "1"
Write-Host "==> 服务启动: http://127.0.0.1:$Port   数据目录: $env:PLAN_DATA_DIR"
Write-Host "==> 默认账号 admin / Admin@123"
& ".\planmaster.exe" -spa "$SpaDir"
